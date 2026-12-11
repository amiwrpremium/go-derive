package transport_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amiwrpremium/go-derive/internal/jsonrpc"
	"github.com/amiwrpremium/go-derive/internal/testutil"
	"github.com/amiwrpremium/go-derive/internal/transport"
	derrors "github.com/amiwrpremium/go-derive/pkg/errors"
)

func newConnectedWS(t *testing.T, srv *testutil.MockWSServer) *transport.WSTransport {
	t.Helper()
	cfg := transport.WSConfig{URL: srv.URL(), PingInterval: 50 * time.Millisecond}
	tt, err := transport.NewWS(cfg)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	require.NoError(t, tt.Connect(ctx))
	return tt
}

func TestWSTransport_RequiresURL(t *testing.T) {
	_, err := transport.NewWS(transport.WSConfig{})
	assert.Error(t, err)
}

func TestWSTransport_CallSuccess(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()
	srv.HandleResult("public/get_time", 1700000000000)

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	var got int64
	require.NoError(t, tt.Call(context.Background(), "public/get_time", nil, &got))
	assert.Equal(t, int64(1700000000000), got)
}

func TestWSTransport_CallAPIError(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()
	srv.Handle("x", func(json.RawMessage) (any, *jsonrpc.Error) {
		return nil, &jsonrpc.Error{Code: 10002, Message: "rate"}
	})

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	err := tt.Call(context.Background(), "x", nil, nil)
	require.Error(t, err)
	var apiErr *derrors.APIError
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, 10002, apiErr.Code)
}

func TestWSTransport_CallContextCancelled(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()
	// No handler — server returns method-not-found, but we cancel before
	// the response can arrive.
	srv.Handle("slow", func(json.RawMessage) (any, *jsonrpc.Error) {
		time.Sleep(200 * time.Millisecond)
		return "ok", nil
	})
	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := tt.Call(ctx, "slow", nil, nil)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestWSTransport_CallNotConnected(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()
	tt, err := transport.NewWS(transport.WSConfig{URL: srv.URL()})
	require.NoError(t, err)
	err = tt.Call(context.Background(), "x", nil, nil)
	assert.ErrorIs(t, err, derrors.ErrNotConnected)
}

func TestWSTransport_DoubleConnect(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()
	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()
	err := tt.Connect(context.Background())
	assert.ErrorIs(t, err, derrors.ErrAlreadyConnected)
}

func TestWSTransport_Subscribe_NotificationDispatch(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	dec := func(raw json.RawMessage) (any, error) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, err
		}
		return s, nil
	}
	sub, err := tt.Subscribe(context.Background(), "trades.BTC-PERP", dec)
	require.NoError(t, err)
	defer func() { _ = sub.Close() }()

	require.True(t, srv.WaitSubscribed("trades.BTC-PERP", 1*time.Second))
	srv.Notify("trades.BTC-PERP", "first")
	srv.Notify("trades.BTC-PERP", "second")

	got := []string{}
	deadline := time.After(1 * time.Second)
	for len(got) < 2 {
		select {
		case <-deadline:
			t.Fatalf("got only %v before timeout", got)
		case v, ok := <-sub.Updates():
			require.True(t, ok)
			got = append(got, v.(string))
		}
	}
	assert.Equal(t, []string{"first", "second"}, got)
}

func TestWSTransport_IsConnected(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()
	tt := newConnectedWS(t, srv)
	assert.True(t, tt.IsConnected())
	require.NoError(t, tt.Close())
	assert.False(t, tt.IsConnected())
}

func TestWSTransport_CloseFinishesPending(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()
	tt := newConnectedWS(t, srv)
	require.NoError(t, tt.Close())
	// A second Close is a no-op.
	require.NoError(t, tt.Close())
}

// decodeStringAny decodes a JSON string payload; the shape the tests below
// push through the mock server.
func decodeStringAny(raw json.RawMessage) (any, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	return s, nil
}

// recvUpdate returns the next value on sub.Updates, failing the test if
// none arrives within 2s or the channel is closed.
func recvUpdate(t *testing.T, sub transport.Subscription) any {
	t.Helper()
	select {
	case v, ok := <-sub.Updates():
		require.True(t, ok, "Updates closed while waiting for a value")
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("no update within 2s")
		return nil
	}
}

// requireUpdatesClosed fails the test unless sub.Updates is closed within
// 2s without yielding a value.
func requireUpdatesClosed(t *testing.T, sub transport.Subscription) {
	t.Helper()
	select {
	case v, ok := <-sub.Updates():
		require.False(t, ok, "unexpected update %v", v)
	case <-time.After(2 * time.Second):
		t.Fatal("Updates still open after 2s")
	}
}

