# Changelog

## [0.16.13](https://github.com/cccteam/ccc/compare/resource/v0.16.12...resource/v0.16.13) (2026-12-23)


### Code Upgrade

* **deps:** Go 1.27.5; net/http GO-2026-7052 fixed ([#1346](https://github.com/cccteam/ccc/issues/1346)) ([a098fba](https://github.com/cccteam/ccc/commit/a098fba999bbe3a9d2389d26234bb1c6e364f8e5))

## [0.16.12](https://github.com/cccteam/ccc/compare/resource/v0.16.11...resource/v0.16.12) (2026-12-08)


### Bug Fixes

* **resource:** a generator that sets no Spanner emulator version is refused with a message that names WithSpannerEmulatorVersion, where the container runtime refused an image with an empty tag ([#1322](https://github.com/cccteam/ccc/issues/1322)) ([cff1046](https://github.com/cccteam/ccc/commit/cff104651deb68aeb4c235bba3938c323a5a9c04))
* **resource:** rebuild the generator schema cache when the emulator or generator version changes ([#1322](https://github.com/cccteam/ccc/issues/1322)) ([cff1046](https://github.com/cccteam/ccc/commit/cff104651deb68aeb4c235bba3938c323a5a9c04))


### Code Upgrade

* **deps:** bump the go-dependencies group across 2 directories with 16 updates ([#1338](https://github.com/cccteam/ccc/issues/1338)) ([d23d072](https://github.com/cccteam/ccc/commit/d23d0727a3432790b514d0cc5afdc369794c1552))
* **deps:** bump the go-dependencies group across 2 directories with 6 updates ([#1329](https://github.com/cccteam/ccc/issues/1329)) ([6f03781](https://github.com/cccteam/ccc/commit/6f03781ac9ea5e87668b1a4b9f14d48c62e8ace7))
* **deps:** Go 1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1312](https://github.com/cccteam/ccc/issues/1312)) ([1c0d719](https://github.com/cccteam/ccc/commit/1c0d719828abd3623927b2adb8f15eacefecaa84))

## [0.16.11](https://github.com/cccteam/ccc/compare/resource/v0.16.10...resource/v0.16.11) (2026-11-07)


### Code Upgrade

* **deps:** bump the go-dependencies group across 2 directories with 8 updates ([#1295](https://github.com/cccteam/ccc/issues/1295)) ([a365737](https://github.com/cccteam/ccc/commit/a3657371c7b93f3381a13d9b751dea69aba369b5))

## [0.16.10](https://github.com/cccteam/ccc/compare/resource/v0.16.9...resource/v0.16.10) (2026-11-04)


### Bug Fixes

* **resource:** a filter on a date or timestamp column reads a value as a person writes it, 2026-12-15, 12/15/2026, 2026-12 or 2026-12-15T09:30, as the whole span it names in the person's zone, and refuses what it cannot read in plain words ([#1280](https://github.com/cccteam/ccc/issues/1280)) ([7d40e09](https://github.com/cccteam/ccc/commit/7d40e092d85a49bf9f643e0611c9c019e1d2c188))

## [0.16.9](https://github.com/cccteam/ccc/compare/resource/v0.16.8...resource/v0.16.9) (2026-11-03)


### Bug Fixes

* **resource:** the search box finds a term anywhere in a field whose tokens carry anchors, as it does in a plain field; the anchors serve startswith and endswith alone ([#1278](https://github.com/cccteam/ccc/issues/1278)) ([c51f972](https://github.com/cccteam/ccc/commit/c51f9722e099094539364005847efaf0189dfb24))

## [0.16.8](https://github.com/cccteam/ccc/compare/resource/v0.16.7...resource/v0.16.8) (2026-11-03)


### Features

* **resource:** a virtual or computed resource's changes reach its live pages: the generator reads the tables off the embedded query with the lexer or takes [@changed](https://github.com/changed)By, which replaces the reading, records them beside the resource as each package's LiveDerivations, and the fan-out publishes the [@rows](https://github.com/rows)Of root under the same keys and any other table's change as one resource document; the metadata says live for such a resource, so its pages are live by default ([#1271](https://github.com/cccteam/ccc/issues/1271)) ([3c96c2e](https://github.com/cccteam/ccc/commit/3c96c2e336163e0983e712df785b53349f22de14))

## [0.16.7](https://github.com/cccteam/ccc/compare/resource/v0.16.6...resource/v0.16.7) (2026-11-03)


### Features

* **resource:** the generated metadata says whether a resource's changes are published (`live`: true on a table-backed resource, false on a virtual or computed resource), so a list or record page on a table is live by default in the browser library from resource-angular 0.0.33 and `live: false` opts a page out; Lodestar's Ships page drops its flag ([#1265](https://github.com/cccteam/ccc/issues/1265)) ([517cf4b](https://github.com/cccteam/ccc/commit/517cf4b2cd51c636f076fd7940ba42e36b7f34c5))

## [0.16.6](https://github.com/cccteam/ccc/compare/resource/v0.16.5...resource/v0.16.6) (2026-11-02)


### Features

* **resource:** search over resources: startswith, endswith and contains on a text field, and a search box over a resource's fields, derived from the schema's token columns and search index; [@search](https://github.com/search)Also branches, PII placement, per-field grants, the key-set statement on Spanner, and the generated search metadata with its PII and branch markers ([#1258](https://github.com/cccteam/ccc/issues/1258)) ([39a92bf](https://github.com/cccteam/ccc/commit/39a92bfd66df2daa0c185bf819fad64262bde67c))


### Bug Fixes

* **resource:** a filter whose top level is an OR is parenthesized before the tenancy, row-condition and cursor predicates, which bound to its last alternative alone ([#1258](https://github.com/cccteam/ccc/issues/1258)) ([39a92bf](https://github.com/cccteam/ccc/commit/39a92bfd66df2daa0c185bf819fad64262bde67c))
* **resource:** a search box in the URL is admitted when the PII fields it would search are all denied to the caller; one the caller may search, granted or conditional, still sends the filter to the body ([#1262](https://github.com/cccteam/ccc/issues/1262)) ([49d30e9](https://github.com/cccteam/ccc/commit/49d30e921c5090a13cc280a2b37de277d9cedf16))

## [0.16.5](https://github.com/cccteam/ccc/compare/resource/v0.16.4...resource/v0.16.5) (2026-10-31)


### Features

* **bedrock:** the placement's persona block names the persona provider; the stack sets the issuer and derives the client id and the callback in the first environment and its pull requests; the pipeline registers each deployment with the provider after traffic and removes a torn-down or closed pull request's (deploy persona register, deploy persona remove) ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **impulse:** impulse add method persona writes the persona method, its cast and the cast's seeding; the persona-cast check holds the cast to its shape and its roles to the role file; the persona package carries the cast contract and the provider's registration client ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **resource:** the generator declares a persona method (PersonaMethod) that the served router mounts and the methods route offers only where the auth registers it, and Lodestar demonstrates the persona sign-in of the test environments on the console's crew auth, with its cast seeded at start ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))


### Bug Fixes

* **bedrock:** a pull-request build registers its persona deployment from its own stack's outputs, so a pull request that introduces or changes the method registers before any release carries it to the environment's triggers ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **bedrock:** a pull-request stack with two regions applies: the revision templates output groups the services by name, since a pull request's service carries one name in every region, instead of failing on the duplicate key ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **bedrock:** the organization's environment layer grants each deploy identity the right to create its own OpenID Connect tokens, which Cloud Build's metadata server requires before it issues the identity token a persona registration proves itself with ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **impulse:** impulse new writes the application's name into the auth packages' Application constant, so the mail an auth sends names the application and not the skeleton's candidate ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))

## [0.16.4](https://github.com/cccteam/ccc/compare/resource/v0.16.3...resource/v0.16.4) (2026-10-30)


### Features

* **impulse:** a person picks the application's look from a hard-coded list, light or dark and one of the palettes the application offers, and the choice holds on that browser: every console offers Blue and Workspace through the library's palettes mixin and names them to provideTheme, the portals offer light and dark alone, the dashboard's Appearance card composes the library's theme picker, and the applications' own stylesheets read the Material tokens so dark follows; an existing application adopts by hand (theme.scss, provideTheme, the card); no code change is needed otherwise ([#1249](https://github.com/cccteam/ccc/issues/1249)) ([dd4a37a](https://github.com/cccteam/ccc/commit/dd4a37a0bff8b12945df8e62e46af6509689991d))
* **resource:** Lodestar offers the person's choice of look on both apps, with a third palette, and declares the demonstration webapp.theme-choice ([#1249](https://github.com/cccteam/ccc/issues/1249)) ([dd4a37a](https://github.com/cccteam/ccc/commit/dd4a37a0bff8b12945df8e62e46af6509689991d))

## [0.16.3](https://github.com/cccteam/ccc/compare/resource/v0.16.2...resource/v0.16.3) (2026-10-30)


### Code Upgrade

* **deps:** bump the go-dependencies group across 2 directories with 2 updates ([#1246](https://github.com/cccteam/ccc/issues/1246)) ([c1d9851](https://github.com/cccteam/ccc/commit/c1d98517e05a49938c77bddfd79c1e59833dc842))
* **deps:** bump the go-dependencies group in /resource with 16 updates ([#1242](https://github.com/cccteam/ccc/issues/1242)) ([4cddc92](https://github.com/cccteam/ccc/commit/4cddc92e1f2b67f6675f4649dfe340b5ba0a2d07))

## [0.16.2](https://github.com/cccteam/ccc/compare/resource/v0.16.1...resource/v0.16.2) (2026-10-29)


### Bug Fixes

* **lodestar:** the console's login page reads "Sign in with Lodestar" and "Sign in with Google" instead of "Sign in with Sign up with Google" ([#1227](https://github.com/cccteam/ccc/issues/1227)) ([18338f9](https://github.com/cccteam/ccc/commit/18338f932a84181ec99c87120c4b6ec7b4a0bf48))


### Documentation

* **resource:** Labeled's documentation says a registration's label is a name the login page writes "Sign in with" before, never a sentence, and "Google" is the right default for an application with one Google registration ([#1227](https://github.com/cccteam/ccc/issues/1227)) ([18338f9](https://github.com/cccteam/ccc/commit/18338f932a84181ec99c87120c4b6ec7b4a0bf48))

## [0.16.1](https://github.com/cccteam/ccc/compare/resource/v0.16.0...resource/v0.16.1) (2026-10-29)


### Bug Fixes

* **lodestar:** the console lists the Sector Ops group once ([#1224](https://github.com/cccteam/ccc/issues/1224)) ([d914d6a](https://github.com/cccteam/ccc/commit/d914d6adfecbc8b626b487bed94857c9a48fefe8))


### Documentation

* **resource:** the identity row's comment says the connection is the directory's key, not the registration ([#1224](https://github.com/cccteam/ccc/issues/1224)) ([d914d6a](https://github.com/cccteam/ccc/commit/d914d6adfecbc8b626b487bed94857c9a48fefe8))

## [0.16.0](https://github.com/cccteam/ccc/compare/resource/v0.15.17...resource/v0.16.0) (2026-10-28)


### ⚠ BREAKING CHANGES

* **resource:** a roles file names every role in the one grammar (letters and digits starting with a capital letter, the scope never part of the name) and gives every role a description, one or two plain sentences saying what it is for, or the permission engine refuses it at start; each <Name>Roles table gains a Description STRING(MAX) NOT NULL column; UserSeats.Roles returns []access.RoleInfo and MemUserStore.DeclareRoles takes access.RoleInfo; the resource module requires github.com/cccteam/access.

### Features

* **impulse:** the skeletons name roles for their job (Administrator, TenantAdministrator, MachineOperator) and describe every role, the roles resources serve each role's description, and impulse check gains roles-file, which reads every role file the way the permission engine does ([#1198](https://github.com/cccteam/ccc/issues/1198)) ([c949146](https://github.com/cccteam/ccc/commit/c9491467fa98fb76abc8974a1b5fd8533f30b2bd))
* **resource:** every role carries a description and the user-management surface serves it: the roles rows and the generated client gain description, the seat store lists each role with what it is for, and the generator detects an enumeration table by its Id and Description columns together ([#1198](https://github.com/cccteam/ccc/issues/1198)) ([c949146](https://github.com/cccteam/ccc/commit/c9491467fa98fb76abc8974a1b5fd8533f30b2bd))

## [0.15.17](https://github.com/cccteam/ccc/compare/resource/v0.15.16...resource/v0.15.17) (2026-10-28)


### Features

* **bedrock:** the administered tenants and Workspaces of a directory registration are placement variables ([3d45773](https://github.com/cccteam/ccc/commit/3d45773884f4d35a42db39312c7a451bf5fc9086))
* **impulse:** every generated auth requires the sign-in code unless a remembered browser or an administered directory stands in for it, a directory method declares the organizations the deployment administers (_ADMINISTERED_TENANTS, _ADMINISTERED_WORKSPACES), the session migration creates the sign-in codes and trusted devices tables, and the pins move to session v0.13.14 ([3d45773](https://github.com/cccteam/ccc/commit/3d45773884f4d35a42db39312c7a451bf5fc9086))
* **resource:** every session carries a second factor: the generated router serves the sign-in code routes, the user surface resets a person's remembered browsers (Reset&lt;…&gt;UserFactors), and Lodestar demonstrates the code, the attested directory and the remembered browser ([3d45773](https://github.com/cccteam/ccc/commit/3d45773884f4d35a42db39312c7a451bf5fc9086))

## [0.15.16](https://github.com/cccteam/ccc/compare/resource/v0.15.15...resource/v0.15.16) (2026-10-28)


### Features

* an application ships a command program with its release: ShipsProgram on a machine outlet names its main package and platforms, the image build compiles it, the outlet serves it behind its token check, and an installed copy upgrades itself from the outlet through resource/shipped ([#1184](https://github.com/cccteam/ccc/issues/1184)) ([5b89382](https://github.com/cccteam/ccc/commit/5b893827e026be12938639afe369e93a58239cba))

## [0.15.15](https://github.com/cccteam/ccc/compare/resource/v0.15.14...resource/v0.15.15) (2026-10-28)


### Bug Fixes

* **resource:** the maintenance page says it will automatically reload when the application becomes available ([5fdbfdc](https://github.com/cccteam/ccc/commit/5fdbfdca19e220f6e34fe5ff3b34687722015099))

## [0.15.14](https://github.com/cccteam/ccc/compare/resource/v0.15.13...resource/v0.15.14) (2026-10-27)


### Bug Fixes

* **resource:** the last-owner rule counts other people, so an administrator holding two administrator roles cannot drop either while nobody else holds one ([#1172](https://github.com/cccteam/ccc/issues/1172)) ([c6ee2ec](https://github.com/cccteam/ccc/commit/c6ee2ecd19bbf5bcde01bc857a944b785859a5e8))

## [0.15.13](https://github.com/cccteam/ccc/compare/resource/v0.15.12...resource/v0.15.13) (2026-10-27)


### Features

* **impulse:** the auth packages set the directory admission, add tenancy wires the default seat and the creator's roles, and the skeleton candidates carry the Sign-in page's seat picker ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))
* **resource:** a tenant directory row carries a default seat ([@directory](https://github.com/directory)DefaultSeat): a stranger from a declared directory is created seated with it or refused by invitation only, before the registration's account rule ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))
* **resource:** a tenant's creator is seated as its first administrator by the create path under every creation shape, and the self-unseat refusal becomes the last-owner rule ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))
* **resource:** the generated client's Create and Patch properties of a nullable column take null, which clears the column ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))

## [0.15.12](https://github.com/cccteam/ccc/compare/resource/v0.15.11...resource/v0.15.12) (2026-10-26)


### Features

* **impulse:** add auth, add method and check refuse a role-synchronizing method beside any other method on an auth, naming an auth of its own or the application authority as the ways out ([#1153](https://github.com/cccteam/ccc/issues/1153)) ([46a8b34](https://github.com/cccteam/ccc/commit/46a8b3472ec69ebafb0f467916caa9c922050f49))
* **resource:** a registration that synchronizes roles stands alone on its auth: the generator and the users surface's declaration refuse a syncing method beside another, and rolesSynced is the auth's fact, no longer resolved from an identity link's connection ([#1153](https://github.com/cccteam/ccc/issues/1153)) ([46a8b34](https://github.com/cccteam/ccc/commit/46a8b3472ec69ebafb0f467916caa9c922050f49))

## [0.15.11](https://github.com/cccteam/ccc/compare/resource/v0.15.10...resource/v0.15.11) (2026-10-26)


### Features

* the console carries the token page and the device approval page: the descriptor names the machine outlets a console's auth issues for, and the auth names its device page ([#1146](https://github.com/cccteam/ccc/issues/1146)) ([7a3162c](https://github.com/cccteam/ccc/commit/7a3162cbdf749bc9aaa86e312e8b0192dc1f5fb0))

## [0.15.10](https://github.com/cccteam/ccc/compare/resource/v0.15.9...resource/v0.15.10) (2026-10-25)


### Features

* **impulse:** machine outlets carry an auth's tokens: Tokens is read and checked, add outlet takes --tokens &lt;auth&gt;, the auth package template carries the device and token handlers, tables and outlet registrations, the session-tables check requires an issuing auth's token tables, and the outlets skeleton's machines outlet drops its configured key ([#1139](https://github.com/cccteam/ccc/issues/1139)) ([491ca8b](https://github.com/cccteam/ccc/commit/491ca8be7f6a8a67effe1c7bcc6c6a8a06c10d49))
* **resource:** a machine outlet declares the auth that issues its bearer tokens, Tokens(importPath), and the generated router carries the token check, the device flow's endpoints and the token routes; the hand-written &lt;Outlet&gt;Auth middleware and APIKey() retire ([#1139](https://github.com/cccteam/ccc/issues/1139)) ([491ca8b](https://github.com/cccteam/ccc/commit/491ca8be7f6a8a67effe1c7bcc6c6a8a06c10d49))


### Bug Fixes

* **resource:** the orphaned-file cleanup reports and succeeds over a store with nothing aged to delete, so an application that has stored no file yet runs its daily cleanup without a failure ([#1138](https://github.com/cccteam/ccc/issues/1138)) ([4fd6055](https://github.com/cccteam/ccc/commit/4fd6055c874b4e6a27065acad1080bf90f67fd1c))

## [0.15.9](https://github.com/cccteam/ccc/compare/resource/v0.15.8...resource/v0.15.9) (2026-10-24)


### Bug Fixes

* **impulse:** the v0.5.12 ledger step pins session v0.13.8 and the web library 0.0.16/0.0.12, whose login page keeps an invitation through a refused sign-in and offers only the buttons that could admit the invitee ([#1127](https://github.com/cccteam/ccc/issues/1127)) ([8fc9946](https://github.com/cccteam/ccc/commit/8fc99468b21726307a306602007671521cd9efdb))
* **resource:** a create answers its new keys under ids, not iDs ([#1127](https://github.com/cccteam/ccc/issues/1127)) ([8fc9946](https://github.com/cccteam/ccc/commit/8fc99468b21726307a306602007671521cd9efdb))

## [0.15.8](https://github.com/cccteam/ccc/compare/resource/v0.15.7...resource/v0.15.8) (2026-10-24)


### Bug Fixes

* the login page fits the browser window, its padding counting inside the full-height minimum ([#1116](https://github.com/cccteam/ccc/issues/1116)) ([38d3e35](https://github.com/cccteam/ccc/commit/38d3e35a8e795d465f0959710b7f8bc061b87d53))

## [0.15.7](https://github.com/cccteam/ccc/compare/resource/v0.15.6...resource/v0.15.7) (2026-10-24)


### Features

* the skeletons and Lodestar declare the address the auths' mail is from, so a no-reply alias of the mailbox account is the sender ([#1110](https://github.com/cccteam/ccc/issues/1110)) ([641e2fc](https://github.com/cccteam/ccc/commit/641e2fc2cf1eee22daa20c3485c426a3da900254))

## [0.15.6](https://github.com/cccteam/ccc/compare/resource/v0.15.5...resource/v0.15.6) (2026-10-23)


### Bug Fixes

* the dashboard's email card says in plain words what the address is for and when it counts as confirmed ([#1103](https://github.com/cccteam/ccc/issues/1103)) ([b4c966f](https://github.com/cccteam/ccc/commit/b4c966fcb965d3a99e5699f8be3734ec2e539aef))

## [0.15.5](https://github.com/cccteam/ccc/compare/resource/v0.15.4...resource/v0.15.5) (2026-10-23)


### Features

* signing out is a route: the sign-out page ends the session, and the login page ends none on arrival ([#1099](https://github.com/cccteam/ccc/issues/1099)) ([a0e29b7](https://github.com/cccteam/ccc/commit/a0e29b75391d881a5cef4d61f42dbcc14eee0856))

## [0.15.4](https://github.com/cccteam/ccc/compare/resource/v0.15.3...resource/v0.15.4) (2026-10-23)


### Features

* every answer of an outlet names the server's release in X-Api-Version, so a browser application can show it ([#1091](https://github.com/cccteam/ccc/issues/1091)) ([b633f73](https://github.com/cccteam/ccc/commit/b633f73da4faeddc6e558aa32f7652b2d3825924))
* every application shows its release under the login card and in the footer of every page ([#1095](https://github.com/cccteam/ccc/issues/1095)) ([c28b999](https://github.com/cccteam/ccc/commit/c28b999463f1bbcc7be66ba44f565110f4844158))
* the consoles' dashboard carries the signed-in person's email address, confirmed through a mailed link ([#1088](https://github.com/cccteam/ccc/issues/1088)) ([9e9bdca](https://github.com/cccteam/ccc/commit/9e9bdcabf8b2cb27db0e93899c3518b15cd32da5))


### Bug Fixes

* the login pages keep the session when an invitation or address-confirmation link is followed ([#1089](https://github.com/cccteam/ccc/issues/1089)) ([79d2a81](https://github.com/cccteam/ccc/commit/79d2a812e6a20ba99d11f4b47fb4f099f1c38d85))

## [0.15.3](https://github.com/cccteam/ccc/compare/resource/v0.15.2...resource/v0.15.3) (2026-10-23)


### Bug Fixes

* the skeletons and Lodestar move to @cccteam/resource 0.0.9, resource-angular 0.0.10 and resource-firestore 0.0.7 ([#1085](https://github.com/cccteam/ccc/issues/1085)) ([3ad3a52](https://github.com/cccteam/ccc/commit/3ad3a5288fa50be9ea58c2d55241c4b564e64331))

## [0.15.2](https://github.com/cccteam/ccc/compare/resource/v0.15.1...resource/v0.15.2) (2026-10-23)


### Features

* invitations, email addresses and sign-up from mailed links across resource, Lodestar, impulse and bedrock ([#1082](https://github.com/cccteam/ccc/issues/1082)) ([c841798](https://github.com/cccteam/ccc/commit/c841798d7c1f40aacea46dccf25f7a3fc1c2754d))


### Code Upgrade

* **deps:** bump the go-dependencies group in /resource with 6 updates ([#1077](https://github.com/cccteam/ccc/issues/1077)) ([0d614b3](https://github.com/cccteam/ccc/commit/0d614b3bc92db31f3822ccb544d7b305b49b9c87))

## [0.15.1](https://github.com/cccteam/ccc/compare/resource/v0.15.0...resource/v0.15.1) (2026-10-23)


### Bug Fixes

* the resource generator knows json.RawMessage under both of its names, so Go 1.27 keeps JSON columns JSON ([#1058](https://github.com/cccteam/ccc/issues/1058)) ([8e73134](https://github.com/cccteam/ccc/commit/8e731345cd8dd38b90e13b2982ee861b06abd7e9))


### Code Upgrade

* **deps:** Go 1.27.3; the Go image moves to go1.27.3, so built images carry crypto/x509 GO-2026-6809's fix ([#1059](https://github.com/cccteam/ccc/issues/1059)) ([24d17c1](https://github.com/cccteam/ccc/commit/24d17c14405fd51e065a2ee7af018b637ed58ec4))

## [0.15.0](https://github.com/cccteam/ccc/compare/resource/v0.14.2...resource/v0.15.0) (2026-10-21)


### ⚠ BREAKING CHANGES

* **resource:** the generator's single-method declarations (Password, OIDCGoogle, OIDCAzure) and the v0.12 handler type names are gone; a program declares generation.Auth(importPath, methods...) with PasswordMethod(), GoogleMethod(name), AzureMethod(name) or WorkOSMethod(name). resource requires session v0.13.0 and access v0.11.1.

### Features

* a consolidation passes the migrations job and the guard, which reads every environment's migration version ([#987](https://github.com/cccteam/ccc/issues/987)) ([289e80c](https://github.com/cccteam/ccc/commit/289e80c743a255529a17edf027963fabd4b5a6e9))
* a tenant record declares who creates tenants: an administrator alone, self-service, or both ([#1017](https://github.com/cccteam/ccc/issues/1017)) ([e33366e](https://github.com/cccteam/ccc/commit/e33366e0a3beac104a6c6db33ff46063e8359037))
* **accesstypes:** the condition evaluator judges composed rows from accesstypes/condition ([#989](https://github.com/cccteam/ccc/issues/989)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))
* every tenant-scoped console page carries the tenant in its URL, settled by a guard on the tenant segment ([#1016](https://github.com/cccteam/ccc/issues/1016)) ([d342ce9](https://github.com/cccteam/ccc/commit/d342ce9923ef224e32e50a83d87c7b311504219d))
* **impulse:** an auth is one Auth with registered sign-in methods, added with impulse add method, and the skeletons hand each auth's user-management surface the stores it serves over ([#980](https://github.com/cccteam/ccc/issues/980)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))
* **impulse:** the tenanted skeletons carry the tenant directories record, the sign-in page under the tenant's routes and the tenant policy on every auth; add tenancy and add auth wire the declaration reader, and a Google registration admitting any account names any Workspace beside it ([#1032](https://github.com/cccteam/ccc/issues/1032)) ([1db2dfb](https://github.com/cccteam/ccc/commit/1db2dfbc16f0babe16d097109e979aa974e631de))
* **lodestar:** sectors declare the example Workspace and Bastion is directory-only; the rigger and the bosun show the declaration deciding a sign-in and a session's sector list ([#1032](https://github.com/cccteam/ccc/issues/1032)) ([1db2dfb](https://github.com/cccteam/ccc/commit/1db2dfbc16f0babe16d097109e979aa974e631de))
* **resource:** a tenant is offered only when the session may enter it; SessionPermissions takes the application's tenant declarations beside its roster, UserPermissions gains Reaches, and the generated domain guard, the consolidated dispatcher and the user-domains endpoint refuse or omit a tenant whose declaration does not admit the way the session was established ([#1032](https://github.com/cccteam/ccc/issues/1032)) ([1db2dfb](https://github.com/cccteam/ccc/commit/1db2dfbc16f0babe16d097109e979aa974e631de))
* **resource:** each Auth's users, seats and roles are served as resources, with grant conditions judged over the composed rows, and the generated descriptor carries a userSurfaces block the user-management page configures itself from ([#989](https://github.com/cccteam/ccc/issues/989)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))
* **resource:** session outlets declare their Auth's sign-in methods, and the generated router serves the methods, session, pending and password-change routes the login page renders from, on session v0.13 ([#958](https://github.com/cccteam/ccc/issues/958)) ([e4d201d](https://github.com/cccteam/ccc/commit/e4d201d8725b03b84f4128b57a7172094cec18f9))
* **resource:** the tenant record declares who may enter it, its directories and whether they are the only way in, as a tenant-scoped directories record and a directory-only column read by the roster at request time and by the session library's tenant policy at sign-in; SignInRoles reads memberships outside the sign-in's transaction, and a self-service tenant declares its creator's directory ([#1032](https://github.com/cccteam/ccc/issues/1032)) ([1db2dfb](https://github.com/cccteam/ccc/commit/1db2dfbc16f0babe16d097109e979aa974e631de))


### Bug Fixes

* resource and Lodestar pin accesstypes at its v0.7.0 release, ahead of the resource release ([#1034](https://github.com/cccteam/ccc/issues/1034)) ([f23f9b0](https://github.com/cccteam/ccc/commit/f23f9b0699a08d769ddf1517ba56d9fe544231ee))
* the skeleton and Lodestar take their fonts from the library, so the service worker's loads render Material text and icons ([#971](https://github.com/cccteam/ccc/issues/971)) ([4649033](https://github.com/cccteam/ccc/commit/4649033f6e594079c13b60ee71b318b1d23cd28b))
* the skeletons and Lodestar move to @cccteam/resource-angular 0.0.9; Lodestar's row-link bridge retires ([#1033](https://github.com/cccteam/ccc/issues/1033)) ([d0a0e6a](https://github.com/cccteam/ccc/commit/d0a0e6a0d519eccbcd9b44fb3c62a354f7ca0167))


### Code Upgrade

* **deps:** Go 1.26.10; crypto/x509 GO-2026-6809 fixed ([#1018](https://github.com/cccteam/ccc/issues/1018)) ([25dc507](https://github.com/cccteam/ccc/commit/25dc507e6226ed8d39fd49960a87ec04d8a04f5a))
* **deps:** the root, middleware and resource modules take dependabot's three dependency groups in one change ([#975](https://github.com/cccteam/ccc/issues/975)) ([bbecfa2](https://github.com/cccteam/ccc/commit/bbecfa25ec8141797c85dcabc6def7e7e722547c))

## [0.14.2](https://github.com/cccteam/ccc/compare/resource/v0.14.1...resource/v0.14.2) (2026-10-15)


### Features

* impulse add job &lt;name&gt; scaffolds a command of the job process, now a cobra command tree (@cccteam/impulse) ([#953](https://github.com/cccteam/ccc/issues/953)) ([f797dce](https://github.com/cccteam/ccc/commit/f797dce8e56fe60a3649bc0aa402a58ca6e03cb9))
* Lodestar's job process takes the cobra command tree shape (@cccteam/resource) ([#953](https://github.com/cccteam/ccc/issues/953)) ([f797dce](https://github.com/cccteam/ccc/commit/f797dce8e56fe60a3649bc0aa402a58ca6e03cb9))

## [0.14.1](https://github.com/cccteam/ccc/compare/resource/v0.14.0...resource/v0.14.1) (2026-10-10)


### Bug Fixes

* **bedrock:** the module pins resource v0.14.0 ([#923](https://github.com/cccteam/ccc/issues/923)) ([737c6ff](https://github.com/cccteam/ccc/commit/737c6ff23f8f2cec017e3aa29d0e4e794de7163d))
* **impulse:** the skeleton and the ledger pin tracer v0.3.0 and resource v0.14.0, the request log step's releases ([#923](https://github.com/cccteam/ccc/issues/923)) ([737c6ff](https://github.com/cccteam/ccc/commit/737c6ff23f8f2cec017e3aa29d0e4e794de7163d))

## [0.14.0](https://github.com/cccteam/ccc/compare/resource/v0.13.0...resource/v0.14.0) (2026-10-10)


### ⚠ BREAKING CHANGES

* **tracer:** tracer.NewHandler takes options (tracer.NewHandler(opts ...HandlerOption)); call sites with no arguments are unchanged, any other call moves to the options.
* **resource:** jobs.NewCloudRun, jobs.CloudRun, jobs.FromEnvironment, jobs.JobOf and jobs.VersionKey leave resource/jobs for resource/jobs/cloudrun (cloudrun.Open, Driver.Start, JobOf, VersionKey); an application opens the job starter through the driver.

### Features

* **bedrock:** the stack derives its variables from the database, job and live drivers' declarations as well as the cloud driver's, reads the job template variable's name off the job driver's declaration, and refuses a job process without the driver's settings embedded or the settings embedded without a job process ([#915](https://github.com/cccteam/ccc/issues/915)) ([a81e76b](https://github.com/cccteam/ccc/commit/a81e76b28272e243a13bd8f742621312d3067d60))
* **bedrock:** the stack renders a project-level log exclusion per application service and environment from the release file's surfaces, so the infrastructure's request-log entries follow the words the code declares ([#916](https://github.com/cccteam/ccc/issues/916)) ([c1a7104](https://github.com/cccteam/ccc/commit/c1a71042afb90bfb812176e21b4b97455c1b440f))
* **impulse:** the provider-drivers recipe moves an application's configuration to the drivers under their neutral aliases and renames its wrappers for the kinds (DatabaseSettings, LiveSettings), the ledger takes the step, and the framework declarations list the four drivers' settings ([#915](https://github.com/cccteam/ccc/issues/915)) ([a81e76b](https://github.com/cccteam/ccc/commit/a81e76b28272e243a13bd8f742621312d3067d60))
* **impulse:** the skeleton candidates and the ledger take the request log step: logger v0.1.30, the tracer's options and the generated declarations ([#916](https://github.com/cccteam/ccc/issues/916)) ([c1a7104](https://github.com/cccteam/ccc/commit/c1a71042afb90bfb812176e21b4b97455c1b440f))
* **resource:** per-surface request log and trace declarations in the generator: WithRequestLog, WithMountedRoutes, OutletRequestLog, OutletTraces and the [@rpc](https://github.com/rpc), [@file](https://github.com/file) and [@schedule](https://github.com/schedule) log and trace words; the generated router hands the request logger and the tracer their prefix tables and the release file lists the surfaces ([#916](https://github.com/cccteam/ccc/issues/916)) ([c1a7104](https://github.com/cccteam/ccc/commit/c1a71042afb90bfb812176e21b4b97455c1b440f))
* **resource:** the database, the live change feed and the Cloud Run job starter open through provider drivers with Settings, Open and Close: resource/database/spanner, resource/database/postgres, resource/live/firestore and resource/jobs/cloudrun, each with a declaration package the tools read; the application binds the drivers under neutral aliases (database, liveservice, jobstarter, cloud) so a provider swap is the import line, and the live driver resolves its emulator project itself ([#915](https://github.com/cccteam/ccc/issues/915)) ([a81e76b](https://github.com/cccteam/ccc/commit/a81e76b28272e243a13bd8f742621312d3067d60))
* **tracer:** the handler takes options, and Surfaces hands it a prefix table that decides each request's sampling at span start: follow the front end, capped at a rate by trace id, or off ([#916](https://github.com/cccteam/ccc/issues/916)) ([c1a7104](https://github.com/cccteam/ccc/commit/c1a71042afb90bfb812176e21b4b97455c1b440f))


### Bug Fixes

* resource and securehash mark the Semgrep report's by-design findings at the site with their reasons ([#911](https://github.com/cccteam/ccc/issues/911)) ([7023586](https://github.com/cccteam/ccc/commit/702358613e0beb448a121d447704c77a38dc3d21))
* **resource:** the module pins tracer v0.3.0, the release of the handler's options ([#922](https://github.com/cccteam/ccc/issues/922)) ([68ccc39](https://github.com/cccteam/ccc/commit/68ccc39d9c779819d8e1eb6a781d837827c461ab))

## [0.13.0](https://github.com/cccteam/ccc/compare/resource/v0.12.0...resource/v0.13.0) (2026-10-09)


### ⚠ BREAKING CHANGES

* resource's StructDecoder is private; a plain request body decodes with httpio's StructDecoder ([#901](https://github.com/cccteam/ccc/issues/901))

### Features

* request body limits in one place: the generated router bounds every route it wraps, RPC methods declare their own ([#900](https://github.com/cccteam/ccc/issues/900)) ([53389b9](https://github.com/cccteam/ccc/commit/53389b9f192c8cd155e471d6e77a6eae62c4587e))


### Bug Fixes

* resource decoders read the body once, with no pipe or goroutine; a null body answers 400 instead of hanging ([#899](https://github.com/cccteam/ccc/issues/899)) ([30acbd3](https://github.com/cccteam/ccc/commit/30acbd3eea6512ea4027ca59daf779e3e31f4385))


### Code Refactoring

* resource's StructDecoder is private; a plain request body decodes with httpio's StructDecoder ([#901](https://github.com/cccteam/ccc/issues/901)) ([166c1f6](https://github.com/cccteam/ccc/commit/166c1f66a0884a4cfba7e1d6302dad69806777a2))


### Code Upgrade

* Go 1.26.9 and x/net v0.60.0 in every module; net/http GO-2026-6612, GO-2026-6613 and GO-2026-6617 fixed ([#879](https://github.com/cccteam/ccc/issues/879)) ([4107fbb](https://github.com/cccteam/ccc/commit/4107fbb68a33305d109a6a8fec23e67986acf046))

## [0.12.0](https://github.com/cccteam/ccc/compare/resource/v0.11.0...resource/v0.12.0) (2026-10-08)


### ⚠ BREAKING CHANGES

* spans are exported over OTLP to Google Cloud's Telemetry API with default credentials (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864))
* WithClientOptions goes; WithEndpoint and WithInsecure name a collector of your own (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864))
* the generated router installs tracing and the request logger itself (@cccteam/resource) ([#864](https://github.com/cccteam/ccc/issues/864))
* LogExporter() replaces LoggerMiddleware() on the generated Handlers interface (@cccteam/resource) ([#864](https://github.com/cccteam/ccc/issues/864))
* every skeleton opens the cloud driver for its logs and spans (@cccteam/impulse) ([#864](https://github.com/cccteam/ccc/issues/864))
* LogExporter replaces LoggerMiddleware on the App; the router builds the logger (@cccteam/impulse) ([#864](https://github.com/cccteam/ccc/issues/864))
* NewProvider and NewHandler replace the Google-named constructors (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864))

### Features

* cloud/gcp: Settings and Open build the log exporter and the trace provider (@cccteam/cloud) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* every skeleton opens the cloud driver for its logs and spans (@cccteam/impulse) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* ledger step 2 pins cloud, resource and tracer 0.2, with the cloud-driver recipe (@cccteam/impulse) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* LogExporter replaces LoggerMiddleware on the App; the router builds the logger (@cccteam/impulse) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* LogExporter() replaces LoggerMiddleware() on the generated Handlers interface (@cccteam/resource) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* NewProvider and NewHandler replace the Google-named constructors (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* spans are exported over OTLP to Google Cloud's Telemetry API with default credentials (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* the cloud-driver recipe moves an application's logging and tracing into the driver (@cccteam/impulse) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* the generated router installs tracing and the request logger itself (@cccteam/resource) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* the provider sets the global propagator, so outgoing requests carry traceparent (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* W3C trace context propagation, with the legacy X-Cloud-Trace-Context header still read (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* WithClientOptions goes; WithEndpoint and WithInsecure name a collector of your own (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* WithSampling records every span (all) or the edge's choice (edge, the default) (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))
* WithTokenSource signs the Telemetry API calls with the caller's own token source (@cccteam/tracer) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))


### Bug Fixes

* a step's commit subject names the modules alone when the pins' versions run long (@cccteam/impulse) ([#864](https://github.com/cccteam/ccc/issues/864)) ([406bf2f](https://github.com/cccteam/ccc/commit/406bf2f27be0738147922e64a8452448343fd138))

## [0.11.0](https://github.com/cccteam/ccc/compare/resource/v0.10.6...resource/v0.11.0) (2026-10-06)


### ⚠ BREAKING CHANGES

* UserPermissions is re-signed to the Decision check seam and every check takes a Scope; the global domain sentinels are gone with accesstypes' Scope type. ([#827](https://github.com/cccteam/ccc/issues/827))
* A structural field permission fails closed, a request under an unknown domain answers 404, a tenant-scoped resource must declare @`domain`, and a package with tenant-scoped resources declares its tenant record with @`tenant`. ([#827](https://github.com/cccteam/ccc/issues/827))
* A sort or filter on a masked field runs over the visible projection unless the field is masking:"positional"; a nullable order column sorts in the database's native NULL placement. ([#827](https://github.com/cccteam/ccc/issues/827))
* The handleError hook, the TxnRunner's Method(), mock_router and the hand-written router test are gone; GenerateHandlerTests and NewTestRouter replace them. ([#827](https://github.com/cccteam/ccc/issues/827))
* NewResourceGenerator takes (ctx, resourcePackageDir, migrationSourceURL, options...); the localPackages list is gone and WithImports replaces it for a path the generator cannot derive. ([#827](https://github.com/cccteam/ccc/issues/827))
* Offset paging is refused: send the cursor the previous page answered, ask limit=all for a whole list, and declare @`order` or send a sort on every paged request. ([#827](https://github.com/cccteam/ccc/issues/827))
* A key-less @`computed` or @`virtual` struct has no read route and no paging, and @`page` on it is refused. ([#827](https://github.com/cccteam/ccc/issues/827))
* An RPC method's form is read off its Execute signature, not off an interface it satisfies, and the client form of Execute takes the resource.Client interface. ([#827](https://github.com/cccteam/ccc/issues/827))
* The TypeScript generator emits zz_gen_api.ts for the @cccteam/resource client and no longer emits the static permission tables, the per-resource Operation types, or input_only fields in the row interface. ([#827](https://github.com/cccteam/ccc/issues/827))
* WithTypescriptOverrides and CustomTypes are replaced by @`typescript`(Name, from: "module"); resource.Link, NullLink and the link display type are removed; a column with no TypeScript mapping fails generation instead of degrading to string. ([#827](https://github.com/cccteam/ccc/issues/827))
* The enumerated struct tag is refused; declare the enumeration with a field-scope @`enumerate`. ([#827](https://github.com/cccteam/ccc/issues/827))

### Features

* @`schedule`("&lt;cron&gt;", zone: ...) on an @`rpc` struct serves the method at /_scheduled/&lt;method&gt; behind the scheduler guard; resource/server speaks HTTP/1.1 and HTTP/2 cleartext on one listener; NewBrowserApp serves a built bundle with hashed assets. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* @`tenant` declares the tenant record, from which the domain route segment and the generated TenantRoster derive, so a tenant created at run time is served at once. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* @`upload` streams multipart files to the application's store and the transaction claims them; @`file` declares a stored or rendered file served under the resource's read route; deleting or replacing a row's file releases the object after commit. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a browser application sends its release in X-Api-Version and the router refuses one older than the outlet's oldest answered release with 412; @`formerly` keeps a renamed field or method answering under its former name across a release. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a commit the database refuses answers in the request's words: a foreign-key or unique refusal 409, a violated CHECK 400, an update of a missing row 404, and a value beyond its column's size or NUMERIC's precision 400 at decode, naming the field. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a conditional grant renders on reads as a row predicate and a per-cell mask, pruned where the row predicate implies it, and on writes as a live check inside the transaction; a condition can compare an update's proposed value with the row's current one. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a grant can carry a condition; @`attribute`, @`domain` and @`subjectValue` bind columns and join paths to the condition vocabulary, @`state` and @`stateRoot` declare a workflow's state field, and every binding carries its comparison type. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a nullable order column sorts in the database's own NULL placement so an index serves it, and a @`computed` or @`virtual` struct with no @`primarykey` is a whole read-only list with no read route and no paging. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a page position is a sealed cursor rendered as a keyset predicate; offset is refused, a paged request carries an order (@`order` on the struct or a sort on the request) or asks limit=all, @`page` declares a list's page sizes, and a paged list answers Link and Total-Count headers. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a request field's enumeration is declared with a field-scope @`enumerate`, not the enumerated struct tag; a key into an @`enumerate` table renders from the generated values, and a field may name the resource its picker lists. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a sort or filter runs over the visible projection, a masked cell as NULL, unless the field declares masking:"positional", which orders on the real column while its cells stay hidden. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* a struct on a JSON column becomes its own TypeScript interface, a type whose shape lives outside Go is declared once with @`typescript`(Name, from: "module"), json.RawMessage is a leaf, and a column with no TypeScript mapping fails generation. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* an RPC method's form is read off its Execute signature; a method answers with a typed second return value, chooses its status with @`answers`, can be dry-run in its transaction form, and declares state transitions with @`transition` and @`target`. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* every tenant-scoped resource declares @`domain` and its rows carry the tenant key, so reads carry the tenant predicate, mutations enforce it, and a resource may opt into domain concealment. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* feature flags: a resource.Feature constant per flag, the FeatureFlags table reconciled by MigrateFeatures at deploy, @`feature`(&lt;Constant&gt;) on a resource, method or field with absence as 404, the features route and the FeatureFlags resource. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* generated files are renamed into place and stale output is swept when the run ends, the generator's cache is locked from construction until Close, and Generator.Warnings() and Generator.Audit() report what the application should look at. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* GenerateHandlerTests emits a self-contained router test and the authorization-matrix suite over every route and mutation arm, with NewTestRouter as the test seam, replacing mock_router, the handleError hook and the TxnRunner's Method(). ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* GenerateRouter emits the application's router beside the route tables; @`outlet` declares a second URL space with its own routes and auth, an API-key outlet registers no session routes, and a browser application at / must be the only one. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* live pages: a request carrying X-Subscribe registers its subscription before the query runs, every commit publishes the rows it touched, and the generated live/renew, live/unsubscribe and live/token routes serve the browser's subscription. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* NewResourceGenerator(ctx, resourcePackageDir, migrationSourceURL, options...) derives every import path from go.mod and the option directories; the localPackages parameter is gone and WithImports names a path beyond the derived set. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* one closed display-type vocabulary for every field: a byte slice is a string carrying bytes, a slice takes its nullability from its column, arrays of numbers, booleans, dates and UUIDs are typed, and the database/sql Null wrappers are refused. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* permission checks go through the ABAC engine's Decision seam; UserPermissions is re-signed, every check takes the Scope the request is in, a structural field permission fails closed, and a request under an unknown domain answers 404. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* resource/filestore opens a store from one URL (gs://, file://, mem://), checks it at start and ships the orphaned-file cleanup; named stores are typed with resource.Key[S] and FilesIn[S]; resource/jobs starts the application's Cloud Run job. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* the live service's signals subscriber holds its Firestore listener to two bounds: a listener without its first snapshot within thirty seconds is reopened as never established, and every five minutes the subscriber reads the signals document itself and fires the kinds that advanced, so a stream silent without ending costs at most five minutes of staleness (WithFirstSnapshotWithin, WithReconcileEvery). ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* the permission-digest and user-domains endpoints are generated, reads answer a Row[T] envelope with per-row metadata and a capability envelope (which fields the caller may write, which rows admit a create). ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))
* the TypeScript generator emits zz_gen_api.ts, the descriptor the @cccteam/resource client interprets (page sizes, declared order, filterable and patchable fields, files, features), and no longer emits the static permission tables or input_only fields. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))


### Bug Fixes

* the migration runner is db-initiator's; the golang-migrate fork and its replace directive leave the module. ([#827](https://github.com/cccteam/ccc/issues/827)) ([77c8780](https://github.com/cccteam/ccc/commit/77c8780100f7c85f242cf90aa37ac7514efb42f0))


### Code Upgrade

* **deps:** every module's Go dependencies move to their latest releases in one change, in place of dependabot's four open pull requests, with the cccteam pins kept at their releases and tracer's semconv import moved to the version the OpenTelemetry SDK's default resource is built on, which its own check requires, while the Google Cloud trace exporter and propagator stay at their current versions, since their later versions carry a deprecation notice that is a change of design for another day ([#837](https://github.com/cccteam/ccc/issues/837)) ([8eda1cf](https://github.com/cccteam/ccc/commit/8eda1cfe6b1b01887ecc826d6bfcb6aece5a011c))

## [0.10.6](https://github.com/cccteam/ccc/compare/resource/v0.10.5...resource/v0.10.6) (2026-08-19)


### Documentation

* clarify field conditions and perm tag semantics in README ([#809](https://github.com/cccteam/ccc/issues/809)) ([6f46afc](https://github.com/cccteam/ccc/commit/6f46afccb2c4883e5463c98030fb4219bb1ab48c))

## [0.10.5](https://github.com/cccteam/ccc/compare/resource/v0.10.4...resource/v0.10.5) (2026-08-19)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.6 to resolve stdlib CVEs ([#798](https://github.com/cccteam/ccc/issues/798)) ([6846035](https://github.com/cccteam/ccc/commit/684603579e91ff13394e2820ae9d6810519b4f59))


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 9 updates ([#797](https://github.com/cccteam/ccc/issues/797)) ([3398161](https://github.com/cccteam/ccc/commit/3398161609a4a2f9a2e38693e6db14c321d2033d))

## [0.10.4](https://github.com/cccteam/ccc/compare/resource/v0.10.3...resource/v0.10.4) (2026-07-30)


### Features

* Add permission-enforcement regression suites and starport demo app (781) ([8e205d8](https://github.com/cccteam/ccc/commit/8e205d82deb174aa5ceaf5bcf7c66dc61cf45238))


### Code Cleanup

* Cleanup typescript generated code to better match prettier formatting ([#778](https://github.com/cccteam/ccc/issues/778)) ([8811826](https://github.com/cccteam/ccc/commit/8811826ff1044e3d4b851118a77329b4235d6d8c))
* Migrate depricated ccc.StartTrace to trace.Start ([#779](https://github.com/cccteam/ccc/issues/779)) ([691d9df](https://github.com/cccteam/ccc/commit/691d9dfe316f4c9733aede860ad486fc806e7a30))
* Remove runtime collection and generation validation code ([#777](https://github.com/cccteam/ccc/issues/777)) ([18f0fd1](https://github.com/cccteam/ccc/commit/18f0fd12cfa607b6d46b7b35e8581b399443a284))


### Code Upgrade

* go deps ([#787](https://github.com/cccteam/ccc/issues/787)) ([6efebd7](https://github.com/cccteam/ccc/commit/6efebd76f617d5c0ccb61543689b4ea2d1ab8cb8))

## [0.10.3](https://github.com/cccteam/ccc/compare/resource/v0.10.2...resource/v0.10.3) (2026-07-24)


### Features

* Generate the resource Collection statically instead of at runtime ([#776](https://github.com/cccteam/ccc/issues/776)) ([ae6b179](https://github.com/cccteam/ccc/commit/ae6b179c1ad032e2cce80a994b5ffcb0c36fa1d3))


### Bug Fixes

* Declare template imports honestly and unify generated-file headers ([#769](https://github.com/cccteam/ccc/issues/769)) ([16f81ce](https://github.com/cccteam/ccc/commit/16f81ce9910fab2a396002f49206ed1a6e203e36))
* Redesign pluralize to eliminate data race in concurrent generation ([#765](https://github.com/cccteam/ccc/issues/765)) ([85aba56](https://github.com/cccteam/ccc/commit/85aba562cf96a4de55afd6701671fe2819e50b3b))
* Replace route string sniffing with structured route metadata ([#768](https://github.com/cccteam/ccc/issues/768)) ([8914fb0](https://github.com/cccteam/ccc/commit/8914fb0fe1a2bed7f95138234a03ef320a27973a))
* Write generated Go files atomically to prevent stranded empty files ([#767](https://github.com/cccteam/ccc/issues/767)) ([42ccb71](https://github.com/cccteam/ccc/commit/42ccb715ff9da42c81d578c3aa9ede5c40b65796))


### Performance Improvements

* Resolve generated-file imports locally instead of via goimports resolution ([#770](https://github.com/cccteam/ccc/issues/770)) ([9e55191](https://github.com/cccteam/ccc/commit/9e551912019a357e9d53a1540e7b135ed6d3ccdd))


### Documentation

* NOTE: Upgrade to this version for migration support ([#776](https://github.com/cccteam/ccc/issues/776)) ([ae6b179](https://github.com/cccteam/ccc/commit/ae6b179c1ad032e2cce80a994b5ffcb0c36fa1d3))


### Code Cleanup

* Fix stale error-wrap labels and small generator warts ([#771](https://github.com/cccteam/ccc/issues/771)) ([a0b1736](https://github.com/cccteam/ccc/commit/a0b173632a72f88899de0eec9462b0eaba86aec3))


### Code Upgrade

* **deps:** Bump the go-dependencies group ([#756](https://github.com/cccteam/ccc/issues/756)) ([73f8579](https://github.com/cccteam/ccc/commit/73f8579f8a2cfcb2f2963b58ca8732431d60731c))

## [0.10.2](https://github.com/cccteam/ccc/compare/resource/v0.10.1...resource/v0.10.2) (2026-07-09)


### Features

* Support suppressing (disabling) route generation for resources ([e022376](https://github.com/cccteam/ccc/commit/e0223760c8664430a7384bea27cddb324c37cb26))


### Bug Fixes

* Correct patch indexing for resources with compound primary keys ([e022376](https://github.com/cccteam/ccc/commit/e0223760c8664430a7384bea27cddb324c37cb26))


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 10 updates ([#752](https://github.com/cccteam/ccc/issues/752)) ([de98251](https://github.com/cccteam/ccc/commit/de982517ac5aadf9f5fbdeed66e0d55f9f0be0f0))

## [0.10.1](https://github.com/cccteam/ccc/compare/resource/v0.10.0...resource/v0.10.1) (2026-06-05)


### Code Upgrade

* dependencies ([#726](https://github.com/cccteam/ccc/issues/726)) ([9342cdd](https://github.com/cccteam/ccc/commit/9342cdde848c6319adb250c2082f4387cd476d69))
* **deps:** Bump the go-dependencies group across 1 directory with 2 updates ([#730](https://github.com/cccteam/ccc/issues/730)) ([a8f6e82](https://github.com/cccteam/ccc/commit/a8f6e82037eff22a4c2d7b91f1e0017669961825))
* **deps:** Bump the go-dependencies group across 1 directory with 3 updates ([#733](https://github.com/cccteam/ccc/issues/733)) ([994d7b9](https://github.com/cccteam/ccc/commit/994d7b9717e752201c1ee9639fd7fe76a11895c3))
* go 1.26.3 =&gt; 1.26.4 ([#734](https://github.com/cccteam/ccc/issues/734)) ([1b89aa7](https://github.com/cccteam/ccc/commit/1b89aa75106f683ecfce649b55bd5966a3e0bce0))

## [0.10.0](https://github.com/cccteam/ccc/compare/resource/v0.9.14...resource/v0.10.0) (2026-05-11)


### ⚠ BREAKING CHANGES

* support multi-schema generation & caching ([#713](https://github.com/cccteam/ccc/issues/713))

### Features

* support multi-schema generation & caching ([#713](https://github.com/cccteam/ccc/issues/713)) ([7339504](https://github.com/cccteam/ccc/commit/733950446a0894f94318a5d05ee165e95316ddcd))


### Bug Fixes

* subpath cache collisions in multi-app generation ([#714](https://github.com/cccteam/ccc/issues/714)) ([26eed38](https://github.com/cccteam/ccc/commit/26eed38a41a8cbe01f577f6376920470ddb2d4bc))


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 5 updates ([#708](https://github.com/cccteam/ccc/issues/708)) ([3661554](https://github.com/cccteam/ccc/commit/36615541b7d860ae6215416d2942f9d370ce0a01))
* go 1.26.2 =&gt; 1.26.3 ([#718](https://github.com/cccteam/ccc/issues/718)) ([5e4aaca](https://github.com/cccteam/ccc/commit/5e4aacac7fee4b2350f369db22758bf1c3c0e691))

## [0.9.14](https://github.com/cccteam/ccc/compare/resource/v0.9.13...resource/v0.9.14) (2026-04-27)


### Bug Fixes

* exclude linter in .golangci.yml, not inline ([#694](https://github.com/cccteam/ccc/issues/694)) ([e8b2afd](https://github.com/cccteam/ccc/commit/e8b2afd7c2026b670f58458b2d62bd4c5c1eee57))


### Code Upgrade

* Upgrade Go dependencies ([#696](https://github.com/cccteam/ccc/issues/696)) ([d7fff09](https://github.com/cccteam/ccc/commit/d7fff09e5b8369998af2954c923e63e8e968ecc1))

## [0.9.13](https://github.com/cccteam/ccc/compare/resource/v0.9.12...resource/v0.9.13) (2026-04-07)


### Bug Fixes

* apply GoCamelConcat fix to router test gen ([#692](https://github.com/cccteam/ccc/issues/692)) ([774c77d](https://github.com/cccteam/ccc/commit/774c77d8e30298ed782ad17d06127cced3661cae))

## [0.9.12](https://github.com/cccteam/ccc/compare/resource/v0.9.11...resource/v0.9.12) (2026-04-07)


### Bug Fixes

* apply camel-case to route param constants ([#690](https://github.com/cccteam/ccc/issues/690)) ([2d71719](https://github.com/cccteam/ccc/commit/2d717196f242d92ab2c121db92d325eaf82905f8))

## [0.9.11](https://github.com/cccteam/ccc/compare/resource/v0.9.10...resource/v0.9.11) (2026-04-03)


### Features

* Add support for WITH clause in Virtual Resources ([#689](https://github.com/cccteam/ccc/issues/689)) ([a9f0f91](https://github.com/cccteam/ccc/commit/a9f0f911635cdc66d648f924fd8e0c86d2074c17))


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 8 updates ([#684](https://github.com/cccteam/ccc/issues/684)) ([9328d02](https://github.com/cccteam/ccc/commit/9328d02255892b5f540fd07b91892449d53e2491))

## [0.9.10](https://github.com/cccteam/ccc/compare/resource/v0.9.9...resource/v0.9.10) (2026-03-13)


### Features

* Support Interleaved tables ([#671](https://github.com/cccteam/ccc/issues/671)) ([9828ef8](https://github.com/cccteam/ccc/commit/9828ef85899db69d598f66d107fed8eae9928134))


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 2 updates ([#659](https://github.com/cccteam/ccc/issues/659)) ([57baf1e](https://github.com/cccteam/ccc/commit/57baf1e72239f34eac13d5065334b0baf3dee8dc))
* Upgrade/remove ptr for new ([#663](https://github.com/cccteam/ccc/issues/663)) ([7dfd20c](https://github.com/cccteam/ccc/commit/7dfd20cd5ba0ecd8fe320b005f5f042c014037bc))

## [0.9.9](https://github.com/cccteam/ccc/compare/resource/v0.9.8...resource/v0.9.9) (2026-03-05)


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 10 updates ([#645](https://github.com/cccteam/ccc/issues/645)) ([a8248db](https://github.com/cccteam/ccc/commit/a8248db26ac79b73cfa74e0217ca2bfdeba90e27))
* Upgrade resource & tracer go deps to address GO-2026-4559 ([#657](https://github.com/cccteam/ccc/issues/657)) ([2a8e00a](https://github.com/cccteam/ccc/commit/2a8e00aeb466f0378d82e7244dbb662a6aad1cd2))

## [0.9.8](https://github.com/cccteam/ccc/compare/resource/v0.9.7...resource/v0.9.8) (2026-02-09)


### Code Upgrade

* go 1.25.6 =&gt; go 1.25.7 ([#633](https://github.com/cccteam/ccc/issues/633)) ([27ea695](https://github.com/cccteam/ccc/commit/27ea695642760b8dbccfe4ef47529f4200fefe66))

## [0.9.7](https://github.com/cccteam/ccc/compare/resource/v0.9.6...resource/v0.9.7) (2026-02-04)


### Bug Fixes

* Enhance the match function to handle nil inputs ([#629](https://github.com/cccteam/ccc/issues/629)) ([3cee244](https://github.com/cccteam/ccc/commit/3cee2440ba70b7f712ab08f6b7f4b67200e6a297))

## [0.9.6](https://github.com/cccteam/ccc/compare/resource/v0.9.5...resource/v0.9.6) (2026-01-30)


### Features

* New tracer package for OpenTelemetry tracing ([#617](https://github.com/cccteam/ccc/issues/617)) ([8a3f027](https://github.com/cccteam/ccc/commit/8a3f027fcf537d2d9a37d63c86f86aebb00b16cb))


### Code Upgrade

* Update go version (to 1.25.6) and deps ([#622](https://github.com/cccteam/ccc/issues/622)) ([b921e92](https://github.com/cccteam/ccc/commit/b921e929a22c03f6cd8beae197d4d6d9ae7f37d6))

## [0.9.5](https://github.com/cccteam/ccc/compare/resource/v0.9.4...resource/v0.9.5) (2026-01-22)


### Bug Fixes

* Diff only handled a typed nil, not a actual nil value ([#612](https://github.com/cccteam/ccc/issues/612)) ([79372f2](https://github.com/cccteam/ccc/commit/79372f289236bdbc3ba8533963fd188f3bdbbc6d))

## [0.9.4](https://github.com/cccteam/ccc/compare/resource/v0.9.3...resource/v0.9.4) (2026-01-16)


### Features

* Added rpc handler generation suppression ([#582](https://github.com/cccteam/ccc/issues/582)) ([1bb9438](https://github.com/cccteam/ccc/commit/1bb9438b7facd843076ed0d71ee21c0474601b8a))


### Bug Fixes

* Output empty fields array when rpc doesn't include any fields ([#608](https://github.com/cccteam/ccc/issues/608)) ([e4a7b4d](https://github.com/cccteam/ccc/commit/e4a7b4d0389f875dd01e0039154156c3c7077682))


### Code Refactoring

* prevent shadowing of request variable when listing resources ([#607](https://github.com/cccteam/ccc/issues/607)) ([3dbb8bb](https://github.com/cccteam/ccc/commit/3dbb8bbe1556015f8994a1f2b8118f1394efc21d))

## [0.9.3](https://github.com/cccteam/ccc/compare/resource/v0.9.2...resource/v0.9.3) (2025-12-18)


### Bug Fixes

* Fix issue where a nil value can not be saved to the database for types which use EncodeSpanner() (i.e. *ccc.UUID) ([#600](https://github.com/cccteam/ccc/issues/600)) ([d31c297](https://github.com/cccteam/ccc/commit/d31c297178c2e5f05c03100992b5993b6df38d78))

## [0.9.2](https://github.com/cccteam/ccc/compare/resource/v0.9.1...resource/v0.9.2) (2025-12-17)


### Bug Fixes

* spread txnReadMocks slice instead of passing slice as single arg to variadic any ([#598](https://github.com/cccteam/ccc/issues/598)) ([76eaba0](https://github.com/cccteam/ccc/commit/76eaba024361367a4f96f28adee36264aedb3770))

## [0.9.1](https://github.com/cccteam/ccc/compare/resource/v0.9.0...resource/v0.9.1) (2025-12-17)


### Code Cleanup

* Add deprecated method to help with migrations, and misc cleanup ([#596](https://github.com/cccteam/ccc/issues/596)) ([94185ac](https://github.com/cccteam/ccc/commit/94185ac4ff479f7be94b545fe37a77879438a487))

## [0.9.0](https://github.com/cccteam/ccc/compare/resource/v0.8.3...resource/v0.9.0) (2025-12-17)


### ⚠ BREAKING CHANGES

* Renamed `default_update_fn` to `output_only_update_fn` ([#591](https://github.com/cccteam/ccc/issues/591))

### Features

* Add support for uniqueindex on virtual resources ([#566](https://github.com/cccteam/ccc/issues/566)) ([df63caf](https://github.com/cccteam/ccc/commit/df63caf4f2ca40757a2e28c71c2ab5cd2c9cb6d4))
* Implement a ToStruct() and FromStruct() method on PatchSet. ([#592](https://github.com/cccteam/ccc/issues/592)) ([e376f40](https://github.com/cccteam/ccc/commit/e376f4080108231e2d20ff2b607a6331d11de2bd))
* Implement read-only transaction ([#568](https://github.com/cccteam/ccc/issues/568)) ([764c175](https://github.com/cccteam/ccc/commit/764c175bf4609dfaaaaa2c21d4defb8d6b2ad531))
* Implement support for comparing Named PatchSets and QuerySets ([#595](https://github.com/cccteam/ccc/issues/595)) ([a8c139e](https://github.com/cccteam/ccc/commit/a8c139ec01c303116fac7e057670722787181496))
* Use ccc-lib for template imports ([#562](https://github.com/cccteam/ccc/issues/562)) ([a2549e6](https://github.com/cccteam/ccc/commit/a2549e650d3319e716785fa901f5247dfa970689))


### Bug Fixes

* Fix base permission check by-pass when adding all accessable fields ([#590](https://github.com/cccteam/ccc/issues/590)) ([e8136d9](https://github.com/cccteam/ccc/commit/e8136d98327c6397365581fc80a2cb2c54a741c8))
* Fix bug where generated code is invalid when a non-primary key is first in a struct ([#589](https://github.com/cccteam/ccc/issues/589)) ([f892f43](https://github.com/cccteam/ccc/commit/f892f439d221a86f0919b652fd3eec060ba3ca95))
* Fix ccc-lib import path for types ([#577](https://github.com/cccteam/ccc/issues/577)) ([76942ff](https://github.com/cccteam/ccc/commit/76942ff4bb0f84f9b9eb8f9e936e9e53167699d9))
* Fix ccc-lib import path for types ([#578](https://github.com/cccteam/ccc/issues/578)) ([f586907](https://github.com/cccteam/ccc/commit/f58690736f95a3f37d0cb7328f7cc105b3c0311c))
* Fix generation for consolidated handlers when all patch handlers are suppressed ([#563](https://github.com/cccteam/ccc/issues/563)) ([5749972](https://github.com/cccteam/ccc/commit/574997270d16f4ad424178ce96a7c5c64886638a))
* Fix generation when all handlers are suppressed ([#563](https://github.com/cccteam/ccc/issues/563)) ([5749972](https://github.com/cccteam/ccc/commit/574997270d16f4ad424178ce96a7c5c64886638a))
* Only include router constants for generated resources ([#565](https://github.com/cccteam/ccc/issues/565)) ([49b692c](https://github.com/cccteam/ccc/commit/49b692c96238d22ad47bf6d978bbc971fd61e7d2))
* Remove generated files for virtual resource before re-generating ([#565](https://github.com/cccteam/ccc/issues/565)) ([49b692c](https://github.com/cccteam/ccc/commit/49b692c96238d22ad47bf6d978bbc971fd61e7d2))
* Remove hard coded PKey name ([#565](https://github.com/cccteam/ccc/issues/565)) ([49b692c](https://github.com/cccteam/ccc/commit/49b692c96238d22ad47bf6d978bbc971fd61e7d2))
* ToStruct was missing PKeys when populating resource struct ([#594](https://github.com/cccteam/ccc/issues/594)) ([2738676](https://github.com/cccteam/ccc/commit/2738676f5762b867314f35edfe16ed659368f8b3))


### Code Refactoring

* Rename Update to OutputOnly to clarify usage intent ([#591](https://github.com/cccteam/ccc/issues/591)) ([f673552](https://github.com/cccteam/ccc/commit/f673552f739fc5c3cdcfc18a559543fd8c321295))
* Renamed `default_update_fn` to `output_only_update_fn` ([#591](https://github.com/cccteam/ccc/issues/591)) ([f673552](https://github.com/cccteam/ccc/commit/f673552f739fc5c3cdcfc18a559543fd8c321295))


### Code Upgrade

* **deps:** Bump github.com/cccteam/ccc ([#588](https://github.com/cccteam/ccc/issues/588)) ([ea6938f](https://github.com/cccteam/ccc/commit/ea6938fdb3b04f77908a0aa0f7de4de765e4b5b1))
* **deps:** Bump the go-dependencies group ([#559](https://github.com/cccteam/ccc/issues/559)) ([ae23fb1](https://github.com/cccteam/ccc/commit/ae23fb117bfc7c25fae783cc95923b321d18bc11))
* **deps:** Bump the go-dependencies group ([#585](https://github.com/cccteam/ccc/issues/585)) ([0935bab](https://github.com/cccteam/ccc/commit/0935bab46e0152a530a66f2327f11ec66ee0914b))
* **deps:** Bump the go-dependencies group in /resource with 2 updates ([#593](https://github.com/cccteam/ccc/issues/593)) ([928b184](https://github.com/cccteam/ccc/commit/928b184387a3c19ffc77a97375627fec501d93e4))
* go =&gt; 1.25.5 and dependencies ([#570](https://github.com/cccteam/ccc/issues/570)) ([8476082](https://github.com/cccteam/ccc/commit/8476082d73d3844d454962f9850aec543bff1922))

## [0.8.3](https://github.com/cccteam/ccc/compare/resource/v0.8.2...resource/v0.8.3) (2025-11-27)


### Features

* Switch to ccc.StartTrace() ([#553](https://github.com/cccteam/ccc/issues/553)) ([ed9c8ef](https://github.com/cccteam/ccc/commit/ed9c8ef84e9582af35311db6a88d725e49b639f8))

## [0.8.2](https://github.com/cccteam/ccc/compare/resource/v0.8.1...resource/v0.8.2) (2025-11-26)


### Features

* Add support for using CustomTypes in resource & method fields ([#529](https://github.com/cccteam/ccc/issues/529)) ([05f2805](https://github.com/cccteam/ccc/commit/05f280503bc6423a5857ed72e16ba523f88319da))


### Documentation

* add QuerySet.BatchList() example usage ([#544](https://github.com/cccteam/ccc/issues/544)) ([c305f2b](https://github.com/cccteam/ccc/commit/c305f2b16c99c80a927317282670f959260e4e6a))


### Code Upgrade

* Go packages ([#545](https://github.com/cccteam/ccc/issues/545)) ([e9b5eda](https://github.com/cccteam/ccc/commit/e9b5eda50c6b6b7de90dcff561d64f91889420d5))

## [0.8.1](https://github.com/cccteam/ccc/compare/resource/v0.8.0...resource/v0.8.1) (2025-11-20)


### Features

* UpdatePatch.Apply() and UpdatePatch.Buffer() will noop for empty patches ([#530](https://github.com/cccteam/ccc/issues/530)) ([0b58c07](https://github.com/cccteam/ccc/commit/0b58c07bde4fa81a9afce47546dcbd09bb9a2db5))


### Bug Fixes

* Correct logic for suppressing read and list handlers on computed resources ([#527](https://github.com/cccteam/ccc/issues/527)) ([653b1b4](https://github.com/cccteam/ccc/commit/653b1b4b858b8d9eecdfb4af3bc139303e5b9ce4))

## [0.8.0](https://github.com/cccteam/ccc/compare/resource/v0.7.2...resource/v0.8.0) (2025-11-15)


### ⚠ BREAKING CHANGES

* Remove PatchSet() method, replace with Apply & Buffer directly on named patchset ([#526](https://github.com/cccteam/ccc/issues/526))
* Remove Query() method, replace with List & Read directly on named patchset ([#526](https://github.com/cccteam/ccc/issues/526))
* generate Resourcer methods and validate resource/filenames ([#522](https://github.com/cccteam/ccc/issues/522))
* virtual resources redesign ([#517](https://github.com/cccteam/ccc/issues/517))
* consolidate package dirs, expect resources package ([#514](https://github.com/cccteam/ccc/issues/514))
* reduce cruft around single and zero arg keywords in annotations ([#512](https://github.com/cccteam/ccc/issues/512))
* require annotations for resource generation ([#511](https://github.com/cccteam/ccc/issues/511))
* QuerySet methods, Read(), and List() changed parameter from Reader[Resource] to ReadOnlyTransaction ([#507](https://github.com/cccteam/ccc/issues/507))
* QuerySet method, BatchList() changed parameter from Reader[Resource] to ReadOnlyTransaction ([#507](https://github.com/cccteam/ccc/issues/507))
* Move Reader interface internal and simplify package public interface ([#507](https://github.com/cccteam/ccc/issues/507))

### Features

* generate Resourcer methods and validate resource/filenames ([#522](https://github.com/cccteam/ccc/issues/522)) ([6df30a4](https://github.com/cccteam/ccc/commit/6df30a4879240bda545c09f6de01fd175a2ce837))
* support scanning resources from a single file or an entire package ([#513](https://github.com/cccteam/ccc/issues/513)) ([901efea](https://github.com/cccteam/ccc/commit/901efea4ec6665e636840657012c6ba516da8b3c))


### Bug Fixes

* Correct package extraction for computed resource and RPC handler generation ([#518](https://github.com/cccteam/ccc/issues/518)) ([793dcf7](https://github.com/cccteam/ccc/commit/793dcf7c5b2504f150c089e11f5fa87f35e81506))
* Fix error message ([#524](https://github.com/cccteam/ccc/issues/524)) ([e27e287](https://github.com/cccteam/ccc/commit/e27e287a3039d0d03e73448262f5d6bbeffa66f2))
* Fix nil-ptr-exception when no package are found in resourcePackageDir ([#515](https://github.com/cccteam/ccc/issues/515)) ([9227a9b](https://github.com/cccteam/ccc/commit/9227a9b5b44530da462739a484a647be01cf9bba))


### Documentation

* Document MockClient usage ([#507](https://github.com/cccteam/ccc/issues/507)) ([20ddd61](https://github.com/cccteam/ccc/commit/20ddd61630eb9f4abf9b6ba07ed9681ad5893143))


### Code Refactoring

* consolidate package dirs, expect resources package ([#514](https://github.com/cccteam/ccc/issues/514)) ([d506584](https://github.com/cccteam/ccc/commit/d506584631b4f9ccd88f56c2fe44d9ee79275d35))
* Make spannerReader[Resource] and postgresReader[Resource] private ([#507](https://github.com/cccteam/ccc/issues/507)) ([20ddd61](https://github.com/cccteam/ccc/commit/20ddd61630eb9f4abf9b6ba07ed9681ad5893143))
* Move Reader interface internal and simplify package public interface ([#507](https://github.com/cccteam/ccc/issues/507)) ([20ddd61](https://github.com/cccteam/ccc/commit/20ddd61630eb9f4abf9b6ba07ed9681ad5893143))
* QuerySet method, BatchList() changed parameter from Reader[Resource] to ReadOnlyTransaction ([#507](https://github.com/cccteam/ccc/issues/507)) ([20ddd61](https://github.com/cccteam/ccc/commit/20ddd61630eb9f4abf9b6ba07ed9681ad5893143))
* QuerySet methods, Read(), and List() changed parameter from Reader[Resource] to ReadOnlyTransaction ([#507](https://github.com/cccteam/ccc/issues/507)) ([20ddd61](https://github.com/cccteam/ccc/commit/20ddd61630eb9f4abf9b6ba07ed9681ad5893143))
* reduce cruft around single and zero arg keywords in annotations ([#512](https://github.com/cccteam/ccc/issues/512)) ([000c3be](https://github.com/cccteam/ccc/commit/000c3bea1e4cbf5c6b4412a2ac9730a4b7d1dba3))
* Remove DefautlConfig() from Resourcer interface ([#510](https://github.com/cccteam/ccc/issues/510)) ([888735b](https://github.com/cccteam/ccc/commit/888735b1b55b5d9e445a54e36917a5e1f84b4331))
* Remove PatchSet() method, replace with Apply & Buffer directly on named patchset ([#526](https://github.com/cccteam/ccc/issues/526)) ([1844295](https://github.com/cccteam/ccc/commit/1844295026e2421bb027a5dfdde75bd24989b7ae))
* Remove Query() method, replace with List & Read directly on named patchset ([#526](https://github.com/cccteam/ccc/issues/526)) ([1844295](https://github.com/cccteam/ccc/commit/1844295026e2421bb027a5dfdde75bd24989b7ae))
* require annotations for resource generation ([#511](https://github.com/cccteam/ccc/issues/511)) ([a187d2e](https://github.com/cccteam/ccc/commit/a187d2ea062b919b1201499e0c158f2d23733130))
* virtual resources redesign ([#517](https://github.com/cccteam/ccc/issues/517)) ([b843c79](https://github.com/cccteam/ccc/commit/b843c796d00ba100ff7292e14f4fc81c04283f2d))

## [0.7.2](https://github.com/cccteam/ccc/compare/resource/v0.7.1...resource/v0.7.2) (2025-10-31)


### Features

* Better feedback to the user when suppressing handler incorrectly ([#502](https://github.com/cccteam/ccc/issues/502)) ([199b5af](https://github.com/cccteam/ccc/commit/199b5afbc7edf7c1fa94d7ae7937e54047ef3b1c))


### Bug Fixes

* Export constructor function for better interoperability with old code ([#500](https://github.com/cccteam/ccc/issues/500)) ([3c1cd8f](https://github.com/cccteam/ccc/commit/3c1cd8fd0d7856f540a1e907e1528b3b190d8d14))
* SpannerClient should not close client it was provided ([#503](https://github.com/cccteam/ccc/issues/503)) ([ed4c6d6](https://github.com/cccteam/ccc/commit/ed4c6d65ce3fb9676da604c23af78c53e690be77))


### Code Refactoring

* Use BatchIter2() from ccc ([#505](https://github.com/cccteam/ccc/issues/505)) ([5bbb227](https://github.com/cccteam/ccc/commit/5bbb227e4a40274e3a8bf6ce7cea9d0a66fc02e8))

## [0.7.1](https://github.com/cccteam/ccc/compare/resource/v0.7.0...resource/v0.7.1) (2025-10-29)


### Code Refactoring

* Replace the CommitBuffer with BatchList() iterator for batching commits ([#498](https://github.com/cccteam/ccc/issues/498)) ([6eca588](https://github.com/cccteam/ccc/commit/6eca5884880fafe4fb17fbe1f286f83e21ae13b1))

## [0.7.0](https://github.com/cccteam/ccc/compare/resource/v0.6.0...resource/v0.7.0) (2025-10-27)


### ⚠ BREAKING CHANGES

* Resource package now has a Client that implements its public interface. Requires refactor.
* Numerous breaking changes in the generated code ([#490](https://github.com/cccteam/ccc/issues/490))

### Features

* Computed Resources ([#490](https://github.com/cccteam/ccc/issues/490)) ([37ffcec](https://github.com/cccteam/ccc/commit/37ffcecfff47a7620661490cdbbcfaaa019bb3d5))
* Now has full mocking support ([18bead9](https://github.com/cccteam/ccc/commit/18bead9b6755a3fa0795b6dd76a3b19c3fb355da))


### Bug Fixes

* add computed resources to router test template ([#493](https://github.com/cccteam/ccc/issues/493)) ([8dc007d](https://github.com/cccteam/ccc/commit/8dc007de63ab5e75f93145656a82b62d8419aba7))
* Template for router tests ([#494](https://github.com/cccteam/ccc/issues/494)) ([b773d22](https://github.com/cccteam/ccc/commit/b773d22f6a4b66f25542c56fc95cf587b1ebfd38))


### Code Refactoring

* Numerous breaking changes in the generated code ([#490](https://github.com/cccteam/ccc/issues/490)) ([37ffcec](https://github.com/cccteam/ccc/commit/37ffcecfff47a7620661490cdbbcfaaa019bb3d5))
* Resource package now has a Client that implements its public interface. Requires refactor. ([18bead9](https://github.com/cccteam/ccc/commit/18bead9b6755a3fa0795b6dd76a3b19c3fb355da))

## [0.6.0](https://github.com/cccteam/ccc/compare/resource/v0.5.3...resource/v0.6.0) (2025-10-10)


### ⚠ BREAKING CHANGES

* Move InsertOrUpdate methods under Apply and Buffer, and made them private ([#489](https://github.com/cccteam/ccc/issues/489))
* Remove Spanner prefix from public interface of PatchSet and interfaces ([#489](https://github.com/cccteam/ccc/issues/489))

### Code Refactoring

* Move InsertOrUpdate methods under Apply and Buffer, and made them private ([#489](https://github.com/cccteam/ccc/issues/489)) ([ba5219a](https://github.com/cccteam/ccc/commit/ba5219a30727568ce4e6c559e7a3a457940d28af))
* Remove Spanner prefix from public interface of PatchSet and interfaces ([#489](https://github.com/cccteam/ccc/issues/489)) ([ba5219a](https://github.com/cccteam/ccc/commit/ba5219a30727568ce4e6c559e7a3a457940d28af))


### Code Cleanup

* Cleanup interface documentation ([#487](https://github.com/cccteam/ccc/issues/487)) ([b93ab41](https://github.com/cccteam/ccc/commit/b93ab412203688d27f26f54f34655af4c2a147b6))
* Remove iteration by indexes ([#487](https://github.com/cccteam/ccc/issues/487)) ([b93ab41](https://github.com/cccteam/ccc/commit/b93ab412203688d27f26f54f34655af4c2a147b6))

## [0.5.3](https://github.com/cccteam/ccc/compare/resource/v0.5.2...resource/v0.5.3) (2025-10-05)


### Features

* **generation:** Add ApplicationName option to NewResourceGenerator ([#483](https://github.com/cccteam/ccc/issues/483)) ([4e1c3b4](https://github.com/cccteam/ccc/commit/4e1c3b4409885baae3feeb9abc05a7f7ed8a89d9))


### Code Cleanup

* Remove Placeholders and re-consolidate imports ([#486](https://github.com/cccteam/ccc/issues/486)) ([7dd0142](https://github.com/cccteam/ccc/commit/7dd01426aa5ed7104a5f28dabce22293c0f73328))

## [0.5.2](https://github.com/cccteam/ccc/compare/resource/v0.5.1...resource/v0.5.2) (2025-10-02)


### Features

* Add more robustness to typescript imports to capture only the imports that are used ([#481](https://github.com/cccteam/ccc/issues/481)) ([df43c73](https://github.com/cccteam/ccc/commit/df43c736894283c7799c408b362156db65c64c99))

## [0.5.1](https://github.com/cccteam/ccc/compare/resource/v0.5.0...resource/v0.5.1) (2025-10-01)


### Features

* exclude resource from typescript generator with notypescript keyword ([#478](https://github.com/cccteam/ccc/issues/478)) ([b4c9b8d](https://github.com/cccteam/ccc/commit/b4c9b8da187e0cc195f5d65700dd2adeb394eeb8))

## [0.5.0](https://github.com/cccteam/ccc/compare/resource/v0.4.5...resource/v0.5.0) (2025-09-27)


### ⚠ BREAKING CHANGES

* Changed public  method name `resource.NewResourceSet` -> `resource.NewSet` ([#475](https://github.com/cccteam/ccc/issues/475))
* Changed public  method name `resource.NewResourceMetadata` -> `resource.NewMetadata` ([#475](https://github.com/cccteam/ccc/issues/475))

### Features

* Reject URL Filters on Sensitive Fields ([#475](https://github.com/cccteam/ccc/issues/475)) ([1c58c34](https://github.com/cccteam/ccc/commit/1c58c34313971927c3ded1eee1d782111994292a))


### Code Refactoring

* Address all remaining linter issues ([#475](https://github.com/cccteam/ccc/issues/475)) ([1c58c34](https://github.com/cccteam/ccc/commit/1c58c34313971927c3ded1eee1d782111994292a))
* Changed public  method name `resource.NewResourceMetadata` -&gt; `resource.NewMetadata` ([#475](https://github.com/cccteam/ccc/issues/475)) ([1c58c34](https://github.com/cccteam/ccc/commit/1c58c34313971927c3ded1eee1d782111994292a))
* Changed public  method name `resource.NewResourceSet` -&gt; `resource.NewSet` ([#475](https://github.com/cccteam/ccc/issues/475)) ([1c58c34](https://github.com/cccteam/ccc/commit/1c58c34313971927c3ded1eee1d782111994292a))

## [0.4.5](https://github.com/cccteam/ccc/compare/resource/v0.4.4...resource/v0.4.5) (2025-09-25)


### Features

* **request:** Allow filter in POST request body ([#473](https://github.com/cccteam/ccc/issues/473)) ([7a110cd](https://github.com/cccteam/ccc/commit/7a110cd52004d31247aade1534b349d236327442))

## [0.4.4](https://github.com/cccteam/ccc/compare/resource/v0.4.3...resource/v0.4.4) (2025-09-24)


### Features

* Implement Paging support for querying data by REST or generated resources ([#469](https://github.com/cccteam/ccc/issues/469)) ([8fe79d7](https://github.com/cccteam/ccc/commit/8fe79d735642a5f3d2c937131cfe0fa7d69e14e7))


### Bug Fixes

* Modify list and read endpoints to filter json fields according to columns requested ([#471](https://github.com/cccteam/ccc/issues/471)) ([7dcb1d4](https://github.com/cccteam/ccc/commit/7dcb1d4801b43327c69b5f5f7b8e314d7d3d5a47))


### Code Cleanup

* Clean up linter issues ([#468](https://github.com/cccteam/ccc/issues/468)) ([a8fa2de](https://github.com/cccteam/ccc/commit/a8fa2de4b9e6980ec1288f2108c63158297e9dcc))
* RPC Generation enhancements: convert instead of coping param object ([#472](https://github.com/cccteam/ccc/issues/472)) ([67549f4](https://github.com/cccteam/ccc/commit/67549f4ef18b1c6f50522f5169b23c7b720d9de7))

## [0.4.3](https://github.com/cccteam/ccc/compare/resource/v0.4.2...resource/v0.4.3) (2025-09-23)


### Bug Fixes

* validate spanner tag before validating field-column nullability ([#465](https://github.com/cccteam/ccc/issues/465)) ([6a5e859](https://github.com/cccteam/ccc/commit/6a5e859febc5e9fbf3700795beabeb83be109e65))


### Code Refactoring

* Remove business layer ([#467](https://github.com/cccteam/ccc/issues/467)) ([58241eb](https://github.com/cccteam/ccc/commit/58241eb9132e65fd1075c30d688508ca17751263))

## [0.4.2](https://github.com/cccteam/ccc/compare/resource/v0.4.1...resource/v0.4.2) (2025-09-20)


### Bug Fixes

* Remove hard coded paths for RPC generation ([#463](https://github.com/cccteam/ccc/issues/463)) ([2fcca2c](https://github.com/cccteam/ccc/commit/2fcca2c067c1763faf1586b68deec3b3b03ec786))


### Code Refactoring

* Remove undefined for fields in rpc  ([#456](https://github.com/cccteam/ccc/issues/456)) ([fa703b8](https://github.com/cccteam/ccc/commit/fa703b88573f3260330567268ada804763682aba))

## [0.4.1](https://github.com/cccteam/ccc/compare/resource/v0.4.0...resource/v0.4.1) (2025-09-19)


### Features

* Support enumerated rpc fields via 'enumerated' json tag ([#461](https://github.com/cccteam/ccc/issues/461)) ([54aef53](https://github.com/cccteam/ccc/commit/54aef538ebc00e33734da80ecec0507fe7937583))

## [0.4.0](https://github.com/cccteam/ccc/compare/resource/v0.3.2...resource/v0.4.0) (2025-09-19)


### ⚠ BREAKING CHANGES

* Removed unused ctx param from `generation.Generator.Generate()` method ([#460](https://github.com/cccteam/ccc/issues/460))

### Features

* Determine nullability of most view columns ([#460](https://github.com/cccteam/ccc/issues/460)) ([a743208](https://github.com/cccteam/ccc/commit/a743208fa06e536269e5f4414940e25af4e48f50))


### Code Refactoring

* Update design for resource-level defaults & validation to improve safeguards ([#457](https://github.com/cccteam/ccc/issues/457)) ([4bdde52](https://github.com/cccteam/ccc/commit/4bdde52f9e57f396dcc4bef5ad72e2614ea0dfbc))


### Code Cleanup

* Addresses most linter warnings in resource/generation ([#460](https://github.com/cccteam/ccc/issues/460)) ([a743208](https://github.com/cccteam/ccc/commit/a743208fa06e536269e5f4414940e25af4e48f50))
* Removed unused ctx param from `generation.Generator.Generate()` method ([#460](https://github.com/cccteam/ccc/issues/460)) ([a743208](https://github.com/cccteam/ccc/commit/a743208fa06e536269e5f4414940e25af4e48f50))

## [0.3.2](https://github.com/cccteam/ccc/compare/resource/v0.3.1...resource/v0.3.2) (2025-09-10)


### Bug Fixes

* Correct display type info for rpc methods ([#454](https://github.com/cccteam/ccc/issues/454)) ([027c5d2](https://github.com/cccteam/ccc/commit/027c5d294b136e2befc746fa1cbeb772335ec8d0))

## [0.3.1](https://github.com/cccteam/ccc/compare/resource/v0.3.0...resource/v0.3.1) (2025-09-05)


### Features

* Setup code workspace file to handle linting mono-repo ([#441](https://github.com/cccteam/ccc/issues/441)) ([13d81e6](https://github.com/cccteam/ccc/commit/13d81e6ce7dedf538c8e2dff5cbf030d1ef626d1))
* Support generation of appropriate display type for Nullable booleans ([#392](https://github.com/cccteam/ccc/issues/392)) ([565a2ca](https://github.com/cccteam/ccc/commit/565a2cab77334eb9151bcaf069c9038705b506c7))
* Support resource-level defaults for create & update ([#437](https://github.com/cccteam/ccc/issues/437)) ([9f12c61](https://github.com/cccteam/ccc/commit/9f12c6122e320626a19d689d0989500fc063c1f0))
* Support resource-level validate functions for create & update ([#438](https://github.com/cccteam/ccc/issues/438)) ([f063c90](https://github.com/cccteam/ccc/commit/f063c90b08885e3a19811867a2940d8bdd5aaa12))


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 3 updates ([#450](https://github.com/cccteam/ccc/issues/450)) ([77d3c8a](https://github.com/cccteam/ccc/commit/77d3c8af889ccb6ffe53b964e632b5a604ad2276))

## [0.3.0](https://github.com/cccteam/ccc/compare/resource/v0.2.21...resource/v0.3.0) (2025-08-28)


### ⚠ BREAKING CHANGES

* Old generated TypeScript files will need all Angular imports updated to the new filename `(constants.ts, resources.ts, methods.ts, and enums.ts)` ([#434](https://github.com/cccteam/ccc/issues/434))
* use zz_gen prefix for TypeScript generated files ([#434](https://github.com/cccteam/ccc/issues/434))

### Features

* Old generated TypeScript files will need all Angular imports updated to the new filename `(constants.ts, resources.ts, methods.ts, and enums.ts)` ([#434](https://github.com/cccteam/ccc/issues/434)) ([6cff30f](https://github.com/cccteam/ccc/commit/6cff30f4647b407d09d3a83b365b14ed542ba2cb))
* use zz_gen prefix for TypeScript generated files ([#434](https://github.com/cccteam/ccc/issues/434)) ([6cff30f](https://github.com/cccteam/ccc/commit/6cff30f4647b407d09d3a83b365b14ed542ba2cb))


### Bug Fixes

* Fix bug in generated Typescript code where import paths were missing file generation prefix ([#436](https://github.com/cccteam/ccc/issues/436)) ([252bc3a](https://github.com/cccteam/ccc/commit/252bc3a849cd0abff23c02b08cabbe883dd94490))

## [0.2.21](https://github.com/cccteam/ccc/compare/resource/v0.2.20...resource/v0.2.21) (2025-08-26)


### Features

* Add typescript metadata for disabled endpoints ([#432](https://github.com/cccteam/ccc/issues/432)) ([7a09a66](https://github.com/cccteam/ccc/commit/7a09a665f4a7b8c1a9bd77e33c6545902c9d2776))
* Implement Typescript Enum generation ([#432](https://github.com/cccteam/ccc/issues/432)) ([7a09a66](https://github.com/cccteam/ccc/commit/7a09a665f4a7b8c1a9bd77e33c6545902c9d2776))


### Bug Fixes

* Fix required fields for compound keys in typescript metadata ([#432](https://github.com/cccteam/ccc/issues/432)) ([7a09a66](https://github.com/cccteam/ccc/commit/7a09a665f4a7b8c1a9bd77e33c6545902c9d2776))

## [0.2.20](https://github.com/cccteam/ccc/compare/resource/v0.2.19...resource/v0.2.20) (2025-08-23)


### Code Upgrade

* Upgrade to latest cache package ([#430](https://github.com/cccteam/ccc/issues/430)) ([7cdc03a](https://github.com/cccteam/ccc/commit/7cdc03aa7eeea8f66104306ad106c09b8796dbc8))

## [0.2.19](https://github.com/cccteam/ccc/compare/resource/v0.2.18...resource/v0.2.19) (2025-08-19)


### Bug Fixes

* Fix bug in Create Resource for resources with provided keys ([#426](https://github.com/cccteam/ccc/issues/426)) ([ed13f05](https://github.com/cccteam/ccc/commit/ed13f05981c4f24ac13b031b22ddb47108cad68e))


### Code Refactoring

* change gencache implementation to use new cache package ([#425](https://github.com/cccteam/ccc/issues/425)) ([68993d0](https://github.com/cccteam/ccc/commit/68993d05e5c9db2968084aa3dd843feaffd364ab))

## [0.2.18](https://github.com/cccteam/ccc/compare/resource/v0.2.17...resource/v0.2.18) (2025-08-19)


### Bug Fixes

* Fix bug in consolidated patch handler template ([#423](https://github.com/cccteam/ccc/issues/423)) ([b436eff](https://github.com/cccteam/ccc/commit/b436eff57dec9423eefa3b4e049205d3c192e3c4))
* Fix bug when creating a resource via consolidated handler ([#423](https://github.com/cccteam/ccc/issues/423)) ([b436eff](https://github.com/cccteam/ccc/commit/b436eff57dec9423eefa3b4e049205d3c192e3c4))

## [0.2.17](https://github.com/cccteam/ccc/compare/resource/v0.2.16...resource/v0.2.17) (2025-08-16)


### Bug Fixes

* Fix bug in the Consolidated Patch Handler template that would double-encode the client message ([#417](https://github.com/cccteam/ccc/issues/417)) ([1f995aa](https://github.com/cccteam/ccc/commit/1f995aa200e34cc6f4be1ab2008c85aa893d16b4))
* Fix bug that would transparently convert a nil value on a non-nillable field to the zero value of the Go type ([#417](https://github.com/cccteam/ccc/issues/417)) ([1f995aa](https://github.com/cccteam/ccc/commit/1f995aa200e34cc6f4be1ab2008c85aa893d16b4))


### Code Upgrade

* **deps:** Bump the go-dependencies group across 1 directory with 4 updates ([#419](https://github.com/cccteam/ccc/issues/419)) ([fb60557](https://github.com/cccteam/ccc/commit/fb605572c157c754cd1d64a594faaea206864d62))

## [0.2.16](https://github.com/cccteam/ccc/compare/resource/v0.2.15...resource/v0.2.16) (2025-08-15)


### Bug Fixes

* Fix encoding of nullable fields in json ([#414](https://github.com/cccteam/ccc/issues/414)) ([033e010](https://github.com/cccteam/ccc/commit/033e010c349919bfdd19cbe0a527d80aeb1a6445))

## [0.2.15](https://github.com/cccteam/ccc/compare/resource/v0.2.14...resource/v0.2.15) (2025-08-15)


### Bug Fixes

* Fix encoding of nullable fields in json ([#412](https://github.com/cccteam/ccc/issues/412)) ([e9b5d4f](https://github.com/cccteam/ccc/commit/e9b5d4f6e248e631d3d5c695262be3fbb6301b68))

## [0.2.14](https://github.com/cccteam/ccc/compare/resource/v0.2.13...resource/v0.2.14) (2025-08-15)


### Bug Fixes

* Add missing default clause in the Consolidated Patch Handler ([#410](https://github.com/cccteam/ccc/issues/410)) ([be3979c](https://github.com/cccteam/ccc/commit/be3979cd374b7aa60ba77cf3eecd2acb89549775))

## [0.2.13](https://github.com/cccteam/ccc/compare/resource/v0.2.12...resource/v0.2.13) (2025-08-13)


### Features

* Add generation cache ([#407](https://github.com/cccteam/ccc/issues/407)) ([1be7c18](https://github.com/cccteam/ccc/commit/1be7c18691b18f3bb8c08fc76259360806797600))

## [0.2.12](https://github.com/cccteam/ccc/compare/resource/v0.2.11...resource/v0.2.12) (2025-08-08)


### Features

* Rpc type generation [#403](https://github.com/cccteam/ccc/issues/403) ([70424fb](https://github.com/cccteam/ccc/commit/70424fb984d918368a253a618339b863fca04417))

## [0.2.11](https://github.com/cccteam/ccc/compare/resource/v0.2.10...resource/v0.2.11) (2025-08-07)


### Bug Fixes

* Fix bug in template for Patch handlers with compound primary keys ([#401](https://github.com/cccteam/ccc/issues/401)) ([fe4ae06](https://github.com/cccteam/ccc/commit/fe4ae06bcdcc42b82c871a100560565766f9dfd9))

## [0.2.10](https://github.com/cccteam/ccc/compare/resource/v0.2.9...resource/v0.2.10) (2025-08-06)


### Bug Fixes

* Fix resourceMeta() function to satisfy typescript ([#399](https://github.com/cccteam/ccc/issues/399)) ([73103e5](https://github.com/cccteam/ccc/commit/73103e55485e989f8d3af8bffb3176c7c73185cc))

## [0.2.9](https://github.com/cccteam/ccc/compare/resource/v0.2.8...resource/v0.2.9) (2025-08-06)


### Features

* rpc method typescript metadata ([#396](https://github.com/cccteam/ccc/issues/396)) ([e6a7aa5](https://github.com/cccteam/ccc/commit/e6a7aa586a1da509fb40cf372a0faaea173a17dc))


### Bug Fixes

* Revert breaking changes to the public interface (397) ([c45b0be](https://github.com/cccteam/ccc/commit/c45b0be637cf0e00a8ca44f87f4ad4ece11b753c))

## [0.2.8](https://github.com/cccteam/ccc/compare/resource/v0.2.7...resource/v0.2.8) (2025-08-05)


### Bug Fixes

* Fix bug causing unstable KEY_ORDINAL_POSITION ([#394](https://github.com/cccteam/ccc/issues/394)) ([7eeecde](https://github.com/cccteam/ccc/commit/7eeecdeb8ac21a2575463aa85cbeea71869d835c))

## [0.2.7](https://github.com/cccteam/ccc/compare/resource/v0.2.6...resource/v0.2.7) (2025-08-04)


### Features

* Add limit parameter to query decoder ([#389](https://github.com/cccteam/ccc/issues/389)) ([6b31061](https://github.com/cccteam/ccc/commit/6b31061981e812bf49415e8ed16e0b3155266c81))
* Add support for Sorting and Limiting Query Clauses ([#393](https://github.com/cccteam/ccc/issues/393)) ([56d9cfd](https://github.com/cccteam/ccc/commit/56d9cfd96933a8f0afdd0e1197a6fa78daa2d729))


### Code Upgrade

* **deps:** Bump github.com/cccteam/session ([#391](https://github.com/cccteam/ccc/issues/391)) ([aa84ed6](https://github.com/cccteam/ccc/commit/aa84ed6a6bca6eef0dd730f4e8d0aa66a5a6bc01))

## [0.2.6](https://github.com/cccteam/ccc/compare/resource/v0.2.5...resource/v0.2.6) (2025-07-31)


### Code Refactoring

* consolidated handlers generation ([#382](https://github.com/cccteam/ccc/issues/382)) ([70fb1a8](https://github.com/cccteam/ccc/commit/70fb1a846b5636a6bcb530b8413351e3324e6f11))

## [0.2.5](https://github.com/cccteam/ccc/compare/resource/v0.2.4...resource/v0.2.5) (2025-07-31)


### Bug Fixes

* Handle named types where underlying type is supported by spanner ([#385](https://github.com/cccteam/ccc/issues/385)) ([0dca4bd](https://github.com/cccteam/ccc/commit/0dca4bdf4c708e6e681038bdc9ee21f0f2b39188))

## [0.2.4](https://github.com/cccteam/ccc/compare/resource/v0.2.3...resource/v0.2.4) (2025-07-29)


### Bug Fixes

* Export RemoveGeneratedFiles() for external usage ([#383](https://github.com/cccteam/ccc/issues/383)) ([1cae856](https://github.com/cccteam/ccc/commit/1cae85636c3966744eb22cb4132f4c1225f6fb75))
* Fix identifier for mostly numeric descriptions ([#378](https://github.com/cccteam/ccc/issues/378)) ([05c5d73](https://github.com/cccteam/ccc/commit/05c5d737368bd3615ad23d7308bfcde5313641f0))
* Spelling ([#380](https://github.com/cccteam/ccc/issues/380)) ([2209b08](https://github.com/cccteam/ccc/commit/2209b08c3527e38983e29e3f90d2dcba6e50d828))

## [0.2.3](https://github.com/cccteam/ccc/compare/resource/v0.2.2...resource/v0.2.3) (2025-07-22)


### Features

* Add support for prefix matching when decoding operations ([#373](https://github.com/cccteam/ccc/issues/373)) ([9dddb3a](https://github.com/cccteam/ccc/commit/9dddb3a071639b20b3135e7360e4a2a265abab8b))
* enum generation ([#377](https://github.com/cccteam/ccc/issues/377)) ([6d00e59](https://github.com/cccteam/ccc/commit/6d00e59c20e9070f0cdcb033d7df35c75141e6ad))


### Bug Fixes

* Cleanup after Jules ([#369](https://github.com/cccteam/ccc/issues/369)) ([6fe0bac](https://github.com/cccteam/ccc/commit/6fe0bacdd07cd559a8365b5b9d63257c161540e2))
* Support `add` and `patch` operations that use Path parameters and have no Value parameters  ([#372](https://github.com/cccteam/ccc/issues/372)) ([bfb4b05](https://github.com/cccteam/ccc/commit/bfb4b053d9b113abf03b55c06fc69521b82d144e))

## [0.2.2](https://github.com/cccteam/ccc/compare/resource/v0.2.1...resource/v0.2.2) (2025-07-16)


### Bug Fixes

* use underlying type for null wrapper types in clause generation ([#364](https://github.com/cccteam/ccc/issues/364)) ([a98dec0](https://github.com/cccteam/ccc/commit/a98dec00c371b9314ca82a5028eb5def15e4bb20))


### Code Upgrade

* **deps:** Bump golang.org/x/tools ([#361](https://github.com/cccteam/ccc/issues/361)) ([a44935a](https://github.com/cccteam/ccc/commit/a44935ab72fa7dd06cafa75899e95021b6a6c7de))
* **deps:** Bump the go-dependencies group across 1 directory with 2 updates ([#368](https://github.com/cccteam/ccc/issues/368)) ([7333932](https://github.com/cccteam/ccc/commit/73339325d3897e6a3c5d115011f3b616a96cd0b5))

## [0.2.1](https://github.com/cccteam/ccc/compare/resource/v0.2.0...resource/v0.2.1) (2025-07-10)


### Bug Fixes

* Fix bug for Named types typescript type ([#360](https://github.com/cccteam/ccc/issues/360)) ([304bdd3](https://github.com/cccteam/ccc/commit/304bdd3bc8a447290773a40708aee4dd3c414c4e))
* Remove pointers from input fields for clause comparisons ([#358](https://github.com/cccteam/ccc/issues/358)) ([6e7887b](https://github.com/cccteam/ccc/commit/6e7887b83b06abf79c334933824176d27ac0ba07))

## [0.2.0](https://github.com/cccteam/ccc/compare/resource/v0.1.19...resource/v0.2.0) (2025-07-09)


### ⚠ BREAKING CHANGES

* Changed signature of `NewResourceGenerator()` (357)

### Features

* Changed signature of `NewResourceGenerator()` (357) ([c1c8013](https://github.com/cccteam/ccc/commit/c1c80132790d8301a321b7ebda24619e53889e6f))
* Take in local packages instead of hard coding (357) ([c1c8013](https://github.com/cccteam/ccc/commit/c1c80132790d8301a321b7ebda24619e53889e6f))


### Bug Fixes

* Return empty array instead of nil when no records found (357) ([c1c8013](https://github.com/cccteam/ccc/commit/c1c80132790d8301a321b7ebda24619e53889e6f))


### Code Upgrade

* **deps:** Bump github.com/go-chi/chi/v5 in /resource ([#351](https://github.com/cccteam/ccc/issues/351)) ([90c29d3](https://github.com/cccteam/ccc/commit/90c29d387967460f0a27e7a05e187dd663d1d07d))
* **deps:** Bump the go-dependencies group across 1 directory with 5 updates ([#356](https://github.com/cccteam/ccc/issues/356)) ([4f8e37f](https://github.com/cccteam/ccc/commit/4f8e37fd7ce6b5e9ce6d852abe56ac837f28d071))

## [0.1.19](https://github.com/cccteam/ccc/compare/resource/v0.1.18...resource/v0.1.19) (2025-07-02)


### Features

* Add support for tokenlist search indexes on virtual resources (views) ([#352](https://github.com/cccteam/ccc/issues/352)) ([713a839](https://github.com/cccteam/ccc/commit/713a839d4c20149719f202aae1a7368ae953ea82))

## [0.1.18](https://github.com/cccteam/ccc/compare/resource/v0.1.17...resource/v0.1.18) (2025-06-19)


### Features

* Implement DefaultString() values ([#347](https://github.com/cccteam/ccc/issues/347)) ([1478241](https://github.com/cccteam/ccc/commit/1478241b72ebff3b935a54e3c8d4b5d6dc0a0a0d))


### Code Refactoring

* Cleanup Option processing ([#345](https://github.com/cccteam/ccc/issues/345)) ([e985297](https://github.com/cccteam/ccc/commit/e9852974e5647bc37a29fb86b0f74378eb9fcb1b))

## [0.1.17](https://github.com/cccteam/ccc/compare/resource/v0.1.16...resource/v0.1.17) (2025-06-18)


### Features

* New Option to set Spanner Emulator Version ([#343](https://github.com/cccteam/ccc/issues/343)) ([6eae667](https://github.com/cccteam/ccc/commit/6eae66781f42e2f1b509ffa76d84f0e114b70ef0))

## [0.1.16](https://github.com/cccteam/ccc/compare/resource/v0.1.15...resource/v0.1.16) (2025-06-18)


### Features

* Add a default function for booleans ([#341](https://github.com/cccteam/ccc/issues/341)) ([72debe6](https://github.com/cccteam/ccc/commit/72debe6593af47b5c8d3d0a32cccc1717e47744f))

## [0.1.15](https://github.com/cccteam/ccc/compare/resource/v0.1.14...resource/v0.1.15) (2025-06-18)


### Features

* Implement allow_filter struct tag to support non-indexed columns in filters ([#338](https://github.com/cccteam/ccc/issues/338)) ([ef0f5c0](https://github.com/cccteam/ccc/commit/ef0f5c0cb13f3cdd053bfd12c63777bc29a6e950))

## [0.1.14](https://github.com/cccteam/ccc/compare/resource/v0.1.13...resource/v0.1.14) (2025-06-17)


### Features

* comment parsing ([#306](https://github.com/cccteam/ccc/issues/306)) ([59bc9ae](https://github.com/cccteam/ccc/commit/59bc9ae7350a41632f3ebb7fe18debc567dc83a7))

## [0.1.13](https://github.com/cccteam/ccc/compare/resource/v0.1.12...resource/v0.1.13) (2025-06-17)


### Features

* Add support for 'sort' query parameter ([#328](https://github.com/cccteam/ccc/issues/328)) ([d110d6f](https://github.com/cccteam/ccc/commit/d110d6f1dde3a1b28b5683d7fa44aac89a2ed1c2))
* Add tests ([#329](https://github.com/cccteam/ccc/issues/329)) ([cb6647f](https://github.com/cccteam/ccc/commit/cb6647f1c64fd6fa83dbebb905b0445a81ea1321))
* support query builder filtering on virtual resources ([#333](https://github.com/cccteam/ccc/issues/333)) ([578ade6](https://github.com/cccteam/ccc/commit/578ade6eae28117e4fb61437a8f42ec7c27121de))


### Bug Fixes

* Cleanup error messages to return client message ([#334](https://github.com/cccteam/ccc/issues/334)) ([3a32195](https://github.com/cccteam/ccc/commit/3a321958806a692549d75e936b6e27e91e8ea013))


### Code Refactoring

* Remove support for legacy query filters by column ([#326](https://github.com/cccteam/ccc/issues/326)) ([138014c](https://github.com/cccteam/ccc/commit/138014c8f8fa0f2ae1fa8989787715cb31d71e49))


### Code Upgrade

* **deps:** Bump the go-dependencies group ([#316](https://github.com/cccteam/ccc/issues/316)) ([8fba3e5](https://github.com/cccteam/ccc/commit/8fba3e5b019ecfe9617b2edc4cc42ce247d23ddc))

## [0.1.12](https://github.com/cccteam/ccc/compare/resource/v0.1.11...resource/v0.1.12) (2025-06-12)


### Features

* Added support for filtering on boolean columns ([#307](https://github.com/cccteam/ccc/issues/307)) ([873baeb](https://github.com/cccteam/ccc/commit/873baeb85fb8e14d175e0f960214a3929cb5eb05))
* Cleanup walk interface to return params ([#319](https://github.com/cccteam/ccc/issues/319)) ([458154f](https://github.com/cccteam/ccc/commit/458154f02d1ab0cc05b723981e24ef33acce6b2f))
* Implement filter query param ([#322](https://github.com/cccteam/ccc/issues/322)) ([222f389](https://github.com/cccteam/ccc/commit/222f389e03be3f2779539b30fbfbf8d4fe619686))
* Support NULL checks ([#308](https://github.com/cccteam/ccc/issues/308)) ([3ef7b17](https://github.com/cccteam/ccc/commit/3ef7b175a7909192c11f9a1148f56efbfddc4b71))


### Bug Fixes

* Enclose index filter fragments in parentheses for multiple terms ([#315](https://github.com/cccteam/ccc/issues/315)) ([afb9ea8](https://github.com/cccteam/ccc/commit/afb9ea8fd62cf64b86ee31a257b2ac76bf960a9f))
* Fix formatting bug with parens for IN/NOT IN clauses ([#320](https://github.com/cccteam/ccc/issues/320)) ([aa2fe0f](https://github.com/cccteam/ccc/commit/aa2fe0f83a554cd0e6e58e8acaea7b8c29add0b7))
* Fix PostgresStmt() method to return resolvedWhereClause like the Spanner variant ([#324](https://github.com/cccteam/ccc/issues/324)) ([5f2664e](https://github.com/cccteam/ccc/commit/5f2664e104e525f840105c1c4b32ed1534222160))
* Return correct typescript data type for uuid and date arrays ([#321](https://github.com/cccteam/ccc/issues/321)) ([438463a](https://github.com/cccteam/ccc/commit/438463a52e3d003adf08e57641f094df383575dd))


### Code Refactoring

* Remove duplicate SQL Generator code ([#323](https://github.com/cccteam/ccc/issues/323)) ([cdfa5e4](https://github.com/cccteam/ccc/commit/cdfa5e426dc7d36c47437f61bac06c55a8b8b98e))


### Code Cleanup

* Cleanup the where clause generation ([#299](https://github.com/cccteam/ccc/issues/299)) ([cb805d4](https://github.com/cccteam/ccc/commit/cb805d4faef6dacd62ffa90ac92faba0a2bda10a))

## [0.1.11](https://github.com/cccteam/ccc/compare/resource/v0.1.10...resource/v0.1.11) (2025-05-14)


### Bug Fixes

* Resolve parameters from where clause in error messages ([#300](https://github.com/cccteam/ccc/issues/300)) ([713e041](https://github.com/cccteam/ccc/commit/713e0412311958ae9d79f30eacabd1b35da5bae7))
* Use unqualified type for local types in the resourceFileTemplate ([#301](https://github.com/cccteam/ccc/issues/301)) ([242813e](https://github.com/cccteam/ccc/commit/242813e49bab70c28f478c83d4b414a7a8a16cce))

## [0.1.10](https://github.com/cccteam/ccc/compare/resource/v0.1.9...resource/v0.1.10) (2025-05-12)


### Features

* Implement default update function support ([#295](https://github.com/cccteam/ccc/issues/295)) ([ff4be47](https://github.com/cccteam/ccc/commit/ff4be4784c039dc2df12ea30d4a0a53e6745807d))

## [0.1.9](https://github.com/cccteam/ccc/compare/resource/v0.1.8...resource/v0.1.9) (2025-05-11)


### Bug Fixes

* Simple date typescript type ([#293](https://github.com/cccteam/ccc/issues/293)) ([ed662ca](https://github.com/cccteam/ccc/commit/ed662ca29687532870c4d702d2a297381ad56a3f))

## [0.1.8](https://github.com/cccteam/ccc/compare/resource/v0.1.7...resource/v0.1.8) (2025-05-09)


### Code Refactoring

* Refactor handler types for better code readability ([#289](https://github.com/cccteam/ccc/issues/289)) ([5357052](https://github.com/cccteam/ccc/commit/5357052237b6a5fa63ccea224c9ee4713c9191ae))

## [0.1.7](https://github.com/cccteam/ccc/compare/resource/v0.1.6...resource/v0.1.7) (2025-05-09)


### Bug Fixes

* Exclude resources with no handlers from typescript resource generation ([#287](https://github.com/cccteam/ccc/issues/287)) ([5e137e9](https://github.com/cccteam/ccc/commit/5e137e934deb15445207fb80b1196341a6541515))

## [0.1.6](https://github.com/cccteam/ccc/compare/resource/v0.1.5...resource/v0.1.6) (2025-05-08)


### Bug Fixes

* Ensure old values for inserts are set to nil in data change tracking ([#284](https://github.com/cccteam/ccc/issues/284)) ([72ab7d0](https://github.com/cccteam/ccc/commit/72ab7d0c05256c3c6eb185e55169eb8dc58c4ae2))
* Fix not found error condition for filters and where clauses ([#284](https://github.com/cccteam/ccc/issues/284)) ([72ab7d0](https://github.com/cccteam/ccc/commit/72ab7d0c05256c3c6eb185e55169eb8dc58c4ae2))


### Code Refactoring

* Remove unused closure ([#286](https://github.com/cccteam/ccc/issues/286)) ([8f4e075](https://github.com/cccteam/ccc/commit/8f4e07539490e26a2ef2d638d4086be1ff9a1001))

## [0.1.5](https://github.com/cccteam/ccc/compare/resource/v0.1.4...resource/v0.1.5) (2025-05-08)


### Features

* Support funcs for setting resource field defaults ([#268](https://github.com/cccteam/ccc/issues/268)) ([af6b4ab](https://github.com/cccteam/ccc/commit/af6b4abb622a4ba0c1419a56433d90c7e70575ab))

## [0.1.4](https://github.com/cccteam/ccc/compare/resource/v0.1.3...resource/v0.1.4) (2025-05-08)


### Features

* Implement InputOnly and OutputOnly field options ([#280](https://github.com/cccteam/ccc/issues/280)) ([4f670c3](https://github.com/cccteam/ccc/commit/4f670c3f3fbe68aa2d87b65a84e02878f3f8a9b8))


### Bug Fixes

* Allow setting immutable fields on Create ([#277](https://github.com/cccteam/ccc/issues/277)) ([f730f7b](https://github.com/cccteam/ccc/commit/f730f7b3d0fbd6c4ecdec075c4eca2809a42c302))

## [0.1.3](https://github.com/cccteam/ccc/compare/resource/v0.1.2...resource/v0.1.3) (2025-05-07)


### Bug Fixes

* Output the correct type name for local types in resourceFileTemplate ([#274](https://github.com/cccteam/ccc/issues/274)) ([c0c44c0](https://github.com/cccteam/ccc/commit/c0c44c036fb946471b9a89ba652b29680cc7d7fb))

## [0.1.2](https://github.com/cccteam/ccc/compare/resource/v0.1.1...resource/v0.1.2) (2025-05-06)


### Bug Fixes

* Correct where clause generation ([#275](https://github.com/cccteam/ccc/issues/275)) ([8902974](https://github.com/cccteam/ccc/commit/890297492a226da5aab99b43f255ad5030d1881f))

## [0.1.1](https://github.com/cccteam/ccc/compare/resource/v0.1.0...resource/v0.1.1) (2025-05-02)


### Features

* Add rpc method config generation ([#270](https://github.com/cccteam/ccc/issues/270)) ([d2f66c8](https://github.com/cccteam/ccc/commit/d2f66c824e3bcf889e808879f41ab7494d4805c8))

## [0.1.0](https://github.com/cccteam/ccc/compare/resource/v0.0.27...resource/v0.1.0) (2025-04-30)


### ⚠ BREAKING CHANGES

* Renamed `StructDecoder.DecodeWithoutPermissions()` -> `StructDecoder.Decode()`

### Features

* Add generation of typescript methods metadata ([#265](https://github.com/cccteam/ccc/issues/265)) ([5b25170](https://github.com/cccteam/ccc/commit/5b25170baeee4387f90f1937617490429fc09f7a))


### Bug Fixes

* Fix bug in StructDecoder permission checking with new RPCDecoder ([f0a1ff9](https://github.com/cccteam/ccc/commit/f0a1ff9b7083fa9a44017e51153c47729e70f430))
* Renamed `StructDecoder.DecodeWithoutPermissions()` -&gt; `StructDecoder.Decode()` ([f0a1ff9](https://github.com/cccteam/ccc/commit/f0a1ff9b7083fa9a44017e51153c47729e70f430))

## [0.0.27](https://github.com/cccteam/ccc/compare/resource/v0.0.26...resource/v0.0.27) (2025-04-24)


### Bug Fixes

* Check that the primary key is a generated UUID (vs just a UUID) ([#262](https://github.com/cccteam/ccc/issues/262)) ([78308f1](https://github.com/cccteam/ccc/commit/78308f1486ecc70ad404d2ee9cd720a4b5738b0f))

## [0.0.26](https://github.com/cccteam/ccc/compare/resource/v0.0.25...resource/v0.0.26) (2025-04-22)


### Features

* Support singular primary keys with names other than 'Id' ([#259](https://github.com/cccteam/ccc/issues/259)) ([733ebb0](https://github.com/cccteam/ccc/commit/733ebb02a25c4b24b109a9745163ec624178cdec))


### Bug Fixes

* add google's civil.date type to typescript overrides ([#257](https://github.com/cccteam/ccc/issues/257)) ([f4ee8f4](https://github.com/cccteam/ccc/commit/f4ee8f44d6bd18d9ed771acf80eb4c9e4f68ceac))
* run go mod tidy ([#260](https://github.com/cccteam/ccc/issues/260)) ([0381744](https://github.com/cccteam/ccc/commit/038174498e26525defc01a3ebada433c72b7f802))
* update resource & app handler templates to import google's civil package instead of ccc's ([#255](https://github.com/cccteam/ccc/issues/255)) ([fb54aef](https://github.com/cccteam/ccc/commit/fb54aefb0c3c87e5c5c2482e10d59ec626c9359f))

## [0.0.25](https://github.com/cccteam/ccc/compare/resource/v0.0.24...resource/v0.0.25) (2025-04-16)


### Features

* Do not label resource field as required when default defined in the DB ([#254](https://github.com/cccteam/ccc/issues/254)) ([8f11c65](https://github.com/cccteam/ccc/commit/8f11c6523b7fba6122f293b44734742245e08913))

## [0.0.24](https://github.com/cccteam/ccc/compare/resource/v0.0.23...resource/v0.0.24) (2025-04-11)


### Features

* update typescript template ([95dcc52](https://github.com/cccteam/ccc/commit/95dcc5242870ed956cfc9141a587ca591da8fcb4))

## [0.0.23](https://github.com/cccteam/ccc/compare/resource/v0.0.22...resource/v0.0.23) (2025-04-08)


### Code Refactoring

* typescript namespacing ([#248](https://github.com/cccteam/ccc/issues/248)) ([8187146](https://github.com/cccteam/ccc/commit/81871463b5b7a2ae4e0b244e119472ba73d79b5c))

## [0.0.22](https://github.com/cccteam/ccc/compare/resource/v0.0.21...resource/v0.0.22) (2025-04-05)


### Bug Fixes

* Fix auto commit bug ([#245](https://github.com/cccteam/ccc/issues/245)) ([459c358](https://github.com/cccteam/ccc/commit/459c358f41e4a9d3b625e5beb06a0e33c0a2cb37))


### Code Refactoring

* Refactor Add Column methods into a separate type ([#246](https://github.com/cccteam/ccc/issues/246)) ([632c1e3](https://github.com/cccteam/ccc/commit/632c1e3e0e3e0ee64a4de8e70cc043a3dfb6b16a))

## [0.0.21](https://github.com/cccteam/ccc/compare/resource/v0.0.20...resource/v0.0.21) (2025-04-04)


### Features

* Implement Commit Buffer ([#243](https://github.com/cccteam/ccc/issues/243)) ([f9e26fd](https://github.com/cccteam/ccc/commit/f9e26fdf93aad2e882f757411b82fecd85a4df4f))

## [0.0.20](https://github.com/cccteam/ccc/compare/resource/v0.0.19...resource/v0.0.20) (2025-04-03)


### Bug Fixes

* correct resource tag assignment in templates ([#241](https://github.com/cccteam/ccc/issues/241)) ([7a610e2](https://github.com/cccteam/ccc/commit/7a610e2518eff63d8647bd345db0c1ff8bc95686))

## [0.0.19](https://github.com/cccteam/ccc/compare/resource/v0.0.18...resource/v0.0.19) (2025-03-31)


### Features

* generate query clause ([#239](https://github.com/cccteam/ccc/issues/239)) ([0813f26](https://github.com/cccteam/ccc/commit/0813f2628fdd6177a8050be88b799f36feebe988))
* query builder ([#235](https://github.com/cccteam/ccc/issues/235)) ([884fc64](https://github.com/cccteam/ccc/commit/884fc64caf22f8279dbf2bf1c7d4d903363a0015))

## [0.0.18](https://github.com/cccteam/ccc/compare/resource/v0.0.17...resource/v0.0.18) (2025-03-28)


### Features

* Support for iter.Seq2 ([#236](https://github.com/cccteam/ccc/issues/236)) ([25c8d90](https://github.com/cccteam/ccc/commit/25c8d9051fca233c6d92733edc886316b4effdfe))

## [0.0.17](https://github.com/cccteam/ccc/compare/resource/v0.0.16...resource/v0.0.17) (2025-03-20)


### Features

* Stateful resources phase 1 - Move permission evaluation to QuerySet ([#230](https://github.com/cccteam/ccc/issues/230)) ([d418330](https://github.com/cccteam/ccc/commit/d418330f6f9be9f728958fe3a6c48fa0220ab860))


### Code Refactoring

* separate parser package ([#232](https://github.com/cccteam/ccc/issues/232)) ([6d856f1](https://github.com/cccteam/ccc/commit/6d856f147cff43951c15e30be4a774704b904f84))

## [0.0.16](https://github.com/cccteam/ccc/compare/resource/v0.0.15...resource/v0.0.16) (2025-03-18)


### Features

* use parsed index tags when generating handlers for views ([#228](https://github.com/cccteam/ccc/issues/228)) ([dca43fd](https://github.com/cccteam/ccc/commit/dca43fd2cf35a5eb7c9afcdc0132bca04c8272c2))


### Bug Fixes

* Support multi field filters ([#227](https://github.com/cccteam/ccc/issues/227)) ([04b9cf6](https://github.com/cccteam/ccc/commit/04b9cf6677b45c6ac0c159be3a9af72db456bb51))

## [0.0.15](https://github.com/cccteam/ccc/compare/resource/v0.0.14...resource/v0.0.15) (2025-03-07)


### Features

* RPC endpoint generation ([#223](https://github.com/cccteam/ccc/issues/223)) ([3c6b527](https://github.com/cccteam/ccc/commit/3c6b5278ff765617999038fc868ea855196b0c4f))


### Code Upgrade

* Upgrade to use omitzero from go 1.24 ([#218](https://github.com/cccteam/ccc/issues/218)) ([244851a](https://github.com/cccteam/ccc/commit/244851aa50b36b42179e2f5606a05fedfc34c431))

## [0.0.14](https://github.com/cccteam/ccc/compare/resource/v0.0.13...resource/v0.0.14) (2025-02-22)


### Features

* generalized the search functionality to allow filtering of any kind ([#197](https://github.com/cccteam/ccc/issues/197)) ([0b59a5e](https://github.com/cccteam/ccc/commit/0b59a5e088ce87783f1964b0c0ec939697f6a725))


### Bug Fixes

* Add missing fix ([#217](https://github.com/cccteam/ccc/issues/217)) ([e06f64a](https://github.com/cccteam/ccc/commit/e06f64ac1af402f993a99e23075c469c680392cb))


### Code Refactoring

* split resource and typescript generators ([#214](https://github.com/cccteam/ccc/issues/214)) ([85d281b](https://github.com/cccteam/ccc/commit/85d281b3b5632f2b603b78e3a416982ce41d413e))

## [0.0.13](https://github.com/cccteam/ccc/compare/resource/v0.0.12...resource/v0.0.13) (2025-02-19)


### Features

* Added columns query param to filter struct fields ([#188](https://github.com/cccteam/ccc/issues/188)) ([b31ef18](https://github.com/cccteam/ccc/commit/b31ef18188e329a154a4e04e1145b8a4c32778ed))
* Added generation for consolidated handler for many resources ([#203](https://github.com/cccteam/ccc/issues/203)) ([83376d1](https://github.com/cccteam/ccc/commit/83376d1b1614ac01e706b8c4c152bcfc1debab5d))
* Added generation for routes and router tests for plugin into existing backend structure ([#195](https://github.com/cccteam/ccc/issues/195)) ([b9cf171](https://github.com/cccteam/ccc/commit/b9cf1717f48875108fbf4afc1837b579b7a7d0a9))
* consolidate-parsing ([#196](https://github.com/cccteam/ccc/issues/196)) ([54a5779](https://github.com/cccteam/ccc/commit/54a57792324ff128f6624d0606c31b1d6743f0f0))
* make resource generation independent of typescript generation ([#211](https://github.com/cccteam/ccc/issues/211)) ([268fe41](https://github.com/cccteam/ccc/commit/268fe4164496cce2cc8fd48b363d2298ef63372e))
* move pkg info and directory change into generator ([#208](https://github.com/cccteam/ccc/issues/208)) ([48fd62a](https://github.com/cccteam/ccc/commit/48fd62a4d4288e0f7c9408bd8881e1f1f8fda70b))
* text search support ([#169](https://github.com/cccteam/ccc/issues/169)) ([5c2ab80](https://github.com/cccteam/ccc/commit/5c2ab8037ba978169f5db0439d74a859d441670c))


### Bug Fixes

* Bake imports into handler template ([#207](https://github.com/cccteam/ccc/issues/207)) ([6e46537](https://github.com/cccteam/ccc/commit/6e46537f273d0d809f1ddcd393afec74d1055f16))

## [0.0.12](https://github.com/cccteam/ccc/compare/resource/v0.0.11...resource/v0.0.12) (2025-02-11)


### Features

* generate enumerated resource fields in typescript metadata ([#186](https://github.com/cccteam/ccc/issues/186)) ([d8097d9](https://github.com/cccteam/ccc/commit/d8097d90a212a50bf17fafd065e2b6a188215742))
* primary key and ordinal position fields in typescript metadata ([#192](https://github.com/cccteam/ccc/issues/192)) ([f3dd430](https://github.com/cccteam/ccc/commit/f3dd430ad0cee7b18fc5660bd031344e165d2646))


### Bug Fixes

* Add options to resource.Operations() to better define path requirements ([#193](https://github.com/cccteam/ccc/issues/193)) ([f02b1bf](https://github.com/cccteam/ccc/commit/f02b1bf6eced75f7226af23285576d919df70667))
* Changed generated suffix to prefix for all generated files ([#187](https://github.com/cccteam/ccc/issues/187)) ([71f06d6](https://github.com/cccteam/ccc/commit/71f06d6b90b98122dbf6bee2098db9837d012184))
* Fix bugs around querying PrimaryKeys ([#191](https://github.com/cccteam/ccc/issues/191)) ([74f203a](https://github.com/cccteam/ccc/commit/74f203ad957d8fa7f85846696a194198890bd7c8))

## [0.0.11](https://github.com/cccteam/ccc/compare/resource/v0.0.10...resource/v0.0.11) (2025-02-05)


### Features

* Added index tags to generated handlers ([#185](https://github.com/cccteam/ccc/issues/185)) ([a00f0d8](https://github.com/cccteam/ccc/commit/a00f0d8474a5ce257ee071d3c541fe055389014b))
* Added Link type for virtual resources ([#174](https://github.com/cccteam/ccc/issues/174)) ([90a3043](https://github.com/cccteam/ccc/commit/90a3043894686c0257092508121c8bfa16c185c8))


### Code Refactoring

* Parse resource file & AST one time ([#177](https://github.com/cccteam/ccc/issues/177)) ([cfec4cb](https://github.com/cccteam/ccc/commit/cfec4cb7d13fdda7c6de9ad98f6f608d3dc744a1))


### Code Upgrade

* ccc and sub repos GO version to `1.23.6` and all dependencies except CCC authored packages ([#178](https://github.com/cccteam/ccc/issues/178)) ([117a49d](https://github.com/cccteam/ccc/commit/117a49d3740b461d1b295047cdeaf85b4cacb53f))

## [0.0.10](https://github.com/cccteam/ccc/compare/resource/v0.0.9...resource/v0.0.10) (2025-02-04)


### Features

* typescript generation augmented ([#175](https://github.com/cccteam/ccc/issues/175)) ([d2f1ccd](https://github.com/cccteam/ccc/commit/d2f1ccd27a92d8f3e503b27c8dbb3179dbcbfb7d))
* Virtual resource generation and resource interface formatting ([#172](https://github.com/cccteam/ccc/issues/172)) ([a3e6747](https://github.com/cccteam/ccc/commit/a3e6747886a67f5bafe2f4540fc67a860bb50f1b))

## [0.0.9](https://github.com/cccteam/ccc/compare/resource/v0.0.8...resource/v0.0.9) (2025-01-29)


### Bug Fixes

* Fixed compound table and pluralization issues ([#168](https://github.com/cccteam/ccc/issues/168)) ([7091a1c](https://github.com/cccteam/ccc/commit/7091a1c97aab69238776d04677b846e2e0ebf670))

## [0.0.8](https://github.com/cccteam/ccc/compare/resource/v0.0.7...resource/v0.0.8) (2025-01-15)


### Bug Fixes

* Remove Key from the Set method name. ([#166](https://github.com/cccteam/ccc/issues/166)) ([af8ce9e](https://github.com/cccteam/ccc/commit/af8ce9e15b825136cbb19ad9efdac835902256df))

## [0.0.7](https://github.com/cccteam/ccc/compare/resource/v0.0.6...resource/v0.0.7) (2025-01-15)


### Bug Fixes

* Use NullJSON type for ChangeSet [#164](https://github.com/cccteam/ccc/issues/164) ([8f1da9b](https://github.com/cccteam/ccc/commit/8f1da9ba0be87ecb535d76f5b68453344a8250be))

## [0.0.6](https://github.com/cccteam/ccc/compare/resource/v0.0.5...resource/v0.0.6) (2025-01-15)


### Features

* Added resource generation code to new generation package ([#161](https://github.com/cccteam/ccc/issues/161)) ([2505d96](https://github.com/cccteam/ccc/commit/2505d96dfe43157574a5055d3f609c6aa9586b72))

## [0.0.5](https://github.com/cccteam/ccc/compare/resource/v0.0.4...resource/v0.0.5) (2025-01-02)


### Bug Fixes

* Allow duplicate registration of permission and resource ([#158](https://github.com/cccteam/ccc/issues/158)) ([04fad82](https://github.com/cccteam/ccc/commit/04fad825c160b10d5e8de1789d168f12faec4c72))

## [0.0.4](https://github.com/cccteam/ccc/compare/resource/v0.0.3...resource/v0.0.4) (2024-12-18)


### Bug Fixes

* Fix use before initialization bug ([#156](https://github.com/cccteam/ccc/issues/156)) ([e062401](https://github.com/cccteam/ccc/commit/e062401abef7eccd728c82f8f094caf4b35046db))

## [0.0.3](https://github.com/cccteam/ccc/compare/resource/v0.0.2...resource/v0.0.3) (2024-12-18)


### Code Refactoring

* QuerySet and PatchSet ([#154](https://github.com/cccteam/ccc/issues/154)) ([7a30fb8](https://github.com/cccteam/ccc/commit/7a30fb88e79480eac38ef7761187a2b2c9218327))

## [0.0.2](https://github.com/cccteam/ccc/compare/resource/v0.0.1...resource/v0.0.2) (2024-12-05)


### Features

* Implement QuerySet ([#146](https://github.com/cccteam/ccc/issues/146)) ([8e71fe8](https://github.com/cccteam/ccc/commit/8e71fe80d044b2c16089b0e40ddf63734aa2f027))
* Merge queryset, resourceset, patchset, resourcestore into a single resource package ([#146](https://github.com/cccteam/ccc/issues/146)) ([8e71fe8](https://github.com/cccteam/ccc/commit/8e71fe80d044b2c16089b0e40ddf63734aa2f027))

## [0.4.2](https://github.com/cccteam/ccc/compare/resourceset/v0.4.1...resourceset/v0.4.2) (2024-12-04)


### Features

* add immutable permission ([#149](https://github.com/cccteam/ccc/issues/149)) ([560b53f](https://github.com/cccteam/ccc/commit/560b53f4aa0a06b6400e779cd944000550edbdf1))

## [0.4.1](https://github.com/cccteam/ccc/compare/resourceset/v0.4.0...resourceset/v0.4.1) (2024-11-16)


### Features

* Move base resouce permission checking into columnset ([#132](https://github.com/cccteam/ccc/issues/132)) ([f76879d](https://github.com/cccteam/ccc/commit/f76879d09ff489b64e5290f9d55b278cc01d7b5c))

## [0.4.0](https://github.com/cccteam/ccc/compare/resourceset/v0.3.3...resourceset/v0.4.0) (2024-11-09)


### ⚠ BREAKING CHANGES

* Support atomic operations across create update delete ([#120](https://github.com/cccteam/ccc/issues/120))

### Features

* Support atomic operations across create update delete ([#120](https://github.com/cccteam/ccc/issues/120)) ([9f15fce](https://github.com/cccteam/ccc/commit/9f15fce5c8022ca5c25b86dee12be0326212cc75))


### Bug Fixes

* Fix import for unit tests ([#115](https://github.com/cccteam/ccc/issues/115)) ([4f0da34](https://github.com/cccteam/ccc/commit/4f0da34c25bc2346e94c54d5ddbfe74ac068be01))


### Code Upgrade

* Upgrade go dependencies ([#126](https://github.com/cccteam/ccc/issues/126)) ([64192ed](https://github.com/cccteam/ccc/commit/64192ed95dace976dbb9088b167144455047c078))

## [0.3.3](https://github.com/cccteam/ccc/compare/resourceset/v0.3.2...resourceset/v0.3.3) (2024-10-23)


### Features

* New BaseResource() method ([#111](https://github.com/cccteam/ccc/issues/111)) ([694ef45](https://github.com/cccteam/ccc/commit/694ef454390be2cbb8223a53f7fccd8eeb7904ff))

## [0.3.2](https://github.com/cccteam/ccc/compare/resourceset/v0.3.1...resourceset/v0.3.2) (2024-10-21)


### Code Upgrade

* Upgrade go dependencies ([#103](https://github.com/cccteam/ccc/issues/103)) ([b728acd](https://github.com/cccteam/ccc/commit/b728acd493365623066089277dcf2de1c9da64c2))

## [0.3.1](https://github.com/cccteam/ccc/compare/resourceset/v0.3.0...resourceset/v0.3.1) (2024-10-11)


### Bug Fixes

* modify go build tags ([#91](https://github.com/cccteam/ccc/issues/91)) ([ef42102](https://github.com/cccteam/ccc/commit/ef42102c8b6c8e4a00b4fba6baf8699f130996ca))

## [0.3.0](https://github.com/cccteam/ccc/compare/resourceset/v0.2.0...resourceset/v0.3.0) (2024-10-07)


### ⚠ BREAKING CHANGES

* Upgrade to address breaking changes in accesstypes ([#82](https://github.com/cccteam/ccc/issues/82))

### Bug Fixes

* Upgrade to address breaking changes in accesstypes ([#82](https://github.com/cccteam/ccc/issues/82)) ([900acb7](https://github.com/cccteam/ccc/commit/900acb7298ae2507bcbfa57b58ba2597a41549fe))

## [0.2.0](https://github.com/cccteam/ccc/compare/resourceset/v0.1.2...resourceset/v0.2.0) (2024-10-04)


### ⚠ BREAKING CHANGES

* Changed FieldPermissions() method to TagPermissions() ([#73](https://github.com/cccteam/ccc/issues/73))

### Code Refactoring

* Changed FieldPermissions() method to TagPermissions() ([#73](https://github.com/cccteam/ccc/issues/73)) ([b99c6cf](https://github.com/cccteam/ccc/commit/b99c6cfca0fef3661cc00f6f79a7ebcb8d8458b7))

## [0.1.2](https://github.com/cccteam/ccc/compare/resourceset/v0.1.1...resourceset/v0.1.2) (2024-10-04)


### Features

* Switch to tag based resource field naming ([#66](https://github.com/cccteam/ccc/issues/66)) ([a5ddcb2](https://github.com/cccteam/ccc/commit/a5ddcb2527806e25caf06cc37698825c883dd136))

## [0.1.1](https://github.com/cccteam/ccc/compare/resourceset/v0.1.0...resourceset/v0.1.1) (2024-10-01)


### Bug Fixes

* Update go dependencies ([#50](https://github.com/cccteam/ccc/issues/50)) ([b031a0f](https://github.com/cccteam/ccc/commit/b031a0f22b6e8f2f16ca9e34d68169c4d6b64b56))

## [0.1.0](https://github.com/cccteam/ccc/compare/resourceset/v0.0.2...resourceset/v0.1.0) (2024-10-01)


### ⚠ BREAKING CHANGES

* Change ResourceSet.Contains() to ResourceSet.PermissionRequired()
* Change ResourceSet.Fields() to ResourceSet.FieldPermissions()

### Code Refactoring

* Change ResourceSet.Contains() to ResourceSet.PermissionRequired() ([7412641](https://github.com/cccteam/ccc/commit/74126411074a647d2176ccc1ab1f516991946b3d))
* Change ResourceSet.Fields() to ResourceSet.FieldPermissions() ([7412641](https://github.com/cccteam/ccc/commit/74126411074a647d2176ccc1ab1f516991946b3d))
* Refactor to use new types from accesstypes package ([7412641](https://github.com/cccteam/ccc/commit/74126411074a647d2176ccc1ab1f516991946b3d))

## [0.0.2](https://github.com/cccteam/ccc/compare/resourceset-v0.0.1...resourceset/v0.0.2) (2024-09-25)


### Features

* Move package to a new location with independent versioning ([#41](https://github.com/cccteam/ccc/issues/41)) ([0f0e563](https://github.com/cccteam/ccc/commit/0f0e5637c1e71efb95e4bc81ab8995ab44036fe7))
