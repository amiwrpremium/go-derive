# Changelog

All notable changes to this project will be documented in this file. See
[Conventional Commits](https://www.conventionalcommits.org/) for commit message
guidelines.

This file is maintained by [release-please](https://github.com/googleapis/release-please);
do not edit it by hand.

## [0.27.6](https://github.com/amiwrpremium/go-derive/compare/v0.27.5...v0.27.6) (2026-12-21)


### Continuous Integration

* fail required checks rollup on any non-success result ([#216](https://github.com/amiwrpremium/go-derive/issues/216)) ([a5bc147](https://github.com/amiwrpremium/go-derive/commit/a5bc147ae536e9303df8adcbc5bd5fd17815330f))
* run verify-release after release.yml finishes ([#215](https://github.com/amiwrpremium/go-derive/issues/215)) ([d352e07](https://github.com/amiwrpremium/go-derive/commit/d352e07e9258994925eb31c412e37f7db174ea50))

## [0.27.5](https://github.com/amiwrpremium/go-derive/compare/v0.27.4...v0.27.5) (2026-12-21)


### Dependencies

* **deps:** update dependency editorconfig-checker/editorconfig-checker to v4.1.0 ([#211](https://github.com/amiwrpremium/go-derive/issues/211)) ([31c014a](https://github.com/amiwrpremium/go-derive/commit/31c014a391911643326f131bc0f5176c1746acbf))
* **deps:** update github actions ([#210](https://github.com/amiwrpremium/go-derive/issues/210)) ([7b8520c](https://github.com/amiwrpremium/go-derive/commit/7b8520cdf0594f941404b1a46b51bd2a56f84eab))
* **deps:** update github actions ([#212](https://github.com/amiwrpremium/go-derive/issues/212)) ([ccf268d](https://github.com/amiwrpremium/go-derive/commit/ccf268d2abfdd2166658ca7ba04b14c9ec7485e6))
* **deps:** update golangci/golangci-lint-action action to v10 ([#213](https://github.com/amiwrpremium/go-derive/issues/213)) ([1067d91](https://github.com/amiwrpremium/go-derive/commit/1067d914aeb70c0f9569b2534cd49f9889ce1e38))
* **deps:** update module github.com/evilmartians/lefthook/v2 to v2.3.3 ([#209](https://github.com/amiwrpremium/go-derive/issues/209)) ([6442b86](https://github.com/amiwrpremium/go-derive/commit/6442b8638005dbca51d61bcda198efb622399946))
* **deps:** update module github.com/google/go-licenses to v2 ([#207](https://github.com/amiwrpremium/go-derive/issues/207)) ([723d27e](https://github.com/amiwrpremium/go-derive/commit/723d27e6a0730c69faca383273ceac42247ba1b9))
* **deps:** update reviewdog/action-actionlint action to v1.85.1 ([#206](https://github.com/amiwrpremium/go-derive/issues/206)) ([53cc362](https://github.com/amiwrpremium/go-derive/commit/53cc3625e71cd6513ed574fa640075e441ce6fda))


### Documentation

* note that v0.27.x targets Derive's v2 API ([#214](https://github.com/amiwrpremium/go-derive/issues/214)) ([923e658](https://github.com/amiwrpremium/go-derive/commit/923e65868bbb5b81f694e144b8a39690af894453))

## [0.27.4](https://github.com/amiwrpremium/go-derive/compare/v0.27.3...v0.27.4) (2026-12-13)


### Bug Fixes

* **transport:** stop reconnect after Close and fix ws subscription lifecycle ([#198](https://github.com/amiwrpremium/go-derive/issues/198)) ([d1d70a8](https://github.com/amiwrpremium/go-derive/commit/d1d70a8979db93f1227bce02985d81a0a503670f))


### Dependencies

* **deps:** update github actions ([#190](https://github.com/amiwrpremium/go-derive/issues/190)) ([832e8b5](https://github.com/amiwrpremium/go-derive/commit/832e8b509761ae53fd0361e83ac06f7c989a0802))
* **deps:** update github actions ([#191](https://github.com/amiwrpremium/go-derive/issues/191)) ([c56b4f5](https://github.com/amiwrpremium/go-derive/commit/c56b4f51585d159c46dd37cba9b0b969732a35ec))
* **deps:** update github actions (major) ([#192](https://github.com/amiwrpremium/go-derive/issues/192)) ([67d2201](https://github.com/amiwrpremium/go-derive/commit/67d22013195ecdc78cf6c98378f7cabb77f5ea93))
* **deps:** update go modules (non-major) ([#195](https://github.com/amiwrpremium/go-derive/issues/195)) ([f268996](https://github.com/amiwrpremium/go-derive/commit/f26899630283f594f977669bd506cafe92159e01))
* **deps:** update module github.com/ethereum/go-ethereum to v1.17.11 ([#194](https://github.com/amiwrpremium/go-derive/issues/194)) ([dc5a309](https://github.com/amiwrpremium/go-derive/commit/dc5a3093a4ece1daadb0e8ed2a7b150495ff769b))
* revert gorilla/websocket to v1.5.3 ([#203](https://github.com/amiwrpremium/go-derive/issues/203)) ([aea79f1](https://github.com/amiwrpremium/go-derive/commit/aea79f1de6f5a3f7c0194924ce5f1ea62f60e6ce))


### Tests

* update integration tests to current method signatures ([#200](https://github.com/amiwrpremium/go-derive/issues/200)) ([13e77f6](https://github.com/amiwrpremium/go-derive/commit/13e77f6ccf09565667c882a264d04515c96cadfc))


### Continuous Integration

* let Renovate manage Go toolchain pins; fix coverage upload ([#204](https://github.com/amiwrpremium/go-derive/issues/204)) ([379d2f8](https://github.com/amiwrpremium/go-derive/commit/379d2f8ad6fa276b7ae478ce16c4e7f3f946dc65))
* move CI to Go 1.27.5 and pin lint tools ([#196](https://github.com/amiwrpremium/go-derive/issues/196)) ([0a98a2b](https://github.com/amiwrpremium/go-derive/commit/0a98a2bf943ce4ae2549c35951512652b5318c19))

## [0.27.3](https://github.com/amiwrpremium/go-derive/compare/v0.27.2...v0.27.3) (2026-05-25)


### Dependencies

* **deps:** update crate-ci/typos action to v1.46.3 ([#189](https://github.com/amiwrpremium/go-derive/issues/189)) ([d9effda](https://github.com/amiwrpremium/go-derive/commit/d9effda9a60cdc0c2a271b0c28a5a096adf7cfb4))
* **deps:** update github actions ([#186](https://github.com/amiwrpremium/go-derive/issues/186)) ([6f76288](https://github.com/amiwrpremium/go-derive/commit/6f76288db2ccabfb855424926f086dbd2e4f5e69))
* **deps:** update github actions ([#187](https://github.com/amiwrpremium/go-derive/issues/187)) ([1eb0882](https://github.com/amiwrpremium/go-derive/commit/1eb088217380bdcf454c6f5478264293692b0a0b))

## [0.27.2](https://github.com/amiwrpremium/go-derive/compare/v0.27.1...v0.27.2) (2026-05-19)


### Dependencies

* **deps:** update codecov/codecov-action action to v6.0.1 ([#182](https://github.com/amiwrpremium/go-derive/issues/182)) ([6627f77](https://github.com/amiwrpremium/go-derive/commit/6627f774db7ecd949c2b72bff6d4ee192f426661))


### Documentation

* fix descriptor-channel drift across getting-started, subscriptions, architecture, transports ([#184](https://github.com/amiwrpremium/go-derive/issues/184)) ([6779092](https://github.com/amiwrpremium/go-derive/commit/677909275ee9614b8fe49bb3ff4b303187557ee3))

## [0.27.1](https://github.com/amiwrpremium/go-derive/compare/v0.27.0...v0.27.1) (2026-05-18)


### Bug Fixes

* **types:** field-level drift fixes (MarginWatch, RFQ fill_rate, InstrumentTicker) ([#181](https://github.com/amiwrpremium/go-derive/issues/181)) ([5349318](https://github.com/amiwrpremium/go-derive/commit/5349318c42d8cb13175e1bbdd305b5ea270d5e93))


### Documentation

* note SubscribeTicker deprecation in MIGRATING.md historical entry ([#179](https://github.com/amiwrpremium/go-derive/issues/179)) ([222db2b](https://github.com/amiwrpremium/go-derive/commit/222db2b593d5ce238531af1f95677a22d3758480))

## [0.27.0](https://github.com/amiwrpremium/go-derive/compare/v0.26.0...v0.27.0) (2026-05-18)


### Features

* **methods:** add SendQuoteDebug and ExecuteQuoteDebug for RFQ signing pre-flight ([#177](https://github.com/amiwrpremium/go-derive/issues/177)) ([b5514f3](https://github.com/amiwrpremium/go-derive/commit/b5514f307fc5a5b2cbf0948df0141d933418f23d))

## [0.26.0](https://github.com/amiwrpremium/go-derive/compare/v0.25.0...v0.26.0) (2026-05-18)


### Features

* **methods:** add GetWalletsFromSessionKey for public/get_wallets_from_session_key ([#175](https://github.com/amiwrpremium/go-derive/issues/175)) ([f1b77dc](https://github.com/amiwrpremium/go-derive/commit/f1b77dc7e236769df710a71b1e25ed53242dea4c))

## [0.25.0](https://github.com/amiwrpremium/go-derive/compare/v0.24.0...v0.25.0) (2026-05-18)


### Features

* **methods:** add ChangeSessionKeyLabel for private/change_session_key_label ([#172](https://github.com/amiwrpremium/go-derive/issues/172)) ([fd69ba1](https://github.com/amiwrpremium/go-derive/commit/fd69ba14651cb9382ef49f9865808701e3aeb6e0))


### Continuous Integration

* exclude auto-generated CHANGELOG.md from typos ([#174](https://github.com/amiwrpremium/go-derive/issues/174)) ([5351e91](https://github.com/amiwrpremium/go-derive/commit/5351e917267beacfb58e58a8cd09746212808468))

## [0.24.0](https://github.com/amiwrpremium/go-derive/compare/v0.23.4...v0.24.0) (2026-05-17)


### Features

* **enums:** add CancelReasonRFQNoLongerOpen for RFQ-specific cancels ([#170](https://github.com/amiwrpremium/go-derive/issues/170)) ([53dcfd4](https://github.com/amiwrpremium/go-derive/commit/53dcfd42c8677268b1a4ec899a9c3a322cf4c199))

## [0.23.4](https://github.com/amiwrpremium/go-derive/compare/v0.23.3...v0.23.4) (2026-05-17)


### Bug Fixes

* **auth:** correct testnet Deposit/Withdraw/Transfer module addresses ([#168](https://github.com/amiwrpremium/go-derive/issues/168)) ([8348088](https://github.com/amiwrpremium/go-derive/commit/8348088bed567ef28e79d87a82365c36b3651739))


### Dependencies

* **deps:** update github actions ([#164](https://github.com/amiwrpremium/go-derive/issues/164)) ([88537e3](https://github.com/amiwrpremium/go-derive/commit/88537e375902e8ea149478559f171fc3c71ffad9))


### Documentation

* **ws:** mark SubscribeTicker deprecated; use SubscribeTickerSlim ([#167](https://github.com/amiwrpremium/go-derive/issues/167)) ([39680e8](https://github.com/amiwrpremium/go-derive/commit/39680e8e52fed8274b3d34fa0b12dedffee10f4b))

## [0.23.3](https://github.com/amiwrpremium/go-derive/compare/v0.23.2...v0.23.3) (2026-05-17)


### Dependencies

* **deps:** update semgrep/semgrep docker digest to 9349edb ([#163](https://github.com/amiwrpremium/go-derive/issues/163)) ([3f811c7](https://github.com/amiwrpremium/go-derive/commit/3f811c70556c21670bf4f926b8ad9de7c602ed8b))

## [0.23.2](https://github.com/amiwrpremium/go-derive/compare/v0.23.1...v0.23.2) (2026-05-16)


### Miscellaneous

* trigger release-please ([#161](https://github.com/amiwrpremium/go-derive/issues/161)) ([308279b](https://github.com/amiwrpremium/go-derive/commit/308279b44a4c22723e1da2c024a961a00e1c3e11))

## [0.23.1](https://github.com/amiwrpremium/go-derive/compare/v0.23.0...v0.23.1) (2026-05-16)


### Miscellaneous

* trigger release-please ([#158](https://github.com/amiwrpremium/go-derive/issues/158)) ([03aa66c](https://github.com/amiwrpremium/go-derive/commit/03aa66c3e1df9da58c10b6288dc596568c547085))

## [0.23.0](https://github.com/amiwrpremium/go-derive/compare/v0.22.2...v0.23.0) (2026-05-16)


### Features

* **enums:** align CancelReason and TxStatus with documented wire values ([#155](https://github.com/amiwrpremium/go-derive/issues/155)) ([686b404](https://github.com/amiwrpremium/go-derive/commit/686b4044b6b3412f34eefef56c4530e073820c1f))

## [0.22.2](https://github.com/amiwrpremium/go-derive/compare/v0.22.1...v0.22.2) (2026-05-16)


### Bug Fixes

* **auth:** correct mainnet TradeModule address ([#153](https://github.com/amiwrpremium/go-derive/issues/153)) ([a396df4](https://github.com/amiwrpremium/go-derive/commit/a396df49b96793e9034e9755115c7334980c2f09))

## [0.22.1](https://github.com/amiwrpremium/go-derive/compare/v0.22.0...v0.22.1) (2026-05-16)


### Documentation

* refresh README and add MIGRATING.md ([#151](https://github.com/amiwrpremium/go-derive/issues/151)) ([6066441](https://github.com/amiwrpremium/go-derive/commit/6066441c08d72171739acd29883663d3e6e0ee18))

## [0.22.0](https://github.com/amiwrpremium/go-derive/compare/v0.21.0...v0.22.0) (2026-05-16)


### ⚠ BREAKING CHANGES

* **methods:** normalize method names to match doc and SDK conventions ([#149](https://github.com/amiwrpremium/go-derive/issues/149))

### Features

* **methods:** normalize method names to match doc and SDK conventions ([#149](https://github.com/amiwrpremium/go-derive/issues/149)) ([a44d4cf](https://github.com/amiwrpremium/go-derive/commit/a44d4cfaaca075cbe314c2ec7fa13f999bb3fa36))

## [0.21.0](https://github.com/amiwrpremium/go-derive/compare/v0.20.0...v0.21.0) (2026-05-16)


### ⚠ BREAKING CHANGES

* **types:** remove unused OrderParams builder pattern ([#147](https://github.com/amiwrpremium/go-derive/issues/147))

### Features

* **types:** remove unused OrderParams builder pattern ([#147](https://github.com/amiwrpremium/go-derive/issues/147)) ([5d1867b](https://github.com/amiwrpremium/go-derive/commit/5d1867ba63dcdf95e6b60a7440e1707f9943e2c3))

## [0.20.0](https://github.com/amiwrpremium/go-derive/compare/v0.19.0...v0.20.0) (2026-05-16)


### ⚠ BREAKING CHANGES

* **contracts:** remove pkg/contracts stub package ([#145](https://github.com/amiwrpremium/go-derive/issues/145))

### Features

* **contracts:** remove pkg/contracts stub package ([#145](https://github.com/amiwrpremium/go-derive/issues/145)) ([45d6bc3](https://github.com/amiwrpremium/go-derive/commit/45d6bc3de1ef35c998f21586cca957486f000cd1))

## [0.19.0](https://github.com/amiwrpremium/go-derive/compare/v0.18.0...v0.19.0) (2026-05-15)


### ⚠ BREAKING CHANGES

* **methods:** normalize GetOrders / GetOrderHistory query+page shape ([#143](https://github.com/amiwrpremium/go-derive/issues/143))

### Features

* **methods:** normalize GetOrders / GetOrderHistory query+page shape ([#143](https://github.com/amiwrpremium/go-derive/issues/143)) ([fbff14b](https://github.com/amiwrpremium/go-derive/commit/fbff14bc21aa23b9d5ec5e3bdb190a8f13f92365))

## [0.18.0](https://github.com/amiwrpremium/go-derive/compare/v0.17.0...v0.18.0) (2026-05-15)


### Features

* **ws:** subscription ergonomics — constants, validation, callbacks ([#140](https://github.com/amiwrpremium/go-derive/issues/140)) ([f82bed9](https://github.com/amiwrpremium/go-derive/commit/f82bed913b444e9a660cf75cd14a6e562fcc0710))


### Tests

* **ws:** close DropClients race in OnReconnect tests ([#142](https://github.com/amiwrpremium/go-derive/issues/142)) ([6417ac6](https://github.com/amiwrpremium/go-derive/commit/6417ac63fe1a71425c3b2647e67f416fca0a5a9c))

## [0.17.0](https://github.com/amiwrpremium/go-derive/compare/v0.16.0...v0.17.0) (2026-05-15)


### ⚠ BREAKING CHANGES

* **auth:** rename Signer Address/Owner to SessionAddress/OwnerAddress ([#138](https://github.com/amiwrpremium/go-derive/issues/138))

### Features

* **auth:** rename Signer Address/Owner to SessionAddress/OwnerAddress ([#138](https://github.com/amiwrpremium/go-derive/issues/138)) ([a39c0a9](https://github.com/amiwrpremium/go-derive/commit/a39c0a9ed0188562f8dab1c79f738a9476ba8c30))

## [0.16.0](https://github.com/amiwrpremium/go-derive/compare/v0.15.0...v0.16.0) (2026-05-15)


### Features

* **rest:** add WithHTTPTimeout option ([#136](https://github.com/amiwrpremium/go-derive/issues/136)) ([2d7af5b](https://github.com/amiwrpremium/go-derive/commit/2d7af5bc4f86b3a782dc1939770acc4d4c3c5a8b))

## [0.15.0](https://github.com/amiwrpremium/go-derive/compare/v0.14.1...v0.15.0) (2026-05-15)


### ⚠ BREAKING CHANGES

* **methods:** convert positional args to typed Input/Query structs ([#130](https://github.com/amiwrpremium/go-derive/issues/130))
* **types:** symmetric constructors across named identifier types ([#133](https://github.com/amiwrpremium/go-derive/issues/133))


### Features

* **methods:** convert positional args to typed Input/Query structs ([#130](https://github.com/amiwrpremium/go-derive/issues/130)) ([33950b5](https://github.com/amiwrpremium/go-derive/commit/33950b5))
* **types:** add Validate() to every input/query missing one ([#131](https://github.com/amiwrpremium/go-derive/issues/131)) ([e6d1a7c](https://github.com/amiwrpremium/go-derive/commit/e6d1a7c879183e74bce6dc1314fc2dad8491e562))
* **types:** symmetric constructors across named identifier types ([#133](https://github.com/amiwrpremium/go-derive/issues/133)) ([06b6674](https://github.com/amiwrpremium/go-derive/commit/06b6674))


### Miscellaneous

* **ci:** drop bump-patch-for-minor-pre-major from release-please config ([#134](https://github.com/amiwrpremium/go-derive/issues/134)) ([a6290bb](https://github.com/amiwrpremium/go-derive/commit/a6290bbf4921779b8d0eeed6e6a2f86cf0b413e1))

## [0.14.1](https://github.com/amiwrpremium/go-derive/compare/v0.14.0...v0.14.1) (2026-05-14)


### Features

* **errors:** categorise errors and add IsRetryable / Code helpers ([#129](https://github.com/amiwrpremium/go-derive/issues/129)) ([7edd55d](https://github.com/amiwrpremium/go-derive/commit/7edd55d4a58d152b6ea6555c72729e0ed702ec7f))
* **methods:** add *All companion methods for paginated endpoints ([#127](https://github.com/amiwrpremium/go-derive/issues/127)) ([226cc1f](https://github.com/amiwrpremium/go-derive/commit/226cc1f6d6a6bd08c16dbf11d5e5d5e3afae2cda))

## [0.14.0](https://github.com/amiwrpremium/go-derive/compare/v0.13.0...v0.14.0) (2026-05-14)


### ⚠ BREAKING CHANGES

* **methods:** expose documented optional fields on signed actions ([#125](https://github.com/amiwrpremium/go-derive/issues/125))
* **methods:** expose documented optional filters on read endpoints ([#123](https://github.com/amiwrpremium/go-derive/issues/123))
* **types:** fill in missing response fields across core DTOs ([#122](https://github.com/amiwrpremium/go-derive/issues/122))
* **ws:** align balances channel, cancel response, and orderbook with docs ([#119](https://github.com/amiwrpremium/go-derive/issues/119))

### Features

* **errors:** add eight missing JSON-RPC error code constants ([#124](https://github.com/amiwrpremium/go-derive/issues/124)) ([9cd7bb6](https://github.com/amiwrpremium/go-derive/commit/9cd7bb6efa185083a8ba024512db7839694b6390))
* **methods:** add session-key management endpoints ([#121](https://github.com/amiwrpremium/go-derive/issues/121)) ([23ce0f3](https://github.com/amiwrpremium/go-derive/commit/23ce0f3c5f20f5face78e5c02a6fcb76cec69c9b))
* **methods:** expose documented optional fields on signed actions ([#125](https://github.com/amiwrpremium/go-derive/issues/125)) ([1b02d27](https://github.com/amiwrpremium/go-derive/commit/1b02d272e268b4371f95c034d673e9531ddd9871))
* **methods:** expose documented optional filters on read endpoints ([#123](https://github.com/amiwrpremium/go-derive/issues/123)) ([ce45f65](https://github.com/amiwrpremium/go-derive/commit/ce45f65618881a1445f221375dd233572c101e76))
* **types:** fill in missing response fields across core DTOs ([#122](https://github.com/amiwrpremium/go-derive/issues/122)) ([e2ef244](https://github.com/amiwrpremium/go-derive/commit/e2ef244d407713ab20821c21e5cbf8fea511892b))


### Bug Fixes

* **ws:** align balances channel, cancel response, and orderbook with docs ([#119](https://github.com/amiwrpremium/go-derive/issues/119)) ([459f780](https://github.com/amiwrpremium/go-derive/commit/459f780dfcc934662503849fae71498c0b0010d5))

## [0.13.0](https://github.com/amiwrpremium/go-derive/compare/v0.12.3...v0.13.0) (2026-05-13)


### ⚠ BREAKING CHANGES

* **methods:** sign RFQ send/execute/replace quote payloads in the SDK ([#117](https://github.com/amiwrpremium/go-derive/issues/117))

### Features

* **methods:** sign RFQ send/execute/replace quote payloads in the SDK ([#117](https://github.com/amiwrpremium/go-derive/issues/117)) ([db46b9c](https://github.com/amiwrpremium/go-derive/commit/db46b9c374f81f75ed006471ecfe7661aefecd57))

## [0.12.3](https://github.com/amiwrpremium/go-derive/compare/v0.12.2...v0.12.3) (2026-05-12)


### Dependencies

* **deps:** update module github.com/ethereum/go-ethereum to v1.17.3 ([#111](https://github.com/amiwrpremium/go-derive/issues/111)) ([ef07e60](https://github.com/amiwrpremium/go-derive/commit/ef07e6085add94b128e126618c07c354fca52557))

## [0.12.2](https://github.com/amiwrpremium/go-derive/compare/v0.12.1...v0.12.2) (2026-05-12)


### Dependencies

* **deps:** update github actions (patch) ([#110](https://github.com/amiwrpremium/go-derive/issues/110)) ([cb04e7c](https://github.com/amiwrpremium/go-derive/commit/cb04e7c0e1f3646e200651ec1b50e373504fb6d7))


### Continuous Integration

* **security:** exempt trufflehog from the dependency-review license gate ([#114](https://github.com/amiwrpremium/go-derive/issues/114)) ([216a374](https://github.com/amiwrpremium/go-derive/commit/216a3748c0159163e79dc9d62fcfcee25879b62e))

## [0.12.1](https://github.com/amiwrpremium/go-derive/compare/v0.12.0...v0.12.1) (2026-05-12)


### Miscellaneous

* **ci:** migrate Renovate config ([#112](https://github.com/amiwrpremium/go-derive/issues/112)) ([4632255](https://github.com/amiwrpremium/go-derive/commit/4632255cae827b14964373d9acf476227f1e5c84))

## [0.12.0](https://github.com/amiwrpremium/go-derive/compare/v0.11.0...v0.12.0) (2026-05-12)


### ⚠ BREAKING CHANGES

* **examples:** inline example/example helpers into each main.go ([#108](https://github.com/amiwrpremium/go-derive/issues/108))

### Documentation

* **examples:** inline example/example helpers into each main.go ([#108](https://github.com/amiwrpremium/go-derive/issues/108)) ([dbeb3fd](https://github.com/amiwrpremium/go-derive/commit/dbeb3fd74956d2495cef718184a833ca96cca996))

## [0.11.0](https://github.com/amiwrpremium/go-derive/compare/v0.10.0...v0.11.0) (2026-05-12)


### ⚠ BREAKING CHANGES

* **methods:** replace map[string]any params with typed inputs ([#106](https://github.com/amiwrpremium/go-derive/issues/106))

### Features

* **methods:** replace map[string]any params with typed inputs ([#106](https://github.com/amiwrpremium/go-derive/issues/106)) ([384b8e5](https://github.com/amiwrpremium/go-derive/commit/384b8e5e2016f53106a244c2f68f999dad9c9885))

## [0.10.0](https://github.com/amiwrpremium/go-derive/compare/v0.9.1...v0.10.0) (2026-05-11)


### ⚠ BREAKING CHANGES

* **methods:** return data records by value instead of pointer ([#104](https://github.com/amiwrpremium/go-derive/issues/104))

### Features

* **methods:** return data records by value instead of pointer ([#104](https://github.com/amiwrpremium/go-derive/issues/104)) ([75bb531](https://github.com/amiwrpremium/go-derive/commit/75bb531d61192317088c5b7661822a6dce38fd08))

## [0.9.1](https://github.com/amiwrpremium/go-derive/compare/v0.9.0...v0.9.1) (2026-05-11)


### Features

* **ws:** add Subscription All for Go 1.23+ range-over-func ([#102](https://github.com/amiwrpremium/go-derive/issues/102)) ([a0081e5](https://github.com/amiwrpremium/go-derive/commit/a0081e5aa1426d09b07eb2d36a87339548941979))

## [0.9.0](https://github.com/amiwrpremium/go-derive/compare/v0.8.7...v0.9.0) (2026-05-11)


### ⚠ BREAKING CHANGES

* **ws:** tie subscription lifetime to the subscribe context ([#100](https://github.com/amiwrpremium/go-derive/issues/100))

### Features

* **ws:** tie subscription lifetime to the subscribe context ([#100](https://github.com/amiwrpremium/go-derive/issues/100)) ([b192a22](https://github.com/amiwrpremium/go-derive/commit/b192a223a4a23707da0f55a007cc5b36e410f533))

## [0.8.7](https://github.com/amiwrpremium/go-derive/compare/v0.8.6...v0.8.7) (2026-05-11)


### Documentation

* **ws:** warn about cross-sub drop semantics in multi-arm select ([#98](https://github.com/amiwrpremium/go-derive/issues/98)) ([57931eb](https://github.com/amiwrpremium/go-derive/commit/57931eb99ca7925feadb80077f7972cab950b88e))

## [0.8.6](https://github.com/amiwrpremium/go-derive/compare/v0.8.5...v0.8.6) (2026-05-11)


### Features

* **ws:** surface decoder errors and add SubscribeInto ([#96](https://github.com/amiwrpremium/go-derive/issues/96)) ([02dd720](https://github.com/amiwrpremium/go-derive/commit/02dd720ee68eeb81f4957123468bf205726faa91))

## [0.8.5](https://github.com/amiwrpremium/go-derive/compare/v0.8.4...v0.8.5) (2026-05-11)


### Features

* **ws:** add SubscribeOption -- buffer size, drop policy, error handler ([#93](https://github.com/amiwrpremium/go-derive/issues/93)) ([c4e0880](https://github.com/amiwrpremium/go-derive/commit/c4e088065e79b70e4bd6850ae08bd87c5a863486))


### Miscellaneous

* retrigger release-please after transient failure ([#94](https://github.com/amiwrpremium/go-derive/issues/94)) ([9aec357](https://github.com/amiwrpremium/go-derive/commit/9aec3570872491d7f9547db297bcc8914f7049d3))

## [0.8.4](https://github.com/amiwrpremium/go-derive/compare/v0.8.3...v0.8.4) (2026-05-11)


### Documentation

* **examples:** cover the 25 remaining RPC methods ([#91](https://github.com/amiwrpremium/go-derive/issues/91)) ([b11fdcf](https://github.com/amiwrpremium/go-derive/commit/b11fdcf8822e10f58a5b8ae6aff4ce9a36062388))

## [0.8.3](https://github.com/amiwrpremium/go-derive/compare/v0.8.2...v0.8.3) (2026-05-11)


### Dependencies

* **deps:** update actions/dependency-review-action action to v5 ([#89](https://github.com/amiwrpremium/go-derive/issues/89)) ([671ed70](https://github.com/amiwrpremium/go-derive/commit/671ed70a356347e3e62593ff6ecd26f6539e300f))
* **deps:** update crate-ci/typos action to v1.46.1 ([#88](https://github.com/amiwrpremium/go-derive/issues/88)) ([0278010](https://github.com/amiwrpremium/go-derive/commit/0278010fb47e8ed7e9579180e2176b581814eb80))

## [0.8.2](https://github.com/amiwrpremium/go-derive/compare/v0.8.1...v0.8.2) (2026-05-10)


### Features

* **methods:** add PlaceAlgoOrder and PlaceTriggerOrder ([#86](https://github.com/amiwrpremium/go-derive/issues/86)) ([8a17598](https://github.com/amiwrpremium/go-derive/commit/8a17598da228404ab264f8b75d38183e0a808cc6))

## [0.8.1](https://github.com/amiwrpremium/go-derive/compare/v0.8.0...v0.8.1) (2026-05-10)


### Documentation

* **types:** drop stale SubAccount reference in Portfolio doc ([#84](https://github.com/amiwrpremium/go-derive/issues/84)) ([83d04c9](https://github.com/amiwrpremium/go-derive/commit/83d04c954a07bb6e28f2f469cec7788c235db8f6))

## [0.8.0](https://github.com/amiwrpremium/go-derive/compare/v0.7.0...v0.8.0) (2026-05-10)


### ⚠ BREAKING CHANGES

* re-trigger release-please for the v0.8.0 breaking change ([#83](https://github.com/amiwrpremium/go-derive/issues/83))

### Features

* re-trigger release-please for the v0.8.0 breaking change ([#83](https://github.com/amiwrpremium/go-derive/issues/83)) ([401afac](https://github.com/amiwrpremium/go-derive/commit/401afacafb6b96b01cade1108e911653a9acf2e3))


### Miscellaneous

* trigger release-please after pr80 squash-merge ([#81](https://github.com/amiwrpremium/go-derive/issues/81)) ([078d11f](https://github.com/amiwrpremium/go-derive/commit/078d11fa8e952eb2cd3ea909dd03250d507bb5ae))

## [0.7.0](https://github.com/amiwrpremium/go-derive/compare/v0.6.0...v0.7.0) (2026-05-10)


### ⚠ BREAKING CHANGES

* **ws,channels:** typed Subscribe methods, auctions.watch, fix wire-name drift ([#78](https://github.com/amiwrpremium/go-derive/issues/78))

### Features

* **ws,channels:** typed Subscribe methods, auctions.watch, fix wire-name drift ([#78](https://github.com/amiwrpremium/go-derive/issues/78)) ([fe75f36](https://github.com/amiwrpremium/go-derive/commit/fe75f368cabab40a6e8bf0e3c2040d369460e486))

## [0.6.0](https://github.com/amiwrpremium/go-derive/compare/v0.5.2...v0.6.0) (2026-05-10)


### ⚠ BREAKING CHANGES

* **types:** move user-facing input DTOs from internal/methods to pkg/types ([#76](https://github.com/amiwrpremium/go-derive/issues/76))

### Features

* **types:** move user-facing input DTOs from internal/methods to pkg/types ([#76](https://github.com/amiwrpremium/go-derive/issues/76)) ([51b9609](https://github.com/amiwrpremium/go-derive/commit/51b9609ceb9309b91d67c92d6a1bc9387513c1a9))

## [0.5.2](https://github.com/amiwrpremium/go-derive/compare/v0.5.1...v0.5.2) (2026-05-10)


### Documentation

* **examples:** cover the 30 methods + best_quotes channel from v0.5.0 ([#74](https://github.com/amiwrpremium/go-derive/issues/74)) ([70820c2](https://github.com/amiwrpremium/go-derive/commit/70820c2050dbb81e950ad8ec53321fd7b1449468))

## [0.5.1](https://github.com/amiwrpremium/go-derive/compare/v0.5.0...v0.5.1) (2026-05-10)


### Documentation

* **types:** point schema annotations at docs.derive.xyz ([#73](https://github.com/amiwrpremium/go-derive/issues/73)) ([77b7139](https://github.com/amiwrpremium/go-derive/commit/77b7139e772a1f189b94372e633443a769653e30))


### Tests

* **methods:** decode coverage for the 30 new methods from v0.5.0 ([#71](https://github.com/amiwrpremium/go-derive/issues/71)) ([7de30cd](https://github.com/amiwrpremium/go-derive/commit/7de30cdbfb0d5cef1261a80abe1c4173212232c1))

## [0.5.0](https://github.com/amiwrpremium/go-derive/compare/v0.4.1...v0.5.0) (2026-05-10)


### ⚠ BREAKING CHANGES

* bump for SubAccount breaking change in #68 ([#69](https://github.com/amiwrpremium/go-derive/issues/69))

### Features

* bump for SubAccount breaking change in [#68](https://github.com/amiwrpremium/go-derive/issues/68) ([#69](https://github.com/amiwrpremium/go-derive/issues/69)) ([2bf845f](https://github.com/amiwrpremium/go-derive/commit/2bf845f841aea91fa9f898fd247ae863cd3c977a))

## [0.4.1](https://github.com/amiwrpremium/go-derive/compare/v0.4.0...v0.4.1) (2026-05-10)


### Features

* **channels:** cover the 4 cockpit channels the SDK was missing ([#67](https://github.com/amiwrpremium/go-derive/issues/67)) ([5fbf8a4](https://github.com/amiwrpremium/go-derive/commit/5fbf8a4799643ece0331edaac38a49b41a85c23c))


### Documentation

* **examples:** cover the 21 typed endpoints from v0.4.0 ([#65](https://github.com/amiwrpremium/go-derive/issues/65)) ([8ccde10](https://github.com/amiwrpremium/go-derive/commit/8ccde1030e2b7106911b2571f5ec66b6a2891085))

## [0.4.0](https://github.com/amiwrpremium/go-derive/compare/v0.3.0...v0.4.0) (2026-05-09)


### ⚠ BREAKING CHANGES

* **methods:** rename GetOrderHistory→GetOrders; restore GetOrderHistory as time-window query ([#64](https://github.com/amiwrpremium/go-derive/issues/64))
* **types:** tighten four bare-string fields to documented enums ([#63](https://github.com/amiwrpremium/go-derive/issues/63))

### Features

* **methods:** add 21 typed read + trigger-order endpoints ([#61](https://github.com/amiwrpremium/go-derive/issues/61)) ([7c95b93](https://github.com/amiwrpremium/go-derive/commit/7c95b93c37c67185c745c15c261ae62ebba6f905))
* **methods:** rename GetOrderHistory→GetOrders; restore GetOrderHistory as time-window query ([#64](https://github.com/amiwrpremium/go-derive/issues/64)) ([ac7b2c7](https://github.com/amiwrpremium/go-derive/commit/ac7b2c70390e5a59307f54aa98bf02e897fc2be3))
* **types:** tighten four bare-string fields to documented enums ([#63](https://github.com/amiwrpremium/go-derive/issues/63)) ([9e029ca](https://github.com/amiwrpremium/go-derive/commit/9e029ca289ab9d9b64684959b88a8c9ccc6caef1))

## [0.3.0](https://github.com/amiwrpremium/go-derive/compare/v0.2.17...v0.3.0) (2026-05-09)


### ⚠ BREAKING CHANGES

* **methods:** type every json.RawMessage return value, reorganise extras.go, fix doc-audit drift ([#59](https://github.com/amiwrpremium/go-derive/issues/59))

### Features

* **methods:** type every json.RawMessage return value, reorganise extras.go, fix doc-audit drift ([#59](https://github.com/amiwrpremium/go-derive/issues/59)) ([a97e4af](https://github.com/amiwrpremium/go-derive/commit/a97e4af083d985124334f4bfc68bcafba4d8f76a))

## [0.2.17](https://github.com/amiwrpremium/go-derive/compare/v0.2.16...v0.2.17) (2026-05-08)


### Continuous Integration

* pin staticcheck via semver tag for Scorecard compliance ([#56](https://github.com/amiwrpremium/go-derive/issues/56)) ([60b06c1](https://github.com/amiwrpremium/go-derive/commit/60b06c1708fe9bbf5198b2c11fd4edc8f88848a7))

## [0.2.16](https://github.com/amiwrpremium/go-derive/compare/v0.2.15...v0.2.16) (2026-05-08)


### Dependencies

* **deps:** update dependency go to v1.26.3 ([#54](https://github.com/amiwrpremium/go-derive/issues/54)) ([159a4ef](https://github.com/amiwrpremium/go-derive/commit/159a4ef093a2ece72efed688ccc16dc8c683d5c1))

## [0.2.15](https://github.com/amiwrpremium/go-derive/compare/v0.2.14...v0.2.15) (2026-05-08)


### Documentation

* add hero banner (dark + light variants) ([#51](https://github.com/amiwrpremium/go-derive/issues/51)) ([c246b48](https://github.com/amiwrpremium/go-derive/commit/c246b4802ed2b7ec758329e98168fcf4091b4241))
* regroup README badges and add margin below banner ([#53](https://github.com/amiwrpremium/go-derive/issues/53)) ([a4a4068](https://github.com/amiwrpremium/go-derive/commit/a4a40684fdb5a3db1ed2c8024eeed38092b25c7c))

## [0.2.14](https://github.com/amiwrpremium/go-derive/compare/v0.2.13...v0.2.14) (2026-05-07)


### Bug Fixes

* **ci:** pin Go to 1.25.10 + 1.26.2 (close GO-2026-4971 + GO-2026-4918) ([#49](https://github.com/amiwrpremium/go-derive/issues/49)) ([cecc84d](https://github.com/amiwrpremium/go-derive/commit/cecc84d8e4c42714254938ac9ca198dfde07d1d3))


### Documentation

* refresh stale data, add scanner badges, plug doc gaps ([#48](https://github.com/amiwrpremium/go-derive/issues/48)) ([9d13b07](https://github.com/amiwrpremium/go-derive/commit/9d13b07e198f29bf08b98ef97577850384bd305e))

## [0.2.13](https://github.com/amiwrpremium/go-derive/compare/v0.2.12...v0.2.13) (2026-05-07)


### Bug Fixes

* **ci:** restore SLSA generator tag pin + exclude it from Renovate ([#47](https://github.com/amiwrpremium/go-derive/issues/47)) ([81e4cc2](https://github.com/amiwrpremium/go-derive/commit/81e4cc255172599385577ce6a5ea42ede36cf41e))


### Dependencies

* **deps:** update actions/checkout action to v6.0.2 ([#39](https://github.com/amiwrpremium/go-derive/issues/39)) ([02bc595](https://github.com/amiwrpremium/go-derive/commit/02bc595fab49a8a355c3a91ac0cc878b6483cdf1))
* **deps:** update github actions (major) ([#43](https://github.com/amiwrpremium/go-derive/issues/43)) ([8e9c424](https://github.com/amiwrpremium/go-derive/commit/8e9c424777da5bcfaad0c3e42f661e8c44af44d4))

## [0.2.12](https://github.com/amiwrpremium/go-derive/compare/v0.2.11...v0.2.12) (2026-05-07)


### Bug Fixes

* **ci:** allow deps scope + stop Renovate from bumping go directive ([#44](https://github.com/amiwrpremium/go-derive/issues/44)) ([69042ab](https://github.com/amiwrpremium/go-derive/commit/69042ab25df1c490b3eef49fb29b49bbd5a5f4bd))


### Dependencies

* **deps:** update github actions (minor) ([#41](https://github.com/amiwrpremium/go-derive/issues/41)) ([0ad5194](https://github.com/amiwrpremium/go-derive/commit/0ad5194be2b34c3364953eac8546de0082d8a17e))

## [0.2.11](https://github.com/amiwrpremium/go-derive/compare/v0.2.10...v0.2.11) (2026-05-07)


### Bug Fixes

* **ci:** enable GFM in remark-lint config (close 20 false-positive alerts) ([#37](https://github.com/amiwrpremium/go-derive/issues/37)) ([ee1c3eb](https://github.com/amiwrpremium/go-derive/commit/ee1c3eb4517e12c27746cccf9d3ce7f97c2ec550))

## [0.2.10](https://github.com/amiwrpremium/go-derive/compare/v0.2.9...v0.2.10) (2026-05-07)


### Documentation

* replicate full package overview into every non-canonical file ([#35](https://github.com/amiwrpremium/go-derive/issues/35)) ([040694b](https://github.com/amiwrpremium/go-derive/commit/040694b504c5a4bfd26d8086544ae7576514d59f))

## [0.2.9](https://github.com/amiwrpremium/go-derive/compare/v0.2.8...v0.2.9) (2026-05-07)


### Documentation

* group README badges into 6 sections + add 5 new badges ([#33](https://github.com/amiwrpremium/go-derive/issues/33)) ([f46f79b](https://github.com/amiwrpremium/go-derive/commit/f46f79bdcd00de712f00e7daffa173afaa4cedae))

## [0.2.8](https://github.com/amiwrpremium/go-derive/compare/v0.2.7...v0.2.8) (2026-05-07)


### Documentation

* surface OpenSSF Best Practices badge (project 12775) ([#31](https://github.com/amiwrpremium/go-derive/issues/31)) ([64372ab](https://github.com/amiwrpremium/go-derive/commit/64372ab732884f922f97010caaa6d2acc0866dc8))

## [0.2.7](https://github.com/amiwrpremium/go-derive/compare/v0.2.6...v0.2.7) (2026-05-07)


### Documentation

* rewrite per-file Package headers to satisfy Revive form check ([#29](https://github.com/amiwrpremium/go-derive/issues/29)) ([e0d5efd](https://github.com/amiwrpremium/go-derive/commit/e0d5efd7a5fe4885e104933b859b5f9e5c481196))

## [0.2.6](https://github.com/amiwrpremium/go-derive/compare/v0.2.5...v0.2.6) (2026-05-07)


### Documentation

* add per-file Package headers (Codacy Revive strict mode) ([#27](https://github.com/amiwrpremium/go-derive/issues/27)) ([6929ac0](https://github.com/amiwrpremium/go-derive/commit/6929ac0f8cc29b6378f0051eb4f4e31fb7314ec5))

## [0.2.5](https://github.com/amiwrpremium/go-derive/compare/v0.2.4...v0.2.5) (2026-05-07)


### Bug Fixes

* **ci:** pin go install tool versions (Scorecard PinnedDependencies) ([#25](https://github.com/amiwrpremium/go-derive/issues/25)) ([57a03b0](https://github.com/amiwrpremium/go-derive/commit/57a03b0a622d7924f37ef7aef610d551c8c97266))
* **ci:** replace curl|bash codacy coverage with pinned Action ([#26](https://github.com/amiwrpremium/go-derive/issues/26)) ([8a79a78](https://github.com/amiwrpremium/go-derive/commit/8a79a786eea55d1eeb9692fac1d9ddddb275ea23))


### Documentation

* move package-comments to alphabetically-first file in each package ([#23](https://github.com/amiwrpremium/go-derive/issues/23)) ([03147fe](https://github.com/amiwrpremium/go-derive/commit/03147fed5023d09b072d2d494514906c33caf87d))

## [0.2.4](https://github.com/amiwrpremium/go-derive/compare/v0.2.3...v0.2.4) (2026-05-07)


### Bug Fixes

* **ci:** bypass implicit success() filter on slsa provenance job ([#21](https://github.com/amiwrpremium/go-derive/issues/21)) ([45eedf6](https://github.com/amiwrpremium/go-derive/commit/45eedf6e840ce3572ebbff4ee062d1e7cdd13165))

## [0.2.3](https://github.com/amiwrpremium/go-derive/compare/v0.2.2...v0.2.3) (2026-05-06)


### Bug Fixes

* **ci:** unblock SLSA provenance after release-event skip propagation ([#19](https://github.com/amiwrpremium/go-derive/issues/19)) ([dba2df9](https://github.com/amiwrpremium/go-derive/commit/dba2df95365dc0225d4b4b84cf9bd07011bf75f2))

## [0.2.2](https://github.com/amiwrpremium/go-derive/compare/v0.2.1...v0.2.2) (2026-05-05)


### Bug Fixes

* **ci:** replace path suppressions with proper rule config ([#15](https://github.com/amiwrpremium/go-derive/issues/15)) ([766ef7b](https://github.com/amiwrpremium/go-derive/commit/766ef7b34f78c6e1e0b0594e0c011796b67bb69d))
* **security:** validate workflow_dispatch inputs + improve security docs ([#18](https://github.com/amiwrpremium/go-derive/issues/18)) ([c1a7eb0](https://github.com/amiwrpremium/go-derive/commit/c1a7eb03030bd06b0bd5e7d17224cec2c1bc55c7))

## [0.2.1](https://github.com/amiwrpremium/go-derive/compare/v0.2.0...v0.2.1) (2026-05-05)


### Bug Fixes

* **ci:** scope GITHUB_TOKEN permissions per-job (Scorecard TokenPermissions) ([#14](https://github.com/amiwrpremium/go-derive/issues/14)) ([a5d6ead](https://github.com/amiwrpremium/go-derive/commit/a5d6eadd2cb21ef8327ed2bb6dd6a550e8c7a0af))
* **ci:** suppress 32 Codacy markdown/CI alerts via .codacy.yml ([#12](https://github.com/amiwrpremium/go-derive/issues/12)) ([7e3a934](https://github.com/amiwrpremium/go-derive/commit/7e3a9349026a9f02841020cc80629e8433c71621))

## [0.2.0](https://github.com/amiwrpremium/go-derive/compare/v0.1.3...v0.2.0) (2026-05-05)


### ⚠ BREAKING CHANGES

* **types:** remove deprecated Trade.Realized alias ([#10](https://github.com/amiwrpremium/go-derive/issues/10))

### Features

* **types:** remove deprecated Trade.Realized alias ([#10](https://github.com/amiwrpremium/go-derive/issues/10)) ([29ccf2e](https://github.com/amiwrpremium/go-derive/commit/29ccf2ea4f5edeec1cc6040764761340c31a5109))


### Code Refactoring

* **ws:** put context.Context first in closeWatcher and readPump ([#9](https://github.com/amiwrpremium/go-derive/issues/9)) ([f77350f](https://github.com/amiwrpremium/go-derive/commit/f77350fa8988d3a3cd27d134c1e6a19e25a8049b))

## [0.1.3](https://github.com/amiwrpremium/go-derive/compare/v0.1.2...v0.1.3) (2026-05-05)


### Bug Fixes

* **ci:** align ruleset check names with what GitHub actually publishes ([1a24b2b](https://github.com/amiwrpremium/go-derive/commit/1a24b2b825d20020195976a36488959b5d6a3598))
* **ci:** branch-master ruleset adjustments for free GitHub plans ([3817045](https://github.com/amiwrpremium/go-derive/commit/381704573e267672f08d5cc0de05dca310975bb9))
* **ci:** drop _comment inside pull_request.parameters (rejected by GitHub schema) ([51aa16d](https://github.com/amiwrpremium/go-derive/commit/51aa16dfd172da09da6a75b5c0f68c52e08afa8a))
* **ci:** drop required_signatures from both rulesets (incompatible with bot PRs) ([dd8eeac](https://github.com/amiwrpremium/go-derive/commit/dd8eeacb1b7102797521740ac68c4df702f916bb))
* **ci:** drop review requirement on master ruleset (solo-maintained project) ([4e03977](https://github.com/amiwrpremium/go-derive/commit/4e039770d1b2c971abab25bdead03b941ab00fac))
* **ci:** tag ruleset — drop Integration bypass (repo-level rulesets reject it) ([e356495](https://github.com/amiwrpremium/go-derive/commit/e35649580a59fbf521427a060ef874e79a0ed990))
* **deps:** drop deprecated top-level "go" key from renovate.json ([91d6999](https://github.com/amiwrpremium/go-derive/commit/91d69991a44d3893fcaf05f188696139e265a31f))

## [0.1.2](https://github.com/amiwrpremium/go-derive/compare/v0.1.1...v0.1.2) (2026-05-05)


### Features

* **ci:** use RELEASE_PLEASE_TOKEN PAT so releases auto-fire release.yml ([b8eca3c](https://github.com/amiwrpremium/go-derive/commit/b8eca3cc763faafe11e9d0c5c20befbd7d4497e6))

## [0.1.1](https://github.com/amiwrpremium/go-derive/compare/v0.1.0...v0.1.1) (2026-05-05)


### Bug Fixes

* **ci:** manually attach SLSA provenance — generator's auto-upload is broken ([6d074d4](https://github.com/amiwrpremium/go-derive/commit/6d074d409d1bc5e04378f068ad13c08b9802769c))
* **ci:** use tag ref for slsa-github-generator (its security model requires it) ([e5a2aba](https://github.com/amiwrpremium/go-derive/commit/e5a2ababb8f4089cced11667553871d93404e913))
* **ci:** wire SLSA subjects + ungate release uploads on workflow_dispatch ([a04741a](https://github.com/amiwrpremium/go-derive/commit/a04741aa757fb6725a4edda130ebf6bf30e6a6f4))
* **docs:** drop legacy CHANGELOG section that clashed with auto-generated style ([865a5dd](https://github.com/amiwrpremium/go-derive/commit/865a5dd15884899399800f9f0628c477ba184f92))

## [0.1.0](https://github.com/amiwrpremium/go-derive/compare/v0.1.0...v0.1.0) (2026-05-05)


### Features

* **auth:** EIP-712 signing, EIP-191 auth headers, and session-key support ([5dd0d31](https://github.com/amiwrpremium/go-derive/commit/5dd0d3196ad54ed8f248fbc7589243ee19fa5064))
* **channels:** typed subscription descriptors for public + private streams ([5d8bcc0](https://github.com/amiwrpremium/go-derive/commit/5d8bcc0328e94817652a07684eadb905bff25147))
* **codec:** ABI/decimal codec helpers for the signing path ([69ef723](https://github.com/amiwrpremium/go-derive/commit/69ef723eae09a107c3842864f61029fcfd3fe753))
* **contracts:** on-chain helper interfaces for deposit, withdraw, session keys ([dc4ccac](https://github.com/amiwrpremium/go-derive/commit/dc4ccac2cce8dbedff1e1b4f9dd1fcde50cd284d))
* **derive:** top-level facade bundling REST + WebSocket clients ([917574a](https://github.com/amiwrpremium/go-derive/commit/917574aa2a76499d1c6731e4a46e9af5d51035d7))
* **enums:** wire enum bindings for every Derive string type ([811120c](https://github.com/amiwrpremium/go-derive/commit/811120cca99a6deffee77bcee4262e52b13268f5))
* **errors:** typed errors with sentinels, APIError, and the 136-code catalogue ([8153d27](https://github.com/amiwrpremium/go-derive/commit/8153d27e7b8fb20cefafc94f70cc080113be3b49))
* **jsonrpc:** JSON-RPC 2.0 envelope, ID generator, and subscription routing ([4e7e242](https://github.com/amiwrpremium/go-derive/commit/4e7e242fd77ed494b7948f28a862245910158e2c))
* **methods:** typed RPC method bindings for every Derive endpoint ([e1ca44d](https://github.com/amiwrpremium/go-derive/commit/e1ca44d45c05575f7b5a1a39202c7a106965a1b4))
* **netconf:** per-network endpoints, chain ids, and EIP-712 domain bundles ([775ec4e](https://github.com/amiwrpremium/go-derive/commit/775ec4e17d08e7cb39714c5ae3aab9aaab1b4e29))
* **rest:** REST client over the HTTP transport with functional options ([2848ee9](https://github.com/amiwrpremium/go-derive/commit/2848ee90d78314d0cd0618dfea65fd0c84e1dd28))
* **retry:** exponential backoff with jitter ([c755d37](https://github.com/amiwrpremium/go-derive/commit/c755d3760215290a661813b8a4fcb3cc5ec86dfd))
* root package with Version constant and UserAgent helper ([7bb53fb](https://github.com/amiwrpremium/go-derive/commit/7bb53fbba5133ead33a9b01095d5bf20bbe4b2a0))
* **transport:** HTTP and WebSocket JSON-RPC transports with rate limiting ([9bba95d](https://github.com/amiwrpremium/go-derive/commit/9bba95d3915b18eaab21578220a8a8d86b0f1c1c))
* **types:** core domain types for prices, accounts, orders, and market data ([7000126](https://github.com/amiwrpremium/go-derive/commit/7000126b7a1e5b7fe99769e0bb5ead036b3d7f53))
* **ws:** WebSocket client with generic typed subscriptions ([0c56820](https://github.com/amiwrpremium/go-derive/commit/0c56820d61f42371ee887e285d9991ceea9dd67e))


### Bug Fixes

* **ci:** convert Go coverage to LCOV before Codacy upload ([3c053f8](https://github.com/amiwrpremium/go-derive/commit/3c053f8d34744c4bc60ad674a5ea1cc83ea4a2cc))
* **ci:** disambiguate Codacy SARIF runs for GitHub Code Scanning ([59ff1a2](https://github.com/amiwrpremium/go-derive/commit/59ff1a2fd409d252e0308882c8fd45b0927b44a2))
* **ci:** handle BASE==HEAD on initial pushes in trufflehog ([80f2efa](https://github.com/amiwrpremium/go-derive/commit/80f2efa66d9b70be0382a50c75270d5ffa4a970d))
* **ci:** ignore go-ethereum in license-check (dual-licensed module) ([dd50933](https://github.com/amiwrpremium/go-derive/commit/dd509337bb60a00d163b635aaa682e526efbf1d6))
* **ci:** repin Semgrep to current digest on the canonical namespace ([d041cd5](https://github.com/amiwrpremium/go-derive/commit/d041cd508bf80db36601d644969df027b890feec))
* **ci:** silence final SC2001 shellcheck warning in pin-check ([b5f386d](https://github.com/amiwrpremium/go-derive/commit/b5f386db111645913ad77ef328fc29bd469ea7fa))
* **ci:** silence shellcheck noise + extend typos dictionary ([5a32f99](https://github.com/amiwrpremium/go-derive/commit/5a32f99020fe48a10ed7e6215d087bd3a89ec273))
* **ci:** switch osv-scanner to the maintainer-recommended reusable workflow ([d6887c3](https://github.com/amiwrpremium/go-derive/commit/d6887c3fd5b5acfcbc378fa561c9901450fbaf7f))
* **ci:** tag Codacy SARIF runs with toolName+index for uniqueness ([4c2e8c0](https://github.com/amiwrpremium/go-derive/commit/4c2e8c07602a02df53a5cf96a64e7cbe0360d94e))
* **ci:** trust trufflehog action's auto-detect branch (revert prev fix) ([cc2b691](https://github.com/amiwrpremium/go-derive/commit/cc2b691c43a3c62beb1e7f110d7043e2f80a54c9))
* **docs:** rewrite line that markdown read as a bare list item ([8585672](https://github.com/amiwrpremium/go-derive/commit/8585672f96216602ab173cae63e378a7f593bbb9))
* **examples:** gofmt the perp-impact TWAP example ([007f770](https://github.com/amiwrpremium/go-derive/commit/007f770474510325d8bc0c22b88bdbc721515ae5))


### Documentation

* governance, contribution, and security policy ([1f55749](https://github.com/amiwrpremium/go-derive/commit/1f55749e8a117860d5258faec19ca0a988929143))
* OpenSSF Security Insights manifest ([c7cdf81](https://github.com/amiwrpremium/go-derive/commit/c7cdf81d5f3a0ba97c45df235478cbe0834aa5cd))
* **readme:** unhide Codacy grade + coverage badges ([9509916](https://github.com/amiwrpremium/go-derive/commit/950991668abb446093fe27e01b6d03632cff0641))
* write the SDK documentation set under docs/ ([daaa685](https://github.com/amiwrpremium/go-derive/commit/daaa685d21cac28a6656627bb39227b1a308aeb8))


### Tests

* **integration:** live testnet integration tests gated by build tag ([fb7416c](https://github.com/amiwrpremium/go-derive/commit/fb7416c57b655d26578ecfd256cfde695ffb5345))
* **testutil:** in-memory mocks for HTTP, WebSocket, and Transport ([fdb8a9b](https://github.com/amiwrpremium/go-derive/commit/fdb8a9be6bb925e3d1c8d3b52910adeac28c35cb))


### Build System

* annotate Version constant for release-please bumping ([aae1fc4](https://github.com/amiwrpremium/go-derive/commit/aae1fc424e2ad110d63e6844c606568d760c85e6))
* **go:** bootstrap go module ([2c124fb](https://github.com/amiwrpremium/go-derive/commit/2c124fb77321269d86fbad7d331a4b1f413b40fb))
* Makefile, lefthook hooks, and code-quality tool configs ([7806822](https://github.com/amiwrpremium/go-derive/commit/7806822ed2bed014c540a6ba8a10663de4077e30))
* Renovate + Dependabot dependency-management configuration ([7f37f4b](https://github.com/amiwrpremium/go-derive/commit/7f37f4b503339fe717145c43df101d73e42d7d68))


### Continuous Integration

* Codecov and Codacy coverage-reporting configuration ([f3e8d8f](https://github.com/amiwrpremium/go-derive/commit/f3e8d8ffd2e7db405b82aa5b4a591c88009193a7))
* declarative repo settings, branch + tag rulesets, templates ([741419f](https://github.com/amiwrpremium/go-derive/commit/741419facc06d7925712a39491338c9b85b46957))
* GitHub Actions workflows for testing, security, and release ([2eb2486](https://github.com/amiwrpremium/go-derive/commit/2eb2486b67547ccc1cd974128cef629f33245711))


### Miscellaneous

* **examples:** 91 runnable example programs covering every public surface ([b56a378](https://github.com/amiwrpremium/go-derive/commit/b56a378ac9c0c2f048c58689b21941ae821d7c0c))
* scaffold repository ([e66b14c](https://github.com/amiwrpremium/go-derive/commit/e66b14c93ca121e637c877d939bd827435223d88))