// TestWSTransport_CloseStopsReconnectLoop: with Reconnect enabled, Close
// must stop the reconnect loop. It used to read the nil conn that Close
// leaves behind as a dropped connection and redial within about a second.
func TestWSTransport_CloseStopsReconnectLoop(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	tt, err := transport.NewWS(transport.WSConfig{
		URL:          srv.URL(),
		Reconnect:    true,
		PingInterval: time.Second,
	})
	require.NoError(t, err)
	require.NoError(t, tt.Connect(context.Background()))
	require.True(t, srv.WaitClients(1, time.Second))

	require.NoError(t, tt.Close())

	// The loop polls once a second, so 2.5s covers at least two rounds.
	assert.False(t, srv.WaitClients(2, 2500*time.Millisecond),
		"transport redialled after Close")
	assert.False(t, tt.IsConnected())
}

// TestWSTransport_ConnectAfterClose: Close is terminal, so a later Connect
// fails instead of reopening a socket.
func TestWSTransport_ConnectAfterClose(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	tt := newConnectedWS(t, srv)
	require.NoError(t, tt.Close())

	err := tt.Connect(context.Background())
	require.Error(t, err)
	var connErr *derrors.ConnectionError
	assert.ErrorAs(t, err, &connErr)
	assert.False(t, tt.IsConnected())
}

// TestWSTransport_CloseFailsPendingCalls: Close must fail in-flight calls
// right away instead of leaving them blocked until their own ctx expires.
func TestWSTransport_CloseFailsPendingCalls(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	started := make(chan struct{})
	release := make(chan struct{})
	defer close(release) // runs before srv.Close, freeing the handler
	srv.Handle("slow", func(json.RawMessage) (any, *jsonrpc.Error) {
		close(started)
		<-release
		return "late", nil
	})

	tt := newConnectedWS(t, srv)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	errCh := make(chan error, 1)
	go func() { errCh <- tt.Call(ctx, "slow", nil, nil) }()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("server never received the call")
	}
	require.NoError(t, tt.Close())

	select {
	case err := <-errCh:
		assert.ErrorIs(t, err, derrors.ErrSubscriptionClosed)
		var connErr *derrors.ConnectionError
		assert.ErrorAs(t, err, &connErr)
	case <-time.After(2 * time.Second):
		t.Fatal("Call still blocked 2s after Close")
	}
}

// TestWSTransport_DropEndsSubscriptionsWithoutReconnect: with Reconnect
// disabled a dropped connection ends every subscription, closing Updates
// and Errors and reporting the connection error from Err.
func TestWSTransport_DropEndsSubscriptionsWithoutReconnect(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	sub, err := tt.Subscribe(context.Background(), "trades.DROP", decodeStringAny)
	require.NoError(t, err)
	require.True(t, srv.WaitSubscribed("trades.DROP", time.Second))

	srv.DropClients()

	requireUpdatesClosed(t, sub)
	var connErr *derrors.ConnectionError
	assert.ErrorAs(t, sub.Err(), &connErr)
	_, ok := <-sub.Errors()
	assert.False(t, ok, "Errors should be closed too")
}

// TestWSTransport_SubscriptionCloseUnsubscribes: closing the only handle on
// a channel sends the server an unsubscribe and ends the handle cleanly.
func TestWSTransport_SubscriptionCloseUnsubscribes(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	sub, err := tt.Subscribe(context.Background(), "trades.U", decodeStringAny)
	require.NoError(t, err)
	require.True(t, srv.WaitSubscribed("trades.U", time.Second))

	require.NoError(t, sub.Close())

	// Close waits for the unsubscribe reply, so the server has already
	// dropped the channel.
	assert.False(t, srv.Subscribed("trades.U"), "server still subscribed after Close")
	requireUpdatesClosed(t, sub)
	assert.NoError(t, sub.Err(), "an explicit Close is a clean shutdown")
	require.NoError(t, sub.Close(), "Close is idempotent")
}

