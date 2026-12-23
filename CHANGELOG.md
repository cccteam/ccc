# Changelog

## [0.4.1](https://github.com/cccteam/ccc/compare/v0.4.0...v0.4.1) (2026-12-23)


### Code Upgrade

* **deps:** Go 1.27.5; net/http GO-2026-7052 fixed ([#1346](https://github.com/cccteam/ccc/issues/1346)) ([a098fba](https://github.com/cccteam/ccc/commit/a098fba999bbe3a9d2389d26234bb1c6e364f8e5))

## [0.4.0](https://github.com/cccteam/ccc/compare/v0.3.7...v0.4.0) (2026-12-08)


### ⚠ BREAKING CHANGES

* **resource:** a roles file names every role in the one grammar (letters and digits starting with a capital letter, the scope never part of the name) and gives every role a description, one or two plain sentences saying what it is for, or the permission engine refuses it at start; each <Name>Roles table gains a Description STRING(MAX) NOT NULL column; UserSeats.Roles returns []access.RoleInfo and MemUserStore.DeclareRoles takes access.RoleInfo; the resource module requires github.com/cccteam/access.

### Features

* an application ships a command program with its release: ShipsProgram on a machine outlet names its main package and platforms, the image build compiles it, the outlet serves it behind its token check, and an installed copy upgrades itself from the outlet through resource/shipped ([#1184](https://github.com/cccteam/ccc/issues/1184)) ([5b89382](https://github.com/cccteam/ccc/commit/5b893827e026be12938639afe369e93a58239cba))
* an application's login page runs the sign-in code step and its users page forgets a person's remembered browsers: the web pins move to @cccteam/resource-angular 0.0.19, with resource 0.0.14 and resource-firestore 0.0.12, and the ledger's v0.5.27 step carries them ([#1200](https://github.com/cccteam/ccc/issues/1200)) ([b0c2309](https://github.com/cccteam/ccc/commit/b0c23090617b10136af36904e3cfc0909dd25f19))
* bedrock org retire takes an application out of the organization, and bedrock destroy takes a final backup first ([#1090](https://github.com/cccteam/ccc/issues/1090)) ([00bc3d0](https://github.com/cccteam/ccc/commit/00bc3d047032211965d029cd47f74f10ae7d016c))
* **bedrock:** a Spanner instance's size follows Spanner's own rule, raised for the databases it holds or for load, and the 200-unit cap is gone ([#1282](https://github.com/cccteam/ccc/issues/1282)) ([1221b7f](https://github.com/cccteam/ccc/commit/1221b7f5729457ad230f7f08dfcc2df99dc5bd87))
* **bedrock:** a vanity domain is declared by the domain (vanityDomains a map), delegated to the network project as before or kept at the customer's DNS provider (dns customer), for which 2-net renders no zone and bedrock domain check verifies the records the customer adds, an A record per hostname on the domain and the certificate's authorization CNAME, printed paste-ready, and the refusal of an occupied apex names both ways out ([#1302](https://github.com/cccteam/ccc/issues/1302)) ([9e7af76](https://github.com/cccteam/ccc/commit/9e7af76df962761508f45bfbe094f3700bea4892))
* **bedrock:** a vanity domain's zone takes the records the person declares for it (vanity_extra_records in 2-net's terraform.tfvars, keyed by the domain), so a domain delegated whole publishes its null SPF, its DMARC policy, a verification record and a CAA record; a mail-exchanger record is refused, since a zone here carries no customer's mail ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** a zones organization ("kind": "zones" in placement.json) holds DNS zones alone in 0-bootstrap and 1-dns, one zone per domain a customer delegates once and one NS record set per application name handed onward to the hosting organization that serves it, with the placement's validation, bedrock domain check reading the zones and the labels, and bedrock org destroy taking the zones out of the state ([#1284](https://github.com/cccteam/ccc/issues/1284)) ([bf91de3](https://github.com/cccteam/ccc/commit/bf91de3c9412f8a8ddea9c45411771f83f39d364))
* **bedrock:** an application is placed in a prefix of the promotion order (tst; tst and stg; every environment), registered and rendered there alone, and bedrock org place moves it later ([#1283](https://github.com/cccteam/ccc/issues/1283)) ([0c735e9](https://github.com/cccteam/ccc/commit/0c735e9ca1fa70ff59b2395ae78f63e4fd99ebef))
* **bedrock:** an organization's identities hold their roles on its folder and its custom roles and tag keys live in its projects, nothing of a hosting organization's at the organization node; one break-glass account per Google Cloud organization runs the root organization's bootstrap and keeps Folder Admin on each organization's folder ([#1291](https://github.com/cccteam/ccc/issues/1291)) ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** every environment protects its data stores from a destroy, and a release retires a secret or a file store one release before removing it ([#1160](https://github.com/cccteam/ccc/issues/1160)) ([87f9b8e](https://github.com/cccteam/ccc/commit/87f9b8e42eb98f8cd6fb21998eb40981b9e1f011))
* **bedrock:** the administered tenants and Workspaces of a directory registration are placement variables ([3d45773](https://github.com/cccteam/ccc/commit/3d45773884f4d35a42db39312c7a451bf5fc9086))
* **bedrock:** the operations workflow's `release` action runs the application's release trigger again on the default branch's head from GitHub, for the release a merged release pull request is owed when the platform ended the push's build before release-please ran; `bedrock release` dispatches it, and the operations identity acts as the release identity in the first environment ([#1235](https://github.com/cccteam/ccc/issues/1235)) ([1586c38](https://github.com/cccteam/ccc/commit/1586c38597c7788a3be2ebea2734cd18790066ac))
* **bedrock:** the organization's own domain is a domain like any other in a root organization's placement and a vanity domain like any other in a hosting organization's, the live domain check deciding whether it is delegated whole or by a label; a root zone carries the records the placement declares for its domain (records: a verification record, a mail policy, a CAA record, at the apex or under it), which the plan names and the apply writes beside the owners' tokens ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the pipeline builds every revision from the release's own stack, and a rollback applies no stack ([#1160](https://github.com/cccteam/ccc/issues/1160)) ([87f9b8e](https://github.com/cccteam/ccc/commit/87f9b8e42eb98f8cd6fb21998eb40981b9e1f011))
* **bedrock:** the placement's persona block names the persona provider; the stack sets the issuer and derives the client id and the callback in the first environment and its pull requests; the pipeline registers each deployment with the provider after traffic and removes a torn-down or closed pull request's (deploy persona register, deploy persona remove) ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **bedrock:** the root organization creates each hosting organization by pull request, as a creating identity, from a record bedrock org create writes: the seed by API, the first applies of the new organization's 0-bootstrap and 1-org, its boot and org identities' Billing Account User, its repository pushed with the rendered foundation (the infrastructure App bypassing the branch ruleset), the identity's withdrawal and a hand-off pull request; bedrock org destroy takes 1-org's tags out of the state before the destroy ([#1291](https://github.com/cccteam/ccc/issues/1291)) ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the root organization is made by one command, bedrock org bootstrap, as the break-glass account, and kept true by API by its two Cloud Build triggers, with no terraform: the folder, the root project and state bucket, the Bot Account's token secret, the three GitHub Apps from bedrock's manifests with their keys pinned, the Cloud Build installation, the zones and NS record sets, the repository and its ruleset, and the creating identity's grants; the Bot Account's token rotates like a key through the alias current every connection names (secret add, org secrets check and secret pin take github-token); org preflight checks the bootstrap's three roles; "machine account" is "GitHub Bot Account" ([#1291](https://github.com/cccteam/ccc/issues/1291)) ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the root organization makes and keeps the spend budgets, one on the whole billing account from the placement's monthlyBudget (which bedrock org bootstrap asks for) and one per hosting organization on its folder from its record, makes the dataset the billing export lands in and reports an export that has not landed or has stopped, and the hand step of setting a budget goes ([#1302](https://github.com/cccteam/ccc/issues/1302)) ([9e7af76](https://github.com/cccteam/ccc/commit/9e7af76df962761508f45bfbe094f3700bea4892))
* **bedrock:** the root organization's apply verifies the applier and the creating identity as its domains' owners in Google's webmaster verification, by their tokens as TXT records at each domain's apex in the zones it keeps, with nobody made an owner by hand; the applier makes every root zone, the bootstrap included; and a domain Google gates whose zone does not exist yet waits for the applier's token where the domain's DNS is served today, which the apply reports ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the three GitHub Apps' keys live in the root organization's root project for every organization, every reader names each secret's alias current, a hosting organization reaches in through one policy-administration role, and bedrock org secrets check proves a key with GitHub before it is pinned ([#1291](https://github.com/cccteam/ccc/issues/1291)) ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* every answer of an outlet names the server's release in X-Api-Version, so a browser application can show it ([#1091](https://github.com/cccteam/ccc/issues/1091)) ([b633f73](https://github.com/cccteam/ccc/commit/b633f73da4faeddc6e558aa32f7652b2d3825924))
* every application shows its release under the login card and in the footer of every page ([#1095](https://github.com/cccteam/ccc/issues/1095)) ([c28b999](https://github.com/cccteam/ccc/commit/c28b999463f1bbcc7be66ba44f565110f4844158))
* **impulse:** a ledger step pins the web library beside the Go modules, impulse upgrade rewrites every web root's pins with the step and runs bun install there, and the web-pins check holds them to the step the application stands at ([#1130](https://github.com/cccteam/ccc/issues/1130)) ([02a5abe](https://github.com/cccteam/ccc/commit/02a5abe006ce63f161e9c0035489f9f3b3b35e8e))
* **impulse:** a new application seeds a Material theme of its own (`theme.scss` with `mat.theme` from its palette and the library's theme sheet) in place of the prebuilt stylesheet, so a change of palette reaches every surface, and Lodestar's roots move onto one keeping their palettes ([#1248](https://github.com/cccteam/ccc/issues/1248)) ([692d49f](https://github.com/cccteam/ccc/commit/692d49f4e8dd1d0df2af1f893e6c55c432b3a48f))
* **impulse:** a person picks the application's look from a hard-coded list, light or dark and one of the palettes the application offers, and the choice holds on that browser: every console offers Blue and Workspace through the library's palettes mixin and names them to provideTheme, the portals offer light and dark alone, the dashboard's Appearance card composes the library's theme picker, and the applications' own stylesheets read the Material tokens so dark follows; an existing application adopts by hand (theme.scss, provideTheme, the card); no code change is needed otherwise ([#1249](https://github.com/cccteam/ccc/issues/1249)) ([dd4a37a](https://github.com/cccteam/ccc/commit/dd4a37a0bff8b12945df8e62e46af6509689991d))
* **impulse:** add auth, add method and check refuse a role-synchronizing method beside any other method on an auth, naming an auth of its own or the application authority as the ways out ([#1153](https://github.com/cccteam/ccc/issues/1153)) ([46a8b34](https://github.com/cccteam/ccc/commit/46a8b3472ec69ebafb0f467916caa9c922050f49))
* **impulse:** CI lints each rendered skeleton with the application's own golangci-lint configuration under both tag sets, so a skeleton line an application's lint rejects fails in ccc ([#1157](https://github.com/cccteam/ccc/issues/1157)) ([35a3da1](https://github.com/cccteam/ccc/commit/35a3da10e74fd07c054cfd653b2e8d9cbde495b6))
* **impulse:** every generated auth requires the sign-in code unless a remembered browser or an administered directory stands in for it, a directory method declares the organizations the deployment administers (_ADMINISTERED_TENANTS, _ADMINISTERED_WORKSPACES), the session migration creates the sign-in codes and trusted devices tables, and the pins move to session v0.13.14 ([3d45773](https://github.com/cccteam/ccc/commit/3d45773884f4d35a42db39312c7a451bf5fc9086))
* **impulse:** every skeleton header carries the Feature flags link, shown to anyone holding List on FeatureFlags and opening the web library's dialog, and the 0.6.14 step's feature-flags-link recipe writes it into an existing application's headers ([#1259](https://github.com/cccteam/ccc/issues/1259)) ([7bf5ae6](https://github.com/cccteam/ccc/commit/7bf5ae6f8807e6c80998d989a4886d4b2ab00714))
* **impulse:** impulse add method persona writes the persona method, its cast and the cast's seeding; the persona-cast check holds the cast to its shape and its roles to the role file; the persona package carries the cast contract and the provider's registration client ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **impulse:** impulse check holds each auth's login page to its outlet's mount path, so a refused or waiting sign-in never returns to a page nothing serves ([#1134](https://github.com/cccteam/ccc/issues/1134)) ([9f84e67](https://github.com/cccteam/ccc/commit/9f84e67473fb485aee866ac08a7e4ebe20e5fb04))
* **impulse:** impulse check runs gofmt over the application's own Go files, test files included, and --fix formats them ([#1145](https://github.com/cccteam/ccc/issues/1145)) ([ebb6124](https://github.com/cccteam/ccc/commit/ebb612401817dff0a60e8103fea575e96655bacc))
* **impulse:** machine outlets carry an auth's tokens: Tokens is read and checked, add outlet takes --tokens &lt;auth&gt;, the auth package template carries the device and token handlers, tables and outlet registrations, the session-tables check requires an issuing auth's token tables, and the outlets skeleton's machines outlet drops its configured key ([#1139](https://github.com/cccteam/ccc/issues/1139)) ([491ca8b](https://github.com/cccteam/ccc/commit/491ca8be7f6a8a67effe1c7bcc6c6a8a06c10d49))
* **impulse:** the administrator-roles check holds every user surface the application builds to resource.WithAdministratorRoles, so the last-owner rule is wired ([#1169](https://github.com/cccteam/ccc/issues/1169)) ([a205c8d](https://github.com/cccteam/ccc/commit/a205c8d2a96399cc2aa62a5601d24c8bf59f0db6))
* **impulse:** the auth packages set the directory admission, add tenancy wires the default seat and the creator's roles, and the skeleton candidates carry the Sign-in page's seat picker ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))
* **impulse:** the directory-admission check holds an application whose tenant record declares directories to the default seat column, the directory admission on each auth whose roles the application assigns, and the grant to set the seat ([#1169](https://github.com/cccteam/ccc/issues/1169)) ([a205c8d](https://github.com/cccteam/ccc/commit/a205c8d2a96399cc2aa62a5601d24c8bf59f0db6))
* **impulse:** the handoff brief tells the agent that anything the running release uses is retired in one release and removed in the next ([#1160](https://github.com/cccteam/ccc/issues/1160)) ([87f9b8e](https://github.com/cccteam/ccc/commit/87f9b8e42eb98f8cd6fb21998eb40981b9e1f011))
* **impulse:** the ledger's v0.5.24 step raises the v0.5.23 step's hand wiring as an obligation the upgrade's agent wires ([#1169](https://github.com/cccteam/ccc/issues/1169)) ([a205c8d](https://github.com/cccteam/ccc/commit/a205c8d2a96399cc2aa62a5601d24c8bf59f0db6))
* **impulse:** the login card's release line sits to the right with room above it; an existing application makes the same change to the `.release` rule of each login stylesheet ([bb37145](https://github.com/cccteam/ccc/commit/bb3714570eb4c8f21095bb43fb062e861ede116d))
* **impulse:** the login-held check holds every login page rendering the library's login component to the shape that holds its card back while the component's arrival reads are in flight, with a page reading the signal its own way passing and a browser application rendering the component nowhere noted ([926eb23](https://github.com/cccteam/ccc/commit/926eb23193887c8624276cfbfa34bfb167590d3b))
* **impulse:** the outlets candidate's machine outlet is named devices ([a068ae2](https://github.com/cccteam/ccc/commit/a068ae22f5f0c8abd8124505d89adac7009dc0c3))
* **impulse:** the sign-in steps a generated server asks the login page for are named in one list, held to the policy the generator writes, and the repository's CI refuses a web pin whose login page does not declare every one of them, so a release never pairs a server with a page that cannot render what it asks ([#1214](https://github.com/cccteam/ccc/issues/1214)) ([530c9f3](https://github.com/cccteam/ccc/commit/530c9f3e869db9fa5686fd5b4619ee20e19a8bf9))
* **impulse:** the skeletons name roles for their job (Administrator, TenantAdministrator, MachineOperator) and describe every role, the roles resources serve each role's description, and impulse check gains roles-file, which reads every role file the way the permission engine does ([#1198](https://github.com/cccteam/ccc/issues/1198)) ([c949146](https://github.com/cccteam/ccc/commit/c9491467fa98fb76abc8974a1b5fd8533f30b2bd))
* **impulse:** the skeletons' and Lodestar's login pages hold their card back while the login component's arrival reads are in flight, so a page renders whole once it knows what to render, and the development sign-in note leaves the pages for the README ([#1150](https://github.com/cccteam/ccc/issues/1150)) ([3d150b8](https://github.com/cccteam/ccc/commit/3d150b82949753b255d7a57153afd7d3f4bb0194))
* **impulse:** the v0.5.21 ledger step raises the login pages' shape as the walk's obligation, so an application that passed the v0.5.19 step with its pages untouched has them wired by the agent ([926eb23](https://github.com/cccteam/ccc/commit/926eb23193887c8624276cfbfa34bfb167590d3b))
* invitations, email addresses and sign-up from mailed links across resource, Lodestar, impulse and bedrock ([#1082](https://github.com/cccteam/ccc/issues/1082)) ([c841798](https://github.com/cccteam/ccc/commit/c841798d7c1f40aacea46dccf25f7a3fc1c2754d))
* **resource:** a machine outlet declares the auth that issues its bearer tokens, Tokens(importPath), and the generated router carries the token check, the device flow's endpoints and the token routes; the hand-written &lt;Outlet&gt;Auth middleware and APIKey() retire ([#1139](https://github.com/cccteam/ccc/issues/1139)) ([491ca8b](https://github.com/cccteam/ccc/commit/491ca8be7f6a8a67effe1c7bcc6c6a8a06c10d49))
* **resource:** a registration that synchronizes roles stands alone on its auth: the generator and the users surface's declaration refuse a syncing method beside another, and rolesSynced is the auth's fact, no longer resolved from an identity link's connection ([#1153](https://github.com/cccteam/ccc/issues/1153)) ([46a8b34](https://github.com/cccteam/ccc/commit/46a8b3472ec69ebafb0f467916caa9c922050f49))
* **resource:** a tenant directory row carries a default seat ([@directory](https://github.com/directory)DefaultSeat): a stranger from a declared directory is created seated with it or refused by invitation only, before the registration's account rule ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))
* **resource:** a tenant's creator is seated as its first administrator by the create path under every creation shape, and the self-unseat refusal becomes the last-owner rule ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))
* **resource:** a virtual or computed resource's changes reach its live pages: the generator reads the tables off the embedded query with the lexer or takes [@changed](https://github.com/changed)By, which replaces the reading, records them beside the resource as each package's LiveDerivations, and the fan-out publishes the [@rows](https://github.com/rows)Of root under the same keys and any other table's change as one resource document; the metadata says live for such a resource, so its pages are live by default ([#1271](https://github.com/cccteam/ccc/issues/1271)) ([3c96c2e](https://github.com/cccteam/ccc/commit/3c96c2e336163e0983e712df785b53349f22de14))
* **resource:** every role carries a description and the user-management surface serves it: the roles rows and the generated client gain description, the seat store lists each role with what it is for, and the generator detects an enumeration table by its Id and Description columns together ([#1198](https://github.com/cccteam/ccc/issues/1198)) ([c949146](https://github.com/cccteam/ccc/commit/c9491467fa98fb76abc8974a1b5fd8533f30b2bd))
* **resource:** every session carries a second factor: the generated router serves the sign-in code routes, the user surface resets a person's remembered browsers (Reset&lt;…&gt;UserFactors), and Lodestar demonstrates the code, the attested directory and the remembered browser ([3d45773](https://github.com/cccteam/ccc/commit/3d45773884f4d35a42db39312c7a451bf5fc9086))
* **resource:** Lodestar offers the person's choice of look on both apps, with a third palette, and declares the demonstration webapp.theme-choice ([#1249](https://github.com/cccteam/ccc/issues/1249)) ([dd4a37a](https://github.com/cccteam/ccc/commit/dd4a37a0bff8b12945df8e62e46af6509689991d))
* **resource:** the generated client's Create and Patch properties of a nullable column take null, which clears the column ([#1163](https://github.com/cccteam/ccc/issues/1163)) ([82eefdb](https://github.com/cccteam/ccc/commit/82eefdbb765d4e20a15e19dfd6ef66a1fa6fd484))
* **resource:** the generated metadata says whether a resource's changes are published (`live`: true on a table-backed resource, false on a virtual or computed resource), so a list or record page on a table is live by default in the browser library from resource-angular 0.0.33 and `live: false` opts a page out; Lodestar's Ships page drops its flag ([#1265](https://github.com/cccteam/ccc/issues/1265)) ([517cf4b](https://github.com/cccteam/ccc/commit/517cf4b2cd51c636f076fd7940ba42e36b7f34c5))
* **resource:** the generator declares a persona method (PersonaMethod) that the served router mounts and the methods route offers only where the auth registers it, and Lodestar demonstrates the persona sign-in of the test environments on the console's crew auth, with its cast seeded at start ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* signing out is a route: the sign-out page ends the session, and the login page ends none on arrival ([#1099](https://github.com/cccteam/ccc/issues/1099)) ([a0e29b7](https://github.com/cccteam/ccc/commit/a0e29b75391d881a5cef4d61f42dbcc14eee0856))
* the console carries the token page and the device approval page: the descriptor names the machine outlets a console's auth issues for, and the auth names its device page ([#1146](https://github.com/cccteam/ccc/issues/1146)) ([7a3162c](https://github.com/cccteam/ccc/commit/7a3162cbdf749bc9aaa86e312e8b0192dc1f5fb0))
* the consoles' dashboard carries the signed-in person's email address, confirmed through a mailed link ([#1088](https://github.com/cccteam/ccc/issues/1088)) ([9e9bdca](https://github.com/cccteam/ccc/commit/9e9bdcabf8b2cb27db0e93899c3518b15cd32da5))
* the skeletons and Lodestar declare the address the auths' mail is from, so a no-reply alias of the mailbox account is the sender ([#1110](https://github.com/cccteam/ccc/issues/1110)) ([641e2fc](https://github.com/cccteam/ccc/commit/641e2fc2cf1eee22daa20c3485c426a3da900254))
* the stack carries an optional From address for the auths' mail, so a no-reply alias of the mailbox account is the sender ([#1109](https://github.com/cccteam/ccc/issues/1109)) ([4c7ad78](https://github.com/cccteam/ccc/commit/4c7ad78ada3142c3725603ec6468a08eb260fbac))
* the web pins move to @cccteam/resource 0.0.16, @cccteam/resource-angular 0.0.23 and @cccteam/resource-firestore 0.0.14, and the skeletons' and Lodestar's session pin to v0.13.15: the login page forwards a deep link straight to the only redirect sign-in method and stops on a direct visit, a refusal, a pending step or a second method; after a refusal the same redirect button asks the provider for its account chooser, and a direct visit offers "Use a different account" under each redirect button; the ledger's v0.6.5 step records the move, and no code change is needed ([#1221](https://github.com/cccteam/ccc/issues/1221)) ([fd00fc6](https://github.com/cccteam/ccc/commit/fd00fc672ed9ee52addd8955760fd41dfa4c72fe))


### Bug Fixes

* a declared shipped program's main package may carry its own tagged settings, which bedrock's derivation leaves out of the application's configuration, and impulse refuses any environment read outside the config package except inside such a package ([#1195](https://github.com/cccteam/ccc/issues/1195)) ([f2ac8e0](https://github.com/cccteam/ccc/commit/f2ac8e029cd1c8cf1587a02679fff1ff8bbc5492))
* a ledger step may move the impulse tool pin alone, so a change made by hand rides a step of its own ([#1100](https://github.com/cccteam/ccc/issues/1100)) ([fdcd718](https://github.com/cccteam/ccc/commit/fdcd718a076fb6cef657a0cfc6b20b9add44c43c))
* a retired application's plan passes in the other environments, and the retire's journal line claims no final backup of an earlier destroy ([#1097](https://github.com/cccteam/ccc/issues/1097)) ([5a3f66a](https://github.com/cccteam/ccc/commit/5a3f66a42ec1aa421228614f9933f1f62e23271a))
* bedrock's Cloud Build client sends a read or a token mint again after a 502, 503 or 504, as the GitHub client does ([#1074](https://github.com/cccteam/ccc/issues/1074)) ([9c340ef](https://github.com/cccteam/ccc/commit/9c340ef49a988ca2d4d6e6c68242370c1266e9be))
* **bedrock:** a Microsoft registration's tenant shape is read from the slot function impulse add method writes and from nowhere else, a registration built any other way is refused with its file and line, and the stack README's hand step names the supported account type from the code instead of saying it could not read it ([#1213](https://github.com/cccteam/ccc/issues/1213)) ([c6ace93](https://github.com/cccteam/ccc/commit/c6ace93fbeab7fff86f6325988c6a5207db6e469))
* **bedrock:** a project Google holds after its deletion does not count as standing, so a destroy run again finds it gone instead of failing on a project that is not active ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** a pull-request build registers its persona deployment from its own stack's outputs, so a pull request that introduces or changes the method registers before any release carries it to the environment's triggers ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **bedrock:** a pull-request stack with two regions applies: the revision templates output groups the services by name, since a pull request's service carries one name in every region, instead of failing on the duplicate key ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **bedrock:** a release whose only change to the environment's stack is an output value (a setting the stack passes through to the revision templates or the substitutions) applies the stack instead of answering that it matches the code, the plan lists the changed outputs, and the applied line counts them ([#1219](https://github.com/cccteam/ccc/issues/1219)) ([7dfa50b](https://github.com/cccteam/ccc/commit/7dfa50bf5d88eb743677f58e183b900b7579ada7))
* **bedrock:** bedrock org destroy destroys 2-net inside the network project kept for its registrations, so the project holds the registrations and nothing else, its epilogue names the two ways out (a transfer after sixty days, or giving the domain up), and bedrock org check reports where each registration points and whether a zone answers for it ([#1302](https://github.com/cccteam/ccc/issues/1302)) ([9e7af76](https://github.com/cccteam/ccc/commit/9e7af76df962761508f45bfbe094f3700bea4892))
* **bedrock:** bedrock org destroy takes the spend budget it made off the billing account, the root organization's on the whole account and a hosting organization's on its folder, so no budget outlives what it watched ([#1306](https://github.com/cccteam/ccc/issues/1306)) ([11a33be](https://github.com/cccteam/ccc/commit/11a33bec97884196255f15b6ed0f6a4b0f9e72da))
* **bedrock:** restore and the other operation commands say when GitHub does not list the operations workflow, and org register prints the apply action in every case, never a trigger to run by hand ([41f03d4](https://github.com/cccteam/ccc/commit/41f03d4cd903a6702c396811509141b5e8a771d6))
* **bedrock:** the check asks a maintenance setting of production only of an application placed there, so an application placed in tst alone is not warned about prd ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the creation sets compute.skipDefaultNetworkCreation on the hosting organization's own folder right after the seed, before its first applies, so no project of the new organization is made with a default network, and the root organization's apply compares it with the baseline ([#1302](https://github.com/cccteam/ccc/issues/1302)) ([9e7af76](https://github.com/cccteam/ccc/commit/9e7af76df962761508f45bfbe094f3700bea4892))
* **bedrock:** the deploy steps retry Cloud Run's and the registry's transient answers (5xx, timeouts) with doubling waits before failing the release, and the image build is run once more when a base image's pull fails transiently ([#1179](https://github.com/cccteam/ccc/issues/1179)) ([bd3ab05](https://github.com/cccteam/ccc/commit/bd3ab059085a8ec70a0208829e2c53be858ebda5))
* **bedrock:** the destroy's note on a tag at the organization node says to look for one and what to do if it is there, since the run cannot tell a key in an environment project, which goes with the project, from one at the node ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the domains sections say a Cloud Domains registration lives and dies with its project, so an organization that will be torn down registers no domain and delegates one registered at the company's registrar ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the memberships on the database and a file store's bucket policy follow the database's and the bucket's ids, so a change to their attributes no longer recreates the grants ([#1160](https://github.com/cccteam/ccc/issues/1160)) ([87f9b8e](https://github.com/cccteam/ccc/commit/87f9b8e42eb98f8cd6fb21998eb40981b9e1f011))
* **bedrock:** the operations workflow lists itself on the push that adds or changes its file, so an operation can start from a repository whose first push did not list it ([41f03d4](https://github.com/cccteam/ccc/commit/41f03d4cd903a6702c396811509141b5e8a771d6))
* **bedrock:** the organization's environment layer grants each deploy identity the right to create its own OpenID Connect tokens, which Cloud Build's metadata server requires before it issues the identity token a persona registration proves itself with ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **bedrock:** the persona registrations are read from the stack as applied rather than the trigger, so the release that adds the method registers its first environment in that release, a pull request torn down before any release removes its registration, and the sweep removes a closed pull request's from the stack it destroys ([#1266](https://github.com/cccteam/ccc/issues/1266)) ([dc95bc6](https://github.com/cccteam/ccc/commit/dc95bc623dd6921cb2acc810d4f68f666c7e5a87))
* **bedrock:** the rendered 2-net layer's three passages on pull-request hostnames say app-pr&lt;N&gt; under the apps domain, served by the wildcard with no entry per pull request, as the code serves them ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the root organization's apply makes the BigQuery Data Transfer Service's agent in the root project and grants it its role ahead of the billing export's console step, so the pricing export's first attempt is not refused in the seconds Google takes to make the agent at the step itself ([#1305](https://github.com/cccteam/ccc/issues/1305)) ([dcf2354](https://github.com/cccteam/ccc/commit/dcf2354a9a845ae00b9ea30a30671829407bc5af))
* **bedrock:** the root organization's commands wire the budgets and BigQuery clients the engine opens and bill a person's calls to the root project but the storage client's (Service Usage Consumer kept for the break-glass account there), the bootstrap run again bills its own calls there too, the leftover report passes over the roles the break-glass account keeps on the root project, and bedrock org destroy deletes the zones ahead of the project so their name servers are free at once ([#1304](https://github.com/cccteam/ccc/issues/1304)) ([099a8ea](https://github.com/cccteam/ccc/commit/099a8ea8b99ab95ff1525ea8981dbb5b3da39f26))
* **bedrock:** the root organization's destroy takes the plan trigger's check out of the repository's ruleset, since the trigger is gone with the project, so the journal line's pull request merges on the review alone until a bootstrap again requires the check ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **bedrock:** the stack declares the administered tenants and Workspaces variables its locals hand to the processes, so a stack with a directory registration plans again on 0.3.23's successor, and the render tests hold every referenced variable to a declaration ([#1197](https://github.com/cccteam/ccc/issues/1197)) ([0774118](https://github.com/cccteam/ccc/commit/07741180122523155d74c535ca95b7acea9bc786))
* **bedrock:** the stack README's hand step for a Microsoft registration names the supported account type the registration's tenant shape needs, and the consent another tenant gives a multi-tenant one ([#1168](https://github.com/cccteam/ccc/issues/1168)) ([0448049](https://github.com/cccteam/ccc/commit/0448049627c8c1190a5195720ca64db16877b633))
* **bedrock:** the triggers' runners hold serviceUsageConsumer on each environment project, so org check in a trigger's run lists the environment projects' API keys instead of noting that it cannot, since each list is billed to the project it reads ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **impulse:** add site and new --site lay in the new site's router package before go mod tidy, so a site is added to an application whose router is generated ([#1136](https://github.com/cccteam/ccc/issues/1136)) ([69cf941](https://github.com/cccteam/ccc/commit/69cf941106683214a99373bc097175db4ae2e554))
* **impulse:** every auth package ends its sign-in rule with the second factor: the second-factor check holds every auth package's New to requireSecondFactor, and impulse upgrade's second-factor recipe (a new ledger step; impulse check --fix writes it too) brings an application upgraded through 0.5.26 to the rule, which it never got and so signed people in on the password alone ([#1231](https://github.com/cccteam/ccc/issues/1231)) ([c582a39](https://github.com/cccteam/ccc/commit/c582a39d35c1cd811eaea14c16de83028df619b4))
* **impulse:** impulse new writes the application's name into the auth packages' Application constant, so the mail an auth sends names the application and not the skeleton's candidate ([#1252](https://github.com/cccteam/ccc/issues/1252)) ([62dbffb](https://github.com/cccteam/ccc/commit/62dbffbe04950e2a3dcd70117cc333f290aab128))
* **impulse:** impulse upgrade --agent commits a step the agent cleared and walks on, instead of stopping for a commit and a second run at every step ([#1143](https://github.com/cccteam/ccc/issues/1143)) ([7e07e39](https://github.com/cccteam/ccc/commit/7e07e39905b085170b38412e94c2278a62abdb99))
* **impulse:** the application reader records a Microsoft registration's tenant shape (one, listed, any, personal) from its configuration ([#1168](https://github.com/cccteam/ccc/issues/1168)) ([0448049](https://github.com/cccteam/ccc/commit/0448049627c8c1190a5195720ca64db16877b633))
* **impulse:** the CI trims the Go build cache before saving it, so a day of builds no longer grows the entry past the runner's disk ([#1174](https://github.com/cccteam/ccc/issues/1174)) ([24924a8](https://github.com/cccteam/ccc/commit/24924a82361e0135649d39f029de04fea1862cae))
* **impulse:** the CI workflow's image job passes the shipped programs to the image build, composed from the ShipsProgram declarations, so the image compiles them instead of a placeholder named ci ([#1191](https://github.com/cccteam/ccc/issues/1191)) ([e495bd2](https://github.com/cccteam/ccc/commit/e495bd2e7824765d68de51f2efc3061fa368ea00))
* **impulse:** the rendered CI's lint jobs restore the build leg's Go caches, so a dependency change no longer runs golangci-lint cold past its timeout ([#1206](https://github.com/cccteam/ccc/issues/1206)) ([e9f0317](https://github.com/cccteam/ccc/commit/e9f031773ee6faf0da4b67985dce78455bd5e6e3))
* **impulse:** the scan reads a Microsoft registration's tenant shape from the slot function impulse add method writes, every shape included, and the personal-only slot is written through a slot function as well, so bedrock's hand step names the supported account type from the code again ([#1212](https://github.com/cccteam/ccc/issues/1212)) ([e8d1fae](https://github.com/cccteam/ccc/commit/e8d1fae15835e700945db04367c72e1355783c70))
* **impulse:** the second-factor recipe and impulse check --fix name what the rule leaves to the author: the application's tests that sign in with a password now meet the code step, which they complete as the skeleton's integration tests do; and auths-wired holds the trusted-device cookie apart between auths as it does the session and XSRF cookies ([#1233](https://github.com/cccteam/ccc/issues/1233)) ([3b49845](https://github.com/cccteam/ccc/commit/3b49845add43b87dd17629adcf6577ed7dbd1344))
* **impulse:** the skeleton's lint allows cloud.google.com/go/civil, which a resource with a date field imports; depguard refused the import in an application's own resource before ([#1237](https://github.com/cccteam/ccc/issues/1237)) ([16f3161](https://github.com/cccteam/ccc/commit/16f316101d05f4828116c7c52e1a6fc8e0d4b002))
* **impulse:** the skeleton's mail sender stands in with the log while the mailbox's app password is not yet pinned, so a first environment runs and its migrations seed before the operator adds the secret's version ([2bf24dd](https://github.com/cccteam/ccc/commit/2bf24dddeb324c944a6561efac0db0c9abbcb59a))
* **impulse:** the skeleton's pins move to resource v0.16.6 and the browser libraries 0.0.20 / 0.0.31 / 0.0.19, which carry search over resources, and the v0.6.14 ledger step names them ([#1263](https://github.com/cccteam/ccc/issues/1263)) ([bf23c47](https://github.com/cccteam/ccc/commit/bf23c4788cf95e6aceb337411d58d732981d7f17))
* **impulse:** the skeleton's pins move to resource v0.16.7 and to resource-angular 0.0.34, resource 0.0.22 and resource-firestore 0.0.21, whose login page returns the browser to a server page named by returnUrl, and the v0.6.15 ledger step names them ([#1270](https://github.com/cccteam/ccc/issues/1270)) ([31207e7](https://github.com/cccteam/ccc/commit/31207e765694d0d0b72232984ed4d15ff14b1eef))
* **impulse:** the skeleton's web pins move to resource-angular 0.0.35, resource 0.0.23 and resource-firestore 0.0.22, whose live session echoes the application's named XSRF cookie on the page-leave unsubscribe, and the v0.6.17 ledger step names them ([#1275](https://github.com/cccteam/ccc/issues/1275)) ([7c68303](https://github.com/cccteam/ccc/commit/7c68303cdf1e753e9d91965cff4427c9b9758b57))
* **impulse:** the skeleton's web pins move to resource-angular 0.0.37, whose idle warning is one notice that any activity ends and nothing has to be clicked to stay signed in, and the v0.6.19 ledger step names it ([#1289](https://github.com/cccteam/ccc/issues/1289)) ([ce4520c](https://github.com/cccteam/ccc/commit/ce4520c0314c60a8510194fa2dc4497e78ce54d7))
* **impulse:** the v0.5.12 ledger step pins session v0.13.8 and the web library 0.0.16/0.0.12, whose login page keeps an invitation through a refused sign-in and offers only the buttons that could admit the invitee ([#1127](https://github.com/cccteam/ccc/issues/1127)) ([8fc9946](https://github.com/cccteam/ccc/commit/8fc99468b21726307a306602007671521cd9efdb))
* **impulse:** the v0.5.13 ledger step pins session v0.13.9, whose directory sign-in resolves to the user holding its confirmed address instead of provisioning a second user ([#1130](https://github.com/cccteam/ccc/issues/1130)) ([02a5abe](https://github.com/cccteam/ccc/commit/02a5abe006ce63f161e9c0035489f9f3b3b35e8e))
* **resource:** a create answers its new keys under ids, not iDs ([#1127](https://github.com/cccteam/ccc/issues/1127)) ([8fc9946](https://github.com/cccteam/ccc/commit/8fc99468b21726307a306602007671521cd9efdb))
* the application identity may revoke a browser's live identity on sign-out: the stack grants it Firebase Authentication Admin ([#1106](https://github.com/cccteam/ccc/issues/1106)) ([84dc01f](https://github.com/cccteam/ccc/commit/84dc01f0447cbb0f69d66917698d350b2b2412f7))
* the dashboard's email card says in plain words what the address is for and when it counts as confirmed ([#1103](https://github.com/cccteam/ccc/issues/1103)) ([b4c966f](https://github.com/cccteam/ccc/commit/b4c966fcb965d3a99e5699f8be3734ec2e539aef))
* the deployer's plan comment separates the environments with a blank line and sets the unpinned-secret notice as its own paragraph ([#1114](https://github.com/cccteam/ccc/issues/1114)) ([3a8ae2e](https://github.com/cccteam/ccc/commit/3a8ae2e9deed9b0c74ab158ced160a0a34b30c76))
* the Google hand steps say the Cloud Identity API must be enabled in the project that owns the OAuth client ([#1121](https://github.com/cccteam/ccc/issues/1121)) ([2596921](https://github.com/cccteam/ccc/commit/2596921c7f86b5a2ea6d0dfffe07e24891c6445d))
* the Google method declaration impulse writes chains SyncsRoles whenever its method file syncs roles from the directory ([#1122](https://github.com/cccteam/ccc/issues/1122)) ([6276e4a](https://github.com/cccteam/ccc/commit/6276e4a32c05e525b916cfcae616d4553dbbb7ad))
* the login page fits the browser window, its padding counting inside the full-height minimum ([#1116](https://github.com/cccteam/ccc/issues/1116)) ([38d3e35](https://github.com/cccteam/ccc/commit/38d3e35a8e795d465f0959710b7f8bc061b87d53))
* the login pages keep the session when an invitation or address-confirmation link is followed ([#1089](https://github.com/cccteam/ccc/issues/1089)) ([79d2a81](https://github.com/cccteam/ccc/commit/79d2a812e6a20ba99d11f4b47fb4f099f1c38d85))
* the outlets-flavor skeleton's device authorization test reads the RFC's snake_case answer as a map, so an application's lint passes ([#1152](https://github.com/cccteam/ccc/issues/1152)) ([8995de4](https://github.com/cccteam/ccc/commit/8995de4247e2fa49b9804b94242768f0cf930347))
* the skeleton's pins move to resource v0.16.10 and the browser libraries that read a date in a filter as a person writes it (@cccteam/resource 0.0.24, @cccteam/resource-angular 0.0.36, @cccteam/resource-firestore 0.0.23), Lodestar's web pins follow, and the v0.6.18 ledger step names them ([#1286](https://github.com/cccteam/ccc/issues/1286)) ([77d0426](https://github.com/cccteam/ccc/commit/77d0426f577c3f68c07324afecaa34a37386a6b6))
* the skeleton's pins move to resource v0.16.8, and the v0.6.16 ledger step names it ([#1274](https://github.com/cccteam/ccc/issues/1274)) ([cb0463f](https://github.com/cccteam/ccc/commit/cb0463f9b8e359fbed9ae357f818521f69349db9))
* the skeletons and Lodestar move to @cccteam/resource 0.0.9, resource-angular 0.0.10 and resource-firestore 0.0.7 ([#1085](https://github.com/cccteam/ccc/issues/1085)) ([3ad3a52](https://github.com/cccteam/ccc/commit/3ad3a5288fa50be9ea58c2d55241c4b564e64331))
* the upgrade walk reads the tool pin for its position, so a ledger step that moves no framework pin is walked ([#1072](https://github.com/cccteam/ccc/issues/1072)) ([d99f9b3](https://github.com/cccteam/ccc/commit/d99f9b354ff9ddeb02b472c3262e094cb86c61a5))
* the v0.6.0 step's brief carries the seats under renamed roles to the new names, since the deploy's role check only warns of a seat naming a role nothing defines ([#1207](https://github.com/cccteam/ccc/issues/1207)) ([5b618b2](https://github.com/cccteam/ccc/commit/5b618b2b579edc4cb8c63df05fdd739ab770781a))
* the v0.6.0 step's brief names description in the roles resources' List and Read grants, which the surface serves only when the grant names it ([#1208](https://github.com/cccteam/ccc/issues/1208)) ([b58f46d](https://github.com/cccteam/ccc/commit/b58f46d531cacd7249e02d83ec4991da20957ffc))


### Dependencies

* **bedrock:** bedrock pins impulse v0.6.13, the release of the persona method and cast it reads, in place of the pushed commit ([#1257](https://github.com/cccteam/ccc/issues/1257)) ([03f8d93](https://github.com/cccteam/ccc/commit/03f8d935a19d1aabd303fe756c6eee480837ac70))
* **impulse:** the skeleton's pins and Lodestar move to @cccteam/resource-angular 0.0.28, the release whose theme sheet hands the library's frame to the application's theme, in the 0.6.11 step ([#1248](https://github.com/cccteam/ccc/issues/1248)) ([692d49f](https://github.com/cccteam/ccc/commit/692d49f4e8dd1d0df2af1f893e6c55c432b3a48f))
* **impulse:** the skeleton's pins and Lodestar move to session v0.13.18 and to @cccteam/resource 0.0.18, @cccteam/resource-angular 0.0.26 and @cccteam/resource-firestore 0.0.16, in the 0.6.9 step: an invitation is accepted through a directory only as the invited address, and the login card's invitation screen offers every way that can accept it for that address and none that cannot ([#1237](https://github.com/cccteam/ccc/issues/1237)) ([16f3161](https://github.com/cccteam/ccc/commit/16f316101d05f4828116c7c52e1a6fc8e0d4b002))
* **impulse:** the skeleton's pins and Lodestar move to session v0.13.19 and the web library's address rule on every path, in the 0.6.10 step ([#1239](https://github.com/cccteam/ccc/issues/1239)) ([88a091a](https://github.com/cccteam/ccc/commit/88a091ab5c1b4c45c07d342aedecbee673c5d9d2))
* **impulse:** the skeleton's pins and Lodestar move to the web library's in-memory live identity, in the 0.6.11 step ([#1244](https://github.com/cccteam/ccc/issues/1244)) ([bc8c8e3](https://github.com/cccteam/ccc/commit/bc8c8e38efc10a2216808295ff8ee2cbbc4cf025))
* **impulse:** the skeleton's pins move to resource v0.15.16, which carries ShipsProgram and resource/shipped and whose maintenance page says it will automatically reload when the application becomes available ([#1188](https://github.com/cccteam/ccc/issues/1188)) ([4fc769c](https://github.com/cccteam/ccc/commit/4fc769c0702d1a551085b0445fd89a27abf64d89))
* **impulse:** the skeleton's pins move to resource v0.15.17, which carries the second factor's routes and methods, and the ledger holds one step for the 0.5.26 release ([#1196](https://github.com/cccteam/ccc/issues/1196)) ([b095ec5](https://github.com/cccteam/ccc/commit/b095ec58231d3464bf3ce61b0acf985e8903eec5))
* **impulse:** the skeleton's pins move to resource v0.16.5 and session v0.13.20, which the persona sign-in method is written against, with the modules resource v0.16.5 raises, in one ledger step for the 0.6.13 release ([#1256](https://github.com/cccteam/ccc/issues/1256)) ([f4f071d](https://github.com/cccteam/ccc/commit/f4f071dec5feff54ac6b5bc4baec80ce60199de9))
* **impulse:** the skeleton's pins move to session v0.13.17, whose trusted device cookie holds one token per user, and to session v0.13.16's front-channel logout fix, resource v0.16.2 and the web library's 0.0.17, 0.0.25 and 0.0.15, in one ledger step for the 0.6.6 release ([#1229](https://github.com/cccteam/ccc/issues/1229)) ([76c6181](https://github.com/cccteam/ccc/commit/76c61810a19ded7ba967a1d0077510db7632b70b))


### Code Upgrade

* **deps:** bedrock on Go 1.27.4; the Go image moves to go1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1323](https://github.com/cccteam/ccc/issues/1323)) ([77c6149](https://github.com/cccteam/ccc/commit/77c6149a51cdaa9e6d051eba84bfe8757fb8b844))
* **deps:** bump go-jose to v4.1.6 and chi to v5.5.0 ([#1308](https://github.com/cccteam/ccc/issues/1308)) ([12f792d](https://github.com/cccteam/ccc/commit/12f792d350ce22962052cbdd312de703cc79b023))
* **deps:** Go 1.27.4 for net/http GO-2026-6859 ([#1296](https://github.com/cccteam/ccc/issues/1296)) ([#1312](https://github.com/cccteam/ccc/issues/1312)) ([1c0d719](https://github.com/cccteam/ccc/commit/1c0d719828abd3623927b2adb8f15eacefecaa84))

## [0.3.7](https://github.com/cccteam/ccc/compare/v0.3.6...v0.3.7) (2026-10-22)


### Code Upgrade

* **deps:** Go 1.27.3; the Go image moves to go1.27.3, so built images carry crypto/x509 GO-2026-6809's fix ([#1059](https://github.com/cccteam/ccc/issues/1059)) ([24d17c1](https://github.com/cccteam/ccc/commit/24d17c14405fd51e065a2ee7af018b637ed58ec4))

## [0.3.6](https://github.com/cccteam/ccc/compare/v0.3.5...v0.3.6) (2026-10-21)


### Code Upgrade

* **deps:** Go 1.26.10; crypto/x509 GO-2026-6809 fixed ([#1018](https://github.com/cccteam/ccc/issues/1018)) ([25dc507](https://github.com/cccteam/ccc/commit/25dc507e6226ed8d39fd49960a87ec04d8a04f5a))
* **deps:** the root, middleware and resource modules take dependabot's three dependency groups in one change ([#975](https://github.com/cccteam/ccc/issues/975)) ([bbecfa2](https://github.com/cccteam/ccc/commit/bbecfa25ec8141797c85dcabc6def7e7e722547c))

## [0.3.5](https://github.com/cccteam/ccc/compare/v0.3.4...v0.3.5) (2026-10-09)


### Features

* the release pins check refuses a release that pins a sibling at a pseudo-version; the ledger marks a pending step ([#902](https://github.com/cccteam/ccc/issues/902)) ([c43278d](https://github.com/cccteam/ccc/commit/c43278d0c7eb4308a76d1c9c6a3c420bba75e25d))


### Code Upgrade

* **deps:** Bump go.opentelemetry.io/otel/sdk ([#875](https://github.com/cccteam/ccc/issues/875)) ([d3c18cf](https://github.com/cccteam/ccc/commit/d3c18cfcc0cdf39cfb9b0755476f58592faa1267))
* Go 1.26.9 and x/net v0.60.0 in every module; net/http GO-2026-6612, GO-2026-6613 and GO-2026-6617 fixed ([#879](https://github.com/cccteam/ccc/issues/879)) ([4107fbb](https://github.com/cccteam/ccc/commit/4107fbb68a33305d109a6a8fec23e67986acf046))

## [0.3.4](https://github.com/cccteam/ccc/compare/v0.3.3...v0.3.4) (2026-10-07)


### Code Upgrade

* **deps:** every module's Go dependencies move to their latest releases in one change, in place of dependabot's four open pull requests, with the cccteam pins kept at their releases and tracer's semconv import moved to the version the OpenTelemetry SDK's default resource is built on, which its own check requires, while the Google Cloud trace exporter and propagator stay at their current versions, since their later versions carry a deprecation notice that is a change of design for another day ([#837](https://github.com/cccteam/ccc/issues/837)) ([8eda1cf](https://github.com/cccteam/ccc/commit/8eda1cfe6b1b01887ecc826d6bfcb6aece5a011c))

## [0.3.3](https://github.com/cccteam/ccc/compare/v0.3.2...v0.3.3) (2026-08-19)


### Bug Fixes

* **deps:** bump remaining modules to Go 1.26.6 ([#805](https://github.com/cccteam/ccc/issues/805)) ([fea1ceb](https://github.com/cccteam/ccc/commit/fea1ceb389c21acc6df1e6db71956879402ebc25))


### Code Upgrade

* **deps:** Bump the go-dependencies group with 3 updates ([#792](https://github.com/cccteam/ccc/issues/792)) ([fe2671e](https://github.com/cccteam/ccc/commit/fe2671e06f39e3f6130d6a5c97acbed2396905c1))

## [0.3.2](https://github.com/cccteam/ccc/compare/v0.3.1...v0.3.2) (2026-07-30)


### Features

* Add permission-enforcement regression suites and starport demo app (781) ([8e205d8](https://github.com/cccteam/ccc/commit/8e205d82deb174aa5ceaf5bcf7c66dc61cf45238))


### Bug Fixes

* Redesign pluralize to eliminate data race in concurrent generation ([#765](https://github.com/cccteam/ccc/issues/765)) ([85aba56](https://github.com/cccteam/ccc/commit/85aba562cf96a4de55afd6701671fe2819e50b3b))


### Code Upgrade

* **deps:** Bump the github-actions group across 1 directory with 3 updates ([#772](https://github.com/cccteam/ccc/issues/772)) ([690c9c1](https://github.com/cccteam/ccc/commit/690c9c14014299f0bc7f9bed343b574c70fe4e86))

## [0.3.1](https://github.com/cccteam/ccc/compare/v0.3.0...v0.3.1) (2026-07-09)


### Dependencies

* Fix all go vulns ([#738](https://github.com/cccteam/ccc/issues/738)) ([ec6c058](https://github.com/cccteam/ccc/commit/ec6c058631faaa3f3c9f8ed093f6fab7d9be0168))


### Code Upgrade

* dependencies ([#726](https://github.com/cccteam/ccc/issues/726)) ([9342cdd](https://github.com/cccteam/ccc/commit/9342cdde848c6319adb250c2082f4387cd476d69))
* **deps:** Bump go.opentelemetry.io/otel/sdk ([#731](https://github.com/cccteam/ccc/issues/731)) ([851f005](https://github.com/cccteam/ccc/commit/851f0058906a18dbf462c88019778a828ca888c3))
* **deps:** Bump googleapis/release-please-action ([#704](https://github.com/cccteam/ccc/issues/704)) ([f6a3c97](https://github.com/cccteam/ccc/commit/f6a3c9782ee4a23c04cafa8382cbb5701080f6e1))
* **deps:** Bump the github-actions group across 1 directory with 3 updates ([#749](https://github.com/cccteam/ccc/issues/749)) ([b99b087](https://github.com/cccteam/ccc/commit/b99b0873939dfc0b09d2afa05e3c0082907f9b39))
* **deps:** Bump the github-actions group across 1 directory with 4 updates ([#720](https://github.com/cccteam/ccc/issues/720)) ([42123e4](https://github.com/cccteam/ccc/commit/42123e4f05f076a23873ae6844b4998e81203d20))
* **deps:** Bump the github-actions group with 3 updates ([#686](https://github.com/cccteam/ccc/issues/686)) ([338ef60](https://github.com/cccteam/ccc/commit/338ef60c796c0182ab6f64540a62f0dfa3db8c40))
* **deps:** Bump the go-dependencies group across 1 directory with 3 updates ([#697](https://github.com/cccteam/ccc/issues/697)) ([70bb3e7](https://github.com/cccteam/ccc/commit/70bb3e79ffafa59e8dd2a18ea1113e419dbdf3d6))

## [0.3.0](https://github.com/cccteam/ccc/compare/v0.2.24...v0.3.0) (2026-03-26)


### ⚠ BREAKING CHANGES

* Change return type for NewGoogleCloudTracerProvider() to hide otel package ([#649](https://github.com/cccteam/ccc/issues/649))

### Features

* Implement middleware to validate requests coming from Google Services ([#680](https://github.com/cccteam/ccc/issues/680)) ([6b97bb2](https://github.com/cccteam/ccc/commit/6b97bb26dd010310fdbe97a287ec314423c30a9d))


### Bug Fixes

* address active Trivy incident ([#676](https://github.com/cccteam/ccc/issues/676)) ([6672ec0](https://github.com/cccteam/ccc/commit/6672ec08c8dcfc4494406a5c26e18ab0dd432aba))


### Code Refactoring

* Change return type for NewGoogleCloudTracerProvider() to hide otel package ([#649](https://github.com/cccteam/ccc/issues/649)) ([56c6839](https://github.com/cccteam/ccc/commit/56c68397fd4913c15188c84609fbeceed4416d04))
* Implement build tags to switch exporter between dev and prod ([#649](https://github.com/cccteam/ccc/issues/649)) ([56c6839](https://github.com/cccteam/ccc/commit/56c68397fd4913c15188c84609fbeceed4416d04))


### Code Upgrade

* **deps:** Bump the github-actions group across 1 directory with 4 updates ([#678](https://github.com/cccteam/ccc/issues/678)) ([fe4b773](https://github.com/cccteam/ccc/commit/fe4b7734f65982f77af88355cd64b713a6f311f3))
* **deps:** Bump the github-actions group with 3 updates ([#656](https://github.com/cccteam/ccc/issues/656)) ([f7eb02a](https://github.com/cccteam/ccc/commit/f7eb02a2b09f619e4663111e824b36ea05601911))
* **deps:** Bump the github-actions group with 3 updates ([#660](https://github.com/cccteam/ccc/issues/660)) ([73750c2](https://github.com/cccteam/ccc/commit/73750c28a423e4901a5c5fefd39cad42b7060299))
* **deps:** Bump the go-dependencies group with 3 updates ([#662](https://github.com/cccteam/ccc/issues/662)) ([5aa7be7](https://github.com/cccteam/ccc/commit/5aa7be7fb56cccda558e75fa210df87839b4d496))
* Upgrade dependencies ([#649](https://github.com/cccteam/ccc/issues/649)) ([56c6839](https://github.com/cccteam/ccc/commit/56c68397fd4913c15188c84609fbeceed4416d04))
* Upgrade/remove ptr for new ([#663](https://github.com/cccteam/ccc/issues/663)) ([7dfd20c](https://github.com/cccteam/ccc/commit/7dfd20cd5ba0ecd8fe320b005f5f042c014037bc))

## [0.2.24](https://github.com/cccteam/ccc/compare/v0.2.23...v0.2.24) (2026-02-10)


### Bug Fixes

* Add missing unit test for `traceResource()` ([#631](https://github.com/cccteam/ccc/issues/631)) ([d2d0616](https://github.com/cccteam/ccc/commit/d2d0616e1c467ef61bb7aa9bd3ac99c6e27f8e29))
* Fix Deprecation comment for `tracer.Start()` ([#631](https://github.com/cccteam/ccc/issues/631)) ([d2d0616](https://github.com/cccteam/ccc/commit/d2d0616e1c467ef61bb7aa9bd3ac99c6e27f8e29))


### Code Upgrade

* **deps:** Bump the go-dependencies group with 3 updates ([#631](https://github.com/cccteam/ccc/issues/631)) ([d2d0616](https://github.com/cccteam/ccc/commit/d2d0616e1c467ef61bb7aa9bd3ac99c6e27f8e29))

## [0.2.23](https://github.com/cccteam/ccc/compare/v0.2.22...v0.2.23) (2026-02-10)


### Code Upgrade

* go 1.25.6 =&gt; go 1.25.7 ([#633](https://github.com/cccteam/ccc/issues/633)) ([27ea695](https://github.com/cccteam/ccc/commit/27ea695642760b8dbccfe4ef47529f4200fefe66))

## [0.2.22](https://github.com/cccteam/ccc/compare/v0.2.21...v0.2.22) (2026-01-30)


### Features

* New tracer package for OpenTelemetry tracing ([#617](https://github.com/cccteam/ccc/issues/617)) ([8a3f027](https://github.com/cccteam/ccc/commit/8a3f027fcf537d2d9a37d63c86f86aebb00b16cb))


### Code Upgrade

* **deps:** Bump the github-actions group with 3 updates ([#603](https://github.com/cccteam/ccc/issues/603)) ([1ea1c89](https://github.com/cccteam/ccc/commit/1ea1c8967495ee5768a91848f7f0c775c9ce8ffe))
* **deps:** Bump the github-actions group with 3 updates ([#616](https://github.com/cccteam/ccc/issues/616)) ([d41f5e6](https://github.com/cccteam/ccc/commit/d41f5e678f92068b40e988077fa78ea2061023ea))
* Update go version (to 1.25.6) and deps ([#622](https://github.com/cccteam/ccc/issues/622)) ([b921e92](https://github.com/cccteam/ccc/commit/b921e929a22c03f6cd8beae197d4d6d9ae7f37d6))

## [0.2.21](https://github.com/cccteam/ccc/compare/v0.2.20...v0.2.21) (2025-12-11)


### Code Upgrade

* **deps:** Bump the go-dependencies group with 3 updates ([#584](https://github.com/cccteam/ccc/issues/584)) ([e29f780](https://github.com/cccteam/ccc/commit/e29f780b979678fd648c8964ea4c7c9e31af05ff))

## [0.2.20](https://github.com/cccteam/ccc/compare/v0.2.19...v0.2.20) (2025-12-08)


### Code Upgrade

* go =&gt; 1.25.5 and dependencies ([#570](https://github.com/cccteam/ccc/issues/570)) ([8476082](https://github.com/cccteam/ccc/commit/8476082d73d3844d454962f9850aec543bff1922))

## [0.2.19](https://github.com/cccteam/ccc/compare/v0.2.18...v0.2.19) (2025-12-08)


### Code Upgrade

* **deps:** Bump the github-actions group with 3 updates ([#567](https://github.com/cccteam/ccc/issues/567)) ([60c02c2](https://github.com/cccteam/ccc/commit/60c02c2175faaf73ac90d181c22954deb48db2e0))

## [0.2.18](https://github.com/cccteam/ccc/compare/v0.2.17...v0.2.18) (2025-12-01)


### Features

* Rename workspace to show which repo the workspace is in ([#560](https://github.com/cccteam/ccc/issues/560)) ([084065d](https://github.com/cccteam/ccc/commit/084065d25c0fbad4a84e890a9aff3650b8a9e57f))

## [0.2.17](https://github.com/cccteam/ccc/compare/v0.2.16...v0.2.17) (2025-11-26)


### Code Upgrade

* CI/CD Workflows ([#551](https://github.com/cccteam/ccc/issues/551)) ([919d233](https://github.com/cccteam/ccc/commit/919d23389933a8b6f9f57f4e53b04e2e3aa420d9))
* **deps:** Bump the github-actions group with 3 updates ([#538](https://github.com/cccteam/ccc/issues/538)) ([0b2da84](https://github.com/cccteam/ccc/commit/0b2da84a9099c857641ed131f80368347a167564))

## [0.2.16](https://github.com/cccteam/ccc/compare/v0.2.15...v0.2.16) (2025-11-21)


### Features

* key hashing for secure storage ([#523](https://github.com/cccteam/ccc/issues/523)) ([663d639](https://github.com/cccteam/ccc/commit/663d6394f790a41be7a0ebef4ae056a2d4b4eac0))
* UpdatePatch.Apply() and UpdatePatch.Buffer() will noop for empty patches ([#530](https://github.com/cccteam/ccc/issues/530)) ([0b58c07](https://github.com/cccteam/ccc/commit/0b58c07bde4fa81a9afce47546dcbd09bb9a2db5))


### Bug Fixes

* Force panic if iterators from BatchIter2 are not used properly ([#543](https://github.com/cccteam/ccc/issues/543)) ([2002d7a](https://github.com/cccteam/ccc/commit/2002d7a81044303840874c980561995db0d0c613))

## [0.2.15](https://github.com/cccteam/ccc/compare/v0.2.14...v0.2.15) (2025-11-11)


### Features

* Implement a StartTrace() function to resolve package and function name. ([#519](https://github.com/cccteam/ccc/issues/519)) ([eb9a318](https://github.com/cccteam/ccc/commit/eb9a3184ffa5f63fbe07af9b4b46e7cef682ac7c))

## [0.2.14](https://github.com/cccteam/ccc/compare/v0.2.13...v0.2.14) (2025-10-31)


### Features

* Implement BatchIter2(), an iterator to break a larger iterator stream into batches ([#504](https://github.com/cccteam/ccc/issues/504)) ([c2f37c4](https://github.com/cccteam/ccc/commit/c2f37c4b352fc3f8653630fded9b5a3b2415a530))
* Implement NextIter(), which will generate a iter.Seq2 from any thing that implements NextIterator ([#506](https://github.com/cccteam/ccc/issues/506)) ([8136761](https://github.com/cccteam/ccc/commit/81367617912967ff45f546bd1a364c4ed3ed537a))
* Implement ReadIter(), which will generate a iter.Seq2 from any thing that implements ReadIterator ([#506](https://github.com/cccteam/ccc/issues/506)) ([8136761](https://github.com/cccteam/ccc/commit/81367617912967ff45f546bd1a364c4ed3ed537a))
* include new cache package in release-please config ([#420](https://github.com/cccteam/ccc/issues/420)) ([0c37a55](https://github.com/cccteam/ccc/commit/0c37a55811d88d8e87120417145f070c7ff24ed6))
* Setup code workspace file to handle linting mono-repo ([#441](https://github.com/cccteam/ccc/issues/441)) ([13d81e6](https://github.com/cccteam/ccc/commit/13d81e6ce7dedf538c8e2dff5cbf030d1ef626d1))


### Bug Fixes

* update cache release please version ([#422](https://github.com/cccteam/ccc/issues/422)) ([ba4467e](https://github.com/cccteam/ccc/commit/ba4467e75dee6396a216c1f48867c4d60864da45))


### Code Refactoring

* Move Release Please from Bot to GitHub Action ([be3979c](https://github.com/cccteam/ccc/commit/be3979cd374b7aa60ba77cf3eecd2acb89549775))


### Code Cleanup

* Fix linter issues ([#449](https://github.com/cccteam/ccc/issues/449)) ([cdbf85a](https://github.com/cccteam/ccc/commit/cdbf85ac3a7695f18d1d76939e23e274309561b6))
* Remove Placeholders and re-consolidate imports ([#486](https://github.com/cccteam/ccc/issues/486)) ([7dd0142](https://github.com/cccteam/ccc/commit/7dd01426aa5ed7104a5f28dabce22293c0f73328))

## [0.2.13](https://github.com/cccteam/ccc/compare/v0.2.12...v0.2.13) (2025-07-21)


### Bug Fixes

* Properly handle nil pointer values in NullEnum.DecodeSpanner() ([#375](https://github.com/cccteam/ccc/issues/375)) ([c1a5e41](https://github.com/cccteam/ccc/commit/c1a5e41e4bf81374837508b03352870b6bbde1ec))

## [0.2.12](https://github.com/cccteam/ccc/compare/v0.2.11...v0.2.12) (2025-07-16)


### Features

* Add a NullEnum type ([#363](https://github.com/cccteam/ccc/issues/363)) ([d037dc2](https://github.com/cccteam/ccc/commit/d037dc28dc976fb1cacaa54a7cbaf844f6c0962c))

## [0.2.11](https://github.com/cccteam/ccc/compare/v0.2.10...v0.2.11) (2025-06-18)


### Code Upgrade

* Update Go version to 1.24.4 to address GO-2025-3750 ([#336](https://github.com/cccteam/ccc/issues/336)) ([62ed5d4](https://github.com/cccteam/ccc/commit/62ed5d4bc52c75565f99ba0fe6b0a5d2b657ca78))

## [0.2.10](https://github.com/cccteam/ccc/compare/v0.2.9...v0.2.10) (2025-06-02)


### Code Upgrade

* ccc and sub repos GO version to `1.23.6` and all dependencies except CCC authored packages ([#178](https://github.com/cccteam/ccc/issues/178)) ([117a49d](https://github.com/cccteam/ccc/commit/117a49d3740b461d1b295047cdeaf85b4cacb53f))
* **deps:** Bump github.com/google/go-cmp in the go-dependencies group ([#221](https://github.com/cccteam/ccc/issues/221)) ([2dbbff6](https://github.com/cccteam/ccc/commit/2dbbff605ff8575402bf5992e128edb7f597a17e))

## [0.2.9](https://github.com/cccteam/ccc/compare/v0.2.8...v0.2.9) (2024-10-21)


### Features

* Add `NewDuration()` and `NewDurationFromString()` constructors ([#104](https://github.com/cccteam/ccc/issues/104)) ([6caff80](https://github.com/cccteam/ccc/commit/6caff805e9540d2b72ef40e4c9a15621e96f1f90))
* Implement `NullDuration` type ([#104](https://github.com/cccteam/ccc/issues/104)) ([6caff80](https://github.com/cccteam/ccc/commit/6caff805e9540d2b72ef40e4c9a15621e96f1f90))

## [0.2.8](https://github.com/cccteam/ccc/compare/v0.2.7...v0.2.8) (2024-10-02)


### Features

* Add new Duration type which supports JSON and Spanner marshaling ([#57](https://github.com/cccteam/ccc/issues/57)) ([1d2db06](https://github.com/cccteam/ccc/commit/1d2db06b145d9ac011c4e45a79620d335f982fe6))

## [0.2.7](https://github.com/cccteam/ccc/compare/v0.2.6...v0.2.7) (2024-09-25)


### Bug Fixes

* Exclude sub-package changes from base package ([#38](https://github.com/cccteam/ccc/issues/38)) ([a9132d1](https://github.com/cccteam/ccc/commit/a9132d17f1ddfb94cb5a3504835d8ee628aff235))

## [0.2.6](https://github.com/cccteam/ccc/compare/v0.2.5...v0.2.6) (2024-09-25)


### Features

* Add license ([#29](https://github.com/cccteam/ccc/issues/29)) ([b33d9be](https://github.com/cccteam/ccc/commit/b33d9be39ed471bf2b8cb6cace9f65fbc432c812))


### Bug Fixes

* Fix release-please config ([#32](https://github.com/cccteam/ccc/issues/32)) ([141cb33](https://github.com/cccteam/ccc/commit/141cb33d307e4190063ffe99ead84bdd0ca0298f))

## [0.2.5](https://github.com/cccteam/ccc/compare/v0.2.4...v0.2.5) (2024-09-24)


### Bug Fixes

* Fix package tag seperator ([#27](https://github.com/cccteam/ccc/issues/27)) ([bc24411](https://github.com/cccteam/ccc/commit/bc24411a37cbe90788ed7eb9688d9ff6132e0370))

## [0.2.4](https://github.com/cccteam/ccc/compare/v0.2.3...v0.2.4) (2024-09-24)


### Features

* Distribute packages versioned separately ([#24](https://github.com/cccteam/ccc/issues/24)) ([aae6b4f](https://github.com/cccteam/ccc/commit/aae6b4f646d7b0b8f4926180f5c90099def694ea))


### Bug Fixes

* Fix bug that prevented mashaling the zero value for ccc.UUID ([#22](https://github.com/cccteam/ccc/issues/22)) ([998a360](https://github.com/cccteam/ccc/commit/998a360131bed098858da1f99e1c76ba64fae022))

## [0.2.3](https://github.com/cccteam/ccc/compare/v0.2.2...v0.2.3) (2024-09-23)


### Features

* Add support for JSON Marchalling ([#20](https://github.com/cccteam/ccc/issues/20)) ([c9eb623](https://github.com/cccteam/ccc/commit/c9eb623ee504536e57bdcab2eea23ab6dd9f19dc))

## [0.2.2](https://github.com/cccteam/ccc/compare/v0.2.1...v0.2.2) (2024-09-17)


### Features

* Initial accesstypes package implementation ([#18](https://github.com/cccteam/ccc/issues/18)) ([791a724](https://github.com/cccteam/ccc/commit/791a7246b73492cbf8fb98c8be97be1153d25ea5))

## [0.2.1](https://github.com/cccteam/ccc/compare/v0.2.0...v0.2.1) (2024-09-06)


### Features

* Add an sns package ([#14](https://github.com/cccteam/ccc/issues/14)) ([52d7864](https://github.com/cccteam/ccc/commit/52d7864df014d23200f7262cbbd7b59be4b567a9))


### Bug Fixes

* Move Must() out of test file so it can be used external to package ([#15](https://github.com/cccteam/ccc/issues/15)) ([7e5f735](https://github.com/cccteam/ccc/commit/7e5f7356e35723da813654dc626516a6003f0c18))

## [0.2.0](https://github.com/cccteam/ccc/compare/v0.1.0...v0.2.0) (2024-08-16)


### ⚠ BREAKING CHANGES

* Removed function `UUIDMustParse()` ([#12](https://github.com/cccteam/ccc/issues/12))

### Features

* Add generic implementation of Must() ([#12](https://github.com/cccteam/ccc/issues/12)) ([29510d5](https://github.com/cccteam/ccc/commit/29510d5740d6dcce32ab39222beb0ed31db805f8))
* Add security scanner and License ([#11](https://github.com/cccteam/ccc/issues/11)) ([960e8f7](https://github.com/cccteam/ccc/commit/960e8f71f1ed31d0f3105d075ef8ba0fd20a01b8))
* Add unit tests ([#9](https://github.com/cccteam/ccc/issues/9)) ([fe68c52](https://github.com/cccteam/ccc/commit/fe68c52af4c1c23d25262a640f67e5c165c3c37e))
* Removed function `UUIDMustParse()` ([#12](https://github.com/cccteam/ccc/issues/12)) ([29510d5](https://github.com/cccteam/ccc/commit/29510d5740d6dcce32ab39222beb0ed31db805f8))

## 0.1.0 (2024-07-25)


### Features

* Add the JSONMap type ([#2](https://github.com/cccteam/ccc/issues/2)) ([75de4c5](https://github.com/cccteam/ccc/commit/75de4c548c033bb3532a32296247b2a9990a5f97))
* Establish baseline repository ([#1](https://github.com/cccteam/ccc/issues/1)) ([83c512e](https://github.com/cccteam/ccc/commit/83c512e6d44836ec805990f99836a31bc087d81c))
* Rename package to ccc ([#5](https://github.com/cccteam/ccc/issues/5)) ([ef027ff](https://github.com/cccteam/ccc/commit/ef027ff01b380815db09d2a7faa53d5a7383a67c))
