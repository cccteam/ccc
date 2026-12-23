# Changelog

## [0.0.22](https://github.com/cccteam/ccc/compare/securehash/v0.0.21...securehash/v0.0.22) (2026-12-23)


### Code Upgrade

* **deps:** Go 1.27.5; net/http GO-2026-7052 fixed ([#1346](https://github.com/cccteam/ccc/issues/1346)) ([a098fba](https://github.com/cccteam/ccc/commit/a098fba999bbe3a9d2389d26234bb1c6e364f8e5))

## [0.0.21](https://github.com/cccteam/ccc/compare/securehash/v0.0.20...securehash/v0.0.21) (2026-12-08)


### Code Upgrade

* **deps:** bump golang.org/x/crypto ([#1331](https://github.com/cccteam/ccc/issues/1331)) ([4e0c9ee](https://github.com/cccteam/ccc/commit/4e0c9eee7c68171cba4d4963ebff2a18bbf8910b))
* **deps:** Go 1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1312](https://github.com/cccteam/ccc/issues/1312)) ([1c0d719](https://github.com/cccteam/ccc/commit/1c0d719828abd3623927b2adb8f15eacefecaa84))

## [0.0.20](https://github.com/cccteam/ccc/compare/securehash/v0.0.19...securehash/v0.0.20) (2026-10-23)


### Code Upgrade

* **deps:** bump golang.org/x/crypto ([#1075](https://github.com/cccteam/ccc/issues/1075)) ([85a77ec](https://github.com/cccteam/ccc/commit/85a77ec2e7c989d9801727f2dfb618ad01fa72eb))

## [0.0.19](https://github.com/cccteam/ccc/compare/securehash/v0.0.18...securehash/v0.0.19) (2026-10-22)


### Code Upgrade

* **deps:** Go 1.27.3; the Go image moves to go1.27.3, so built images carry crypto/x509 GO-2026-6809's fix ([#1059](https://github.com/cccteam/ccc/issues/1059)) ([24d17c1](https://github.com/cccteam/ccc/commit/24d17c14405fd51e065a2ee7af018b637ed58ec4))

## [0.0.18](https://github.com/cccteam/ccc/compare/securehash/v0.0.17...securehash/v0.0.18) (2026-10-21)


### Code Upgrade

* **deps:** Go 1.26.10; crypto/x509 GO-2026-6809 fixed ([#1018](https://github.com/cccteam/ccc/issues/1018)) ([25dc507](https://github.com/cccteam/ccc/commit/25dc507e6226ed8d39fd49960a87ec04d8a04f5a))

## [0.0.17](https://github.com/cccteam/ccc/compare/securehash/v0.0.16...securehash/v0.0.17) (2026-10-09)


### Bug Fixes

* resource and securehash mark the Semgrep report's by-design findings at the site with their reasons ([#911](https://github.com/cccteam/ccc/issues/911)) ([7023586](https://github.com/cccteam/ccc/commit/702358613e0beb448a121d447704c77a38dc3d21))

## [0.0.16](https://github.com/cccteam/ccc/compare/securehash/v0.0.15...securehash/v0.0.16) (2026-10-09)


### Code Upgrade

* Go 1.26.9 and x/net v0.60.0 in every module; net/http GO-2026-6612, GO-2026-6613 and GO-2026-6617 fixed ([#879](https://github.com/cccteam/ccc/issues/879)) ([4107fbb](https://github.com/cccteam/ccc/commit/4107fbb68a33305d109a6a8fec23e67986acf046))

## [0.0.15](https://github.com/cccteam/ccc/compare/securehash/v0.0.14...securehash/v0.0.15) (2026-10-07)


### Code Upgrade

* **deps:** every module's Go dependencies move to their latest releases in one change, in place of dependabot's four open pull requests, with the cccteam pins kept at their releases and tracer's semconv import moved to the version the OpenTelemetry SDK's default resource is built on, which its own check requires, while the Google Cloud trace exporter and propagator stay at their current versions, since their later versions carry a deprecation notice that is a change of design for another day ([#837](https://github.com/cccteam/ccc/issues/837)) ([8eda1cf](https://github.com/cccteam/ccc/commit/8eda1cfe6b1b01887ecc826d6bfcb6aece5a011c))

## [0.0.14](https://github.com/cccteam/ccc/compare/securehash/v0.0.13...securehash/v0.0.14) (2026-08-19)


### Bug Fixes

* **deps:** bump remaining modules to Go 1.26.6 ([#805](https://github.com/cccteam/ccc/issues/805)) ([fea1ceb](https://github.com/cccteam/ccc/commit/fea1ceb389c21acc6df1e6db71956879402ebc25))

## [0.0.13](https://github.com/cccteam/ccc/compare/securehash/v0.0.12...securehash/v0.0.13) (2026-07-30)


### Features

* Add permission-enforcement regression suites and starport demo app (781) ([8e205d8](https://github.com/cccteam/ccc/commit/8e205d82deb174aa5ceaf5bcf7c66dc61cf45238))


### Code Upgrade

* **deps:** Bump golang.org/x/crypto ([#755](https://github.com/cccteam/ccc/issues/755)) ([0833d52](https://github.com/cccteam/ccc/commit/0833d528c99597d460dd5c5344f43ef511b3c578))

## [0.0.12](https://github.com/cccteam/ccc/compare/securehash/v0.0.11...securehash/v0.0.12) (2026-07-09)


### Code Upgrade

* **deps:** Bump golang.org/x/crypto ([#742](https://github.com/cccteam/ccc/issues/742)) ([791bac6](https://github.com/cccteam/ccc/commit/791bac6dd2ed6faa08d62e6ee0fe491e56d2e9e6))

## [0.0.11](https://github.com/cccteam/ccc/compare/securehash/v0.0.10...securehash/v0.0.11) (2026-06-10)


### Dependencies

* Fix all go vulns ([#738](https://github.com/cccteam/ccc/issues/738)) ([ec6c058](https://github.com/cccteam/ccc/commit/ec6c058631faaa3f3c9f8ed093f6fab7d9be0168))


### Code Upgrade

* dependencies ([#726](https://github.com/cccteam/ccc/issues/726)) ([9342cdd](https://github.com/cccteam/ccc/commit/9342cdde848c6319adb250c2082f4387cd476d69))
* **deps:** Bump golang.org/x/crypto ([#674](https://github.com/cccteam/ccc/issues/674)) ([cc5899b](https://github.com/cccteam/ccc/commit/cc5899bba3aa9cafe32cbf983bd65fd3f7b017f6))
* **deps:** Bump golang.org/x/crypto ([#699](https://github.com/cccteam/ccc/issues/699)) ([6e1ec0c](https://github.com/cccteam/ccc/commit/6e1ec0cc88a210ce1730c51630eaa32ecac203d1))
* Upgrade/remove ptr for new ([#663](https://github.com/cccteam/ccc/issues/663)) ([7dfd20c](https://github.com/cccteam/ccc/commit/7dfd20cd5ba0ecd8fe320b005f5f042c014037bc))

## [0.0.10](https://github.com/cccteam/ccc/compare/securehash/v0.0.9...securehash/v0.0.10) (2026-02-18)


### Code Upgrade

* **deps:** Bump golang.org/x/crypto ([#646](https://github.com/cccteam/ccc/issues/646)) ([9302875](https://github.com/cccteam/ccc/commit/9302875f7a93a377598a6a0ccbf3249e3d625757))

## [0.0.9](https://github.com/cccteam/ccc/compare/securehash/v0.0.8...securehash/v0.0.9) (2026-02-09)


### Code Upgrade

* go 1.25.6 =&gt; go 1.25.7 ([#633](https://github.com/cccteam/ccc/issues/633)) ([27ea695](https://github.com/cccteam/ccc/commit/27ea695642760b8dbccfe4ef47529f4200fefe66))

## [0.0.8](https://github.com/cccteam/ccc/compare/securehash/v0.0.7...securehash/v0.0.8) (2026-01-30)


### Code Upgrade

* **deps:** Bump golang.org/x/crypto ([#610](https://github.com/cccteam/ccc/issues/610)) ([888766f](https://github.com/cccteam/ccc/commit/888766ff487f92d62ba0f0c6bc0fbe27efd29986))
* Update go version (to 1.25.6) and deps ([#622](https://github.com/cccteam/ccc/issues/622)) ([b921e92](https://github.com/cccteam/ccc/commit/b921e929a22c03f6cd8beae197d4d6d9ae7f37d6))

## [0.0.7](https://github.com/cccteam/ccc/compare/securehash/v0.0.6...securehash/v0.0.7) (2025-12-11)


### Code Upgrade

* **deps:** Bump golang.org/x/crypto ([#583](https://github.com/cccteam/ccc/issues/583)) ([b629614](https://github.com/cccteam/ccc/commit/b62961458529d08e5dbf2513b5c04339e38bf194))

## [0.0.6](https://github.com/cccteam/ccc/compare/securehash/v0.0.5...securehash/v0.0.6) (2025-12-08)


### Code Upgrade

* go =&gt; 1.25.5 and dependencies ([#570](https://github.com/cccteam/ccc/issues/570)) ([8476082](https://github.com/cccteam/ccc/commit/8476082d73d3844d454962f9850aec543bff1922))

## [0.0.5](https://github.com/cccteam/ccc/compare/securehash/v0.0.4...securehash/v0.0.5) (2025-11-27)


### Features

* Add Scanner and Valuer support for PostgreSQL ([#556](https://github.com/cccteam/ccc/issues/556)) ([6b1b41d](https://github.com/cccteam/ccc/commit/6b1b41d15662954c845f32d2231d6f68ebb356db))


### Bug Fixes

* Fix bug in Spanner Decoder support ([#556](https://github.com/cccteam/ccc/issues/556)) ([6b1b41d](https://github.com/cccteam/ccc/commit/6b1b41d15662954c845f32d2231d6f68ebb356db))

## [0.0.4](https://github.com/cccteam/ccc/compare/securehash/v0.0.3...securehash/v0.0.4) (2025-11-26)


### Features

* Add KeyType methods ([#549](https://github.com/cccteam/ccc/issues/549)) ([9cc30f2](https://github.com/cccteam/ccc/commit/9cc30f2d6418cf2f2ce91f7d533e2dafd7438656))

## [0.0.3](https://github.com/cccteam/ccc/compare/securehash/v0.0.2...securehash/v0.0.3) (2025-11-24)


### Code Cleanup

* Switch plaintext from []byte to string for better user experience ([#548](https://github.com/cccteam/ccc/issues/548)) ([6d2fa95](https://github.com/cccteam/ccc/commit/6d2fa95c20ca82017850bf4757624f24abe4f371))


### Code Upgrade

* **deps:** Bump golang.org/x/crypto ([#539](https://github.com/cccteam/ccc/issues/539)) ([7b8acde](https://github.com/cccteam/ccc/commit/7b8acde55c31ff4bafccf1b92bc18a55c06ba49a))

## [0.0.2](https://github.com/cccteam/ccc/compare/securehash/v0.0.1...securehash/v0.0.2) (2025-11-21)


### Features

* key hashing for secure storage ([#523](https://github.com/cccteam/ccc/issues/523)) ([663d639](https://github.com/cccteam/ccc/commit/663d6394f790a41be7a0ebef4ae056a2d4b4eac0))


### Code Refactoring

* Cleanup receiver names to be idiomatic ([#542](https://github.com/cccteam/ccc/issues/542)) ([92602de](https://github.com/cccteam/ccc/commit/92602de336e89e199af6a55fe292d389585aa134))
