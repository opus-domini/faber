# Changelog

## [0.9.3](https://github.com/opus-domini/faber/compare/v0.9.2...v0.9.3) (2026-12-27)

**Overview** and **Plan** in `faber ui` stay readable at a glance in a project with a long history.

* **Overview** lists the open findings from the worst to the least. It shows the first eight, with a button for the others.
* **Plan** shows the first twelve items of a long group whose items are all in the same state, so the validations and the closure checks stand near the top. A group with some work left shows every item.
* Back and Forward find a long list as you left it and return to the same place in the page.
* A code name longer than its line keeps its background on every line, in the text and in tables. A commit written in full goes by its first seven characters.

Record formats, commands and managed files are the same as in 0.9.2.

### Features

* **ui:** fold the long groups of the Plan ([0fd5a34](https://github.com/opus-domini/faber/commit/0fd5a34d30dc0911b4ac9153b5850997f2835237))
* **ui:** list the worst open findings first in the Overview ([985bafe](https://github.com/opus-domini/faber/commit/985bafe4e95586b2a11364856095fed53c94e8b5))


### Bug Fixes

* **ui:** find a long list as the reader left it ([30b8969](https://github.com/opus-domini/faber/commit/30b896923628f842c5abec5ce338e58f66603472))
* **ui:** keep the ground of a long code name on every line ([b97e1fe](https://github.com/opus-domini/faber/commit/b97e1fee6ef3a07426e2536aced17c4489d6c19f))
* **ui:** shorten every whole commit of an evaluation ([23a945e](https://github.com/opus-domini/faber/commit/23a945ed6c50d781b481242109efa2c009067551))


### Build

* move release-please-action to its latest stable version ([5ed9b25](https://github.com/opus-domini/faber/commit/5ed9b2560ddcd44343eeeabf17d62e4950e25a23))

## [0.9.2](https://github.com/opus-domini/faber/compare/v0.9.1...v0.9.2) (2026-12-25)

**Review** in `faber ui` now answers its question at a glance, and the detail of a record can take the whole width of a smaller desktop screen.

* **Review** has a list and, beside it, what you chose. You choose between the evaluations and the findings of the whole spec. An evaluation shows its verdict, then the criteria that failed, and folds the ones that passed. A finding shows who raised it, what repaired it and which evaluation resolved it.
* **Trace**, **Evidence** and **Review** have a button next to the arrows that hides the list, in windows from 761 to 1159 px wide. The place in the list, such as "33 of 98", takes its place, and you go on reading from the same part of the text. The choice holds for the three views and for your next visit.
* Back and Forward return to the place where you left each entry. Before, a detail could come back in its middle.

Record formats, commands and managed files are the same as in 0.9.1.

### Features

* **ui:** hide the list to read a detail on the whole width ([9bf502e](https://github.com/opus-domini/faber/commit/9bf502e6bc0f71914e69cafe9ff42f078eea8650))
* **ui:** make the Review readable at a glance ([e7cb94e](https://github.com/opus-domini/faber/commit/e7cb94eaa6b7f34b075bcbb8f606a3369c095f5d))

## [0.9.1](https://github.com/opus-domini/faber/compare/v0.9.0...v0.9.1) (2026-12-24)

**Plan**, **Trace** and **Evidence** in `faber ui` now answer their question at a glance, on a desktop first and on any screen down to a phone.

* **Plan** opens at the first milestone with work left, under one head with its title and its progress. The history of an item lists every entry with its result, date and title.
* **Trace** lets you choose what to trace at the top of the list. One thread joins what a declaration requires, what validates it and its results.
* **Evidence** says in each row what is left of an entry: how many of its items it still proves, which entry repaired it or took its place, or how much of what it reopened still waits. The entry shows the titles of its items and findings, not only their IDs.

Arrows lead to the item before and after in the three views. Record formats, commands and managed files are the same as in 0.9.0.

### Features

* **ui:** make the Evidence readable at a glance ([97bc08c](https://github.com/opus-domini/faber/commit/97bc08cc049dbf3707299c93524706a41274f410))
* **ui:** make the Plan readable at every width ([17b15a3](https://github.com/opus-domini/faber/commit/17b15a3cdc6adc60ec854fe19d8a3fa9cfa30c8c))
* **ui:** make the Trace readable at a glance ([df12d59](https://github.com/opus-domini/faber/commit/df12d59b177c94b94f666c904418ba8d163779bd))


### Build

* move Cosign to its latest stable version ([a020e7f](https://github.com/opus-domini/faber/commit/a020e7f09e48b1a6386787a8d05a527830e8bf21))
* move TanStack Query to its latest stable version ([8d9320f](https://github.com/opus-domini/faber/commit/8d9320f4276f0cdb324ef9d2aaabbff40f119352))

## [0.9.0](https://github.com/opus-domini/faber/compare/v0.8.0...v0.9.0) (2026-12-24)

The five records of a spec now share one form that reads well as plain Markdown, on GitHub and in `faber ui`. A research opens with its answer, an execution with its progress and a review with its verdict. When a line is written almost right, the check names it and says what to write.

### ⚠ BREAKING CHANGES

* **Record formats** — All five records use format v8. Faber no longer reads earlier formats and reports them as `unrecognized`.
* **Writing a record** — You edit the requirements, the plan and the research in Markdown and run `check`, which names each problem with its line. The `edit`, `reconcile` and `list` commands of the five records are gone, and so are `challenge handoff`, `review index` and `review reassess`.
* **Evidence and evaluations** — `faber execution record` and `faber review record` read a whole entry or evaluation as JSON on `--input -`, and Faber computes the progress and the verdict from them.
* **Previews** — `faber preview new` replaces `preview prepare` and `preview reconcile`.
* **Requirements** — Amendments and retired IDs are gone. A decision gives the reason for a change, and the owner approves the text again.
* **Status** — An approved record whose text changed is `reopened`. `approval.state` no longer has the values `renewal` and `stale`.

Before upgrading, save the original records and the output of `faber status <id> --json`. Run `faber update --dry-run` and `faber update` with the new binary to refresh the managed files. Existing specs need a [separate conversion](https://opus-domini.github.io/faber/#/guides/upgrades?id=convert-a-record). A converted record that nobody has started to execute needs a new approval from its owner.

### Features

* **spec:** compute the progress of an execution ([1babfa8](https://github.com/opus-domini/faber/commit/1babfa8073e01458ae8b3c7df02b23c7f632cf62))
* **spec:** compute where a review stands from its evaluations ([97b80d9](https://github.com/opus-domini/faber/commit/97b80d9388211b9abe27679bd3a36c8cfe5ff705))
* **spec:** open a research with its answer ([964ee64](https://github.com/opus-domini/faber/commit/964ee6432077fd2ce8f17a204069ef2355a1ead7))
* **spec:** reopen an approved record when its text changes ([25f8f4e](https://github.com/opus-domini/faber/commit/25f8f4eaed158972e1b677774ad0e36e56e1c1fc))
* **spec:** state the design of a plan in fields of its own ([963d132](https://github.com/opus-domini/faber/commit/963d1328407e4f7f7b2667b6f330c4761ba0ced5))
* **spec:** write the five records in one grammar ([362c2d2](https://github.com/opus-domini/faber/commit/362c2d24c64c8f231eb29a59da2f357aeac3b90e))
* **ui:** open the search of a record from the head of its sections ([27fa3f1](https://github.com/opus-domini/faber/commit/27fa3f16472a09a89948ae02952cebc0350dca3d))
* **ui:** show in Read when an approval no longer covers the text ([86a8980](https://github.com/opus-domini/faber/commit/86a8980c6ce62038f4a03d7a3bc494923bba413e))
* **ui:** show the design of a plan at a glance in Read ([197ecd9](https://github.com/opus-domini/faber/commit/197ecd974ab20caa37462edbcb3e1dd5c1d4df81))


### Bug Fixes

* **ui:** center words and icons on the middle of their row ([f28b4ea](https://github.com/opus-domini/faber/commit/f28b4ea3a5f9a241faf63e5272945c2afd01b7a0))
* **ui:** keep each name of the spec list in its own column ([5830d71](https://github.com/opus-domini/faber/commit/5830d71b7aebcf3308576c695f8e506ea268710f))
* **workspace:** notice a file that changed in the instant of the index ([d9fc662](https://github.com/opus-domini/faber/commit/d9fc6621cfaee25d43539256506ee864fb6b42f9))


### Build

* move Node, Syft and Vite+ to their latest stable versions ([73a4589](https://github.com/opus-domini/faber/commit/73a45891c2bc265614bee48ecaee6bf8a705b762))


### Documentation

* **specs:** convert the records to the shared grammar ([1919982](https://github.com/opus-domini/faber/commit/191998211fef20468cdbeb87358c22602a1603d0))

## [0.8.0](https://github.com/opus-domini/faber/compare/v0.7.0...v0.8.0) (2026-12-23)

Every record of a spec now opens with one list of fields under its title, in the same order and with the same words. `faber ui` shows the state of a spec at a glance, lists its evaluations from the latest and keeps one scroll in **Read**.

### ⚠ BREAKING CHANGES

* **Record formats** — Requirements, plans, executions, reviews and each evaluation use format v7. Faber no longer reads earlier formats and reports them as `unrecognized`.

Before upgrading, save the original records and the output of `faber status <id> --json`. Run `faber update --dry-run` and `faber update` with the new binary to refresh the managed files. Existing specs need a [separate conversion](https://opus-domini.github.io/faber/#/guides/upgrades?id=convert-a-record). A decision written as free text becomes an unrecorded status, never an approval, and a converted record that nobody has started to execute needs a new approval from its owner.

### Features

* **spec:** write the fields of every record as one list under its title ([3920970](https://github.com/opus-domini/faber/commit/3920970651a67d3b6e79371b1ebee4938e473b57))
* **ui:** end every verb of a scenario next to its text ([0450b25](https://github.com/opus-domini/faber/commit/0450b253133a053b95f9dcc20537d1061dccc5e6))
* **ui:** fit the head of a record to its panel ([80e0bde](https://github.com/opus-domini/faber/commit/80e0bdeb1c75b1ed90ebd01b65169f0d531cf9af))
* **ui:** give every record of a spec the same shape in the Overview ([a3536c7](https://github.com/opus-domini/faber/commit/a3536c72805227e7967089e92cef52e4fb53a583))
* **ui:** let the verdict lead the Overview without a frame ([e3f69f8](https://github.com/opus-domini/faber/commit/e3f69f8b764c29d6f23bec44335360d573fe6aa8))
* **ui:** list the evaluations of the Review from the latest ([8b3c27a](https://github.com/opus-domini/faber/commit/8b3c27a7f8c162c1386e8d0ad48af4b90d59c2ed))
* **ui:** make the Overview readable at a glance ([ad8959d](https://github.com/opus-domini/faber/commit/ad8959db4c8473f5b8f2b4c8defbaff80e848162))


### Bug Fixes

* **review:** keep a retired ID out of the list of fields ([552fbf7](https://github.com/opus-domini/faber/commit/552fbf71d834a273d97777523aacf158e9630faa))
* **spec:** keep the author's text around an approval ([2a73353](https://github.com/opus-domini/faber/commit/2a73353d7cb840d7da5102b24c8fb0df41bc2692))
* **spec:** name the approval that an amendment waits for ([d6f5909](https://github.com/opus-domini/faber/commit/d6f59096496a0765ff457f37a6a6ba6fb7823aaf))
* **ui:** scroll one part of Read at a time ([0ba0847](https://github.com/opus-domini/faber/commit/0ba0847105895da40626013c96b4722712d2afbe))


### Documentation

* **ui:** show the interface as it is now ([c8b3b5a](https://github.com/opus-domini/faber/commit/c8b3b5ac0afc66dec535319b7d0793071635178d))

## [0.7.0](https://github.com/opus-domini/faber/compare/v0.6.1...v0.7.0) (2026-12-22)


### ⚠ BREAKING CHANGES

* **cli:** The `approve` operation leaves `faber requirements edit` and `faber plan edit`. Use `faber approve <id>`, and run `faber update` to install the matching skills.

### Features

* **cli:** let a person approve a scope or a plan with one command ([f0c7c23](https://github.com/opus-domini/faber/commit/f0c7c23328d4ad4cf291592086f1ae94d3bb8700))


### Bug Fixes

* **cli:** name every record that changed before an approval ([bd37d24](https://github.com/opus-domini/faber/commit/bd37d240c035427b86d9544159055772d3c29661))
* **cli:** name the command that shows each file that changed ([9351ee6](https://github.com/opus-domini/faber/commit/9351ee60d73ad509c1b5bba705b36220d4d8392f))
* **cli:** say when a clone lacks a version of an approved record ([06d720c](https://github.com/opus-domini/faber/commit/06d720c44d43f2ed896a4a2aeb9241807f2c0934))


### Documentation

* **adr:** accept ADR 0019, a person approves with one command ([7d9f2e9](https://github.com/opus-domini/faber/commit/7d9f2e9f4c18db53ce3666c8da123a26209a3143))
* **specs:** record the evidence for the tests of REV-020 ([20eae6f](https://github.com/opus-domini/faber/commit/20eae6f6bc9cd61dde403fb5bb8179137e711e44))
* **specs:** record the seventh evaluation and close the plan ([8451560](https://github.com/opus-domini/faber/commit/8451560b45fb5a2386f7b711720f248dd3f96bee))

## [0.6.1](https://github.com/opus-domini/faber/compare/v0.6.0...v0.6.1) (2026-12-22)


### Features

* **ui:** give each question about a spec its own view and keep Read for reading ([8d97dc8](https://github.com/opus-domini/faber/commit/8d97dc87b7238e1ec3d14b0fce63a6d8b3662b7a))


### Bug Fixes

* **install:** consume the full release response before downloading Faber ([084dec8](https://github.com/opus-domini/faber/commit/084dec836c3170380039554d7bc99b4263c67dd1))
* **review:** keep every link of the spec views on its target ([41008cf](https://github.com/opus-domini/faber/commit/41008cf0b80ba58b88cab2dcd0c945d223558449))

## [0.6.0](https://github.com/opus-domini/faber/compare/v0.5.0...v0.6.0) (2026-12-21)

Use `faber ui` to follow a requirement to its acceptance criteria, see which decisions changed the scope and trace an expected impact to the tasks that address it. The eight skills now use 188 CLI operations. Run `faber version --json` to see which fields each operation accepts and when it can run.

### ⚠ BREAKING CHANGES

* **Record formats** — `requirements.md` and `plan.md` use v6. Goals, non-goals, risks, impacts, questions, decisions and amendments have stable identifiers. Research, execution and review stay on v2.
* **CLI edits** — The pilot write flags have been replaced. [Preview the edit](https://opus-domini.github.io/faber/#/reference/cli?id=reviewed-edits), review the proposed files and effects, then publish the unchanged proposal with `--from` and `--review`. If the response is interrupted, reconcile the result before retrying.

Before upgrading, save the original records and the output of `faber status <id> --json`. Run `faber update --dry-run` and `faber update` with the new binary to refresh the managed files. Existing specs require a [separate conversion](https://opus-domini.github.io/faber/#/guides/upgrades?id=convert-scope-and-choices). Verify the original execution references before conversion, then compare each spec's IDs, progress, evidence and review results with the saved records.

### Features

* **cli:** explain publication evidence and available draft sections ([616ec4d](https://github.com/opus-domini/faber/commit/616ec4d2cd06e607f241bcb54c890f124faf7c14))
* **cli:** guard record edits with reviewed proposals and reconcile their effects ([e58a104](https://github.com/opus-domini/faber/commit/e58a104459a503eb5b5adb7a1522f32ff6937a65))
* **cli:** preview and publish guarded requirements edits from stdin ([0db1a5d](https://github.com/opus-domini/faber/commit/0db1a5de91d480a0db89addf6c913182a00c1521))
* **cli:** reconcile saved requirements edits in Go (REV-020) ([39aea9c](https://github.com/opus-domini/faber/commit/39aea9cbcfcb7fc53473808fd4feee9dfa5366db))
* **cli:** summarize spec progress and surface rules without AC links ([a0cf1b9](https://github.com/opus-domini/faber/commit/a0cf1b9397fde7297ee09032cb3ba55c02cb249f))
* **portal:** prepare scoped edits to decisions, navigation and previews ([c0f55ea](https://github.com/opus-domini/faber/commit/c0f55ea5e66671610523ce7244702acecf0c1b80))
* **preview:** validate HTML sources and local resources in Go ([2b16b05](https://github.com/opus-domini/faber/commit/2b16b05fe9215b74ff1d55554f6fd325dab17a1c))
* **safefs:** verify file identity and permissions before publication ([f842560](https://github.com/opus-domini/faber/commit/f8425605b4ba5a167422ba62338ddfb6a09227e7))
* **skills:** default to focused reads and read-only challenge handoffs ([4d41021](https://github.com/opus-domini/faber/commit/4d410214c12143928aa85730ca9d451b4f3d7aea))
* **skills:** give agents complete commands and test all eight installed workflows ([9316b11](https://github.com/opus-domini/faber/commit/9316b11f6bd41804d4a76d819e7056ef90fc5beb))
* **skills:** recommend 39 verified draft edits by default ([3a05934](https://github.com/opus-domini/faber/commit/3a05934db7ae0e9cd85d31bb07a612549d78f9a1))
* **skills:** recommend the 88 validated protected operations ([4354e34](https://github.com/opus-domini/faber/commit/4354e34ebcc83613abe9b0f26b316b9cf4e44ea1))
* **skills:** recommend the remaining 36 draft edits with exact replacement grants ([41dacc7](https://github.com/opus-domini/faber/commit/41dacc735256d3d2ee1f1f889a762e7aefe3e5fa))
* **skills:** ship and test operation guidance for all eight roles ([e83c612](https://github.com/opus-domini/faber/commit/e83c612ea0b8ed10edebe98887e013357b39088a))
* **spec:** resolve draft items and validate scoped changes as one batch ([190ace2](https://github.com/opus-domini/faber/commit/190ace2736242a188261818cde9da2b0821e9d08))
* **spec:** start requirements drafts without numbered examples ([bb375eb](https://github.com/opus-domini/faber/commit/bb375eb7eaa517af106267d081b9b2dd40ea08a1))
* **spec:** trace goals, exclusions and risk responses in requirements ([5b3b5be](https://github.com/opus-domini/faber/commit/5b3b5be6a560bdb997c364cb69009450b103fa48))
* **spec:** trace questions, decisions and amendments across records ([adc259b](https://github.com/opus-domini/faber/commit/adc259bb0d332a9014288f84157c33e0560ee65e))
* **ui:** align acceptance criteria with requirements in Read ([b9de7d4](https://github.com/opus-domini/faber/commit/b9de7d4dda1cb5778ac068483307f0dc14a9029e))
* **ui:** follow decisions and amendments from the records they affect ([e9f3371](https://github.com/opus-domini/faber/commit/e9f337178bc001d3b8b4b0d0b40d1fdd66dd7082))
* **ui:** link requirements and acceptance criteria in both directions ([d15a7c0](https://github.com/opus-domini/faber/commit/d15a7c0aa9d95fed6b823f4beaaf5ff8972dba30))
* **ui:** read expected impacts and trace their links to plan tasks ([f2cf8d0](https://github.com/opus-domini/faber/commit/f2cf8d0bc233d9d94ab698fecf5c0bc83d2e8bdb))
* **ui:** show every linked acceptance criterion beside its requirement ([5e5e667](https://github.com/opus-domini/faber/commit/5e5e667d2db74947b44a94d675c7badb956f5f6f))
* **web:** navigate scope and risk responses in Read ([2caefab](https://github.com/opus-domini/faber/commit/2caefab12cfd999326021bb126ed7c8563aafaa9))


### Bug Fixes

* **cli:** align edit help and preview recovery with the writer protocol ([572cd86](https://github.com/opus-domini/faber/commit/572cd864db932bd407319321ee0dc095c16eb133))
* **cli:** bound draft responses and verify saved changes ([e2c4fd5](https://github.com/opus-domini/faber/commit/e2c4fd5f9cf6f9e81a3ca42e9abee9b4e7c0b6d9))
* **cli:** enforce approval sources and keep ADR repairs recoverable ([70da800](https://github.com/opus-domini/faber/commit/70da8000ff23faa873c44a61da354b21c1fe1da4))
* **cli:** identify observed differences in stale proposals ([7ce4506](https://github.com/opus-domini/faber/commit/7ce45068b90a5de78b9aa486ee5ed64647a900c7))
* **cli:** refuse ambiguous or unreadable record selections ([d397e1a](https://github.com/opus-domini/faber/commit/d397e1a1c40e44ccd85e8559743fb018c66f3cf6))
* **cli:** reserve recovery and receipt space before editing a draft ([5e405fe](https://github.com/opus-domini/faber/commit/5e405fecba7d11ead7a588eb1fb21465b0ea62aa))
* **cli:** reserve recovery space before and after requirements edits ([b34d6ad](https://github.com/opus-domini/faber/commit/b34d6ad89659fd775ba354d3bf63a083c74e6dd9))
* **cli:** show how to reconcile draft edits and verify both links (REV-020) ([1d7b113](https://github.com/opus-domini/faber/commit/1d7b1137f7e926435283391aaf16309f718d24c3))
* **execution:** require visible final checks and evidence ([a7b36a9](https://github.com/opus-domini/faber/commit/a7b36a9d497bcbb0e62b9fd151a11b0b775c0293))
* **markdown:** distinguish visible text from hidden inline content ([883b119](https://github.com/opus-domini/faber/commit/883b119f93b973715ecb9c5cd20a71a5cccd5bc2))
* **markdown:** track visibility across blocks and preserve outline parameters ([7364c40](https://github.com/opus-domini/faber/commit/7364c400c149cd0d1e25657f2d81ba390a0c0352))
* **plan:** require a separate review before superseding a new decision ([48fdaf2](https://github.com/opus-domini/faber/commit/48fdaf22f7523e3c39f199116ea8c4da9ba5040d))
* **portal:** verify ADR catalog entries and visible preview sources ([77dcac4](https://github.com/opus-domini/faber/commit/77dcac436b8646e3926265c449cbdb04c33163f6))
* **requirements:** reconcile exact passages and citations after batch edits ([349ec03](https://github.com/opus-domini/faber/commit/349ec036a80ad4d8e894a3914910aa99667ea4ec))
* **review:** clarify record links and restore reading position ([68199bd](https://github.com/opus-domini/faber/commit/68199bd0cf82d6249f798c285505acda22f930e1))
* **review:** narrow historical risk claims to their evidence ([22e2737](https://github.com/opus-domini/faber/commit/22e27378759451fb2f9f387e65e746763a6c1e6a))
* **review:** preserve evidence links and enforce verdicts across rounds ([801c9d7](https://github.com/opus-domini/faber/commit/801c9d74aae0494879364379806ad89cfe009435))
* **review:** preserve references to findings across edits and withdrawals ([03a3308](https://github.com/opus-domini/faber/commit/03a3308bb4d06f6b9bde0672cf52d31949e9b780))
* **review:** preserve table links and keep long hints in view ([b12011f](https://github.com/opus-domini/faber/commit/b12011fabac2f02d5365cd8e6127b27ec50e7e21))
* **review:** restore the scope and provenance of historical choices ([2c26514](https://github.com/opus-domini/faber/commit/2c2651489ed17963ed4a910f4f191ee42bdb2bf8))
* **review:** validate decision authority and preserve full conditions ([2306c4b](https://github.com/opus-domini/faber/commit/2306c4b293ce6ba0c9b1a63041fbe6056bca1e7a))
* **review:** validate scope declarations and expose complete rule text ([f62e400](https://github.com/opus-domini/faber/commit/f62e400681b952e2356ab0153b2768a5542af226))
* **safefs:** preserve access restrictions on guarded writes (REV-001) ([986ccab](https://github.com/opus-domini/faber/commit/986ccab9929d4c0144f9e9d21b8e9a61fb127de2))
* **safefs:** verify staged contents and identity before guarded publication ([c16e350](https://github.com/opus-domini/faber/commit/c16e3505425460fe216d211c2e28d75c087f52a7))
* **skills:** align all eight workflows with the CLI and test installed examples ([d0cc69a](https://github.com/opus-domini/faber/commit/d0cc69a48e086955de4279eee73e2339876be275))
* **skills:** delegate recovery to Faber and guard against embedded shell programs ([b3fdefa](https://github.com/opus-domini/faber/commit/b3fdefa7520fd81bc424ea0275813e74be0e4625))
* **skills:** require verified conflict reports for draft defaults ([9ff791b](https://github.com/opus-domini/faber/commit/9ff791b1e5a37b3d60714a3c5863debe8c98a80c))
* **skills:** verify draft effects before retrying interrupted edits (REV-020) ([a346251](https://github.com/opus-domini/faber/commit/a346251451819bae0e55371c268d778e559c305f))
* **skills:** verify editor support and scope before editing requirements ([5f3feaf](https://github.com/opus-domini/faber/commit/5f3feaf7d966a12bedca47e51c9318a61a30d8cf))
* **spec:** enforce draft prerequisites during concurrent creation ([15aa4a7](https://github.com/opus-domini/faber/commit/15aa4a72aee61d0f0672a74dfe18af4e7878c3d6))
* **spec:** guard draft authority, edits and source locations ([a1f6fa9](https://github.com/opus-domini/faber/commit/a1f6fa90d8ff2a9f51b2eec4394cc14f7caac73f))
* **spec:** protect visible draft fields and references across edits ([6213a08](https://github.com/opus-domini/faber/commit/6213a0806cbc91b0ce8bdbe10b8fbec3add1d5a1))
* **ui:** align criterion and result pills in the review view ([844faf3](https://github.com/opus-domini/faber/commit/844faf3645324ad8547849a7bb7ce289aa2c7c6a))
* **ui:** show absent records as plain text in the Read sidebar ([20bc165](https://github.com/opus-domini/faber/commit/20bc165b2041e58ecf5bad8c4ad0f5faa31bd8cc))
* **ui:** simplify acceptance criteria and number repeated When steps per scenario ([6764d2c](https://github.com/opus-domini/faber/commit/6764d2c8ba2916dcb1f017480a88838461cdb38c))


### Build

* **web:** update Vite+ to 1.11.1 and match its core version ([62f2045](https://github.com/opus-domini/faber/commit/62f2045e10b5a6d2602283d426b74efc8f62354e))


### Documentation

* **execution:** record native reconciliation and its limits (REV-020) ([818e5c2](https://github.com/opus-domini/faber/commit/818e5c2f7593907ac2ab8adc4051a4d20c171358))
* **execution:** record verification and the inconclusive agent screening ([6507661](https://github.com/opus-domini/faber/commit/650766164b781fb05b7cd7125341bf790a44969b))
* explain record authoring, recovery and per-operation adoption ([344b085](https://github.com/opus-domini/faber/commit/344b085f1f092f8daaab73f67e55854adbbb10b5))
* **plan:** define the approved nine milestones for record authoring ([4b6f8d6](https://github.com/opus-domini/faber/commit/4b6f8d6c6f405f28b19db9eda1f9afd2934af88b))
* **requirements:** document editing and recovery during the requirements pilot ([e5510ef](https://github.com/opus-domini/faber/commit/e5510efc92c16dcda3411996e89e8e00f4ebf164))
* **research:** compare CLI instructions and pre-publication authority ([9740260](https://github.com/opus-domini/faber/commit/9740260b27110d7ef382d1a5ab01eeebd328b3e3))
* **review:** record editor repairs and reassess the agent calibration ([03bfad6](https://github.com/opus-domini/faber/commit/03bfad640ca28ec6400e598009ea7758b915eeaf))
* **review:** record recovery evidence and the 180-session stopping decision ([a60c805](https://github.com/opus-domini/faber/commit/a60c805ae106adc561cac282582e28e2748be279))
* **review:** record repairs and reassess all 13 decision findings ([3568e81](https://github.com/opus-domini/faber/commit/3568e813cf4bc71a1826cf7a20384bde8caf4e99))
* **review:** record scope repairs and reassess all eight findings ([73c8d4a](https://github.com/opus-domini/faber/commit/73c8d4a508246934a6c7b0deedb47d8c2cf585b1))
* **review:** record the editor and screening audit ([a7ec1af](https://github.com/opus-domini/faber/commit/a7ec1af853074744509d320149dcf8211d9340c6))
* **spec:** approve record authoring scope and adoption per operation ([e6ddc9d](https://github.com/opus-domini/faber/commit/e6ddc9d55ff2cfe7443f42986fee390611a82415))
* **spec:** close the requirements editor pilot and resolve REV-020 ([dab8a3c](https://github.com/opus-domini/faber/commit/dab8a3c69c035353a7d5cde31198d83e367b2124))
* **spec:** define guarded requirements authoring and the agent study ([f487120](https://github.com/opus-domini/faber/commit/f487120baeb2a666aec78792ddf1afa98b8d01dc))
* **spec:** propose CLI authoring across all eight skills ([78bce07](https://github.com/opus-domini/faber/commit/78bce07ad710fa8fe076d6b9332ee3d3157b158a))
* **spec:** record execution and independent reassessment of record authoring ([6f8a2ae](https://github.com/opus-domini/faber/commit/6f8a2ae69ca006fbd9dc068e08872acf6589e86b))
* **spec:** record the installed command contract and adversarial re-evaluation ([371d055](https://github.com/opus-domini/faber/commit/371d055f6ad0281e971478e2c387479b19f27c82))
* **specs:** map historical goals, exclusions and risks to stable IDs ([80b939c](https://github.com/opus-domini/faber/commit/80b939ca1ca688816f27b294f6f9997228e4bd97))
* **specs:** convert requirements and plans to v6 and refresh execution pins ([9567bc1](https://github.com/opus-domini/faber/commit/9567bc1b02c6ce3e6e56620155979b075b546dd0))
* **specs:** convert ten historical specs and record local verification ([29651eb](https://github.com/opus-domini/faber/commit/29651eb02e07ac1d6422064bdb88b1243e434577))
* **specs:** record the scope contract and verified execution ([8570cad](https://github.com/opus-domini/faber/commit/8570cad3e0efb1db4873a64d30793c2021e6d4aa))
* **workflow:** teach scope links in installed guides and skills ([7c0b838](https://github.com/opus-domini/faber/commit/7c0b838fb137282a65fa44a2bc0355b0bc4a4934))
* **workflow:** teach the decision lifecycle in the guides and shared skills ([3b6ffcd](https://github.com/opus-domini/faber/commit/3b6ffcd8e68df8c44e10e23e415fef447f81876d))

## [0.5.0](https://github.com/opus-domini/faber/compare/v0.4.4...v0.5.0) (2026-12-18)

Follow a spec from its acceptance criteria through each milestone, execution event and review in `faber ui`. Filter the project table, read diagrams and explore scenario examples in the browser.

### ⚠ BREAKING CHANGES

* **Records** — Keep milestones and validation steps in `plan.md`. Move progress and evidence to `execution.md`. Each evaluation in `review.md` has its own ID and a shared Markdown index.
* **Criteria** — In `requirements.md`, replace single-line criteria with titled scenarios, scenario outlines or constraints. Each criterion keeps one ID for traceability and review.
* **Skills** — Use `faber-execution` in place of `faber-implement`.

Run `faber update` to refresh managed files. [Convert earlier records](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-renames-a-record) separately, then verify each spec with `faber status <id>`.

### Features

* **portal:** render diagrams with Mermaid 13 and link superseding decisions ([54d22f0](https://github.com/opus-domini/faber/commit/54d22f07301d1cad562a2926c117fbb5014a4b50))
* **records:** separate execution and index independent evaluations ([249ae40](https://github.com/opus-domini/faber/commit/249ae40567f8c28160664c4cc9f5dbf0cef0e810))
* **skills:** align the harness and guides with execution records ([829e999](https://github.com/opus-domini/faber/commit/829e9999dd298e47c2651810f78ae88899b7de22))
* **spec:** require structured acceptance criteria and expose them to the UI ([fa64100](https://github.com/opus-domini/faber/commit/fa641009ae8fd2e574db5ed622584a0321dd830d))
* **ui:** add a reusable keyboard-accessible select ([d2dcd8f](https://github.com/opus-domini/faber/commit/d2dcd8ff28cffed59f498394bbc2ea9f4d803dbf))
* **ui:** drive spec filtering, sorting and pagination from the URL ([a855c77](https://github.com/opus-domini/faber/commit/a855c77c6d5a336aae3503f188f9a74d20e82b1f))
* **ui:** expose the current branch or detached commit in project metadata ([903f28f](https://github.com/opus-domini/faber/commit/903f28f78041664d6811e9040f2c9043c28c8c88))
* **ui:** follow execution events and review decisions across records ([ff311ee](https://github.com/opus-domini/faber/commit/ff311ee4288a834d685f2efcec0046425279cd96))
* **ui:** improve record typography and track the current section ([1c3007f](https://github.com/opus-domini/faber/commit/1c3007f237f41e4ff850dad2a8b894ec75501209))
* **ui:** render Mermaid diagrams locally in spec records ([8fcc86c](https://github.com/opus-domini/faber/commit/8fcc86c6ed2aca6b066d0b9a9425e3d082fb89db))
* **ui:** render structured criteria and explore scenario examples ([62067c2](https://github.com/opus-domini/faber/commit/62067c21b3cff5a8a677b07738e2552117e7624b))
* **ui:** replace the spec list with a responsive table ([77f5214](https://github.com/opus-domini/faber/commit/77f5214ea1b75c4ba2e7d00af0125d31544aa320))
* **ui:** standardize pills and localize status labels ([8295c7c](https://github.com/opus-domini/faber/commit/8295c7c9522a037714b67f17e5241c3b927d7595))
* **ui:** unify the project header and add configurable auto-refresh ([553a917](https://github.com/opus-domini/faber/commit/553a91723bb1bbdb018746c6ddf7e99f6a10b9f6))


### Bug Fixes

* **harness:** align skills and guides with record validation ([b98df9f](https://github.com/opus-domini/faber/commit/b98df9f4669eecb368baeaa5ad9a78d23f8b016d))
* **records:** recheck dependencies before publishing drafts and edits ([c2023be](https://github.com/opus-domini/faber/commit/c2023beaf98ab3ecfd8ac46c9680016895c3920d))
* **records:** validate review proofs and preserve execution evidence ([4d0fa17](https://github.com/opus-domini/faber/commit/4d0fa17cbe2f348ffe1fe6a5338449c1323c15ca))
* **spec:** detect orphaned criteria and validate outline parameters ([bee26db](https://github.com/opus-domini/faber/commit/bee26db8ce460677e6a11e1d26882fe078863707))
* **specs:** restore historical evidence order, scope and traceability ([86bbf35](https://github.com/opus-domini/faber/commit/86bbf35bd0c822c47b83b2e85bb205da8dd70e1d))
* **specs:** restore required cases and outcomes in historical criteria ([c0deb70](https://github.com/opus-domini/faber/commit/c0deb7076bb1663c4a1708322ebc6dc24136d37c))
* **ui:** announce active filters and restore focus across breakpoints ([ada0c7b](https://github.com/opus-domini/faber/commit/ada0c7b4d29c3e5c04fbdf44ed58794cddaa6e8d))
* **ui:** keep redirect notices within their own history entry ([b52db51](https://github.com/opus-domini/faber/commit/b52db514ea01f2fb8081182c7ede19a049992f40))
* **ui:** keep review status, progress and navigation faithful to the records ([e5ed64a](https://github.com/opus-domini/faber/commit/e5ed64accde2cb53dc7620696361dc55e6ff6da8))
* **ui:** keep reviews navigable when a finding link is stale ([8d5e2fe](https://github.com/opus-domini/faber/commit/8d5e2fe8fc5209fde6bb69c2c881586ee793e7d1))
* **ui:** keep the active theme across pages when storage refuses writes ([ef9fe5a](https://github.com/opus-domini/faber/commit/ef9fe5ab39826e8f93c946fde70c86c5d7884aa8))
* **ui:** preserve criterion links, reading position and example focus ([4036fda](https://github.com/opus-domini/faber/commit/4036fda21a3cb62b35406e2824a1629520699c84))
* **ui:** show pending re-evaluations beside the latest verdict ([77c7891](https://github.com/opus-domini/faber/commit/77c78919e7a4a773f0ea88fa716fd5bf6bf7d61f))


### Performance

* **ui:** embed and serve compressed JavaScript assets ([85dc9ef](https://github.com/opus-domini/faber/commit/85dc9efbb1b88de56604781e74145fd1a791a657))


### Refactors

* **specs:** convert historical criteria and refresh execution baselines ([4ac8446](https://github.com/opus-domini/faber/commit/4ac8446b06875f507cdb8f240a77ccbea61802c7))
* **ui:** define semantic tokens for themes, type and layout ([d90c4a0](https://github.com/opus-domini/faber/commit/d90c4a0e25b15e502241e89bd762decf7ac162e9))
* **ui:** group core modules by responsibility and update bundle tooling ([0a648ab](https://github.com/opus-domini/faber/commit/0a648aba65a6c46f30475dfd5ee46e0cb8bbe099))
* **ui:** isolate record navigation and keep scroll local to each reader ([7eab15f](https://github.com/opus-domini/faber/commit/7eab15f4496a2e00a993d64016c42bb056add60d))
* **ui:** reuse list detail panels, status chips and progress meters ([0cdbcaf](https://github.com/opus-domini/faber/commit/0cdbcafd8fc950ed8226dde3d0ba34ed5cebe038))
* **ui:** scope list memory and scroll restoration to one interface ([9a1e267](https://github.com/opus-domini/faber/commit/9a1e267236e2762d2c796d40d31f23d05694abff))
* **ui:** separate overview panels, trace steps and evidence filters ([4537984](https://github.com/opus-domini/faber/commit/453798429ca79bc1b16160823cf15bcc55654c99))
* **ui:** separate presentation, route loaders and spec composition ([f42ba49](https://github.com/opus-domini/faber/commit/f42ba496398f1be7d84e97c8c3467ad172203ed2))
* **ui:** share project and spec readings at route boundaries ([c8c52a6](https://github.com/opus-domini/faber/commit/c8c52a62a7cf2d92bfd30ffaeff6aae1860b2941))
* **ui:** share select controls across spec filters and pagination ([88b09f4](https://github.com/opus-domini/faber/commit/88b09f45eeea2b6c18dd38be6b1c8229e73922ce))
* **ui:** split plan sections and test milestone selection independently ([7db6a92](https://github.com/opus-domini/faber/commit/7db6a92be8b961d021f1a84ef3e60e1512be9bf1))


### Documentation

* **comparison:** update workflow comparisons and product filters ([a136357](https://github.com/opus-domini/faber/commit/a136357bc74ef654f22b365caf0337531f6ed8a4))
* **specs:** convert the ten recorded initiatives and preserve review history ([78b4e95](https://github.com/opus-domini/faber/commit/78b4e951044301a793da1691e23faeb91a2282bb))
* **ui:** explain spec table filters and review status ([91006fa](https://github.com/opus-domini/faber/commit/91006fafc000eae635db59ffcf9980be08842913))
* **ui:** walk through a spec and align the guides with the record lifecycle ([ad367d7](https://github.com/opus-domini/faber/commit/ad367d724353e474d288ea842cedc2b3efd93095))
* **workflow:** teach structured criteria in the harness and reference ([ae74b3c](https://github.com/opus-domini/faber/commit/ae74b3cb46d9c4da79a0231af12b6f0c31ca88eb))

## [0.4.4](https://github.com/opus-domini/faber/compare/v0.4.3...v0.4.4) (2026-12-16)

This release fits `faber ui` to a desk, from 1024 to 1920 px, with specs at the length of real ones. A phone reads as before.

### Bug Fixes

* **ui:** a record reads whole on a desk: code breaks only at a space or after a slash, never at a hyphen; a block of code carries its line and is as wide as the prose beside it, which keeps a measure of 72 characters; a checklist shows its boxes, which no reader can change; and a wide table shows a shadow where it scrolls ([3e03263](https://github.com/opus-domini/faber/commit/3e03263e9d3cc253dd28a28bbd26cc4e202b1a14), [753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [bbcdd1a](https://github.com/opus-domini/faber/commit/bbcdd1a40a19e9c7f7c9fcfbf0602792c9488151))
* **ui:** on a desk, a view whose address chooses nothing opens its first row beside the list, in sight: the first open item of the milestone, the first criterion that does not pass, the latest entry ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [68010fe](https://github.com/opus-domini/faber/commit/68010fe541092cbdcec607855c32568f4833eced))
* **ui:** down a long record, its head stays right under the tabs, and a switch between the rendered record and its source keeps the place of the reader ([8f34edc](https://github.com/opus-domini/faber/commit/8f34edc04a8b29b1e059fd21cf52933b10d430dc), [dd86294](https://github.com/opus-domini/faber/commit/dd86294948b5a4a0bdaded8619e45d3253ae7559))
* **ui:** the Plan sets its index beside the checklist and the detail only where each keeps 420 px, brings the chosen milestone into sight, and under a filter says how many rows a group shows apart from how many are marked ([0fdf6d9](https://github.com/opus-domini/faber/commit/0fdf6d90964755d11ca58e2b96a2692e06e846cf), [68010fe](https://github.com/opus-domini/faber/commit/68010fe541092cbdcec607855c32568f4833eced), [986d0dc](https://github.com/opus-domini/faber/commit/986d0dce1d45dfa1efa8b31d701375d5ba4f5561))
* **ui:** the Trace shows the lists of an item and of a judgement, and opens an earlier judgement at three lines ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189))
* **ui:** the Evidence gives the whole entry the wider column from 1160 px, in the type of the records, and a filter keeps the chosen entry only while the list still holds it ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [bbcdd1a](https://github.com/opus-domini/faber/commit/bbcdd1a40a19e9c7f7c9fcfbf0602792c9488151))
* **ui:** the Review lines up its two groups of findings on one grid and shows the decision a later evaluation wrote. A finding that the address names opens under the heading of its group; at an evaluation that neither holds it open nor resolves it, the Review says so and leads to the evaluation that raised it ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [1afc13d](https://github.com/opus-domini/faber/commit/1afc13de5d509b9d1d66f42d2e918be37f47d73f))
* **ui:** the spec bar keeps its title and wraps its indicators, a row of a list shows up to three whole lines and the detail all of the text, every list marks a chosen row the same way, and the list of specs calls a spec unrecognized only when every record it holds is ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [15c2a36](https://github.com/opus-domini/faber/commit/15c2a364619c52be107d598e13b05d0c68319fce))
* **ui:** in a project that reads in Portuguese, the state Faber gives each record is a word of the interface and a count of one takes the singular. A verdict, a result or a decision that a record writes stays as written ([a7cb5d9](https://github.com/opus-domini/faber/commit/a7cb5d923d0e6e2fc8360515753da270bd1e0c46), [4c40e33](https://github.com/opus-domini/faber/commit/4c40e33538b8cc8a0c1b96935b6232bc1de68b82))


### Documentation

* **cli:** say what `faber ui` opens on a desk and in the list ([83b5266](https://github.com/opus-domini/faber/commit/83b526619bde96890ccec62cfe4d0175671a0ef6))

## [0.4.3](https://github.com/opus-domini/faber/compare/v0.4.2...v0.4.3) (2026-12-16)


### Features

* **ui:** `faber ui` serves the specs of a project as an interface in the browser, on `127.0.0.1` alone. It lists the specs, and for each one it shows an Overview, the Plan with each item and its history, the Trace from requirement to evidence, the Evidence, the Review and the records as written, with their sources. Each page reads the records as they are on disk, and the server writes nothing. The binary carries the interface, which loads nothing from the network ([f14c8c9](https://github.com/opus-domini/faber/commit/f14c8c9dbfe9aff6a5a9abef86a47548ad7d2b77), [ae6dd65](https://github.com/opus-domini/faber/commit/ae6dd6523c82be1625f82b55c73549bab57fe81d), [58d69eb](https://github.com/opus-domini/faber/commit/58d69ebb60050fb45fb2e0b2708ce78ca0c9a7a9), [b179f35](https://github.com/opus-domini/faber/commit/b179f35265a63183874a3ed65ba20be1a0e36f9d), [e9c18c7](https://github.com/opus-domini/faber/commit/e9c18c71988465eb224df25e56825408991b4512))
* **ui:** every choice is part of the address, so a copied address opens what was on the screen and Back undoes the choice. An address that names nothing opens the nearest view and says what it did not find. The labels follow the specs language (English or Brazilian Portuguese), the theme follows the system or the light or dark one chosen, and the interface works from the keyboard and fits a phone ([e7fb2e7](https://github.com/opus-domini/faber/commit/e7fb2e7308890c1a281fc24ad21fb1196405b5d5))
* **skills:** `faber-preview` opens a whole spec in `faber ui` ([f14c8c9](https://github.com/opus-domini/faber/commit/f14c8c9dbfe9aff6a5a9abef86a47548ad7d2b77))


### Bug Fixes

* **portal:** `faber docs serve` answers only a request for `127.0.0.1` or `localhost` on its own port, and only reads, so a page of another site cannot reach it through a name of its own ([c5b6f0f](https://github.com/opus-domini/faber/commit/c5b6f0f6e43f81524555955b1b13482cccb64a1d))
* **release:** every archive carries `THIRD_PARTY_NOTICES`, the license files of the Go standard library and of each Go module the binary links ([04b41a6](https://github.com/opus-domini/faber/commit/04b41a6951a89f491311e61b36e598a069194b5e), [0e88549](https://github.com/opus-domini/faber/commit/0e88549fa8bffc6f38e830be30a98358bb005f37))
* **spec:** `faber plan record` writes a middle dot in a phase or a revision as `&#183;`, so the fields of an evidence line stay apart ([43042fd](https://github.com/opus-domini/faber/commit/43042fd6212b573326fbb1aabd97966bb7fd0cdf))
* **safefs:** a write waits for another writer to finish before it fails ([0645395](https://github.com/opus-domini/faber/commit/06453958d781345add21f195c177dd99a8f3d5f0))


### Refactors

* **spec:** expose inspected passages and verify workspace ownership ([63c4a45](https://github.com/opus-domini/faber/commit/63c4a45f0e383b555c02f8a9ec7bb99bde3d1dd3))


### Build

* **deps:** move golangci-lint to v2.16.0 ([2d799c5](https://github.com/opus-domini/faber/commit/2d799c57ce501a7d1133412566dd900b1df39f6e))
* **deps:** move govulncheck to v1.11.0 ([3d1ac0f](https://github.com/opus-domini/faber/commit/3d1ac0f3e6c13acd78602edeff00a8200f749a92))
* **deps:** move release-please-action to v5.0.3 ([1d8e565](https://github.com/opus-domini/faber/commit/1d8e565ad690eabfca191901933849dd2a960f90))
* **ui:** build the interface with Vite+ and pin its supply chain: exact versions, the lockfile, and an SBOM of the interface on each release ([08b839d](https://github.com/opus-domini/faber/commit/08b839d8878f5557ed37aa7b24ff3e2cb90cb501))


### CI

* install agent-browser without its install script ([1935604](https://github.com/opus-domini/faber/commit/1935604354694e1f5bad50754639fb4c897aaadc))
* read the interface in a browser on every pull request, in the stable Chrome of the day ([08b839d](https://github.com/opus-domini/faber/commit/08b839d8878f5557ed37aa7b24ff3e2cb90cb501), [09f4baa](https://github.com/opus-domini/faber/commit/09f4baa571ae366d981ab182fa8e98e5a41ce4ae))


### Documentation

* follow a spec in the interface of `faber ui` ([4b220c9](https://github.com/opus-domini/faber/commit/4b220c9a8df1a0311dff05d24a467932a4d77e6a), [b9eb8b5](https://github.com/opus-domini/faber/commit/b9eb8b57d3b8488d86ce5986dc1874ca4d2ee1b5))
* **adr:** ADR 0012 serves the specs in an interface on loopback ([f14c8c9](https://github.com/opus-domini/faber/commit/f14c8c9dbfe9aff6a5a9abef86a47548ad7d2b77))
* **releasing:** name the two checks the ruleset requires ([164d559](https://github.com/opus-domini/faber/commit/164d5592e535284fed2424513110aebe2e2bf552))

## [0.4.2](https://github.com/opus-domini/faber/compare/v0.4.1...v0.4.2) (2026-12-15)

This release highlights shell sessions and every option of a shell command in the portal, and moves goldmark to v2.2.0.

### Bug Fixes

- A code block fenced as `console`, the name GitHub gives a shell session, is highlighted as one: the prompt stays quiet, the command after it stands out, and what it prints keeps the color of code. The portal read such a block with the grammar of HTML, so a word of the output in angle brackets could be colored as a tag. A `console` grammar of your own in `portal.languages` keeps its rules.
- An option with a hyphen in its name, such as `--dry-run`, has the color of an option, as `--force` has. The portal takes the rule Prism fixed on its branch v2, which has no release yet, and drops it when it moves to Prism 2.

### Build

- goldmark moves to v2.2.0, which fixes [yuin/goldmark#654](https://github.com/yuin/goldmark/issues/654), reported by Faber: a block tag name with one character after it at the end of a file started an HTML block. Faber reads every record as before.

### Upgrading

- Install 0.4.2 on every machine and in every CI job that runs `faber`, then run `faber update` in each repository. In a repository whose portal Faber records, it replaces `docs/assets/faber/portal.js` and `docs/assets/faber/theme.css` and writes their digests to `.faber.json`; the skills and your files are not touched. A repository without the portal gets nothing new.
- The portal asks jsDelivr for one more Prism component, `prism-shell-session.min.js` of Prism 1.30.0, with its integrity hash.

### Documentation

- [Know which part is yours](https://opus-domini.github.io/faber/#/project/documentation?id=know-which-part-is-yours) says that a `console` block is highlighted as a shell session.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.4.1](https://github.com/opus-domini/faber/compare/v0.4.0...v0.4.1) (2026-12-15)

This release gives the diagrams of the portal the colors of the site.

### Features

- A diagram takes its colors from the theme. `--accent` gives the border of a node, and the fill and border of a sequence actor and the fill of the box that names a loop are mixed from it, so a site that sets its accent gets diagrams of the same color. Twelve variables color the other roles, from `--diagram-node-fill` to `--diagram-secondary`, in any notation CSS reads, such as `hsl()`, `oklch()` or `color-mix()`. The text of a class diagram, a state transition and a chart follows `--diagram-text` in a softer shade. A value that is no color leaves its role with the shipped color, and the console names the variable once. [Color the diagrams](https://opus-domini.github.io/faber/#/project/documentation?id=color-the-diagrams) lists them.
- A site that keeps the shipped accent and sets none of the new variables draws its diagrams as before.

### Bug Fixes

- A heading that opens a quote or a notice, or that follows the label of a notice, no longer keeps the space it has above it on the page.

### Upgrading

- Install 0.4.1 on every machine and in every CI job that runs `faber`, then run `faber update` in each repository. In a repository whose portal Faber records, it replaces `docs/assets/faber/theme.css` and `docs/assets/faber/mermaid.js` and writes their digests to `.faber.json`; the skills and your files are not touched. A repository without the portal gets nothing new.
- A site that sets `--accent` sees its diagrams take that color. Read each page that has a diagram. The text of a diagram stays light on dark fills: give a fill of your own a dark color. A light accent keeps the text of an actor readable, and a node that carries a `classDef` keeps the colors its diagram gives it.

### Documentation

- [Color the diagrams](https://opus-domini.github.io/faber/#/project/documentation?id=color-the-diagrams) lists each variable, what it colors and its shipped value. `TestDocsNameEveryDiagramVariable` holds that table to the shipped theme.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.4.0](https://github.com/opus-domini/faber/compare/v0.3.1...v0.4.0) (2026-12-15)

This release moves the portal to the latest stable Docsify, Prism and Mermaid, and makes Faber stay on the latest stable version of everything it ships and builds with.

### Breaking Changes

- The portal loads Docsify 5.1.0, where it loaded 4.13.1. The anchor of a heading is now made from the heading as written: a sign taken out between two spaces, such as an em dash or an ampersand, leaves two hyphens. `A — B` was `#a-b` and is `#a--b`, so a link to such a heading must be written again. A paragraph of raw HTML with the class `tip` becomes `callout important`, and `warn` becomes `callout tip`. A plugin of `portal.plugins` is yours to try against Docsify 5.
- The portal loads Mermaid 12.4.1, where it loaded 11.12.0. A flowchart, a state diagram and a class diagram are laid out by ELK, the layout Mermaid 12 chooses: straight edges, and each edge label on a row or a column of its own. A diagram drawn for the earlier layout can get wider or taller. To keep the earlier layout for one diagram, start its block with frontmatter that sets `layout: dagre`, as [Write notices and diagrams](https://opus-domini.github.io/faber/#/project/documentation?id=write-notices-and-diagrams) shows.
- Mermaid 12 needs a browser that runs ES2024, such as Safari 17.4 or later. When Mermaid cannot load, each diagram stays on the page as the text of its source.

### Features

- The portal loads Prism 1.30.0, where it loaded 1.29.0.
- A quote whose first line is `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]` becomes a notice of that kind, as on GitHub, with the kind written above it in the language of the site. A caution takes `--danger-accent`, which a style sheet of your own can set.
- A link to a section scrolls smoothly and moves the focus to the heading. The `\` key hides and shows the navigation outside a field, and on a phone the page behind the open navigation waits until it closes.
- A page that does not exist shows the page `_404.md` of the site when it has one.
- The `faber-docs` skill tells an agent that the portal lays out diagrams with ELK while GitHub's preview can place them differently, how to keep dagre for one diagram, and to read each diagram it changes at the width of a laptop.

### Bug Fixes

- A search result opens the heading it names when the heading holds a sign that Docsify takes out of its anchor.

### Upgrading

- Install 0.4.0 on every machine and in every CI job that runs `faber`, then run `faber update` in each repository. It moves the recorded portal files, the `faber-docs` skill and `.faber.json`; your files are not touched.
- Read each page that has a diagram, and follow each link of your pages that points at a heading with a dash or an ampersand in it.
- An entry of `portal.languages` keeps the version written in its address until you move it to Prism 1.30.0, with its new integrity hash.
- [When a release moves the libraries of the portal](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-moves-the-libraries-of-the-portal) lists what a team checks.

### Documentation

- [ADR 0010](https://opus-domini.github.io/faber/#/internals/adr/0010-latest-stable-versions) records that Faber ships and builds with the latest stable version of every third-party thing it pins, what counts as the latest stable version, the hold, and the cost of ELK measured on this site.
- [Releasing](https://opus-domini.github.io/faber/#/internals/releasing?id=a-version-behind-holds-the-release) says what a maintainer does when a version holds a release.

### Build

- goldmark moves to v2, GoReleaser to v2.20.6 and Cosign to v3.1.6, the two last with fixes of advisories of their own.
- The workflows install golangci-lint and govulncheck through the Makefile, which refuses a binary of another version than the one it pins.
- `make versions-check` compares every pinned version and its advisories with their sources. A release counts seven days after its publication, or at once when it fixes an advisory. It runs every week, where it keeps one issue open while a version is behind, and on every release pull request, where a version behind stops the merge.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.3.1](https://github.com/opus-domini/faber/compare/v0.3.0...v0.3.1) (2026-12-14)

This release corrects one sentence of the `faber-docs` skill.

### Bug Fixes

- The `faber-docs` skill said that the portal sets `theme: 'base'` in `docs/index.html`. The script of the portal that draws the diagrams sets it, and since 0.3.0 `docs/index.html` holds your choices alone. The skill now says that the portal draws every diagram with Mermaid's `base` theme, and keeps its advice: leave `theme: dark` out of a diagram.

### Upgrading

- Run `faber update` in each repository. It replaces `.agents/skills/faber-docs/SKILL.md` and writes the new digest to `.faber.json`.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.3.0](https://github.com/opus-domini/faber/compare/v0.2.0...v0.3.0) (2026-12-14)

This release makes Faber keep the documentation portal it creates. The site is divided by path: `docs/index.html` and your pages are yours, and the eight files in `docs/assets/faber/` are Faber's. `.faber.json` records them, `faber update` keeps them current and `faber check` verifies them.

### Breaking Changes

- `.faber.json` moves to schema 4, which records the portal files. `faber update` writes it, and from that commit on a binary of 0.2.0 or earlier refuses the repository with `upgrade faber first` and changes no file. Move the version your CI installs in the same push.
- `faber docs init` stops with exit 1 on a portal that an earlier release created, where it used to report `Nothing to create`. It names `docs/index.html` and the steps that hand the site over. That site keeps working as it is, and no command changes it.
- `faber docs init` is refused when the harness is on another release than the binary, as `faber update` already was for an older binary. Run `faber update` first.

### Features

- `faber docs init` writes the portal in two parts and records Faber's part in `.faber.json`. Your part is `docs/index.html`, the sidebar, the home page and the decision catalog. Faber's part is the theme, the loader and the scripts in `docs/assets/faber/`. See [Know which part is yours](https://opus-domini.github.io/faber/#/project/documentation?id=know-which-part-is-yours).
- `faber update` brings a recorded portal to the release in the same run as the skills. A portal file edited since Faber wrote it is a conflict that stops the update before any write. See [A conflict in the portal](https://opus-domini.github.io/faber/#/guides/upgrades?id=a-conflict-in-the-portal).
- `faber check` holds the portal files to the shipped ones, with the skills: nineteen managed files in a repository with a portal.
- `faber docs eject` takes the portal back. `.faber.json` stops recording the files, none is deleted or changed, and the whole site is yours from then on. See [Take the portal back](https://opus-domini.github.io/faber/#/project/documentation?id=take-the-portal-back).
- `docs/index.html` carries only your choices: the title and the link preview as static HTML, and the name, logo and repository link in `window.$docsify`, where your value wins over the shipped one. `portal.plugins` and `portal.languages` load a plugin of your own and another language for syntax highlighting.
- A style sheet of your own, linked after the theme, sets its variables. One variable, `--accent`, moves every tint of the theme, and `--warn-accent` every wash of a warning.
- `portal.fonts: false` is for a site that may not call Google Fonts. The site then shows a font of the reader's system.
- When Docsify cannot load, the site says so and points to the Markdown files, where it used to stay blank.

### Upgrading

- Install 0.3.0 on every machine and in every CI job that runs `faber` in the repository, then run `faber update` in each repository. The skills did not change in this release, so the update writes `.faber.json` alone.
- In a repository with a portal from an earlier release, choose one of two. To receive the portal from Faber from now on, follow [Hand an earlier portal to Faber](https://opus-domini.github.io/faber/#/guides/upgrades?id=hand-an-earlier-portal-to-faber): rename `docs/index.html`, run `faber docs init`, carry your title, logo and links into the new file and remove the files the earlier release wrote. To keep the site as your own, do nothing: `faber docs check` and `faber docs serve` work as before.
- If you changed `docs/assets/css/theme.css` or a script in `docs/assets/js/`, move that change to a style sheet or a script of your own before you remove the file. A recorded portal file stays as Faber wrote it.

### Documentation

- [ADR 0009](https://opus-domini.github.io/faber/#/internals/adr/0009-portal-ownership) records who owns each part of the portal and the alternatives that were set aside.
- [Living documentation](https://opus-domini.github.io/faber/#/project/documentation) shows where each change to the site goes, and [the manifest reference](https://opus-domini.github.io/faber/#/reference/manifest?id=who-owns-what) lists the nineteen files Faber may own.
- [The CLI reference](https://opus-domini.github.io/faber/#/reference/cli?id=faber-docs) lists what `faber docs init` checks before it writes.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.2.0](https://github.com/opus-domini/faber/compare/v0.1.0...v0.2.0) (2026-12-14)

This release gives every thing one word. The unit of work is a spec, and each of its records carries one word in its skill, its command and its file: requirements, research, plan and review.

### Breaking Changes

- The unit of work is a spec: one dated directory under `specs/`. `faber spec new` creates it once, with the draft of its requirements. A slug already in use is refused with the ID of the spec that has it.
- `faber spec list`, `faber spec show` and `faber spec check` are now `faber requirements list`, `show` and `check`. The record is `requirements.md`, its first line is `<!-- faber:requirements v1 -->`, and the skill `faber-specify` is `faber-requirements`.
- `new` on research, plan and review adds the record to a spec that exists. A slug that matches no spec is refused, where it used to start a second directory.
- The JSON of `faber status` names the record `requirements`, where it said `spec`.

### Features

- `faber requirements new` writes the requirements draft for a spec that has none yet, such as one that began with research. See [Start a spec](https://opus-domini.github.io/faber/#/reference/cli?id=start-a-spec).
- `faber update` removes a managed file that the release no longer ships and names it in the preview and in the report. A file edited since Faber installed it is a conflict that stops the update. See [When a release retires a file](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-retires-a-file).
- `.faber.json` accepts only the files Faber installs: a file of a `faber-*` skill or `specs/README.md`. Every command refuses a manifest that lists another path. See [Who owns what](https://opus-domini.github.io/faber/#/reference/manifest?id=who-owns-what).

### Bug Fixes

- `faber check` passes on an intact harness from an earlier release when the new binary ships a skill that release never had. It reports how many files the update will change and hints at `faber update --dry-run`.
- `faber check` fails when `.faber.json` names the release of the binary and no longer records what that release installed, for example after a skill was deleted together with its entry.

### Upgrading

- Run `faber update` in each repository. It installs `faber-requirements` and removes `faber-specify`.
- Where an agent reads the skills through links, such as `.claude/skills/`, run the link block of [Connect your agent](https://opus-domini.github.io/faber/#/workflow/harness?id=connect-your-agent) again. It drops the link to the retired skill and creates the new one.
- Rename each `spec.md` to `requirements.md` and change its first line to `<!-- faber:requirements v1 -->`. Until then `faber status` shows the requirements of that spec as absent and its plan and review as invalid. Do it before running `faber spec new` or `faber requirements new` for that spec. See [When a release renames a record](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-renames-a-record).
- In scripts and team notes, `faber spec list`, `show` and `check` become `faber requirements list`, `show` and `check`, and `faber-specify` becomes `faber-requirements`.

### Documentation

- [ADR 0008](https://opus-domini.github.io/faber/#/internals/adr/0008-one-word-per-record) records the vocabulary and amends ADR 0006 and ADR 0007.
- [Specs](https://opus-domini.github.io/faber/#/project/specs) replaces the page about initiatives and shows one criterion across three records.
- The comparison page maps the words other tools use for the same change in [One change, other names](https://opus-domini.github.io/faber/#/getting-started/comparison?id=one-change-other-names).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.1.0](https://github.com/opus-domini/faber/compare/v0.0.3...v0.1.0) (2026-12-14)

This release gives each setup command one job. `faber init` adopts a project once, `faber config` holds its settings, `faber work prepare` readies a clone and `faber check` verifies integrity.

### Breaking Changes

- `faber init` runs once. In a project that already uses Faber it writes nothing and exits 1 with `this project already uses Faber`.
- `faber check` reports integrity only. The line with the harness version and the languages is gone, and so are `harness_version` and `project` in its JSON.
- `faber update` reports files and versions. Its text and its JSON no longer carry the languages.

### Features

- `faber config show` prints the languages of `docs/` and `specs/`, and `faber config set` changes them. A change applies to what is written afterwards: existing pages and records keep their language. See [faber config](https://opus-domini.github.io/faber/#/reference/cli?id=faber-config).
- `faber work prepare` makes `.work/` ready in a new clone and restores its `.gitignore` rule. See [Prepare a new clone](https://opus-domini.github.io/faber/#/project/workspace?id=prepare-a-new-clone).
- A documentation site created with `faber docs init` keeps the current page visible in the sidebar on a direct visit. A site that already exists keeps its own files.

### Bug Fixes

- A project that lost the `.gitignore` rule for `.work/` gets it back with `faber work prepare`. The hint used to name `faber init`, which refused the workspace Faber itself had prepared.

### Upgrading

- Run `faber update` in each repository to receive the new skills. They read the documentation language from `faber config show`.
- Where a script or a note ran `faber init` a second time, use `faber config set` to change a language and `faber work prepare` in a new clone.
- A script that read `project` from `faber check --json` reads `faber config show --json` instead.

### Documentation

- The README and the adoption guide point to [Sator](https://opus-domini.github.io/sator/) for a new Go or TypeScript project.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.0.3](https://github.com/opus-domini/faber/compare/v0.0.2...v0.0.3) (2026-12-13)

This release gives every command one output layout and moves what was mechanical in the skills into the CLI.

### Features

- Every report has the same parts in the same order: a title, rows in aligned columns, the result and then hints. A record is named once and its lines are cited as `L7`. The [CLI reference](https://opus-domini.github.io/faber/#/reference/cli?id=text-output) describes the layout.
- `faber check` names the installed harness version and the languages of `docs/` and `specs/` under its title, and as `harness_version` and `project` in JSON. It answers from any subdirectory.
- The skills no longer read `.faber.json`. A record is written in the language its draft names, and `faber check` answers the rest. They also lose shell recipes and the rules a check already enforces. [What a skill leaves to the CLI](https://opus-domini.github.io/faber/#/reference/skills?id=what-a-skill-leaves-to-the-cli) lists the boundary.
- A harness older than the binary still passes `faber check`, now with a hint to run `faber update --dry-run`.

### Bug Fixes

- `faber preview check` refuses a preview when Git does not ignore `.work/`, and when its banner still shows the placeholder instead of the source record. A path that does not exist gets a plain message.

### Upgrading

- Run `faber update` in each repository to receive the new skills.
- Text output changed in every command. A script that reads it should use `--json`, whose structure is the same: `faber check --json` only gained two fields.

### Documentation

- The output shown in the README and the guides is now compared with what the commands print, so an example cannot drift from the binary.
- Examples no longer name a Faber version.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.0.2](https://github.com/opus-domini/faber/compare/v0.0.1...v0.0.2) (2026-12-13)

This release makes the diagrams readable at normal zoom and gives a plain message for a flag value of the wrong type.

### Features

- A documentation site created with `faber docs init` draws sequence diagrams in the site's colors and at the same text size as its flowcharts. A site that already exists keeps its own theme file.

### Bug Fixes

- A flag value of the wrong type gets a plain message, such as `must be an integer`, instead of a Go parsing error.

### Documentation

- The workflow diagram in the README and on the [documentation home](https://opus-domini.github.io/faber/) is drawn in two rows and stays readable without zooming.
- Seven new diagrams, among them [the review loop](https://opus-domini.github.io/faber/#/workflow/review?id=close-the-loop), [the states of a record](https://opus-domini.github.io/faber/#/reference/cli?id=record-states) and [what a release signature covers](https://opus-domini.github.io/faber/#/internals/releasing?id=verify-a-downloaded-release).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## 0.0.1 (2026-12-13)

Faber gives engineers and AI agents a shared workflow for changing software in an existing repository. Keep your own language, build system and tests.

### Features

- Run `faber init` to install eight `faber-*` skills, prepare a private workspace and verify the installation.
- Create and check specifications, research, plans, reviews and architecture decisions with the CLI.
- Record test evidence against acceptance criteria. Resume work with `faber status` and keep earlier findings when reviewing a fix.
- Add an optional documentation site with `faber docs init` and [compare engineering workflows](https://opus-domini.github.io/faber/#/getting-started/comparison).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)
