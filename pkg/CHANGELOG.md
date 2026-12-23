# Changelog

## [0.1.11](https://github.com/cccteam/ccc/compare/pkg/v0.1.10...pkg/v0.1.11) (2026-12-23)


### Code Upgrade

* **deps:** Go 1.27.5; net/http GO-2026-7052 fixed ([#1346](https://github.com/cccteam/ccc/issues/1346)) ([a098fba](https://github.com/cccteam/ccc/commit/a098fba999bbe3a9d2389d26234bb1c6e364f8e5))

## [0.1.10](https://github.com/cccteam/ccc/compare/pkg/v0.1.9...pkg/v0.1.10) (2026-12-08)


### Code Upgrade

* **deps:** Go 1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1312](https://github.com/cccteam/ccc/issues/1312)) ([1c0d719](https://github.com/cccteam/ccc/commit/1c0d719828abd3623927b2adb8f15eacefecaa84))

## [0.1.9](https://github.com/cccteam/ccc/compare/pkg/v0.1.8...pkg/v0.1.9) (2026-10-22)


### Code Upgrade

* **deps:** Go 1.27.3; the Go image moves to go1.27.3, so built images carry crypto/x509 GO-2026-6809's fix ([#1059](https://github.com/cccteam/ccc/issues/1059)) ([24d17c1](https://github.com/cccteam/ccc/commit/24d17c14405fd51e065a2ee7af018b637ed58ec4))

## [0.1.8](https://github.com/cccteam/ccc/compare/pkg/v0.1.7...pkg/v0.1.8) (2026-10-21)


### Code Upgrade

* **deps:** Go 1.26.10; crypto/x509 GO-2026-6809 fixed ([#1018](https://github.com/cccteam/ccc/issues/1018)) ([25dc507](https://github.com/cccteam/ccc/commit/25dc507e6226ed8d39fd49960a87ec04d8a04f5a))

## [0.1.7](https://github.com/cccteam/ccc/compare/pkg/v0.1.6...pkg/v0.1.7) (2026-10-09)


### Code Upgrade

* Go 1.26.9 and x/net v0.60.0 in every module; net/http GO-2026-6612, GO-2026-6613 and GO-2026-6617 fixed ([#879](https://github.com/cccteam/ccc/issues/879)) ([4107fbb](https://github.com/cccteam/ccc/commit/4107fbb68a33305d109a6a8fec23e67986acf046))

## [0.1.6](https://github.com/cccteam/ccc/compare/pkg/v0.1.5...pkg/v0.1.6) (2026-10-07)


### Code Upgrade

* **deps:** every module's Go dependencies move to their latest releases in one change, in place of dependabot's four open pull requests, with the cccteam pins kept at their releases and tracer's semconv import moved to the version the OpenTelemetry SDK's default resource is built on, which its own check requires, while the Google Cloud trace exporter and propagator stay at their current versions, since their later versions carry a deprecation notice that is a change of design for another day ([#837](https://github.com/cccteam/ccc/issues/837)) ([8eda1cf](https://github.com/cccteam/ccc/commit/8eda1cfe6b1b01887ecc826d6bfcb6aece5a011c))

## [0.1.5](https://github.com/cccteam/ccc/compare/pkg/v0.1.4...pkg/v0.1.5) (2026-08-19)


### Bug Fixes

* **deps:** bump remaining modules to Go 1.26.6 ([#805](https://github.com/cccteam/ccc/issues/805)) ([fea1ceb](https://github.com/cccteam/ccc/commit/fea1ceb389c21acc6df1e6db71956879402ebc25))

## [0.1.4](https://github.com/cccteam/ccc/compare/pkg/v0.1.3...pkg/v0.1.4) (2026-06-09)


### Dependencies

* Fix all go vulns ([#738](https://github.com/cccteam/ccc/issues/738)) ([ec6c058](https://github.com/cccteam/ccc/commit/ec6c058631faaa3f3c9f8ed093f6fab7d9be0168))


### Code Upgrade

* Upgrade/remove ptr for new ([#663](https://github.com/cccteam/ccc/issues/663)) ([7dfd20c](https://github.com/cccteam/ccc/commit/7dfd20cd5ba0ecd8fe320b005f5f042c014037bc))

## [0.1.3](https://github.com/cccteam/ccc/compare/pkg/v0.1.2...pkg/v0.1.3) (2026-02-10)


### Code Upgrade

* go 1.25.6 =&gt; go 1.25.7 ([#633](https://github.com/cccteam/ccc/issues/633)) ([27ea695](https://github.com/cccteam/ccc/commit/27ea695642760b8dbccfe4ef47529f4200fefe66))

## [0.1.2](https://github.com/cccteam/ccc/compare/pkg/v0.1.1...pkg/v0.1.2) (2026-01-30)


### Code Upgrade

* Update go version (to 1.25.6) and deps ([#622](https://github.com/cccteam/ccc/issues/622)) ([b921e92](https://github.com/cccteam/ccc/commit/b921e929a22c03f6cd8beae197d4d6d9ae7f37d6))

## [0.1.1](https://github.com/cccteam/ccc/compare/pkg/v0.1.0...pkg/v0.1.1) (2025-12-08)


### Code Upgrade

* go =&gt; 1.25.5 and dependencies ([#570](https://github.com/cccteam/ccc/issues/570)) ([8476082](https://github.com/cccteam/ccc/commit/8476082d73d3844d454962f9850aec543bff1922))

## [0.1.0](https://github.com/cccteam/ccc/compare/pkg/v0.0.2...pkg/v0.1.0) (2025-11-26)


### ⚠ BREAKING CHANGES

* Changed type PkgInfo to Information to remove stutter ([#448](https://github.com/cccteam/ccc/issues/448))

### Features

* Setup code workspace file to handle linting mono-repo ([#441](https://github.com/cccteam/ccc/issues/441)) ([13d81e6](https://github.com/cccteam/ccc/commit/13d81e6ce7dedf538c8e2dff5cbf030d1ef626d1))


### Code Refactoring

* Changed type PkgInfo to Information to remove stutter ([#448](https://github.com/cccteam/ccc/issues/448)) ([a9c4af9](https://github.com/cccteam/ccc/commit/a9c4af98dcd130b8bb53d47086468d1d13594e5d))


### Code Cleanup

* Fix linter complaints ([#448](https://github.com/cccteam/ccc/issues/448)) ([a9c4af9](https://github.com/cccteam/ccc/commit/a9c4af98dcd130b8bb53d47086468d1d13594e5d))

## [0.0.2](https://github.com/cccteam/ccc/compare/pkg/v0.0.1...pkg/v0.0.2) (2025-02-18)


### Features

* Package Information ([#202](https://github.com/cccteam/ccc/issues/202)) ([fcb19aa](https://github.com/cccteam/ccc/commit/fcb19aa1b96230899a231e256bdf3472f9886a32))
