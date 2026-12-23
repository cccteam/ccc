# Changelog

## [0.2.19](https://github.com/cccteam/ccc/compare/sns/v0.2.18...sns/v0.2.19) (2026-12-23)


### Code Upgrade

* **deps:** Go 1.27.5; net/http GO-2026-7052 fixed ([#1346](https://github.com/cccteam/ccc/issues/1346)) ([a098fba](https://github.com/cccteam/ccc/commit/a098fba999bbe3a9d2389d26234bb1c6e364f8e5))

## [0.2.18](https://github.com/cccteam/ccc/compare/sns/v0.2.17...sns/v0.2.18) (2026-12-08)


### Code Upgrade

* **deps:** Go 1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1312](https://github.com/cccteam/ccc/issues/1312)) ([1c0d719](https://github.com/cccteam/ccc/commit/1c0d719828abd3623927b2adb8f15eacefecaa84))

## [0.2.17](https://github.com/cccteam/ccc/compare/sns/v0.2.16...sns/v0.2.17) (2026-10-22)


### Code Upgrade

* **deps:** Go 1.27.3; the Go image moves to go1.27.3, so built images carry crypto/x509 GO-2026-6809's fix ([#1059](https://github.com/cccteam/ccc/issues/1059)) ([24d17c1](https://github.com/cccteam/ccc/commit/24d17c14405fd51e065a2ee7af018b637ed58ec4))

## [0.2.16](https://github.com/cccteam/ccc/compare/sns/v0.2.15...sns/v0.2.16) (2026-10-21)


### Code Upgrade

* **deps:** Go 1.26.10; crypto/x509 GO-2026-6809 fixed ([#1018](https://github.com/cccteam/ccc/issues/1018)) ([25dc507](https://github.com/cccteam/ccc/commit/25dc507e6226ed8d39fd49960a87ec04d8a04f5a))

## [0.2.15](https://github.com/cccteam/ccc/compare/sns/v0.2.14...sns/v0.2.15) (2026-10-09)


### Code Upgrade

* Go 1.26.9 and x/net v0.60.0 in every module; net/http GO-2026-6612, GO-2026-6613 and GO-2026-6617 fixed ([#879](https://github.com/cccteam/ccc/issues/879)) ([4107fbb](https://github.com/cccteam/ccc/commit/4107fbb68a33305d109a6a8fec23e67986acf046))

## [0.2.14](https://github.com/cccteam/ccc/compare/sns/v0.2.13...sns/v0.2.14) (2026-10-07)


### Code Upgrade

* **deps:** every module's Go dependencies move to their latest releases in one change, in place of dependabot's four open pull requests, with the cccteam pins kept at their releases and tracer's semconv import moved to the version the OpenTelemetry SDK's default resource is built on, which its own check requires, while the Google Cloud trace exporter and propagator stay at their current versions, since their later versions carry a deprecation notice that is a change of design for another day ([#837](https://github.com/cccteam/ccc/issues/837)) ([8eda1cf](https://github.com/cccteam/ccc/commit/8eda1cfe6b1b01887ecc826d6bfcb6aece5a011c))

## [0.2.13](https://github.com/cccteam/ccc/compare/sns/v0.2.12...sns/v0.2.13) (2026-08-19)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.6 to resolve stdlib CVEs ([#798](https://github.com/cccteam/ccc/issues/798)) ([6846035](https://github.com/cccteam/ccc/commit/684603579e91ff13394e2820ae9d6810519b4f59))

## [0.2.12](https://github.com/cccteam/ccc/compare/sns/v0.2.11...sns/v0.2.12) (2026-07-10)


### Code Upgrade

* **deps:** Upgrade SNS Go runtime to address GO-2026-5856 ([#758](https://github.com/cccteam/ccc/issues/758)) ([6a0de47](https://github.com/cccteam/ccc/commit/6a0de471cb80bb2f5c865b063c46423286cd46ba))

## [0.2.11](https://github.com/cccteam/ccc/compare/sns/v0.2.10...sns/v0.2.11) (2026-06-05)


### Code Upgrade

* go 1.26.3 =&gt; 1.26.4 ([#734](https://github.com/cccteam/ccc/issues/734)) ([1b89aa7](https://github.com/cccteam/ccc/commit/1b89aa75106f683ecfce649b55bd5966a3e0bce0))

## [0.2.10](https://github.com/cccteam/ccc/compare/sns/v0.2.9...sns/v0.2.10) (2026-05-11)


### Code Upgrade

* go 1.26.2 =&gt; 1.26.3 ([#718](https://github.com/cccteam/ccc/issues/718)) ([5e4aaca](https://github.com/cccteam/ccc/commit/5e4aacac7fee4b2350f369db22758bf1c3c0e691))
* Upgrade/remove ptr for new ([#663](https://github.com/cccteam/ccc/issues/663)) ([7dfd20c](https://github.com/cccteam/ccc/commit/7dfd20cd5ba0ecd8fe320b005f5f042c014037bc))

## [0.2.9](https://github.com/cccteam/ccc/compare/sns/v0.2.8...sns/v0.2.9) (2026-02-09)


### Code Upgrade

* go 1.25.6 =&gt; go 1.25.7 ([#633](https://github.com/cccteam/ccc/issues/633)) ([27ea695](https://github.com/cccteam/ccc/commit/27ea695642760b8dbccfe4ef47529f4200fefe66))

## [0.2.8](https://github.com/cccteam/ccc/compare/sns/v0.2.7...sns/v0.2.8) (2026-01-30)


### Code Upgrade

* Update go version (to 1.25.6) and deps ([#622](https://github.com/cccteam/ccc/issues/622)) ([b921e92](https://github.com/cccteam/ccc/commit/b921e929a22c03f6cd8beae197d4d6d9ae7f37d6))

## [0.2.7](https://github.com/cccteam/ccc/compare/sns/v0.2.6...sns/v0.2.7) (2025-12-08)


### Code Upgrade

* go =&gt; 1.25.5 and dependencies ([#570](https://github.com/cccteam/ccc/issues/570)) ([8476082](https://github.com/cccteam/ccc/commit/8476082d73d3844d454962f9850aec543bff1922))

## [0.2.6](https://github.com/cccteam/ccc/compare/sns/v0.2.5...sns/v0.2.6) (2025-11-26)


### Features

* Setup code workspace file to handle linting mono-repo ([#441](https://github.com/cccteam/ccc/issues/441)) ([13d81e6](https://github.com/cccteam/ccc/commit/13d81e6ce7dedf538c8e2dff5cbf030d1ef626d1))


### Code Cleanup

* Fix linter issues ([#451](https://github.com/cccteam/ccc/issues/451)) ([4b08f38](https://github.com/cccteam/ccc/commit/4b08f388927cc8919b1c90140292f0bbdf51151a))

## [0.2.5](https://github.com/cccteam/ccc/compare/sns/v0.2.4...sns/v0.2.5) (2025-06-02)


### Code Upgrade

* ccc and sub repos GO version to `1.23.6` and all dependencies except CCC authored packages ([#178](https://github.com/cccteam/ccc/issues/178)) ([117a49d](https://github.com/cccteam/ccc/commit/117a49d3740b461d1b295047cdeaf85b4cacb53f))

## [0.2.4](https://github.com/cccteam/ccc/compare/sns-v0.2.3...sns-v0.2.4) (2024-09-24)


### Features

* Add an sns package ([#14](https://github.com/cccteam/ccc/issues/14)) ([52d7864](https://github.com/cccteam/ccc/commit/52d7864df014d23200f7262cbbd7b59be4b567a9))
* Distribute packages versioned separately ([#24](https://github.com/cccteam/ccc/issues/24)) ([aae6b4f](https://github.com/cccteam/ccc/commit/aae6b4f646d7b0b8f4926180f5c90099def694ea))
