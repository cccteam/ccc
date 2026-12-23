# Changelog

## [0.2.6](https://github.com/cccteam/ccc/compare/cache/v0.2.5...cache/v0.2.6) (2026-12-23)


### Code Upgrade

* **deps:** Go 1.27.5; net/http GO-2026-7052 fixed ([#1346](https://github.com/cccteam/ccc/issues/1346)) ([a098fba](https://github.com/cccteam/ccc/commit/a098fba999bbe3a9d2389d26234bb1c6e364f8e5))

## [0.2.5](https://github.com/cccteam/ccc/compare/cache/v0.2.4...cache/v0.2.5) (2026-12-08)


### Code Upgrade

* **deps:** Go 1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1312](https://github.com/cccteam/ccc/issues/1312)) ([1c0d719](https://github.com/cccteam/ccc/commit/1c0d719828abd3623927b2adb8f15eacefecaa84))

## [0.2.4](https://github.com/cccteam/ccc/compare/cache/v0.2.3...cache/v0.2.4) (2026-10-22)


### Code Upgrade

* **deps:** Go 1.27.3; the Go image moves to go1.27.3, so built images carry crypto/x509 GO-2026-6809's fix ([#1059](https://github.com/cccteam/ccc/issues/1059)) ([24d17c1](https://github.com/cccteam/ccc/commit/24d17c14405fd51e065a2ee7af018b637ed58ec4))

## [0.2.3](https://github.com/cccteam/ccc/compare/cache/v0.2.2...cache/v0.2.3) (2026-10-21)


### Code Upgrade

* **deps:** Go 1.26.10; crypto/x509 GO-2026-6809 fixed ([#1018](https://github.com/cccteam/ccc/issues/1018)) ([25dc507](https://github.com/cccteam/ccc/commit/25dc507e6226ed8d39fd49960a87ec04d8a04f5a))

## [0.2.2](https://github.com/cccteam/ccc/compare/cache/v0.2.1...cache/v0.2.2) (2026-10-09)


### Code Upgrade

* Go 1.26.9 and x/net v0.60.0 in every module; net/http GO-2026-6612, GO-2026-6613 and GO-2026-6617 fixed ([#879](https://github.com/cccteam/ccc/issues/879)) ([4107fbb](https://github.com/cccteam/ccc/commit/4107fbb68a33305d109a6a8fec23e67986acf046))

## [0.2.1](https://github.com/cccteam/ccc/compare/cache/v0.2.0...cache/v0.2.1) (2026-10-07)


### Code Upgrade

* **deps:** every module's Go dependencies move to their latest releases in one change, in place of dependabot's four open pull requests, with the cccteam pins kept at their releases and tracer's semconv import moved to the version the OpenTelemetry SDK's default resource is built on, which its own check requires, while the Google Cloud trace exporter and propagator stay at their current versions, since their later versions carry a deprecation notice that is a change of design for another day ([#837](https://github.com/cccteam/ccc/issues/837)) ([8eda1cf](https://github.com/cccteam/ccc/commit/8eda1cfe6b1b01887ecc826d6bfcb6aece5a011c))

## [0.2.0](https://github.com/cccteam/ccc/compare/cache/v0.1.7...cache/v0.2.0) (2026-10-06)


### ⚠ BREAKING CHANGES

* Every Cache must be closed. A second Cache opened over the same root waits for the first one's Close, in another process and in the same one, where before they ran at once and raced. The cache root now holds a .lock file; a cache directory kept under version control should ignore it. ([#826](https://github.com/cccteam/ccc/issues/826))

### Features

* cache.New takes an exclusive advisory lock on the file .lock at the cache root and holds it until Close; when another process holds it, New prints one line naming the root and waits, and the operating system releases the lock when its process ends, so a killed process leaves nothing stale. ([#826](https://github.com/cccteam/ccc/issues/826)) ([a1ea145](https://github.com/cccteam/ccc/commit/a1ea14572f7370eaebccdd97731f51d52508045f))


### Bug Fixes

* DeleteAll empties the root but keeps the root folder and the lock file, so a store after it succeeds, and Keys leaves the lock file out. ([#826](https://github.com/cccteam/ccc/issues/826)) ([a1ea145](https://github.com/cccteam/ccc/commit/a1ea14572f7370eaebccdd97731f51d52508045f))
* Store and New tolerate a directory another process created between their stat and their mkdir. ([#826](https://github.com/cccteam/ccc/issues/826)) ([a1ea145](https://github.com/cccteam/ccc/commit/a1ea14572f7370eaebccdd97731f51d52508045f))
* Store writes the value to a temporary file beside the key and renames it over the key, so two processes storing the same key at once both succeed and a reader never sees a partial file. ([#826](https://github.com/cccteam/ccc/issues/826)) ([a1ea145](https://github.com/cccteam/ccc/commit/a1ea14572f7370eaebccdd97731f51d52508045f))

## [0.1.7](https://github.com/cccteam/ccc/compare/cache/v0.1.6...cache/v0.1.7) (2026-08-19)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.6 to resolve stdlib CVEs ([#798](https://github.com/cccteam/ccc/issues/798)) ([6846035](https://github.com/cccteam/ccc/commit/684603579e91ff13394e2820ae9d6810519b4f59))

## [0.1.6](https://github.com/cccteam/ccc/compare/cache/v0.1.5...cache/v0.1.6) (2026-07-30)


### Features

* Add permission-enforcement regression suites and starport demo app (781) ([8e205d8](https://github.com/cccteam/ccc/commit/8e205d82deb174aa5ceaf5bcf7c66dc61cf45238))

## [0.1.5](https://github.com/cccteam/ccc/compare/cache/v0.1.4...cache/v0.1.5) (2026-07-09)


### Bug Fixes

* address tracer and cache go vulns ([#754](https://github.com/cccteam/ccc/issues/754)) ([bdcbf1b](https://github.com/cccteam/ccc/commit/bdcbf1b2f37908c97514751c1e04b1ff43abc4ad))


### Dependencies

* Fix all go vulns ([#738](https://github.com/cccteam/ccc/issues/738)) ([ec6c058](https://github.com/cccteam/ccc/commit/ec6c058631faaa3f3c9f8ed093f6fab7d9be0168))


### Code Upgrade

* dependencies ([#726](https://github.com/cccteam/ccc/issues/726)) ([9342cdd](https://github.com/cccteam/ccc/commit/9342cdde848c6319adb250c2082f4387cd476d69))

## [0.1.4](https://github.com/cccteam/ccc/compare/cache/v0.1.3...cache/v0.1.4) (2026-03-11)


### Code Upgrade

* Upgrade/remove ptr for new ([#663](https://github.com/cccteam/ccc/issues/663)) ([7dfd20c](https://github.com/cccteam/ccc/commit/7dfd20cd5ba0ecd8fe320b005f5f042c014037bc))

## [0.1.3](https://github.com/cccteam/ccc/compare/cache/v0.1.2...cache/v0.1.3) (2026-02-10)


### Code Upgrade

* go 1.25.6 =&gt; go 1.25.7 ([#633](https://github.com/cccteam/ccc/issues/633)) ([27ea695](https://github.com/cccteam/ccc/commit/27ea695642760b8dbccfe4ef47529f4200fefe66))

## [0.1.2](https://github.com/cccteam/ccc/compare/cache/v0.1.1...cache/v0.1.2) (2026-01-30)


### Code Upgrade

* Update go version (to 1.25.6) and deps ([#622](https://github.com/cccteam/ccc/issues/622)) ([b921e92](https://github.com/cccteam/ccc/commit/b921e929a22c03f6cd8beae197d4d6d9ae7f37d6))

## [0.1.1](https://github.com/cccteam/ccc/compare/cache/v0.1.0...cache/v0.1.1) (2025-12-08)


### Code Upgrade

* go =&gt; 1.25.5 and dependencies ([#570](https://github.com/cccteam/ccc/issues/570)) ([8476082](https://github.com/cccteam/ccc/commit/8476082d73d3844d454962f9850aec543bff1922))

## [0.1.0](https://github.com/cccteam/ccc/compare/cache/v0.0.3...cache/v0.1.0) (2025-09-06)


### ⚠ BREAKING CHANGES

* Switch to cbor will require you to delete the existing cache because cbor can not read gob encoding ([#447](https://github.com/cccteam/ccc/issues/447))

### Features

* Setup code workspace file to handle linting mono-repo ([#441](https://github.com/cccteam/ccc/issues/441)) ([13d81e6](https://github.com/cccteam/ccc/commit/13d81e6ce7dedf538c8e2dff5cbf030d1ef626d1))
* Switch to cbor to allow larger cache sizes ([#447](https://github.com/cccteam/ccc/issues/447)) ([6f91065](https://github.com/cccteam/ccc/commit/6f910659ecbbf221832aa72df3c08beb94b022ba))
* Switch to cbor will require you to delete the existing cache because cbor can not read gob encoding ([#447](https://github.com/cccteam/ccc/issues/447)) ([6f91065](https://github.com/cccteam/ccc/commit/6f910659ecbbf221832aa72df3c08beb94b022ba))


### Bug Fixes

* Remove cache object instead of overwriting to avoid permission issues ([#447](https://github.com/cccteam/ccc/issues/447)) ([6f91065](https://github.com/cccteam/ccc/commit/6f910659ecbbf221832aa72df3c08beb94b022ba))

## [0.0.3](https://github.com/cccteam/ccc/compare/cache/v0.0.2...cache/v0.0.3) (2025-08-23)


### Features

* Add options for managing permissions on cache objects ([#428](https://github.com/cccteam/ccc/issues/428)) ([170c4f7](https://github.com/cccteam/ccc/commit/170c4f7759e4583f31ce7b27a8613dabf3908227))

## [0.0.2](https://github.com/cccteam/ccc/compare/cache/v0.0.1...cache/v0.0.2) (2025-08-18)


### Features

* cache package ([#416](https://github.com/cccteam/ccc/issues/416)) ([c14c820](https://github.com/cccteam/ccc/commit/c14c820cda66e029f60b0dbc875538c4cbc45188))
