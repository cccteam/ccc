# Changelog

## [0.7.3](https://github.com/cccteam/ccc/compare/accesstypes/v0.7.2...accesstypes/v0.7.3) (2026-12-23)


### Code Upgrade

* **deps:** Go 1.27.5; net/http GO-2026-7052 fixed ([#1346](https://github.com/cccteam/ccc/issues/1346)) ([a098fba](https://github.com/cccteam/ccc/commit/a098fba999bbe3a9d2389d26234bb1c6e364f8e5))

## [0.7.2](https://github.com/cccteam/ccc/compare/accesstypes/v0.7.1...accesstypes/v0.7.2) (2026-12-08)


### Code Upgrade

* **deps:** Go 1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1312](https://github.com/cccteam/ccc/issues/1312)) ([1c0d719](https://github.com/cccteam/ccc/commit/1c0d719828abd3623927b2adb8f15eacefecaa84))

## [0.7.1](https://github.com/cccteam/ccc/compare/accesstypes/v0.7.0...accesstypes/v0.7.1) (2026-10-22)


### Code Upgrade

* **deps:** Go 1.27.3; the Go image moves to go1.27.3, so built images carry crypto/x509 GO-2026-6809's fix ([#1059](https://github.com/cccteam/ccc/issues/1059)) ([24d17c1](https://github.com/cccteam/ccc/commit/24d17c14405fd51e065a2ee7af018b637ed58ec4))

## [0.7.0](https://github.com/cccteam/ccc/compare/accesstypes/v0.6.1...accesstypes/v0.7.0) (2026-10-21)


### ⚠ BREAKING CHANGES

* **resource:** the generator's single-method declarations (Password, OIDCGoogle, OIDCAzure) and the v0.12 handler type names are gone; a program declares generation.Auth(importPath, methods...) with PasswordMethod(), GoogleMethod(name), AzureMethod(name) or WorkOSMethod(name). resource requires session v0.13.0 and access v0.11.1.

### Features

* **accesstypes:** the condition evaluator judges composed rows from accesstypes/condition ([#989](https://github.com/cccteam/ccc/issues/989)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))
* **impulse:** an auth is one Auth with registered sign-in methods, added with impulse add method, and the skeletons hand each auth's user-management surface the stores it serves over ([#980](https://github.com/cccteam/ccc/issues/980)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))
* **resource:** each Auth's users, seats and roles are served as resources, with grant conditions judged over the composed rows, and the generated descriptor carries a userSurfaces block the user-management page configures itself from ([#989](https://github.com/cccteam/ccc/issues/989)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))
* **resource:** session outlets declare their Auth's sign-in methods, and the generated router serves the methods, session, pending and password-change routes the login page renders from, on session v0.13 ([#958](https://github.com/cccteam/ccc/issues/958)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))


### Code Upgrade

* **deps:** Go 1.26.10; crypto/x509 GO-2026-6809 fixed ([#1018](https://github.com/cccteam/ccc/issues/1018)) ([25dc507](https://github.com/cccteam/ccc/commit/25dc507e6226ed8d39fd49960a87ec04d8a04f5a))

## [0.6.1](https://github.com/cccteam/ccc/compare/accesstypes/v0.6.0...accesstypes/v0.6.1) (2026-10-09)


### Code Upgrade

* Go 1.26.9 and x/net v0.60.0 in every module; net/http GO-2026-6612, GO-2026-6613 and GO-2026-6617 fixed ([#879](https://github.com/cccteam/ccc/issues/879)) ([4107fbb](https://github.com/cccteam/ccc/commit/4107fbb68a33305d109a6a8fec23e67986acf046))

## [0.6.0](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.9...accesstypes/v0.6.0) (2026-10-06)


### ⚠ BREAKING CHANGES

* The global domain and global resource sentinels are gone. A permission check, a permission digest and the foothold question take a Scope (GlobalScope() or DomainScope(domain)); where a membership or a custom role is held is a PolicyScope (GlobalPolicyScope(), DomainPolicyScope(domain) or EveryDomainPolicyScope()), and RoleCollection is keyed by PolicyScope. A PolicyScope cannot be passed where a Scope is expected and nothing converts one into a Scope; code that did so fails to compile. The casbin wire-format helpers are removed and have no replacement in this package.

### Features

* Scope is the partition a request is in, the global partition (GlobalScope()) or one tenant domain (DomainScope(domain)), and replaces the global domain and resource sentinels; no domain string reads as the global partition, and a tenant named global is an ordinary tenant. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* PolicyScope is where policy is held: the global partition, one tenant domain, or every tenant domain (EveryDomainPolicyScope()), so a membership held in every domain reaches a tenant the store holds no other row in; RoleCollection is keyed by it. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* Scope carries the axis its domain belongs to, read by Axis(). ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* the casbin wire-format helpers are deleted. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* the condition expression language lives in accesstypes/condition: the AST, the parser, the fact folder and the evaluation rules, with a reference evaluator in conditiontest over a row image. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* a condition on an Update grant compares the proposed value against the row's current value, and wall-clock windows (timeOfDay and dayOfWeek) fold in the engine. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* the condition package answers whether one condition set covers another, counting a condition that implies another as covered under a closed set of same-attribute rules. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* the parser refuses now compared against a number, a boolean or a bare subject. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* AttributeType is the comparison-type vocabulary for attributes, subject sets and values, so a comparison across types is refused at parse where before every such check silently failed. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* Environment and Decision are the check seam the ABAC engine answers through, and Decisions.ConditionalResources lists the resources whose answer depends on a condition. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* Principal is the session subject, a user or a role with the kind structural; PermissionMask is the allowlist an impersonated session carries, and MaskPermissions only narrows. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))
* PermissionDigest is the structural payload that enumerates a session's grants, served to the browser by the generated permission-digest endpoint. ([f5b1a08](https://github.com/cccteam/ccc/commit/f5b1a08daba43e3f94f0cc01a1304c4b09054fd1))

## [0.5.9](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.8...accesstypes/v0.5.9) (2026-08-19)


### Bug Fixes

* **deps:** bump remaining modules to Go 1.26.6 ([#805](https://github.com/cccteam/ccc/issues/805)) ([fea1ceb](https://github.com/cccteam/ccc/commit/fea1ceb389c21acc6df1e6db71956879402ebc25))

## [0.5.8](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.7...accesstypes/v0.5.8) (2026-07-30)


### Features

* Add permission-enforcement regression suites and starport demo app (781) ([8e205d8](https://github.com/cccteam/ccc/commit/8e205d82deb174aa5ceaf5bcf7c66dc61cf45238))

## [0.5.7](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.6...accesstypes/v0.5.7) (2026-07-09)


### Dependencies

* Fix all go vulns ([#738](https://github.com/cccteam/ccc/issues/738)) ([ec6c058](https://github.com/cccteam/ccc/commit/ec6c058631faaa3f3c9f8ed093f6fab7d9be0168))


### Code Upgrade

* Upgrade/remove ptr for new ([#663](https://github.com/cccteam/ccc/issues/663)) ([7dfd20c](https://github.com/cccteam/ccc/commit/7dfd20cd5ba0ecd8fe320b005f5f042c014037bc))

## [0.5.6](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.5...accesstypes/v0.5.6) (2026-02-10)


### Code Upgrade

* go 1.25.6 =&gt; go 1.25.7 ([#633](https://github.com/cccteam/ccc/issues/633)) ([27ea695](https://github.com/cccteam/ccc/commit/27ea695642760b8dbccfe4ef47529f4200fefe66))

## [0.5.5](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.4...accesstypes/v0.5.5) (2026-01-30)


### Code Upgrade

* Update go version (to 1.25.6) and deps ([#622](https://github.com/cccteam/ccc/issues/622)) ([b921e92](https://github.com/cccteam/ccc/commit/b921e929a22c03f6cd8beae197d4d6d9ae7f37d6))

## [0.5.4](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.3...accesstypes/v0.5.4) (2025-12-08)


### Code Upgrade

* go =&gt; 1.25.5 and dependencies ([#570](https://github.com/cccteam/ccc/issues/570)) ([8476082](https://github.com/cccteam/ccc/commit/8476082d73d3844d454962f9850aec543bff1922))

## [0.5.3](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.2...accesstypes/v0.5.3) (2025-11-26)


### Features

* Setup code workspace file to handle linting mono-repo ([#441](https://github.com/cccteam/ccc/issues/441)) ([13d81e6](https://github.com/cccteam/ccc/commit/13d81e6ce7dedf538c8e2dff5cbf030d1ef626d1))


### Code Cleanup

* Fix linter issues ([#452](https://github.com/cccteam/ccc/issues/452)) ([a07d8d7](https://github.com/cccteam/ccc/commit/a07d8d72f4772a1dbee9098647ec01da03658d00))

## [0.5.2](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.1...accesstypes/v0.5.2) (2025-04-04)


### Features

* Stateful resources phase 1 - Move permission evaluation to QuerySet ([#230](https://github.com/cccteam/ccc/issues/230)) ([d418330](https://github.com/cccteam/ccc/commit/d418330f6f9be9f728958fe3a6c48fa0220ab860))

## [0.5.1](https://github.com/cccteam/ccc/compare/accesstypes/v0.5.0...accesstypes/v0.5.1) (2025-03-07)


### Features

* Add Execute permission ([#215](https://github.com/cccteam/ccc/issues/215)) ([c0dafd0](https://github.com/cccteam/ccc/commit/c0dafd063c7e2bede265150b93d27122831d0e5c))
* text search support ([#169](https://github.com/cccteam/ccc/issues/169)) ([5c2ab80](https://github.com/cccteam/ccc/commit/5c2ab8037ba978169f5db0439d74a859d441670c))


### Code Upgrade

* ccc and sub repos GO version to `1.23.6` and all dependencies except CCC authored packages ([#178](https://github.com/cccteam/ccc/issues/178)) ([117a49d](https://github.com/cccteam/ccc/commit/117a49d3740b461d1b295047cdeaf85b4cacb53f))

## [0.5.0](https://github.com/cccteam/ccc/compare/accesstypes/v0.4.1...accesstypes/v0.5.0) (2024-11-09)


### ⚠ BREAKING CHANGES

* Support atomic operations across create update delete ([#120](https://github.com/cccteam/ccc/issues/120))

### Features

* Support atomic operations across create update delete ([#120](https://github.com/cccteam/ccc/issues/120)) ([9f15fce](https://github.com/cccteam/ccc/commit/9f15fce5c8022ca5c25b86dee12be0326212cc75))

## [0.4.1](https://github.com/cccteam/ccc/compare/accesstypes/v0.4.0...accesstypes/v0.4.1) (2024-10-14)


### Features

* Add List permission ([#98](https://github.com/cccteam/ccc/issues/98)) ([c4787ad](https://github.com/cccteam/ccc/commit/c4787ad590ff049bf4eeb006fb7b63e35d78be75))

## [0.4.0](https://github.com/cccteam/ccc/compare/accesstypes/v0.3.0...accesstypes/v0.4.0) (2024-10-10)


### ⚠ BREAKING CHANGES

* Remove unused methods from UserPermissionCollection and RolePermissionCollection ([#87](https://github.com/cccteam/ccc/issues/87))
* Refactor UserPermissionCollection type ([#87](https://github.com/cccteam/ccc/issues/87))

### Code Refactoring

* Refactor UserPermissionCollection type ([#87](https://github.com/cccteam/ccc/issues/87)) ([2d8c76c](https://github.com/cccteam/ccc/commit/2d8c76c4762ad0ee968e7d9e47ea7f2d9f22e85e))
* Remove unused methods from UserPermissionCollection and RolePermissionCollection ([#87](https://github.com/cccteam/ccc/issues/87)) ([2d8c76c](https://github.com/cccteam/ccc/commit/2d8c76c4762ad0ee968e7d9e47ea7f2d9f22e85e))

## [0.3.0](https://github.com/cccteam/ccc/compare/accesstypes/v0.2.6...accesstypes/v0.3.0) (2024-10-04)


### ⚠ BREAKING CHANGES

* Changed method ResourceWithField() to ResourceWithTag() ([#69](https://github.com/cccteam/ccc/issues/69))

### Code Refactoring

* Changed method ResourceWithField() to ResourceWithTag() ([#69](https://github.com/cccteam/ccc/issues/69)) ([e73de18](https://github.com/cccteam/ccc/commit/e73de1840538be8288943bd93f510b69b2204bc0))
* New Tag type and changed dependent types ([#69](https://github.com/cccteam/ccc/issues/69)) ([e73de18](https://github.com/cccteam/ccc/commit/e73de1840538be8288943bd93f510b69b2204bc0))

## [0.2.6](https://github.com/cccteam/ccc/compare/accesstypes/v0.2.5...accesstypes/v0.2.6) (2024-10-02)


### Features

* Added `CRUD` permission types to the accesstypes package ([#63](https://github.com/cccteam/ccc/issues/63)) ([427f602](https://github.com/cccteam/ccc/commit/427f602feef542231a847739efcdcf01f6823df3))

## [0.2.5](https://github.com/cccteam/ccc/compare/accesstypes/v0.2.4...accesstypes/v0.2.5) (2024-10-01)


### Features

* Add license ([#29](https://github.com/cccteam/ccc/issues/29)) ([b33d9be](https://github.com/cccteam/ccc/commit/b33d9be39ed471bf2b8cb6cace9f65fbc432c812))
* Added new types for resolving permissions ([#47](https://github.com/cccteam/ccc/issues/47)) ([f6d12c7](https://github.com/cccteam/ccc/commit/f6d12c74f7547855a6aeaec3b6f38a6549c3ad54))
* Moved Enforcer interface to accesstypes ([#47](https://github.com/cccteam/ccc/issues/47)) ([f6d12c7](https://github.com/cccteam/ccc/commit/f6d12c74f7547855a6aeaec3b6f38a6549c3ad54))


### Bug Fixes

* Fix release-please config ([#32](https://github.com/cccteam/ccc/issues/32)) ([141cb33](https://github.com/cccteam/ccc/commit/141cb33d307e4190063ffe99ead84bdd0ca0298f))
* Fix unit test ([#39](https://github.com/cccteam/ccc/issues/39)) ([842bb33](https://github.com/cccteam/ccc/commit/842bb331cc3ea26d679e53e9423264741a26a153))


### Code Refactoring

* Cleanup tests ([#36](https://github.com/cccteam/ccc/issues/36)) ([897dd52](https://github.com/cccteam/ccc/commit/897dd52ac68f95fe1db8f5392a559db0937261c7))

## [0.2.4](https://github.com/cccteam/ccc/compare/accesstypes-v0.2.3...accesstypes-v0.2.4) (2024-09-24)


### Features

* Distribute packages versioned separately ([#24](https://github.com/cccteam/ccc/issues/24)) ([aae6b4f](https://github.com/cccteam/ccc/commit/aae6b4f646d7b0b8f4926180f5c90099def694ea))
* Initial accesstypes package implementation ([#18](https://github.com/cccteam/ccc/issues/18)) ([791a724](https://github.com/cccteam/ccc/commit/791a7246b73492cbf8fb98c8be97be1153d25ea5))
