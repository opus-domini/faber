# Changelog

## [0.4.1](https://github.com/opus-domini/faber/compare/v0.4.0...v0.4.1) (2026-12-12)


### Bug Fixes

* **docs:** fit Mermaid diagrams to the viewport and keep zoom centered ([b28b205](https://github.com/opus-domini/faber/commit/b28b205387ba2f69871b8c4e77f47d06e74dab6f))
* **templates:** separate Go imports from the Omarchy plugin lifecycle ([ff1a55f](https://github.com/opus-domini/faber/commit/ff1a55f024f650c0516f3c9cb9f80c7e80069bee))


### Documentation

* split complex diagrams into focused views with accessible descriptions ([865437b](https://github.com/opus-domini/faber/commit/865437b6ef7651b0ccffd56cc821e7128c89275f))

## [0.4.0](https://github.com/opus-domini/faber/compare/v0.3.0...v0.4.0) (2026-12-12)


### ⚠ BREAKING CHANGES

* **scaffold:** New projects use internal/health and health.Pinger in place of internal/domain and storage.Store. Existing applications keep their packages on update. Review import rules and adjust team-owned callers separately if adopting the new layout.

### Features

* **examples:** exercise a flag through SQLite, CLI and HTTP ([ebdd119](https://github.com/opus-domini/faber/commit/ebdd11969e32fb71662b454c1e06a47e7be9ef2c))
* **harness:** carry human decisions across sessions and isolate review builds ([9604cf7](https://github.com/opus-domini/faber/commit/9604cf7668e88154ca7a1219324b185761873f99))
* **scaffold:** isolate health and protect feature boundaries ([3671316](https://github.com/opus-domini/faber/commit/3671316b40ab3a8d518092e954f6ed452c04a856))


### Bug Fixes

* **review:** exercise the compiled service and exact JSON keys (REV-004, REV-008) ([d87b016](https://github.com/opus-domini/faber/commit/d87b016fa4bd40e43faa8cad83f91a1a77c89357))
* **review:** verify starter profiles, health responses and ownership (REV-001 to REV-007) ([9b37a33](https://github.com/opus-domini/faber/commit/9b37a33c649e525095bd5858e04069f580b143db))


### Documentation

* **architecture:** teach application boundaries and progressive growth ([449a0b6](https://github.com/opus-domini/faber/commit/449a0b63a564c23af7c23c8f4b85658ad0a48499))
* **harness:** connect shared checks to a human-led lifecycle ([ca69794](https://github.com/opus-domini/faber/commit/ca69794c4af5f9570d5e9d13363099809a962f1a))
* introduce the two paths through Faber ([3d20cae](https://github.com/opus-domini/faber/commit/3d20cae9534e69e9fc19ef432f5d582d3aa728ba))
* record the independent pre-release review ([280bd89](https://github.com/opus-domini/faber/commit/280bd89c06a99ac8cfcb7a751bfef8732f503d80))
* record verification and independent approval after fixes ([dd3662d](https://github.com/opus-domini/faber/commit/dd3662d312da8dfc20af10d20b2872fa4e199684))

## [0.3.0](https://github.com/opus-domini/faber/compare/v0.2.1...v0.3.0) (2026-12-11)


### ⚠ BREAKING CHANGES

* **updater:** Any unresolved conflict now stops the whole update before writing. Review the dry run and resolve local edits before retrying. Downgrades and incompatible manifests are refused even with --force.

### Features

* **updater:** guard release transitions and explain upgrade impact ([c1248db](https://github.com/opus-domini/faber/commit/c1248db5f2ffbae3faaf662bdb738ef570e1c1a6))


### Bug Fixes

* **harness:** require passing named tests and explicit Git authorization ([0cd683d](https://github.com/opus-domini/faber/commit/0cd683d5c9ecf8fc5918fe120d70e7a740b48eeb))
* **scaffold:** prevent import collisions and reject unusable Go pins ([ffae14e](https://github.com/opus-domini/faber/commit/ffae14e4fcd4c99435c6770dcdb3cbe75e99e786))


### CI

* exercise generated Go and web applications and historical upgrades ([932f25f](https://github.com/opus-domini/faber/commit/932f25f361eeb6e781703a8841959d379032884d))


### Documentation

* **release:** approve pending checks before merging release PRs ([8dac644](https://github.com/opus-domini/faber/commit/8dac644afc6932cc8afa7f20de65410a8a3c6558))
* teach Go project adoption, verification and safe upgrades ([78c3308](https://github.com/opus-domini/faber/commit/78c330894198b0f36534e9b0bcc9c2d0fcbf1b3b))

## [0.2.1](https://github.com/opus-domini/faber/compare/v0.2.0...v0.2.1) (2026-12-09)


### Bug Fixes

* **audit:** clarify ephemeral-artifacts-in-work hint for brownfield repos ([a6f85b4](https://github.com/opus-domini/faber/commit/a6f85b4e98d30f9ff1310c02b63b399bcc31bdd7))
* **cli:** order skills-link before baseline commit and size doctor column dynamically ([ff47334](https://github.com/opus-domini/faber/commit/ff473347d0e1b39cf5ce477a46c0d0428c37b8e4))
* **skills:** replace Faber possessive wording in sdlc-preview ([5846e52](https://github.com/opus-domini/faber/commit/5846e522ed3bc3c092ea273c131f07d5b81372e2))


### Documentation

* document .claude/skills tracking choice and updated next-steps order ([8caf96f](https://github.com/opus-domini/faber/commit/8caf96f576c9e3b78c0326f76cb81a10350300e1))

## [0.2.0](https://github.com/opus-domini/faber/compare/v0.1.3...v0.2.0) (2026-12-09)


### ⚠ BREAKING CHANGES

* **cli:** `faber new --agent` is removed and `faber new --json` no longer emits `agent_links`; run `make skills-link` in the generated repository instead.

### Features

* **cli:** remove faber new --agent in favor of make skills-link ([e0c4477](https://github.com/opus-domini/faber/commit/e0c4477f0be98be1dfcc409949fa6b36ab0b5a41))


### Bug Fixes

* **audit:** reduce ephemeral-artifacts-in-work to the root artifact check ([064e9a5](https://github.com/opus-domini/faber/commit/064e9a5f6795e498b053d22691140ec61b6e10a6))
* **cli:** size report columns from the longest rule ID and managed path ([b3aab5e](https://github.com/opus-domini/faber/commit/b3aab5e65549ab17b0c05b0ae96f20876d6e387c))
* **doctor:** compare golangci-lint with the nearest go.mod and reject v1 ([58856be](https://github.com/opus-domini/faber/commit/58856be4e71763cbcd171b548bb259f35c6f344d))
* **skills:** keep shipped agent guidance to judgment, not scaffold recipes ([0b2abaa](https://github.com/opus-domini/faber/commit/0b2abaa4db9c0289b38294f175d94f86c38f8806))
* **templates:** drop the golangci-lint Go-version guard from check-lint ([e3abea9](https://github.com/opus-domini/faber/commit/e3abea963b9d6d0a8fc71dd98e9e8175c7811239))


### Documentation

* align docs with judgment-only skills, the narrowed audit rule, and doctor ([d19499e](https://github.com/opus-domini/faber/commit/d19499e4b91c86dc2bb4be144db1bd75ef2d9937))
* **release:** document the main ruleset and the admin merge of Release PRs ([121db71](https://github.com/opus-domini/faber/commit/121db71f8fa3cdcdee91eed116216a7dc171bd41))

## [0.1.3](https://github.com/opus-domini/faber/compare/v0.1.2...v0.1.3) (2026-12-09)


### Features

* **audit:** enforce .work/tmp for coverage and test artifacts ([b3050eb](https://github.com/opus-domini/faber/commit/b3050eb52ac7d53f55ac8ff0cbc0a41a6e12b193))

## [0.1.2](https://github.com/opus-domini/faber/compare/v0.1.1...v0.1.2) (2026-12-08)


### Features

* **cli:** add --agent claude, make skills-link, lint Go minor guard, and baseline next step ([d425340](https://github.com/opus-domini/faber/commit/d425340378520ee4491baa30c85b2f5718cf9a85))
* **skills:** add baseline commit preflight and AC-to-test traceability ([4316f23](https://github.com/opus-domini/faber/commit/4316f23c2d579476f9aecc38d9cb0cd8586f0f4c))


### Bug Fixes

* **audit:** separate deleted managed files and corrupt manifests in hints ([1d3e03a](https://github.com/opus-domini/faber/commit/1d3e03add1cac98266772e778a0408f2dfb30c94))
* **docs:** restore Mermaid lightbox backdrop close and fix blueprint diagram overlap ([a52fdab](https://github.com/opus-domini/faber/commit/a52fdab88d53ecf0debb5232822dda27ad490b3d))
* **templates:** branch web-install with if/else instead of npm ci fallback ([43d26a9](https://github.com/opus-domini/faber/commit/43d26a9197d895b0118e4dfb308beafb1855640b))

## [0.1.1](https://github.com/opus-domini/faber/compare/v0.1.0...v0.1.1) (2026-12-08)


### Features

* **docs:** add native Mermaid inline zoom and fullscreen pan-zoom lightbox ([f37a895](https://github.com/opus-domini/faber/commit/f37a8955bb8eaaa0f7c74bae4811c25fe33ac7c9))
* **docs:** add scalable ADR catalog, two-level docs contract, and sidebar logo ([6d92938](https://github.com/opus-domini/faber/commit/6d929384c1d5ba3ba6fb71807710c0ab3b96289e))
* **docs:** polish typography, sidebar popover, and native copy, zoom, and search plugins ([5b2bd9b](https://github.com/opus-domini/faber/commit/5b2bd9bc6a4227d92f1ddb7cebdee0bd3297c913))
* **docs:** replace docsify-themeable with self-hosted Faber dark theme and modular Mermaid script ([5751084](https://github.com/opus-domini/faber/commit/575108450f833c10327d8c42f92b908b326590af))
* **harness:** add structured sdlc-preview and sdlc-challenge skills ([8e20de1](https://github.com/opus-domini/faber/commit/8e20de125651e0617b9dbf22fc26bc1e53ccce83))
* **templates:** add a 404 page and SQLite ignores, and correct generated docs claims ([cf98dd3](https://github.com/opus-domini/faber/commit/cf98dd31e15a18ab1cfa76e77fca63bfdaee31ec))


### Bug Fixes

* **audit:** require a make ci-fast step and stop hints that loop on local edits ([1fb4d8f](https://github.com/opus-domini/faber/commit/1fb4d8ff01f36fc8e78ff5322482f78d339dcdd2))
* **cli:** label aborted init runs, honor split locales, and correct help text ([cf8e335](https://github.com/opus-domini/faber/commit/cf8e3350d851de90df6035179d0dd7510497401b))
* **cli:** stop telling adopters to remove custom skills and tighten help text ([c38611d](https://github.com/opus-domini/faber/commit/c38611db1231ca5d04439d4d5ec5085a00823f8e))
* **docs:** add docs/.nojekyll and render Mermaid v11 via native Docsify hook ([8eeaacb](https://github.com/opus-domini/faber/commit/8eeaacbd4396266bd340b1b1ac0f5e57703104ef))
* **docs:** constrain wide sidebar logos to 156px max-width in theme.css ([b6c3785](https://github.com/opus-domini/faber/commit/b6c37859eba7c9bac6dbb6292b6c4ab73165a4c1))
* **docs:** overhaul Docsify onboarding, IA, Mermaid diagrams, and runtime parity ([09e1049](https://github.com/opus-domini/faber/commit/09e104919fba9a3a1e666c91819c538959f16550))
* **docs:** repair portal shell rendering on desktop and mobile ([1b48f88](https://github.com/opus-domini/faber/commit/1b48f88430bb7b37002f0a38976fe4bc7c79665a))
* **doctor:** suggest mise only where mise.toml pins the tool ([925444b](https://github.com/opus-domini/faber/commit/925444ba83e2153f8609817ffa55b3e649df3a63))
* **safefs:** stop repeating the root path in confined-root errors ([ab4ce23](https://github.com/opus-domini/faber/commit/ab4ce2359811e392e1f17bc2ac36a576ee044dee))
* **templates:** install dev-web dependencies through web-install ([2984bb6](https://github.com/opus-domini/faber/commit/2984bb63d6f55476b97aa7980a20a6017cc67209))


### Documentation

* align contributor guides and release config comments with current behavior ([713404b](https://github.com/opus-domini/faber/commit/713404b9975e6b82c4c7dcb54042369589919e16))
* align counts, verification guards, and wording with this round's changes ([aa55ed8](https://github.com/opus-domini/faber/commit/aa55ed8584b1f933ed945b9caf9291a36de6adda))
* **brand:** add minimalist forge logo, README header badges, and docs branding ([d4760cd](https://github.com/opus-domini/faber/commit/d4760cd9a959a22aa7d45f3f5785ac61d8650d4b))
* **guide:** add generated app blueprint, evolution playbook, and template parity ([cd79208](https://github.com/opus-domini/faber/commit/cd792083e22326cf0ffcb7fd90a9202b0c203f1f))
* **readme:** slim the root README into an entry point to the portal ([668cb13](https://github.com/opus-domini/faber/commit/668cb134800fe11d7e666df60b7200fba38b8cfe))
* restructure the portal for accuracy, navigation, and diagrams ([983d902](https://github.com/opus-domini/faber/commit/983d9026036e1eb809b44774baa7d03dd52919f7))

## 0.1.0 (2026-12-07)


### Features

* **audit,manifest:** support reusable CI workflows, brownfield frontend/go.mod storage, and docs/assets skip ([ff5405d](https://github.com/opus-domini/faber/commit/ff5405d94a059c6458b188b304be14256d584724))
* **init,audit:** improve allowlist, duplicate TestDocsSidebar, and depguard checks ([f594602](https://github.com/opus-domini/faber/commit/f594602187054cadf305ff4aafe0ceb2f6989110))
* initial public release of faber ([3dd4340](https://github.com/opus-domini/faber/commit/3dd43400daeec87dd7a454b28cdc64677394b4de))
* **omarchy:** unify scaffold layout to embedded internal/omarchy/plugin/ ([d5aeb0f](https://github.com/opus-domini/faber/commit/d5aeb0fe29b290c1560d50c6860c6321e7307f0f))
* **release:** add GoReleaser v2 and Release Please release pipeline ([298d122](https://github.com/opus-domini/faber/commit/298d122524c3e69b123de5c8bfa4722b16780cf1))


### Bug Fixes

* **ci:** install golangci-lint v2 via go install instead of invalid --version flag ([4e2a12e](https://github.com/opus-domini/faber/commit/4e2a12e0df057d729a5e32c1a8efbcb3e11d57da))
* **harness:** confine TestDocsSidebar to docs root via os.OpenRoot ([39bc514](https://github.com/opus-domini/faber/commit/39bc51418001e817cefb7ae85d0e56057b526333))


### Refactors

* **manifest:** drop go_version from manifest and audit go.mod/mise.toml parity ([56dfad0](https://github.com/opus-domini/faber/commit/56dfad096f9d3104cf6afcbeb624be54b1fa27c6))