// TestWSTransport_SubscribeAfterCloseGetsFreshHandle: a Subscribe after
// Close must not hand back the closed handle. The stale handle used to
// drop about half of all events.
func TestWSTransport_SubscribeAfterCloseGetsFreshHandle(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	old, err := tt.Subscribe(context.Background(), "trades.R", decodeStringAny)
	require.NoError(t, err)
	require.NoError(t, old.Close())

	sub, err := tt.Subscribe(context.Background(), "trades.R", decodeStringAny)
	require.NoError(t, err)
	defer func() { _ = sub.Close() }()
	require.True(t, srv.WaitSubscribed("trades.R", time.Second))

	const n = 20
	want := make([]any, 0, n)
	for i := range n {
		want = append(want, strconv.Itoa(i))
		srv.Notify("trades.R", strconv.Itoa(i))
	}
	got := make([]any, 0, n)
	for range n {
		got = append(got, recvUpdate(t, sub))
	}
	assert.Equal(t, want, got)
}

// TestWSTransport_ReconnectSkipsClosedSubscriptions: after a reconnect only
// the channels that still have an open handle are resubscribed.
func TestWSTransport_ReconnectSkipsClosedSubscriptions(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	reconnected := make(chan error, 1)
	tt, err := transport.NewWS(transport.WSConfig{
		URL:          srv.URL(),
		Reconnect:    true,
		PingInterval: time.Second,
		OnReconnect: func(err error) {
			select {
			case reconnected <- err:
			default:
			}
		},
	})
	require.NoError(t, err)
	require.NoError(t, tt.Connect(context.Background()))
	defer func() { _ = tt.Close() }()

	keep, err := tt.Subscribe(context.Background(), "trades.KEEP", decodeStringAny)
	require.NoError(t, err)
	defer func() { _ = keep.Close() }()
	gone, err := tt.Subscribe(context.Background(), "trades.GONE", decodeStringAny)
	require.NoError(t, err)
	require.True(t, srv.WaitSubscribed("trades.KEEP", time.Second))
	require.True(t, srv.WaitSubscribed("trades.GONE", time.Second))

	require.NoError(t, gone.Close())
	srv.DropClients()

	select {
	case err := <-reconnected:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("transport never reconnected")
	}
	assert.True(t, srv.Subscribed("trades.KEEP"), "open subscription not restored")
	assert.False(t, srv.Subscribed("trades.GONE"), "closed subscription was resubscribed")
}

// TestWSTransport_SharedChannelHandles: two Subscribe calls on one channel
// share the server subscription but get separate handles. Each handle sees
// every event, closing one leaves the other running, and the server is
// unsubscribed only when the last handle closes.
func TestWSTransport_SharedChannelHandles(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	a, err := tt.Subscribe(context.Background(), "trades.S", decodeStringAny)
	require.NoError(t, err)
	b, err := tt.Subscribe(context.Background(), "trades.S", decodeStringAny)
	require.NoError(t, err)
	require.True(t, srv.WaitSubscribed("trades.S", time.Second))

	srv.Notify("trades.S", "one")
	assert.Equal(t, "one", recvUpdate(t, a))
	assert.Equal(t, "one", recvUpdate(t, b))

	require.NoError(t, a.Close())
	requireUpdatesClosed(t, a)
	assert.True(t, srv.Subscribed("trades.S"), "closing one handle unsubscribed the other")

	srv.Notify("trades.S", "two")
	assert.Equal(t, "two", recvUpdate(t, b))

	require.NoError(t, b.Close())
	assert.False(t, srv.Subscribed("trades.S"), "last Close should unsubscribe")
}

// TestWSTransport_SubscribeFailureEndsJoinedHandles: a handle that joins a
// channel while its first subscribe RPC is in flight ends with that RPC's
// error if the RPC fails, rather than waiting forever for events.
func TestWSTransport_SubscribeFailureEndsJoinedHandles(t *testing.T) {
	srv := testutil.NewMockWSServer()
	defer srv.Close()

	started := make(chan struct{})
	release := make(chan struct{})
	srv.Handle("subscribe", func(json.RawMessage) (any, *jsonrpc.Error) {
		close(started)
		<-release
		return nil, &jsonrpc.Error{Code: -32602, Message: "bad channel"}
	})

	tt := newConnectedWS(t, srv)
	defer func() { _ = tt.Close() }()

	firstErr := make(chan error, 1)
	go func() {
		_, err := tt.Subscribe(context.Background(), "bogus", decodeStringAny)
		firstErr <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("server never received the subscribe")
	}

	joined, err := tt.Subscribe(context.Background(), "bogus", decodeStringAny)
	require.NoError(t, err)
	close(release)

	var apiErr *derrors.APIError
	require.ErrorAs(t, <-firstErr, &apiErr)
	requireUpdatesClosed(t, joined)
	assert.ErrorAs(t, joined.Err(), &apiErr)
}
