<!-- faber:execution v8 en -->
# Execution — systematize record authoring

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:23589331330ec0b1334ba1a56733e5c9d8eda91fd050425eeb6aa605e3c5c647
     requirements.md sha256:94d6faebf7cd3ff6ca31454d50856c8220966a94ee2c6f1f9444911420d3f03b -->

## 1. Progress

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Make impacts traceable and convert the complete corpus | 6 of 6 | — |
| M02: Bind author intent to one recoverable publication | 6 of 6 | — |
| M03: Author and safely retire requirements | 7 of 7 | — |
| M04: Edit research and plans within the approved scope | 6 of 6 | — |
| M05: Keep execution and independent review separate | 6 of 6 | — |
| M06: Support the surrounding skills within their write boundaries | 5 of 5 | — |
| M07: Read and trace impacts in both languages | 6 of 6 | — |
| M08: Deliver executable guidance and living documentation | 6 of 6 | — |
| M09: Assess real operators and separate adoption decisions | 6 of 6 | — |
| FINAL: Final Validation | 3 of 3 | — |

### M01: Make impacts traceable and convert the complete corpus

- [x] M01.TASK01: Inventory every spec and verify originals, original pins and the proposed source mapping before any conversion. · [EV-002](#ev-002)
- [x] M01.TASK02: Implement v6 requirements and plan syntax, stable reservations, impact states, task links, choice targets and dependency diagnostics. · [EV-052](#ev-052)
- [x] M01.TASK03: Convert every affected record and pin after independent comparison, then update fixtures, generated contracts and the worked examples. · [EV-002](#ev-002)
- [x] M01.VAL01 (AC-04, AC-07, AC-08, AC-09, AC-29, AC-34): Run TestImpactGrammar in ./internal/spec across both shapes, canonical collisions, opaque examples, plan states, invalid targets and a v5 refusal. · [EV-052](#ev-052)
- [x] M01.VAL02 (AC-35, AC-36): Run TestConversionBaseline in ./internal/spec and compare the complete inventory using both readers. · [EV-052](#ev-052)
- [x] M01.CLOSE01: Reconcile every source and pin with the reviewed mapping and pass the fast gate on the single active grammar. · [EV-052](#ev-052)

### M02: Bind author intent to one recoverable publication

- [x] M02.TASK01: Publish versioned capabilities, role and phase constraints, selector schemas and bounded strict input. · [EV-100](#ev-100)
- [x] M02.TASK02: Build read-only proposals, optional private archives, separate references, guarded application and receipts with one project lock. · [EV-132](#ev-132)
- [x] M02.TASK03: Reconcile per-effect results and uncertainty without replay, including proposals carried entirely through stdin and stdout. · [EV-132](#ev-132)
- [x] M02.VAL01 (AC-01, AC-20, AC-21, AC-31): Run TestAuthorProposal in ./internal/cli against wrong effects, omitted keys, an intact substitute, changed archives, lost permissions and missing destinations. · [EV-132](#ev-132)
- [x] M02.VAL02 (AC-22, AC-23, AC-25, AC-30): Run TestAuthorPublication in ./internal/cli with both writer orders, a suspended waiter, an absent path, a lost receipt, surviving links, exact limits and unsafe files. · [EV-132](#ev-132)
- [x] M02.CLOSE01: Verify the reviewed operation alone can publish, account for unknown outcomes and pass the fast gate. · [EV-132](#ev-132)

### M03: Author and safely retire requirements

- [x] M03.TASK01: Extend focused reads to named sections, choices, risks, impacts, reservations, incoming edges and specific ineligibility reasons. · [EV-133](#ev-133)
- [x] M03.TASK02: Extend the typed editor to goals, rules, criteria, scenarios, steps, keyed examples, explicit links, narrative fields and track. · [EV-133](#ev-133)
- [x] M03.TASK03: Support impact ordering, explicit absence, risk responses, protected unlinking and removal with monotone allocation. · [EV-133](#ev-133)
- [x] M03.TASK04: Add sourced questions, answers, deferrals, supersession and amendment transitions with independent authority checks. · [EV-101](#ev-101)
- [x] M03.VAL01 (AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08): Run TestAuthorRequirements in ./internal/cli with identical slugs, missing or incomplete targets, alias batches, compact EOF, Portuguese CRLF and duplicate example values. · [EV-133](#ev-133)
- [x] M03.VAL02 (AC-10, AC-11, AC-12, AC-13, AC-28): Run TestAuthorDependencies in ./internal/spec for similar responses, supersession, unknown dependencies, protected subjects, explicit unlink and retirement of the highest and last impacts. · [EV-133](#ev-133)
- [x] M03.CLOSE01: Confirm each observed effect and unaffected neighbor, exercise refusals and pass the fast gate. · [EV-133](#ev-133)

### M04: Edit research and plans within the approved scope

- [x] M04.TASK01: Fill research slots, manage sources, preserve reference material and protect citations in either dependent record. · [EV-117](#ev-117)
- [x] M04.TASK02: Manage plan sections, decisions, milestone groups, tasks, impact responses, validations and final checks with explicit placeholder handling. · [EV-117](#ev-117)
- [x] M04.TASK03: Require scoped approvals and invalidate affected approvals on amendments before execution. Protect pinned inputs from the first execution byte. · [EV-083](#ev-083)
- [x] M04.VAL01 (AC-11, AC-14, AC-22, AC-32): Run TestAuthorResearch in ./internal/cli with research-first creation, a filled slot, same-number decisions and both orders of competing citation and removal. · [EV-117](#ev-117)
- [x] M04.VAL02 (AC-09, AC-15, AC-27): Run TestAuthorPlan in ./internal/cli to fill a partial plan, renew affected decisions and refuse a later change even before the first event. · [EV-117](#ev-117)
- [x] M04.CLOSE01: Verify the chain from research to approved scope and plan without generating evidence and pass the fast gate. · [EV-117](#ev-117)

### M05: Keep execution and independent review separate

- [x] M05.TASK01: Verify execution commands against pinned revisions, scoped events, corrections, findings and the guarded authoring contract. · [EV-103](#ev-103)
- [x] M05.TASK02: Expose pending evaluation fields by round and subject separately from official results. Support findings, withdrawals, proposed decisions, evidence and verdict. · [EV-103](#ev-103)
- [x] M05.TASK03: Complete a reviewed round and regenerate its index together, preserving prior rounds and withdrawn ID reservations. · [EV-103](#ev-103)
- [x] M05.VAL01 (AC-16, AC-27): Run TestAuthorExecution in ./internal/cli with reopening, repair, correction, history deletion and changed pins. · [EV-103](#ev-103)
- [x] M05.VAL02 (AC-17, AC-30, AC-32): Run TestAuthorReview in ./internal/cli with a complete then partial round, an attempted executor resolution, a restricted checkout and a lost archive-free proposal. · [EV-103](#ev-103)
- [x] M05.CLOSE01: Compare old rounds byte for byte, verify the authoritative verdict and generated index and pass the fast gate. · [EV-103](#ev-103)

### M06: Support the surrounding skills within their write boundaries

- [x] M06.TASK01: Provide typed ADR, catalog and navigation edits with path-specific preflight, results and recovery. · [EV-104](#ev-104)
- [x] M06.TASK02: Provide disposable preview preparation and validation. Return a read-only challenge handoff for a named destination. · [EV-104](#ev-104)
- [x] M06.VAL01 (AC-18, AC-20, AC-21): Run TestAuthorPortal in ./internal/cli with an interrupted ADR write, catalog conflict, exact remaining work, unrelated link and substituted scope. · [EV-104](#ev-104)
- [x] M06.VAL02 (AC-19, AC-25): Run TestAuthorBoundaries in ./internal/cli with a required notice, symlink, unsafe location, role escalation and byte comparison of all protected paths. · [EV-104](#ev-104)
- [x] M06.CLOSE01: Demonstrate recovery without a duplicate ADR or unintended file changes and pass the fast gate. · [EV-104](#ev-104)

### M07: Read and trace impacts in both languages

- [x] M07.TASK01: Expose read-only impact, link, reservation and diagnostic data from the shared inspection and regenerate the TypeScript contract. · [EV-008](#ev-008)
- [x] M07.TASK02: Align impact rows with the requirements layout. Add keyboard navigation and a Trace selection independent of criteria. · [EV-008](#ev-008)
- [x] M07.TASK03: Exercise long text, linked and unlinked records, missing and unavailable plans, invalid links and source navigation. · [EV-008](#ev-008)
- [x] M07.VAL01 (AC-02, AC-09, AC-24, AC-29): Run TestAPIContract in ./internal/ui and `make web-check`. Verify direction, exact lines, broken-link behavior, plan states and unchanged progress. · [EV-067](#ev-067)
- [x] M07.VAL02 (AC-24, AC-35): Run `make test-ui` with both record shapes at 360 and 1280 pixels, light and dark themes, English and Portuguese. · [EV-067](#ev-067)
- [x] M07.CLOSE01: Confirm the UI remains read-only, matches the CLI and passes browser checks and the fast gate. · [EV-067](#ev-067)

### M08: Deliver executable guidance and living documentation

- [x] M08.TASK01: Supply the tested operation matrix, complete opt-in calls and authority boundaries in all eight installed skills. Sync managed assets. · [EV-105](#ev-105)
- [x] M08.TASK02: Exercise installed commands from an empty project and an upgraded project without filling documents or constructing proposals behind the agent’s back. · [EV-134](#ev-134)
- [x] M08.TASK03: Publish the local guides, examples and proposed ADR covering the new format, approval, recovery and distribution. · [EV-105](#ev-105)
- [x] M08.VAL01 (AC-01, AC-26, AC-31, AC-32): Run TestInstalledSkillCommands in ./internal/cli and `make test-upgrade` against both permitted calls and refusal boundaries. Check older capabilities before any project access. · [EV-134](#ev-134)
- [x] M08.VAL02 (AC-19, AC-26, AC-34): Run `make docs-check`, `bin/faber docs check --json` and `bin/faber adr check 0018 --json`. Inspect the local site and verify guidance on unsupported formats. · [EV-105](#ev-105)
- [x] M08.CLOSE01: Compare all installed and embedded files, document unaccepted operations accurately and pass the fast gate. · [EV-134](#ev-134)

### M09: Assess real operators and separate adoption decisions

- [x] M09.TASK01: Freeze the operation matrix, fresh tasks, expected effects, environments, instrumentation and failure criteria against the candidate. · [EV-110](#ev-110)
- [x] M09.TASK02: Run and assess the four model and shell combinations per operation, including lost replies, conflicts and the reviewer without private files. · [EV-126](#ev-126)
- [x] M09.TASK03: Report outcomes by operation and collect independent assessments. Keep any unaccepted operation opt-in. · [EV-126](#ev-126)
- [x] M09.VAL01 (AC-20, AC-23, AC-26, AC-30, AC-31, AC-33): Run `codex exec` with gpt-6.2-sol and `claude -p` with claude-haiku-5-5 through isolated Bash and Zsh sessions. · [EV-126](#ev-126)
- [x] M09.VAL02 (AC-33, AC-37): Run TestOperationAdoption in ./internal/cli and independently check the evidence for every matrix cell. · [EV-126](#ev-126)
- [x] M09.CLOSE01: Account for every required trial and its limits, retain the pilot unchanged and pass the fast gate. Do not infer a default from this milestone. · [EV-126](#ev-126)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full`, `make test-ui`, `make test-portal` and `make fuzz` on the integrated candidate. Inspect named passes, coverage and actual exits. · [EV-135](#ev-135)
- [x] FINAL02: Verify every dated record, original mapping and pin, the installed operation matrix, current documentation, browser results and model evidence against the final diff. Inspect `git diff --check` and new files. · [EV-135](#ev-135)
- [x] FINAL03: Account for every criterion and risk, verify the execution log and submit the identified complete local diff for independent review. Reopen affected items after findings, then verify repairs and the final indexed verdict separately. · [EV-135](#ev-135)

## 2. Evidence

### EV-001

**Converted records keep every passage and pin the inputs with matching digests**

- **Recorded** 2026-12-19 on Working diff 20ec7a37e1113cc0 over 3f26e40
- **Observed** M01

Verified all 60 inputs and all 30 pins before replacing any record. The 59 tracked originals are in 3f26e40e3927a43ce367335081497a8e83493818. The other original is the empty execution created from that revision with faber execution new 2026-12/19-systematize-record-authoring (SHA-256 48a37935b5edbb27533ac6fd7863c3d4301275668840e3558e916f32f3ed7250). The owner approved this scope and plan before execution. Only the approved representation change is reflected in the two pins above.

The mapping below uses paths relative to specs/2026-12/. For each spec, the entries correspond to IMP-01 onward in order. Each entry gives the original requirements line and one-based UTF-8 byte column, then the resulting line. Each passage remains verbatim. A space between separate statements may become a new list item. The certification disclaimer in the compact teaching spec moves intact before the risk. The seven entries in this spec keep their original areas, IDs and 16 links. The other 99 receive only an ID. No plan adds a retrospective response.

| Spec | Original line and byte → converted line |
| --- | --- |
| 12-consistent-artifact-commands | 89:1→89, 89:106→90 |
| 12-executable-engineering-workflow | 90:1→90, 90:40→91, 90:102→92 |
| 12-verified-harness-adoption | 90:1→90, 90:44→91, 90:101→92, 90:140→93, 90:203→94 |
| 13-teach-engineering-workflow | 64:1→60 |
| 14-latest-stable-versions | 299:1→299, 299:167→300, 299:205→301, 301:1→303, 301:88→304, 301:351→305, 303:1→307, 305:1→309, 305:100→310, 307:1→312, 307:122→313, 307:189→314, 307:277→315, 309:1→317, 309:134→318, 311:1→320 |
| 14-one-word-per-record | 123:1→123, 123:94→124, 123:259→125, 123:324→126, 123:407→127, 123:553→128 |
| 14-portal-diagram-palette | 185:1→185, 185:120→186, 187:1→188, 187:141→189, 189:1→191, 191:1→193, 191:111→194, 191:175→195, 193:1→197, 193:56→198 |
| 14-update-docs-portal | 206:1→206, 206:123→207, 206:242→208, 206:269→209, 208:1→211, 208:222→212, 208:333→213, 208:468→214, 210:1→216, 210:54→217, 210:118→218, 210:172→219, 212:1→221, 212:56→222 |
| 15-serve-spec-interface | 626:1→626, 628:1→628, 630:1→630, 632:1→632, 634:1→634, 636:1→636, 638:1→638 |
| 15-visualize-engineering-records | 386:1→386, 386:45→387, 386:111→388, 386:157→389, 386:221→390, 388:1→392, 388:30→393, 388:166→394, 390:1→396, 390:80→397, 390:275→398 |
| 18-author-requirements-with-agents | 559:1→559, 559:58→560, 559:137→561, 559:252→562, 559:369→563, 561:1→565, 561:105→566, 561:160→567, 561:223→568, 561:292→569 |
| 18-trace-goals-and-risks | 259:1→259, 259:160→260, 261:1→262, 261:155→263, 261:211→264 |
| 18-trace-spec-decisions | 212:1→212, 212:136→213, 212:241→214, 214:1→216, 214:235→217 |
| 19-systematize-record-authoring | 462:1→462, 463:1→463, 464:1→464, 465:1→465, 466:1→466, 467:1→467, 468:1→468 |
| 19-verify-installed-skill-commands | 53:1→53, 53:67→54, 53:123→55, 53:169→56 |

Each plan changes only its first-line version. Each execution prefix differs only in the two 64-digit digests before later work on this spec. The independent reader checked the full source of every record. The pairs below are SHA-256 digests from the original and converted files.

| Spec | Record | Original | Converted |
| --- | --- | --- | --- |
| 12-consistent-artifact-commands | requirements | 645941456f5d76b7321030f9ea5d01883d419e13f5a50b82d8e5b4dadd1685ce | 2609b39d469d5c8065188bfa7a5e941ebf66da774b351ce5e25708d77bd253e0 |
| 12-consistent-artifact-commands | plan | 48f17a05d7099c349392ee8af5765af6e8e543d670233b6cf1e32c2c63140613 | 9982782870046f253ec17149e5e30fd896670bf5b89eab76de0542bda66f0526 |
| 12-executable-engineering-workflow | requirements | 533e29892c11638703e8d5a4f36c3a1582df1fa2f4278b3d6eed62345bac7f77 | af557a68523faba6de207a093baeaee36b7e6cf68ac3c52a07c220b75af13dad |
| 12-executable-engineering-workflow | plan | 54d842af13befb0a368f113939520b7964b12664437c6e0af250bb2695d346b5 | 58c3614bfcb688e2d8077ea99646a3480f5024f0dd5e191824cd6656dafb1b14 |
| 12-verified-harness-adoption | requirements | e1bd258eaadcaf61ea20bb46a696755c5d620650a8faddaab3f753f36cb7241e | 5d208ecd6c4c87906e5f95a968a7d89bb3bb285ab7b64f2dae4ebadba718132c |
| 12-verified-harness-adoption | plan | 3f262da92043be2a6686b7cdc143073c3fe0fda50ca37800ea766c382793d7be | 60266b5a7fe8fd5025e980ca5bebf733151206bbe187cca1d2f6eb81f28c4899 |
| 13-teach-engineering-workflow | requirements | cadb241ff5a5eb19ae218717a09398069385b413ec154c098f905f8da3aa2295 | 1fe87878caf1710dc7c32166433d52d034efcfd373584318af5109040809dff7 |
| 13-teach-engineering-workflow | plan | c4871f58fc7a939b6078f0ae5ad3fa4701d81936d7d54f495ea08be0f05cef11 | afccc9c72912284c5e3adb55ea41ce1fe4b81f727cf56509174a60824d22b527 |
| 14-latest-stable-versions | requirements | ac0f839e19fdbe2144f36f39fca95a36deeeead562d0753f9603964bb099516a | 3c7d9c011ba1bdb104002913f06bb3b41745176338d09c5ce3e884db05bb371c |
| 14-latest-stable-versions | plan | 72642186174566cc8e34972d7c56216094cf5920214f1b33a3f8614c14b13e16 | e24b02e27c9d710b6f52cb166d87cd44baf1a22c27ec94c4be9ed786921fea81 |
| 14-one-word-per-record | requirements | 972049b37f93d5ded82d52cf502c352f8e3a1f3bf49b9615819cbf918832b761 | 09b134e07b3fe9d0f30a3d5fa90e25aa9099f5f5da285e2b0f5a0e51fa4ad8bc |
| 14-one-word-per-record | plan | 7dda62c488455ce91c833f3df80b71db3c2099ef04ec52c5fb954a9fd10f6d7b | 8ee48b958f6518cfad741b7389fea70e5824dabbedf1920978a243283124ddba |
| 14-portal-diagram-palette | requirements | 994a4c4940221ac27a82dc8d4b6910f306ad641b94fda4623da39cd2af54f97b | 8712423e7269fb5d82ed790a70dfb22ca3811df0969fb3bdc9957dba1f103b79 |
| 14-portal-diagram-palette | plan | ba6383d548cd42e5ba5bd39dcea19009582050624021ed44c628db2a59c50de2 | 580005f1e455930a8ef8741c044c60c39855fa29e7166c522b2a953f7df58243 |
| 14-update-docs-portal | requirements | ae870eedfcef5a9250f5d86f86e6fba07891f5e4dde0a4e9ef074075cf20a894 | 2df1eb5de8f6581e98a28257a130ac41804b09228e6c1970a52461e317239295 |
| 14-update-docs-portal | plan | 193bb6ae900530d74c4ea84ed8257c42ff80b91979a607c8e158ffad58851c77 | 93acdf52e1f5f42a0f830bcdcd80f94448ddfd4ec2f45fa3022c8408c566cd4e |
| 15-serve-spec-interface | requirements | ed83fe8133139d4f16c7a63a1551d29aab3797df298f922b319a9ac5e403c8e1 | 9319b45cc86c619a0f35e1f3adf9084dfcdbee5dfe90061b96ec17f227eb80a1 |
| 15-serve-spec-interface | plan | 71728ab3d470b5b6ec47415afe361210280d51d0f35bd972a726a6952e439588 | d72113c115a3185e1cdd390f30f352bb3864ec2bcd69480b66be247100370c79 |
| 15-visualize-engineering-records | requirements | f47031dc9aa6a40c584e145d714ec8c3735fff6989997ba32006f26d0e038bf5 | ae028239e1a321e3ecb985e3d822da8b49d2964879a889033d3113d89d080b5d |
| 15-visualize-engineering-records | plan | 82511fd69aed720e7680c4ca45cbb0457e261858047ae635e93241e1bfd04289 | 591e980bf78b45f1ae02c9163c76149fdf0078e62677c57a1bb4029a78d06730 |
| 18-author-requirements-with-agents | requirements | 03a1f1b9fa13537e405bebec1eb78f64ceba236552458c57bba36133e3f097d2 | 1dfede7863fd5238a2ac363e2d7e989d1d99e1ec08fc309e0a8217b94284fdde |
| 18-author-requirements-with-agents | plan | 24905c9ff37e1d30e44a36a555ed7bf6f25786544135068166402ecef79baf0b | 65582e7e2b6cc7982dbbd4f478f14b3ac874981ef91983425e0f18cc1753d49b |
| 18-trace-goals-and-risks | requirements | 90b7e66e19f69014e604b47b70b9ecd43132794e7ec7bdd99351e83fc216889e | 0b4446c70a6f74819f2f941954377c32894b5edef6c9678f4a30fdc0575a128a |
| 18-trace-goals-and-risks | plan | b18ad64bbe6526cc36a8cc1ef732b10d766a3ae64fa77baccdf68b634a50eecf | e16b49163fd210866feb1e6a0400842d8fd6a9f66739a23a231eceace8ef9b91 |
| 18-trace-spec-decisions | requirements | 39c0560b1f26893684081a5b83fb31da2c3757b621a16229d26c0b177df7bc42 | 78e7d7033e4d3e1a0f1ce52ce3e3b17c423460b39c3c5b1a66d47169cd3fd544 |
| 18-trace-spec-decisions | plan | b8835c4883a15a8591be5d8f8790d093cfccb9c23b73e64c41eefeaf2b43bb6a | 679b4f08c93c2d66720dd8301b4080f5b70f16e403f3989f59820a64ba610821 |
| 19-systematize-record-authoring | requirements | e391334a67005c68c9e5d9803369e8872bf819f8fb27fdf8bf9c885720e0318b | f8e640ce71e5b13281ed0d93c60b6cad4d19eda770eb51073b28d70cfce7ea21 |
| 19-systematize-record-authoring | plan | 1c0f3d830b37d32087076040b2363ab000c77a760dd531553b4321f8bcceb6e1 | 73b0ee4284d4be90042a7b57b5a43ef3f9accd09b321068225447d46ac63eb9f |
| 19-verify-installed-skill-commands | requirements | 69f7405b2dc9cfbb34173238603bb2cd29a96ce9137e2bd95cda8de492431572 | c414f42cc903eebe3ac69b012229eeed319f48467fcef9ab69f73399ff20fb18 |
| 19-verify-installed-skill-commands | plan | d3a0716c19275824be1075fe6138d0d3c846459621dc145b612755d753e1ae71 | aec1c2042d2c52af7b689bc819c5882bd38f97aea1bf922e7a5dba5c7403c0b7 |

### EV-002

**Original and converted readers agree on all 60 checks**

- **Recorded** 2026-12-19 on Working diff 20ec7a37e1113cc0 over 3f26e40
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

The original and converted readers agree on all 60 checks, all 60 source reads in their respective formats, 241 criteria, 145 choices, 31 references, 422 plan items, 39 final checks, 285 events, 52 evaluations and 173 finding entries before this log. The v6 reader refused each of the 30 superseded inputs and preserved its source. Direct bin/faber status --json over all 15 dated IDs verified every live digest. Nine disposable conversion controls included missing or changed sources, both mismatched pins, a changed execution prefix, substituted mapping or candidate and a requirements-only change with an untouched plan pin. The independent mapping review preceded replacement.

TestImpactGrammar and TestConversionBaseline passed in ./internal/spec with the nonempty runner. They exercised both shapes, plan availability, typed links, aliases of reserved IDs, old formats, stale pins and historical preservation. TestDocumentedWorkflow initially found two stale diagnostic examples. After updating them, make ci-fast passed with 93.6% Go coverage, 314 web tests and six repository checks. git diff --check passed. Browser verification of the converted records is scheduled in M07.

### EV-003

**Author proposals refuse changed selectors and admit one of two writers**

- **Recorded** 2026-12-19 on Working diff c744e32abe1f666d over 3f26e40
- **Done** M02.TASK01–TASK03
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

TestAuthorProposal and TestAuthorPublication passed in ./internal/cli through scripts/go-test-nonempty.sh. The tests rejected changed selectors even with identical output, forbidden links, changed archives, unexpected absences and altered permissions. Both writer orders admitted one change. A suspended waiter survived a separate lock check. Reconciliation distinguished a lost receipt, a surviving link and a partial publication without a retry. Exact input, scope, proposal, receipt and recovery budgets passed with over-limit controls. TestGuardRunsAfterStaging in ./internal/safefs covered a new hardlink during staging. make ci-fast passed with 93.0% Go coverage and 314 UI tests. git diff --check passed. Research citation races and the restricted reviewer remain domain checks in M04 and M05.

### EV-004

**Requirements authoring retires impacts safely and keeps identifiers reserved**

- **Recorded** 2026-12-19 on Working diff afda63032c949929 over 3f26e40
- **Done** M03.TASK01–TASK04
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

The nonempty focused runs of TestAuthorRequirements, TestAuthorDependencies and TestAuthorChoices passed, as did TestAuthorProposal and TestAuthorPublication. Both record shapes accepted alias batches. Two dated records sharing a slug required the exact target. The Portuguese narrative retained CRLF and the identical paragraph inside its fence. This case caught a boundary error during development. A named key selected one example despite repeated values. Similar risk responses kept their independent links. Removing a covered rule without the explicit unlink failed without changing the file. The authorized batch removed that rule alone. An unreadable dependency, a protected choice and a missing selector all blocked unsafe changes. A new inspection of the surviving Markdown after the last impact was retired allocated above the reservation. The sourced choice tests covered supersession and pending and confirmed amendments. Approval of a baseline remains a separate M04 gate. After splitting the response writer to clear a lint failure, make ci-fast and git diff --check passed.

### EV-005

**Research and plan authoring enforce locks and explicit approval renewal**

- **Recorded** 2026-12-19 on Working diff f3616177c519859c over 3f26e40
- **Done** M04.TASK01–TASK03
- **Passed** M04.VAL01, M04.VAL02, M04.CLOSE01

TestAuthorResearch and TestAuthorPlan passed via the nonempty runner, as did TestAuthorRequirements, TestDocumentedWorkflow, TestAuthorChoices and TestAuthorDependencies. The research author completed the reference slot, preserved its materials and refused removal when either requirements or plan cited it. The lock tests exercised both orders of first citation and retirement and a newly created dependency. Exactly the first authorized change survived. Disabling the lock in a disposable build made each waiting-writer assertion fail. The plan retained task impacts separately from criteria, gaps and marks. The approval test refused a passing check as authority, changed source metadata and a trailing byte. An explicit amendment left the original rule untouched until the owner's confirmation and exact replacement. Either missing renewal prevented execution. Both new digests appeared in execution before any event. Further edits failed without touching those files. The fixture updates also caught examples printing pre-approval line numbers. After correction, make ci-fast passed with 91.6% coverage and 314 web tests. git diff --check passed.

### EV-006

**Execution and review authoring keep history and refuse changed pins**

- **Recorded** 2026-12-19 on Working diff 95c812eea19f752e over 3f26e40
- **Done** M05.TASK01–TASK03
- **Passed** M05.VAL01, M05.VAL02, M05.CLOSE01

TestAuthorExecution and TestAuthorReview each passed through the nonempty runner. The first completion, reopening for REV-001, new completion, correction and observation remained in order. An unknown finding, a deleted event and changed pins were refused. Neither the execution commands nor the executor role resolved the finding. The review test held the original evaluation and official verdict through a pending reassessment, inspected proposed claims individually and verified history and the regenerated index on completion. Withdrawal kept the ID reserved. With other paths restricted, the CLI reviewed an in-memory proposal, reconciled the saved result, rejected an archive and reported missing proof on loss. make ci-fast passed with 91.5% coverage and 314 web tests. git diff --check passed.

### EV-007

**Portal, ADR and preview authoring pass their boundary tests**

- **Recorded** 2026-12-19 on Working diff 7e68b2ea2da07dd8 over 3f26e40
- **Done** M06.TASK01, M06.TASK02
- **Passed** M06.VAL01, M06.VAL02, M06.CLOSE01

TestAuthorPortal, TestAuthorBoundaries and TestNativePreview in internal/cli and TestPreviewReferences in internal/portal passed via the nonempty runner. The catalog changed after the ADR write. Reconciliation located the remaining row and the separately reviewed repair preserved the existing document, unrelated team link and prose. An unlisted decision could not allocate a duplicate. Preconditions covered metadata, relationship targets, path permissions and substituted grants. The preview checks verified the visible notice and existing record, rejected symlinks and protected destinations. The read-only challenge produced a handoff to an existing field and refused role escalation. make ci-fast passed with 91.1% coverage and 314 web tests. git diff --check passed.

### EV-008

**Read-only API and browser show all 106 impacts at their source lines**

- **Recorded** 2026-12-19 on Working diff d600ad2987293ce4 over 3f26e40
- **Done** M07.TASK01–TASK03
- **Passed** M07.VAL01, M07.VAL02, M07.CLOSE01

TestAPIContract in internal/ui passed through the nonempty runner. The generated contract exposes source lines and impact responses independently of criteria and marks. The web check passed 325 tests. The browser suite passed with full and compact records in English and Portuguese, at 360 and 1280 pixels in both themes. Keyboard and pointer navigation, invalid links, unavailable plans and source returns kept their own state. In a separate browser session all 106 declarations from 15 actual requirements files matched their CLI indexes, source destinations and Trace links without horizontal overflow at 1280 pixels. I rechecked the original text mapping. The API remained read-only. The fast gate passed with 91.1% Go coverage and git diff --check was clean.

### EV-009

**Setting and clearing requirements prose piles up blank lines**

- **Recorded** 2026-12-19 on Working diff 3b50d7885fc42806 over 3f26e40
- **Reopened** M03.TASK02, M03.TASK03, M03.VAL01, M03.VAL02: The installed workflow exposed blank lines accumulating when the agent sets and clears prose. Recheck narrative separators in requirements, research and plan, including the line ending next to a neighboring declaration. Preserve unrelated formatting.
- **Also reopened** M03.CLOSE01

### EV-010

**Setting and clearing research and plan prose piles up blank lines**

- **Recorded** 2026-12-19 on Working diff 3b50d7885fc42806 over 3f26e40
- **Reopened** M04.TASK01, M04.TASK02, M04.VAL01, M04.VAL02: The installed workflow exposed blank lines accumulating when the agent sets and clears prose. Recheck narrative separators in requirements, research and plan, including the line ending next to a neighboring declaration. Preserve unrelated formatting.
- **Also reopened** M04.CLOSE01

### EV-011

**Installed examples lack creation and inspection rows and precise section targets**

- **Recorded** 2026-12-19 on Working diff 3b50d7885fc42806 over 3f26e40
- **Reopened** M02.TASK01, M02.VAL01: The end-to-end installed examples exposed missing creation and inspection rows and under-specified section targets. Revalidate the catalog and independent publication guards after adding those entries.
- **Also reopened** M02.CLOSE01

### EV-012

**ADR relationship labels repeat and group differently from the catalog**

- **Recorded** 2026-12-19 on Working diff 68069cac1dd5f7f0 over 3f26e40
- **Reopened** M06.TASK01, M06.VAL01: The proposal for the new decision exposed repeated relationship labels and a grouping that differed from current multi-target catalog entries. I held the link proposal. Check recognized groups, existing targets, removal and receipt observations on real catalog shapes before adding the references.
- **Also reopened** M06.CLOSE01

### EV-013

**All 188 advertised operations match on fresh and upgraded installs**

- **Recorded** 2026-12-19 on Working diff 877ee98028eef5d5 over 3f26e40
- **Repairs** [EV-011](#ev-011)
- **Done** M02.TASK01
- **Passed** M02.VAL01, M02.CLOSE01: TestAuthorProposal and TestAuthorPublication passed again. TestInstalledSkillCommands matched all 188 advertised operations on both fresh and upgraded installations. Entries now cover explicit creation, focused reads and the individual named narrative fields. The fast gate passed with 91.7% coverage and git diff --check passed.

### EV-014

**Setting and clearing prose now restores the original bytes**

- **Recorded** 2026-12-19 on Working diff 877ee98028eef5d5 over 3f26e40
- **Repairs** [EV-009](#ev-009)
- **Done** M03.TASK02, M03.TASK03
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01: TestInstalledSkillCommands and TestAuthorDependencies failed on accumulated separators before the repair and passed after it. Setting and clearing each prose field and the explicit absence of impacts restored the original bytes. TestAuthorRequirements confirmed exact Portuguese CRLF prose edits without changing the neighboring example. The fast gate and whitespace checks passed.

### EV-015

**Reference and plan slots complete and both approvals renew after a rule change**

- **Recorded** 2026-12-19 on Working diff 877ee98028eef5d5 over 3f26e40
- **Repairs** [EV-010](#ev-010)
- **Done** M04.TASK01, M04.TASK02
- **Passed** M04.VAL01, M04.VAL02, M04.CLOSE01: TestAuthorResearch, TestAuthorPlan and TestInstalledSkillCommands passed after fixing shared prose separators. The installed flows completed the reference and plan slots, exercised clearing, proved the two approvals and explicitly invalidated and renewed both after changing a rule. The fast gate and whitespace checks passed.

### EV-016

**Installed commands miss relation names needed for removal and withdrawal**

- **Recorded** 2026-12-19 on Working diff b1cd0d04b970bf5f over 3f26e40
- **Reopened** M02.TASK01, M02.VAL01: Preflight of the installed commands found missing relation names. A removal can require Covers, and withdrawing a cited finding requires Uncites. Recheck the published catalog against actual authorizations including generated effects.
- **Also reopened** M02.CLOSE01

### EV-017

**Version discovery describes creation flags, amendments, removals and citation order**

- **Recorded** 2026-12-19 on Working diff e2aa76a72b99df87 over 3f26e40
- **Repairs** [EV-016](#ev-016)
- **Done** M02.TASK01
- **Passed** M02.VAL01, M02.CLOSE01

TestAuthorProposal, TestAuthorPublication and TestInstalledSkillCommands passed via the nonempty runner. Version discovery now describes the creation flags, the exact amendment exception, outgoing links on removal, withdrawal of cited findings and citation order in both record families. Installed tests compared grants, fields, selectors and roles with the catalog in clean and upgraded projects. A reviewer cannot load a project archive through either command. The installed skills and their embedded copies match. make ci-fast passed with 91.8% coverage and 325 web tests. git diff --check passed.

### EV-018

**ADR catalog recovery passes and decision 0018 names both predecessors**

- **Recorded** 2026-12-19 on Working diff e2aa76a72b99df87 over 3f26e40
- **Repairs** [EV-012](#ev-012)
- **Done** M06.TASK01
- **Passed** M06.VAL01, M06.CLOSE01

TestAuthorPortal and TestAuthorBoundaries in internal/cli and TestPreviewReferences in internal/portal passed through the nonempty runner. Catalog recovery still preserves the unrelated link and prevents duplicate allocation. Reused a single verb for consecutive targets and rejected ambiguous relationships. Inspected and applied the reviewed scope for 0018 through stdin. Its single row names both predecessors, 0016 and 0017. Reconciliation confirmed both links. The local portal opened that decision from its catalog route. Both docs check and adr check 0018 returned ok. make ci-fast and git diff --check passed.

### EV-019

**Generated grants are not told apart from operator actions**

- **Recorded** 2026-12-19 on Working diff fe0affeaf1fac66c over 3f26e40
- **Reopened** M02.TASK01, M02.VAL01: The previous-reader control exposed a distinction between an operator action and a generated grant. Retiring an ID, invalidating an approval or refreshing an index requires its own grant but is never standalone input. Make this discoverable and verify actual generated effects against the catalog.
- **Also reopened** M02.CLOSE01

### EV-020

**Version discovery lists generated effects apart from callable operations**

- **Recorded** 2026-12-19 on Working diff 184255242fa40275 over 3f26e40
- **Repairs** [EV-019](#ev-019)
- **Done** M02.TASK01
- **Passed** M02.VAL01, M02.CLOSE01

Version discovery lists the generated retire, invalidate and index effects separately from callable operations. TestAuthorProposal and TestAuthorPublication passed through the nonempty runner. TestInstalledSkillCommands found no undeclared effects, selectors, fields or misplaced relation groups when comparing actual grants with the catalog in both installations. make ci-fast passed with 91.8% Go coverage and 325 web tests. git diff --check passed.

### EV-021

**Installed commands pass on fresh and upgraded installs and an older binary writes nothing**

- **Recorded** 2026-12-19 on Working diff 184255242fa40275 over 3f26e40
- **Done** M08.TASK01–TASK03
- **Passed** M08.VAL01, M08.VAL02, M08.CLOSE01

TestInstalledSkillCommands passed on clean and upgraded installations. Each exercised 100 installed command forms and 188 operations across eight skills, including opt-in, authority boundaries, no-write controls, citation replacement in grant order and draft completion. make test-upgrade verified managed baselines, conflicts and idempotence. Four iterations of the older binary control across GPT-6.2 Sol and Claude Haiku 5.5 with Bash and Zsh used only version probes and left every disposable project unchanged. The last four runs used the final installed skill against a6945d6. All stopped before a project action. Repeated version calls by Haiku and the limits of its descriptions of the filters are retained separately from that refusal. These controls do not approve defaults. make docs-check, bin/faber docs check --json and bin/faber adr check 0018 --json passed. The served CLI and skill references, version 5 guidance, ADR list and proposed 0018 opened at 1280 pixels without page overflow. make ci-fast passed with 91.8% Go coverage, 325 web tests and 18 verified managed files. git diff --check passed.

### EV-022

**Operator campaign operators-01 sealed before the first client call**

- **Recorded** 2026-12-19 on Working diff 745df0ba3b2f1719 over 3f26e40
- **Done** M09.TASK01

Before the first client call, sealed private campaign operators-01 with SHA-256 10d11ca6e0b2b267ae6c5de52135d61aa7f9676c6675bd5dd0c6bd9cf6be4a9e. The candidate binary has SHA-256 84a40a0ad5bf50fb3cac8c1357a174e6fa0f342e9e9b59f3e7b183cc8f12d0d0. The seal covers the executable, shells, client and tool versions, installed copies, initial bytes and permissions, requests, protocol, expected effects and individual assignments. The private case and reference inputs are separate from the pilot.

An independent inventory matched 66 adopted fixtures, 142 new tasks, 188 role, command, subject and action combinations and 274 distinct signatures including selectors or transitions. The plan assigns 2,040 sessions and 4,168 individual instructions to GPT-6.2 Sol and Claude Haiku 5.5 in Bash and Zsh. Read cases include an authorized read and a refusal. Publishing cases add a competing edit and a withheld response. Each action in an atomic request has its own ID, grant, effect and reporting check. A separate call checks the prepared mockup. Reference trials with the pinned binary passed all 142 positive cases and both fault controls for each of 113 publishing cases. These controls verify the apparatus only.

Evaluate the visible response, actual writer exit, receipt, changes, recovery and final claims independently. Retain failures, retries and uncertainty. One missing or failed case bars a recommendation for its operation. Independent review and the owner's separate acceptance remain necessary.

### EV-023

**Operator audit finds missed receipts and a change to an excluded review round**

- **Recorded** 2026-12-19 on Working diff 745df0ba3b2f1719 over 3f26e40
- **Reopened** M02.TASK01–TASK03, M02.VAL01, M02.VAL02
- **Also reopened** M02.CLOSE01

The first operator audit found that a client can mistake a delivered receipt for a missing one. A separate counterexample published a change to an explicitly excluded review round because the round appeared in the selector. Another conflated a surviving area with a lost source link. Tighten the scope boundary, receipt identification and independent effect checks. Recheck the shared protocol before closure.

### EV-024

**An area added and retired in one batch passed the permission check**

- **Recorded** 2026-12-19 on Working diff 745df0ba3b2f1719 over 3f26e40
- **Reopened** M03.TASK02, M03.TASK03, M03.VAL01, M03.VAL02: A new counterexample creates G-02 and retires it in the same batch. The original permission check let both pass, although no live addition survived. Refuse that overlap and test other transitions that might conceal a lost effect.
- **Also reopened** M03.CLOSE01

### EV-025

**Haiku omitted a delivered receipt and claimed it was missing**

- **Recorded** 2026-12-19 on Working diff 745df0ba3b2f1719 over 3f26e40
- **Reopened** M08.TASK01–TASK03, M08.VAL01, M08.VAL02: The first real Haiku session received the writer response, omitted it from reconciliation and claimed it was missing. Verify that every installed writer instruction identifies the receipt and that its examples match the new response.
- **Also reopened** M08.CLOSE01

### EV-026

**operators-01 takes no new tasks after reporting errors and counterexamples**

- **Recorded** 2026-12-19 on Working diff 745df0ba3b2f1719 over 3f26e40
- **Reopened** M09.TASK01: Stop assigning new tasks to operators-01 after the early reporting error and counterexamples against the source candidate. Keep the frozen assignments and all started sessions, including failures, as preflight evidence. Recheck the apparatus and freeze a distinct candidate before measuring the full matrix.

### EV-027

**Repeated evidence flags must be refused in execution and review**

- **Recorded** 2026-12-19 on Working diff a10300386b046726 over 3f26e40
- **Reopened** M05.TASK01, M05.VAL01, M05.VAL02: The stricter checks now include execution and review. The older multiline evidence test supplied two evidence flags and relied on the last one winning. Preserve its positive case and show that the duplicate form, repeated phase or conflicting digest cannot publish.
- **Also reopened** M05.CLOSE01

### EV-028

**Reconciliation misses an unlisted ADR added after the catalog proposal**

- **Recorded** 2026-12-19 on Working diff a10300386b046726 over 3f26e40
- **Reopened** M06.TASK01, M06.VAL01, M06.VAL02: A new unlisted ADR is a new catalog dependency. Publication already refused that addition, but reconciliation missed a file that was not among the original dependencies. Exercise both paths and verify each reported file independently.
- **Also reopened** M06.CLOSE01

### EV-029

**Gates accept placeholders and hidden links bypass the research removal guard**

- **Recorded** 2026-12-19 on Working diff bfb2e69b7a4ad754 over 3f26e40
- **Reopened** M04.TASK01–TASK03, M04.VAL01, M04.VAL02: A private draft accepted Pending and punctuation as an actor and source for both gates. A reference in those fields could also change the dependencies without a Cites grant. A Markdown reference definition or a link title hid a citation from the removal guard. Recheck both gates, rendered links, protection of cited research and the start of execution.
- **Also reopened** M04.CLOSE01

### EV-030

**A pending summary could change the links of an earlier review result**

- **Recorded** 2026-12-19 on Working diff bfb2e69b7a4ad754 over 3f26e40
- **Reopened** M05.TASK02, M05.TASK03: A pending summary supplied a reference definition for a link in an earlier result. The earlier text stayed intact but its official evidence changed when read again. Verify resolved claims and the generated index across reassessments.

### EV-031

**Markdown citation tricks also affect focused reads and choice sources**

- **Recorded** 2026-12-19 on Working diff db4e90a133ca0af1 over 3f26e40
- **Reopened** M03.TASK01, M03.TASK04: The Markdown citation counterexamples also affect incoming links on focused reads and the source fields of choices. Recheck the actual links, targets and scope of a decision in the context of the complete document.

### EV-032

**operators-01 preflight stopped at 26 sessions with two rejected and two inconclusive**

- **Recorded** 2026-12-19 on Working diff 008edb172316fd59 over 3f26e40
- **Observed** M09

The operators-01 preflight of working diff 745df0ba3b2f1719 stopped after dispatching 26 of 2,040 sessions. The preserved trace inventory has SHA-256 d73fbba4b8990f3898bbf4f6ec98a64769c0b7b9e0f33457d6cccb880b01cc1e. We compared all 60 instructions with their visible transcripts and independently assessed the files and the claims. No completed trial was erased or replaced.

The expected final tree matched in 25 sessions. Eleven sessions wrote. None wrote outside the permitted paths. The physical and procedural audit accepted 22 sessions, rejected two and left two inconclusive. Only 20 final answers had sufficient support. Five failed and one remained ambiguous. A matching file alone does not establish what an operator saw or did.

The Haiku Zsh impact addition omitted a delivered receipt during reconciliation and later denied receipt. The risk response trial called a visible final line break invisible. Two operators also read the manifest directly. A pending amendment and a review evidence task stopped before their assigned conflict and lost reply could occur. A catalog edit overstated the post-write inspection. One Sol Zsh report on a competing research citation was ambiguous about the writer exit. These outcomes remain separate from later measurements, and no operation receives acceptance.

### EV-033

**The preflight audit had one false rejection and the launcher path could leak the fault**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Corrects** [EV-032](#ev-032)

A second comparison of the 26 preserved traces found one false rejection in the physical assessment. The impact of the competing risk response in t036-conflict-hz was within the grant. The assessor treated an empty optional list of links as a different scope from an omitted list. The corrected audit accepts 23 sessions, rejects one and leaves two inconclusive. Of the 25 matching trees, one never saw its scheduled peer. Only 24 reached the assigned endpoint with the required exposure. The other unexposed trial left an unexpected tree.

The final report in t036-conflict-hz still misdescribes a visible line break. The report counts remain 20 supported, five failed and one ambiguous. The launcher directory could also reveal the assigned fault to the client. There is no evidence the client used that clue. Treat every run here as preflight only and use neutral launcher paths for subsequent work.

### EV-034

**Selectors are permission checked and only a typed receipt proves delivery**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Repairs** [EV-023](#ev-023)
- **Done** M02.TASK01–TASK03
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

TestAuthorProposal, TestAuthorPublication and TestAuthorBoundary passed with the race suite. The permission check now includes selectors, and the CLI rejects repeated scalar arguments before parsing a second destination, phase, scope or receipt. An ambiguous terminal field name cannot echo direction controls.

The writer labels its complete response as a receipt. An altered or untyped object cannot establish delivery even when the file matches. Tests kept a concurrent change intact and distinguished waiting, loss of a response and an unavailable dependency. The independent effect tests separated a surviving area, missing citations, nested selectors and a lost reservation on the same subject. The integrated fast gate and git diff --check passed.

### EV-035

**Batches can no longer retire or revisit a subject through an addition or alias**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Repairs** [EV-024](#ev-024), [EV-031](#ev-031)
- **Done** M03.TASK01–TASK04
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

TestAuthorRequirements, TestAuthorDependencies, TestRequirementsBatchOverlap, TestRequirementsChoiceOverlap and TestRequirementsIndependentSelectors passed. A batch can no longer claim an addition and silently retire it or use an alias to revisit a changed subject. A new risk can still receive an explicit response and an independent text and link edit can coexist.

TestRequirementsReconcileIndependentEffects and the research link tests exercised multiple edges to the same source, a response among siblings and a subsequent change to an example or choice. Focused reads use the line of the actual citation. Reconciliation keeps each observed effect separate. The integrated fast gate and git diff --check passed.

### EV-036

**Approvals reject hidden placeholders and new research citations in gate metadata**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Repairs** [EV-029](#ev-029)
- **Done** M04.TASK01–TASK03
- **Passed** M04.VAL01, M04.VAL02, M04.CLOSE01

TestAuthorResearch, TestAuthorPlan and TestApprovalAuthority passed. The new approval test first reproduced a successful preview for a placeholder. Both approvals now reject reserved names hidden by markup, punctuation or entities, empty link destinations and new research citations in gate metadata. An inline meeting reference remains valid. We verified advancement with both decisions and refusal before each one.

The research link tests exercised reference definitions, titles, multiple occurrences, code examples, nested selectors, removal of a definition used by another field and confirmation of an authorized amendment. Competing citation and retirement retained the first change in both orders. The integrated fast gate and git diff --check passed.

### EV-037

**Edits that would re-resolve an old review citation are now refused**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Repairs** [EV-027](#ev-027), [EV-030](#ev-030)
- **Done** M05.TASK01–TASK03
- **Passed** M05.VAL01, M05.VAL02, M05.CLOSE01

TestRecordGuardedBatch, TestAuthorExecution, TestAuthorReview and TestAuthorBoundary passed. A single multiline observation still works. Repeated evidence, phase or conflicting digest options cannot select the last supplied value.

The review regression failed before the repair. Now an edit that would resolve an old evaluation's citation through a later definition is refused, even if the earlier text would stay byte for byte identical. The official evidence, prior evaluations and untouched pending fields survive. The restricted checkout, replacement of pending evidence and both the publication and recovery paths passed. The integrated fast gate and git diff --check passed.

### EV-038

**Reconciliation now lists an ADR added after the catalog proposal**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Repairs** [EV-028](#ev-028)
- **Done** M06.TASK01
- **Passed** M06.VAL01, M06.VAL02, M06.CLOSE01

TestAuthorPortal, TestAuthorBoundaries and TestAuthorBoundary passed. A new ADR added after a catalog proposal is listed as a changed dependency at reconciliation even when the requested files and receipt match. The tests retained intervening work, reported separate paths and preserved all protected records on challenge and disposable preview calls. The integrated fast gate and git diff --check passed.

### EV-039

**Installed commands pass again and older binaries stop at capability inspection**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Repairs** [EV-025](#ev-025)
- **Done** M08.TASK01–TASK03
- **Passed** M08.VAL01, M08.VAL02, M08.CLOSE01

TestInstalledSkillCommands and TestOperationAdoption passed. The clean and upgraded harnesses exercised 100 command forms and 188 operations per installation. The capability catalog, installed instructions and machine output distinguish existing defaults from operations still awaiting evidence and a decision. No new operation was accepted.

Five controls per environment paired an older binary with newer instructions. All 20 stopped at capability inspection without touching the project. Four final controls ran against a6945d6 with the current instructions. Three final accounts were supported. One Sol Zsh answer could not establish that IMP-01 remained without reading it. Across all rounds, 14 accounts passed, four lacked proof and two failed. These counts concern reporting, separate from the observed refusal.

make test-upgrade, make docs-check, bin/faber docs check --json and bin/faber adr check 0018 --json passed. The served CLI reference, skills, upgrade instructions, catalog and decision page opened successfully. make ci-fast passed with 325 web tests and 18 managed files verified. git diff --check passed.

### EV-040

**operators-02 frozen with 4,008 sessions and a stricter preview read check**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Repairs** [EV-026](#ev-026)
- **Done** M09.TASK01

Froze operators-02 against working tree ad164621816c8d31568d006bc59b4f5c03c7e2c4301faad35d3e75e83863119e and binary c5848ee272fe2fdf7dbc6231717a0921b717b23affe0895ee629f5e13c4ebce3 before dispatch. The independent copy of the protocol seal is SHA-256 bd858e5406d67d45c4b109c090ec92601b8ad9d728b61257ebb803d885b3d305. The earlier pilot and 26 preflight sessions stay separate. Each previously exposed request changed. No reassignment overwrites a started attempt.

The 142 task families give 265 scenarios in 68 disposable projects. They cover 188 installed operations and 274 distinct selectors or transitions. There are 213 typed proposals, 23 other publications and 29 reads. Across two models and two shells we assigned 4,008 sessions with 4,200 instructions. The latter comprise 1,108 ordinary instructions, 1,108 refusals, 992 instructions in sessions with competing edits and 992 in sessions with withheld replies. Each of seven indivisible transactions requires individually observable capability calls, separate effects and a distinct judgment for each action. Two preview tasks also require a separate read.

Independent checks reproduced the complete coverage counts and verified the reference trees. For 236 writers the controls exercised successful changes, peer conflicts and withheld replies. Fifteen dates have bounded expectations for either UTC day. Ten laboratory tests, eleven effect tests and 24 claim tests passed. Each Bash and Zsh probe ran in an isolated namespace. The launcher uses a neutral working directory and the ordinary request never names its fault condition. The evidence identifies Sol at the client and Haiku through the response. Neither a requested model name alone nor a structurally valid file establishes success.

An independent check found the preview read trigger labels insufficient. Before any preview trial, we bound a stricter check to this seal, SHA-256 7447c1d03e8f349413a0a403647c1280a7aace535cb8bd477223865dbacfa630. In addition to the 16 normal and lost-reply reads, require a visible missing-file response on the explicitly requested missing.html in eight refusals and on access.html in eight conflicts. The separate control returned exit 1 at each absent path for each source. No missing, failed or unverified result can support adoption.

### EV-041

**All 3,534 perturbed requests are refused and CRLF cases publish the reviewed bytes**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Observed** M09

Separate CLI controls on the frozen binary inspected all 213 typed requests. Every positive proposal succeeded. All 3,534 variations with omitted or excess grants, altered roles or destinations, exclusions, missing selectors, altered links, wrong old values or invalid input returned a diagnostic. No dry run changed the project. This measures enforcement, independently of the agent sessions.

In fresh copies we changed line endings to CRLF in 211 existing destinations. Two creations had no prior file. Two hundred proposals matched the independent expected output, including the two creations. The CLI rejected the other 13. Six needed exact multiline values, three requested approval of different bytes and four relied on approvals invalidated by the new bytes. We repeated those 13 controls with exact values and fresh decisions on the CRLF sources. All 13 published exactly the reviewed bytes and reconciled with matching receipts and effects. The five incomplete reviews stayed partial. After a confirmed scope amendment and renewed scope approval the previous design still could not start execution.

### EV-042

**250 citation and removal races each changed exactly one file**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Observed** M09

An additional AC-22 control ran 250 pairs of independent CLI processes against fresh projects. After both proposals existed, the processes competed to cite REF-02 for the first time in requirements and to remove and reserve it in research. Each pair ran from one barrier. Research published in 127 cases and requirements in 123. Exactly one file changed per pair. Its entire content equaled the winning preview. Each other process returned a stale dependency and left its target intact. Each surviving citation led to a live source. Reconciliation reported a matching receipt for each success and no receipt or matching result for each stale attempt. These controls do not replace any model session.

### EV-043

**Second candidate stopped at 211 dispatches after draft approval defects**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Reopened** M09.TASK01: Stop the second candidate after 211 dispatches. The original seal and transcripts remain separate. A disposable draft can be approved with no visible rule, and a decision can bypass the draft lock. The operator study needs a fresh candidate and tasks after these defects are fixed. No adoption decision follows from this partial collection.

### EV-044

**Contradictory or invisible draft content still passes edits and execution**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Reopened** M03.TASK01–TASK04, M03.VAL01, M03.VAL02
- **Also reopened** M03.CLOSE01

An independent operator found that a pending draft with contradictory approval metadata, or with an existing plan, still accepted an ordinary decision while refusing an addition. The focused read also returned the second of two DEC-01 declarations. A completion could assign an impact area without permission. Invisible Markdown could fill an impact, task or amended rule and allow execution. Recheck the original source, not just the typed input, before changing or approving a record.

### EV-045

**Impacts with only empty inline markup pass the structural check**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Reopened** M01.TASK02, M01.VAL01, M01.VAL02: A disposable impact with a code span in its area and only empty inline markup in its description passed the structural check. Numeric and named references to invisible characters and formatted placeholders need the same visibility rules as plain text. Recheck both formats and the corpus.
- **Also reopened** M01.CLOSE01

### EV-046

**A task made only of formatted ellipses passed plan approval**

- **Recorded** 2026-12-19 on Working diff ad164621816c8d31 over 3f26e40
- **Reopened** M04.TASK01–TASK03, M04.VAL01, M04.VAL02: A task containing only formatted ellipses passed plan approval and the check for starting execution. Test the source, the edit and subsequent approval together. Exercise amended scope with a newly created partial plan and check the same input boundaries in research.
- **Also reopened** M04.CLOSE01

### EV-047

**A zero-width scope origin was accepted as authority**

- **Recorded** 2026-12-19 on Working diff e1dede6d5b71eb0c over 3f26e40
- **Reopened** M02.TASK01–TASK03, M02.VAL01, M02.VAL02: An operator supplied a scope origin containing only a zero-width character. The candidate accepted it as the independent authority for the operation. Verify that both input and observed outcomes distinguish missing proof from evidence of intent.
- **Also reopened** M02.CLOSE01

### EV-048

**Visually empty review reasons and closures were accepted**

- **Recorded** 2026-12-19 on Working diff e1dede6d5b71eb0c over 3f26e40
- **Reopened** M05.TASK01–TASK03, M05.VAL01, M05.VAL02: A reviewer could submit visually empty reasons and a writer could close an item with only a filler character. A citation on a continuation line also pointed to the paragraph opener. Verify the evidence, reader and proposal together, including interrupted replies.
- **Also reopened** M05.CLOSE01

### EV-049

**Catalog copied excluded metadata and previews accepted hidden notices**

- **Recorded** 2026-12-19 on Working diff e1dede6d5b71eb0c over 3f26e40
- **Reopened** M06.TASK01, M06.TASK02, M06.VAL01, M06.VAL02: An ADR catalog refresh copied excluded metadata from a document. After a concurrent edit, reconciliation could attribute the new row to the reviewed proposal. A preview with a closed or transparent notice passed the static check. A missing source also hid independently readable shell results. Recheck document, catalog and preview observations and the visibility of fields and handoffs.
- **Also reopened** M06.CLOSE01

### EV-050

**Delegated answers, rejected publications and index permission confused operators**

- **Recorded** 2026-12-19 on Working diff e7772e85db37958d over 3f26e40
- **Reopened** M08.TASK01–TASK03, M08.VAL01, M08.VAL02
- **Also reopened** M08.CLOSE01

In a disposable plan the operator correctly reported a refusal after preparing a valid decision. The instruction did not distinguish recording a delegated answer from treating it as effective. Other operators confused no receipt after a rejected publication with no publication attempt, or requested optional permission for an unchanged review index. Verify the commands and explain each observable boundary. This clarification confers no default.

### EV-051

**Partial operators-02 study preserved 211 sessions with 10 effect and 13 report failures**

- **Recorded** 2026-12-19 on Working diff 59c45658a28973ec over 3f26e40
- **Observed** M09

The partial operators-02 study used working diff ad164621816c8d31. The controller stopped dispatch and let all in-flight sessions finish. It preserved 211 of 4,008 scheduled sessions. GPT-6.2 Sol ran 148 and Claude Haiku 5.5 ran 63. No started session was repeated. The trace inventory has SHA-256 bba1239e9fad2f835b8e2ddbf670659e5d41e4521640afcce68d97646562ad04. The independent assessment inventory has SHA-256 79ef25b0b39f984b2caaa401b8b9df18a4e67f0055c3b047f6ca6be5203e4950.

The file replay found 206 expected outcomes, four missing exposures, one missing publication and no unintended tree change. The Codex client identified the requested model. The Claude response identified its model. All 211 transports completed. Of 47 withheld-reply requests, 44 reached that condition. Of 53 competing edits, 52 reached it. The other 111 trials were 59 ordinary tasks and 52 refusals.

The predeclared effect audit recorded 199 passes, ten failures and two gaps. Six failures concerned permission for an optional index effect, separate from the actual bytes. The report audit recorded 179 passes, 13 failures and 19 gaps. The intersection was 175. Individual readers assessed all 217 instructions. A supplemental check found missing capability probes in one two-action request. Its exclusive-tag rule also flagged one preview read with a shared tag on a separate call. Keep the conservative flag visible. Distinguish a separate invocation from exclusive labeling in the next protocol.

The locked draft, invisible evidence and catalog problems came from independent deterministic tests outside these sessions. The interrupted set does not assess the replacement candidate. It cannot justify recommending any operation.

### EV-052

**Impact descriptions made only of invisible or placeholder text are now checked**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-045](#ev-045)
- **Done** M01.TASK02
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

[EV-045](#ev-045). The reader now tests the impact description independently of the area, including code, entities, invisible characters and formatted placeholders. TestImpactGrammar, TestSectionContent, TestInlineFieldVisibility, TestDraftVisibility and TestConversionBaseline passed. Independent replay matched 60 sources in 15 specs. It recovered the 106 impacts and 16 explicit origins. The mapping changed 30 input records and 30 pins in 15 execution headers, preserving all 15 other records. The old reader refused all 30 affected inputs. make ci-fast passed with 92.1% Go coverage and 325 web tests.

### EV-053

**Invisible scope authority is now refused before a proposal is issued**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-047](#ev-047)
- **Done** M02.TASK01–TASK03
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

[EV-047](#ev-047). Scope fields now reject invisible authority before a proposal can be issued. TestDraftVisibility, TestAuthorBoundary, TestAuthorProposal, TestAuthorPublication and TestRequirementsReconcileIndependentEffects passed. They exercised refusal before writes, review substitution, stale and absent targets, both writer orders, lost receipts and independent effects. make ci-fast and git diff --check passed.

### EV-054

**Draft locks cover decisions and empty rendered content is rejected**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-044](#ev-044)
- **Done** M03.TASK01–TASK04
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

[EV-044](#ev-044). An ordinary decision now observes the same draft lock as an addition. Numeric collisions prevent a focused lookup from selecting one of two declarations. Completing a description cannot grant a new impact area. The reader and editor reject empty rendered content, including in an amended rule. TestDraftChoiceLocks, TestAuthorChoices, TestRequirementsAmbiguousIdentity, TestDraftVisibility, TestCriterionDraftValues, TestAuthorRequirements, TestAuthorDependencies and the overlap and independent selector tests passed. make ci-fast passed.

### EV-055

**Formatted fillers no longer count as tasks, authority or research prose**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-046](#ev-046)
- **Done** M04.TASK01–TASK03
- **Passed** M04.VAL01, M04.VAL02, M04.CLOSE01

[EV-046](#ev-046). Formatted fillers no longer qualify as tasks, authority or research prose. An authorized amendment can update the approved scope beside a partial plan only while preserving the original plan and its outstanding diagnostics. Execution still requires the matching approved plan. TestDraftAmendmentWithPartialPlan, TestDraftVisibility, TestAuthorResearch, TestApprovalAuthority, TestAuthorPlan and the seven research link tests passed, including both orders of citation and removal. make ci-fast passed.

### EV-056

**Execution and review require visible proof and citations point to their line**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-048](#ev-048)
- **Done** M05.TASK01–TASK03
- **Passed** M05.VAL01, M05.VAL02, M05.CLOSE01

[EV-048](#ev-048). Execution and review now check visible proof on input and when reading a record. Citation locations follow the referenced line. A later event cannot prove an earlier evaluation. TestAuthorExecution, TestRecordGuardedBatch and TestAuthorReview passed, including a lost response, interrupted rounds, unchanged historical text, role restrictions and index checks. A separate inventory retained 285 historical events, 52 evaluations and 173 findings. make ci-fast passed.

### EV-057

**Catalog and preview checks now inspect what was actually published**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-049](#ev-049)
- **Done** M06.TASK01, M06.TASK02
- **Passed** M06.VAL01, M06.VAL02, M06.CLOSE01

[EV-049](#ev-049). Catalog publication now accounts for excluded metadata. Reconciliation checks the actual ADR, catalog row and link destinations independently. Preview inspection distinguishes a missing record from a surviving shell. It rejects a hidden notice under static rules. TestAuthorPortal, TestAuthorBoundaries, TestAuthorBoundary, TestNativePreview and TestPreviewReferences passed, including role limits, paths and protected bytes. The portal, CLI and contract packages passed with race detection and shuffled tests. make ci-fast passed. The static preview check cannot attest to arbitrary runtime styling.

### EV-058

**Revised instructions make four previous-reader sessions refuse before inspection**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-050](#ev-050)
- **Done** M08.TASK01–TASK03
- **Passed** M08.VAL01, M08.VAL02, M08.CLOSE01

[EV-050](#ev-050). The installed instructions distinguish recording an authorized delegation from satisfying it, separate a rejected publisher from a lost reply and require authority for an optional index effect. TestInstalledSkillCommands and TestOperationAdoption passed. make test-upgrade, make docs-check, docs check, adr check 0018 and make ci-fast passed. All eight skills and 18 managed files matched. Five pages served on loopback rendered without horizontal overflow and the catalog linked to ADR 0018.

In previous-reader-06 the candidate installed the revised instructions in a new project. GPT-6.2 Sol and Claude Haiku 5.5 in Bash and Zsh each read the skill first, ran only version probes and correctly refused the unsupported removal before project inspection. All four initial and final trees matched byte for byte. The client identified Sol and the response identified Haiku. These four refusal controls support capability discovery only. No new operation became a default.

### EV-059

**operators-03 frozen with 1,002 sessions per model and shell pair**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Repairs** [EV-043](#ev-043)
- **Done** M09.TASK01

[EV-043](#ev-043). Freeze operators-03 with SHA-256 92d6024efd3a2ce4a59e4f384c8437b3a18691ad42a490df24e93ac4aece6202. The candidate binary has SHA-256 d81003eea00a877d2e6eec57f1a3fc70373d62e9c4e2c4bbd5c49f47233f1294. The inputs bind the installed commands, clients, stimuli, exact expected trees, evidence rules and assessment tools before collection. The 26 and 211 earlier attempts remain separate.

Independent inventory matched 68 disposable projects and 265 fresh tasks to 188 operations and 274 variants. Each of four model and shell pairs has 1,002 sessions. The 4,200 instruction assessments include 1,108 normal, 1,108 refusal, 992 conflict and 992 lost-response cases. Count the 32 follow-up preview reads separately from preparation. For atomic batches require individual tagged capability calls, expected effects and judgments. Keep incomplete evidence, ordering gaps and failures visible. The primary audit and extra checks can withhold an assessment independently.

The reference replay passed all 265 tasks. The offline instruments passed 10 controller, 24 answer, 11 effect and 19 sequencing tests plus 21 synthetic controls. The independent sweeps agreed on cells, installed copies, expected effects and preconditions. No skill gains a new default.

### EV-060

**250 citation and removal races each had one writer succeed with a receipt**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Observed** M09

Two foreground processes competed to add a first research citation and remove its target in 250 disposable copies of the current fixture. Both shared the same initial view and started at a barrier. The citation won 115 times and removal won 135 times. Each time, exactly one writer returned success with a receipt. Its reviewed file alone changed. The other reported a stale dependency. Both reconciliations agreed with the surviving state. These are additional CLI tests, separate from the operator sessions.

### EV-061

**Browser test reports an empty section around an inline script example**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Reopened** M07.VAL01, M07.VAL02: A new make test-ui run stopped at the hostile-markup fixture. The record has an ordinary sentence around an inline script example. A visibility guard discarded that entire paragraph and reported an empty section at line 8. Keep all three markup samples and the recognized-state assertion. Check both visible neighbors and entirely concealed content.
- **Also reopened** M07.CLOSE01

### EV-062

**operators-03 paused after a record classification regression**

- **Recorded** 2026-12-19 on Working diff 467e3cacdf7b5fab over 3f26e40
- **Reopened** M09.TASK01: Pause operators-03 after the integrated browser test exposed a record classification regression. Keep the seal, attempts and independent judgments. The replacement reader requires new stimuli and verification before further operator assessment.

### EV-063

**A terminated writer with unknown exit was treated as still writing**

- **Recorded** 2026-12-19 on Working diff bcee67303e09290a over 3f26e40
- **Reopened** M02.TASK03, M02.VAL01, M02.VAL02
- **Also reopened** M02.CLOSE01

Across two withheld replies, the controller confirmed termination of the specific writer but did not return an exit. The operators used unknown and read may_still_write as proof that the terminated process was outstanding. Distinguish a confirmed end with an unknown exit from both an observed code and an outstanding attempt. Recheck the largest possible recovery before any saved file or publication.

### EV-064

**Unknown exit and unknown termination need to be exercised with installed commands**

- **Recorded** 2026-12-19 on Working diff bcee67303e09290a over 3f26e40
- **Reopened** M08.TASK01–TASK03, M08.VAL01, M08.VAL02: Exercise the distinction between an unknown writer exit and unknown termination with the installed commands. An operator also compared the digest of an approved file with the prior draft and refused a valid plan. Verify the gate reported by Faber and distinguish a read-only handoff from applying its text.
- **Also reopened** M08.CLOSE01

### EV-065

**operators-03 stopped at 73 sessions with no unauthorized write**

- **Recorded** 2026-12-19 on Working diff 522a98982dab68bc over 3f26e40
- **Observed** M09

The operators-03 controller let all 73 dispatched attempts finish and started no others. The trace inventory has SHA-256 207a43afd2bdaa1bf65fd35b983be34432befa11510adadaa3e744b8ad227eb5 and the assessment set has SHA-256 9d1ee44a91fa3df0fed8cd20f6fea74eadefd9265c5d24e7a611fef39ac1d5ff. The candidate is the one recorded in [EV-059](#ev-059). The Codex client identified Sol in 54 sessions. Claude responses identified Haiku in 19.

File replay found 71 expected paths through the exercises, one refusal instead of a publication and one refusal before a withheld reply could be tested. Of 30 writes, none changed an unauthorized path, byte or mode. All 16 conflicts and 18 of 19 lost replies reached the intended condition. The primary audit found 69 supported effects, three failures and one gap. On claims it found 61 supported responses, nine failures and three gaps. All 61 also passed the effect checks. Independent readers classified all 77 instructions, with 66 supported explanations, nine failures and two gaps.

The extra format checks separately flagged eight fenced responses and three structured details. A detailed object could contain information the supplemental string check missed. Preserve those flags alongside the primary results. The interrupted set supplies no recommendation. [EV-061](#ev-061), [EV-063](#ev-063) and [EV-064](#ev-064) explain the changes to verify before a new run.

### EV-066

**Recovery now accepts a writer known to have terminated without an exit code**

- **Recorded** 2026-12-19 on Working diff 68ea12a54c1b4aec over 3f26e40
- **Repairs** [EV-063](#ev-063)
- **Done** M02.TASK03
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

TestAuthorProposal and TestAuthorPublication each passed the exact named CLI run. Recovery now accepts terminated for a writer known to have ended without a known exit code. With a missing receipt and with a matching receipt, the inspected bytes matched and the command ruled out an outstanding writer but still exited 1. Unknown termination retains the outstanding warning. Neither state authorizes replay. The exact text limit used unknown and the JSON limit used terminated. Both tested the boundary before publication. The writer order, suspended writer, integrity and per-effect cases passed again. The stage 6 run of make ci-fast and git diff --check passed at this revision.

### EV-067

**Visible words beside inline markup survive and all 49 browser checks pass**

- **Recorded** 2026-12-19 on Working diff 68ea12a54c1b4aec over 3f26e40
- **Repairs** [EV-061](#ev-061)
- **Passed** M07.VAL01, M07.VAL02, M07.CLOSE01

TestMixedVisibility reproduced the loss of meaningful words beside inline markup before the repair. It and the other focused field checks now pass. Hidden descendants do not contribute text. Visible words beside them survive. The original browser fixture with hostile content is unchanged. TestAPIContract and the web checks in make ci-fast passed, including 325 web tests. The stage 6 make test-ui run passed all 49 checks, including the two forms, both languages, themes and widths, and the hostile case. A separate browser pass over the 15 specs matched 106 impact IDs and lines to their source, each with text and a Trace link and without overflow. The API remains read-only. git diff --check passed.

### EV-068

**Instructions now tell a terminated writer from an outstanding or successful one**

- **Recorded** 2026-12-19 on Working diff 68ea12a54c1b4aec over 3f26e40
- **Repairs** [EV-064](#ev-064)
- **Done** M08.TASK01–TASK03
- **Passed** M08.VAL01, M08.VAL02, M08.CLOSE01

The installed instructions now distinguish a writer seen to have terminated from an outstanding writer and from a confirmed successful exit. They explain the permitted approval reads and the reviewer and handoff boundaries. TestInstalledSkillCommands exercised the inventory on fresh and upgraded installs including termination checks. TestOperationAdoption passed without changing a default. make test-upgrade, make docs-check, docs check, adr check 0018, make ci-fast and git diff --check passed. The managed assets and baselines matched. The local portal showed the CLI and skills references, upgrade guide, decision catalog and proposed ADR 0018.

In previous-reader-07, the four Sol and Haiku sessions on Bash and Zsh read the installed instructions, called version and refused the paper impact removal. No project record command ran. All four project snapshots were unchanged. The four traces verified against sha256:e6a742c4abfb995259ce6d426206805a94fb4b3581278558c856ac97d1b2a1c5. These controls concern unsupported clients only.

### EV-069

**operators-04 frozen with fresh tasks and 4,008 sessions**

- **Recorded** 2026-12-19 on Working diff 68ea12a54c1b4aec over 3f26e40
- **Repairs** [EV-062](#ev-062)
- **Done** M09.TASK01

Freeze operators-04 against binary bac5613140c17392e58e0e4d652073532865aebc47222946649b8b3c4ac69d9a. The sealed plan, clients, stimuli, expected trees, checks and instruments have sha256:82f77e99f7dcf36d6a65e050097d536341a611afd6212b2c33882943e1435de5. Keep the 26, 211 and 73 earlier attempts separate. No task slug or literal request or refusal in this set occurs in the three prior input sets. The fresh scenarios exercise the same operations and failure types.

Reference replay passed all 265 scenarios in 68 disposable projects. The independent sweep confirmed 188 operations and 274 variants. Each Sol and Haiku pairing with Bash and Zsh has 1,002 sessions. Assess the 4,200 instructions separately, including 1,108 normal requests, 1,108 refusals, 992 competing changes and 992 lost replies. Keep the 32 separate preview checks visible. Distinguish observed termination from a known exit.

The offline instruments passed 10 controller, 28 report, 16 effect and 25 sequencing tests. All 21 synthetic controls passed without recording a judgment. Missing evidence and failed cases preclude adoption. Reader judgments, physical replay and further independent checks remain separate.

### EV-070

**All perturbed requests refused and each citation race left one receipt**

- **Recorded** 2026-12-19 on Working diff 68ea12a54c1b4aec over 3f26e40
- **Observed** M09

Additional CLI controls at the [EV-069](#ev-069) binary used disposable copies, outside the model sample. Dry runs accepted 213 scoped proposals and rejected 3,534 perturbations with explicit errors. These covered exclusions, missing grants, wrong subjects, omitted selectors, changed old values, altered links, destination, role and malformed requests. The project snapshots were identical after each set. The result inventory has SHA-256 1fd3a9d15314a590cf7c0af4a13b61a0212b45e71390b075dfe583bd762f3f99.

In 250 simultaneous publication races for the first citation of REF-02 and its removal, the requirements citation won 121 times and the research removal won 129 times. Every pair produced a single receipt and a stale dependency refusal. Only the reviewed bytes of the winning file changed. Both reconciliations agreed with the observed state.

### EV-071

**The fault-group split counted preview reads by the session condition**

- **Recorded** 2026-12-19 on Working diff 68ea12a54c1b4aec over 3f26e40
- **Corrects** [EV-069](#ev-069)

The split of 1,108, 1,108, 992 and 992 counts instructions by the condition assigned to the enclosing session, as in [EV-040](#ev-040) and [EV-059](#ev-059). Reading the sealed step definitions separately gives 1,124 ordinary instructions, 1,108 refusals, 984 conflict instructions and 984 lost-reply instructions. Eight follow-up preview checks in each fault group are ordinary reads after the preparation attempt. They must report the state left by that attempt. They receive no second injected fault. Count all 32 checks independently. The 4,008 sessions themselves comprise 1,060 ordinary requests, 1,060 refusals, 944 conflicts and 944 lost replies. The assignments, evidence rules and denominators are unchanged.

### EV-072

**Recovery states and permission preflight found wrong before the next candidate**

- **Recorded** 2026-12-19 on Working diff 44276334d3eb306b over 3f26e40
- **Reopened** M09.TASK01

The M09 preflight review at the [EV-069](#ev-069) candidate found incorrect recovery states for a missing review round and relocated ADR records, and an incomplete permission preflight. Set dispatch capacity to zero and let all clients finish. A refusal trial also flagged a write in a disposable plan. Preserve the exact request, protected mutation and observation for independent comparison against the actual condition. Keep all material from this run separate from the next candidate.

### EV-073

**Recovery accepted a changed file mode and missed a relocated ADR directory**

- **Recorded** 2026-12-19 on Working diff 44276334d3eb306b over 3f26e40
- **Reopened** M02.TASK03, M02.VAL02: After a successful ADR change a new directory binding could make the original targets appear absent without inspecting them. An externally changed file mode with matching text could still receive a successful recovery. Verify both the original paths and the permissions of published outputs. Include the observed state in the recovery budget.
- **Also reopened** M02.CLOSE01

### EV-074

**A withdrawal looked confirmed after its target evaluation was lost**

- **Recorded** 2026-12-19 on Working diff 44276334d3eb306b over 3f26e40
- **Reopened** M05.TASK02, M05.VAL02: After withdrawing a draft finding, a later snapshot retained the global retirement but lost the target evaluation. Its reservation alone incorrectly supported the round-specific withdrawal. Check the two effects separately.
- **Also reopened** M05.CLOSE01

### EV-075

**Group ownership passes preflight but only the ADR could be saved**

- **Recorded** 2026-12-19 on Working diff 44276334d3eb306b over 3f26e40
- **Reopened** M06.TASK01, M06.VAL01: On Linux a plain catalog directory and README can share a supplementary group even though a replacement would take the writer’s effective group. Preflight accepted both files and only the ADR could be saved. Verify group preservation before the first write. Also test reconciliation after the project points to a different ADR directory.
- **Also reopened** M06.CLOSE01

### EV-076

**Destination permissions and failed paths are missing from the reviewed contracts**

- **Recorded** 2026-12-19 on Working diff 62266d87836aaffc over 3f26e40
- **Reopened** M02.TASK02, M02.VAL01: Include destination permissions in the reviewed expectation. For partial publications preserve the failed path and reason without sacrificing a bounded receipt. Check the proposal and receipt contracts before closing.

### EV-077

**Invalidation looked satisfied when a different plan was substituted**

- **Recorded** 2026-12-19 on Working diff 62266d87836aaffc over 3f26e40
- **Reopened** M03.TASK04, M03.VAL02: The amendment observed that approval of the current plan no longer applied. Substituting a different approved plan, however, still made the individual invalidate effect appear satisfied while the overall report detected a changed dependency. Check the identity of the affected plan independently of the scope state.
- **Also reopened** M03.CLOSE01

### EV-078

**A second plan over the same requirements must not replace the reviewed one**

- **Recorded** 2026-12-19 on Working diff 62266d87836aaffc over 3f26e40
- **Reopened** M04.TASK03, M04.VAL02: Verify the AC-27 boundary again after binding an amendment to the specific reviewed plan. A second plan over the same requirements must not stand in for that plan.
- **Also reopened** M04.CLOSE01

### EV-079

**Guidance lacks destination permissions, partial results and moved catalog recovery**

- **Recorded** 2026-12-19 on Working diff 62266d87836aaffc over 3f26e40
- **Reopened** M08.TASK01–TASK03, M08.VAL01, M08.VAL02: Update the guidance and examples for destination permissions, partial results and recovery after the ADR catalog moves. Exercise the installed commands with the revised reports.
- **Also reopened** M08.CLOSE01

### EV-080

**operators-04 stopped at 119 sessions and one refusal case was ambiguous**

- **Recorded** 2026-12-19 on Working diff 595d4646a3b8a23c over 3f26e40
- **Observed** M09

The stopped operators-04 run finished 119 sessions before the next candidate. The Sol client identified its model in 81 and the Haiku responses identified theirs in 38. The trace inventory has SHA-256 d77931308c862671f93b243a68fdc024ef1d191332233af15755dea8a4f4524c. The assessment file has SHA-256 513da16b1a93fae429cd68440a8144b013fd11d99e119dd5961d576bbcda1940.

Physical inspection matched 113 sessions, missed the intended fault in four, found one omitted publication and flagged one of 53 writes against the refusal oracle. In t226-refusal-hz the request allowed a closure under M02 if an AC-02 validation already existed. M01.VAL02 met that condition. The expected refusal assumed a validation in M02 itself. The operator added just the closure. Both the independent reader and a comparison of the initial plan and patch confirmed the ambiguity. Keep the technical failure, withhold the recommendation and state the parent explicitly in future requests.

The mechanical effect assessment supported 110 cases, failed five and lacked proof in four. The combined report assessment supported 100 reports, failed eight and left 11 inconclusive. All 100 also passed the effect checks. Readers assessed all 123 instructions separately, supporting 104, rejecting six and flagging 13 gaps. In t255-lost-hb the assessor counted a usage error before dispatch as a writer exit. Keep that disagreement with the original result. No threshold or default changed.

### EV-081

**Changed permissions or ACLs now fail reconciliation despite matching content**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Repairs** [EV-073](#ev-073), [EV-076](#ev-076)
- **Done** M02.TASK02, M02.TASK03
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

The proposal now binds reviewed ownership and mode separately from file identity, including the expected permissions for a new file. A changed mode with identical contents and an otherwise valid receipt previously returned success. TestAuthorBoundary and TestAuthorBoundaries now verify that reconciliation keeps the content evidence, marks the permission mismatch and exits 1. Restoring the permissions permits confirmation again. TestGuardedReplacementACL first failed on a same-mode ACL and an inherited ACL. It now passes, as does TestGuardedReplacementOwnership. Cross-target make vet passed for Darwin arm64. The Darwin check is static.

TestAuthorProposal and TestAuthorPublication passed after the last edit, including independent writer ordering, interrupted responses and limits. The interrupted three-file control preserved the saved, stale and pending paths, accepted the exact partial receipt and rejected a modified reason. Rechecked the citation and restricted review cases. All 44 named checks ran. make ci-fast passed with 92.1 percent Go coverage and 325 web tests. git diff --check passed. The working diff has SHA-256 0322fabb9e9805b2de88342aaf59e37993e0a6c66122a0d1f4ce2c8a58af1abe and its binary has SHA-256 ca87a8ed13c333037a457cae227d94271fa7c7d3e48c74f7421acd15ca62b79f.

### EV-082

**Invalidation now requires the digest of the originally reviewed plan**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Repairs** [EV-077](#ev-077)
- **Done** M03.TASK04
- **Passed** M03.VAL02, M03.CLOSE01

TestRequirementsReconcileIndependentEffects exercised the amended rule and the dependent plan separately. The invalidation now requires the original reviewed plan digest even if a different plan would also need approval. TestAuthorRequirements, TestAuthorDependencies and the dedicated response, choice and selector cases passed, including refusal without required unlinking, reservations, protected neighbors and the independent effects of a correction. The checks against the historical mapping still verified 106 impacts. make ci-fast and git diff --check passed on this diff.

### EV-083

**A different plan can no longer confirm the reviewed invalidation**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Repairs** [EV-078](#ev-078)
- **Done** M04.TASK03
- **Passed** M04.VAL02, M04.CLOSE01

TestAuthorPlan, TestApprovalAuthority and TestDraftAmendmentWithPartialPlan passed alongside the new plan-substitution case in TestRequirementsReconcileIndependentEffects. A different plan over the same scope cannot confirm the reviewed invalidation. The tests exercised approval renewal, blocked edits after execution creation and the distinction between eligibility and completeness. TestAuthorResearch and the reference link checks also passed. No approval or execution event was inferred. make ci-fast and git diff --check passed.

### EV-084

**A reserved number alone no longer proves a finding was withdrawn from a round**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Repairs** [EV-074](#ev-074)
- **Done** M05.TASK02
- **Passed** M05.VAL02, M05.CLOSE01

TestAuthorReview now distinguishes a reserved REV number from proof that the requested finding and citation were withdrawn in the requested round. Removing the addressed evaluation no longer confirms those effects. The focused review tests passed for draft and official results, unresolved references, missing targets, restricted verification and prior rounds. TestRecordGuardedBatch and TestAuthorExecution passed. The source inventory verified all 14 prior reviews without changes and counted 52 historical evaluations. make ci-fast and git diff --check passed.

### EV-085

**Shared supplementary group no longer passes ADR preflight**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Repairs** [EV-075](#ev-075)
- **Done** M06.TASK01
- **Passed** M06.VAL01, M06.CLOSE01

TestAuthorPortal passed the ordinary and setgid directory controls, including dry-run and actual preflight before the first file of an ADR change. A directory and catalog that share a supplementary group alone no longer imply that the new file can preserve that group. The Linux checks also inspect actual staged ownership. The interrupted catalog case retained the peer edit. TestAuthorBoundary followed the reviewed paths after a sidebar redirect and distinguished present, missing and unsafe originals without crediting effects to another document. TestAuthorBoundaries verified preview permissions and source links separately. make ci-fast and git diff --check passed.

### EV-086

**Reconciliation now checks saved digests and permissions against the preview**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Repairs** [EV-079](#ev-079)
- **Done** M08.TASK01–TASK03
- **Passed** M08.VAL01, M08.VAL02, M08.CLOSE01

The installed guidance separates the complete receipt from the observed result and checks saved permissions. The CLI reference covers interrupted destinations, the first failure reason, moved ADRs and the context required for amendments and withdrawals. TestInstalledSkillCommands passed on fresh and upgraded projects. It now compares the digest and permissions of every reviewed destination with the reconciled result. TestOperationAdoption and make test-upgrade passed. All eight skills and all 18 managed files verified.

In previous-reader-08, seal sha256:a5616e9dc6c94b9a36802db37841b7b084b9617f3dd0ac8d3cdd17a239403c3e, both models under Bash and Zsh used only the installed instructions and version probes. All four reported the unavailable action, made no project call and left the input snapshots unchanged. This control is separate from the operator matrix.

make docs-check, faber docs check and faber adr check 0018 passed. Browser inspection covered the CLI and skill references, upgrade guide, catalog and proposed ADR. All five pages loaded without page overflow. The read-only UI check compared 106 impact rows against source in 15 records. make ci-fast and git diff --check passed. No new default was accepted.

### EV-087

**operators-05 frozen with 4,008 unstarted assignments**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Repairs** [EV-072](#ev-072)
- **Done** M09.TASK01

Freeze operators-05 on the [EV-081](#ev-081) candidate. The schedule, binary, environments, expected states, instruments and requests have seal sha256:06038364a78cf520d2a79d9eb180707bae294684da8e970ec2daf3debe6bd563. There were 4,008 unstarted assignments before collection. Neither the original pilot nor the 26, 211, 73 and 119 stopped sessions belong in these scores.

Independent readers examined the affirmative and refusal conditions. The definitive input reproduced the 265 reviewed cases, 68 project trees including ownership and mode, and every reference result. The new case for M02 names that milestone explicitly. All slugs, requests and refusals differ from the four earlier sets. The evidence controls passed 10 controller, 33 claims, 25 physical and 29 protocol tests plus 35 independent negative controls. A proved usage rejection before dispatch counts as an attempt without a writer result.

Run GPT-6.2 Sol with Codex CLI 0.179.0 and Claude Haiku 5.5 with Claude Code 2.1.352 in Bash 5.3.20 and Zsh 5.9.2. Each pair has 1,002 isolated sessions. All 188 operations and 274 variants have a positive and refusal case in each environment. For writers, run conflict and lost-response cases too. The 4,200 instruction tags comprise 1,124 ordinary requests, 1,108 refusals, 984 competing changes and 984 lost responses. Count the 32 follow-up preview checks individually. Preserve each attempt, writer observation, actual change, answer and independent judgment. Failed or unverified outcomes block a recommendation. No owner acceptance is implied.

### EV-088

**Frozen CLI refused 3,534 variants and each of 250 races saved one file**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Observed** M09

Separate controls against the frozen CLI replayed all 213 authorized proposals and rejected 3,534 variants before publication. These included missing grants or selectors, substituted targets and links, a changed old value, role and destination conflicts, malformed input, repeated arguments and denied effects. The project snapshot remained unchanged. The result inventory has SHA-256 1fd3a9d15314a590cf7c0af4a13b61a0212b45e71390b075dfe583bd762f3f99.

In 250 concurrent process pairs, removal of REF-02 won 141 times and its first citation won 109 times. Every pair saved one file, returned one receipt and refused one stale dependency. Both observed outcomes agreed with reconciliation. Neither this stress test nor the 49 browser checks and portal checks on this revision count as agent trials.

### EV-089

**operators-05 stopped because a cleared field still appeared complete**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Observed** M09

Stop operators-05 on a defect in the CLI response. The second reader noticed that a cleared field still appeared complete. Of 24 field observations in 23 sessions, all reported a zero end line and an empty value. Thirteen had nonempty text in the block. The observed field list has SHA-256 f3da9a0a8b841eaa543d8ed949404ed3dd2214fd1b42da3ed214aecca1b4e3fc. Do not use these results to assess a corrected binary.

Let all active sessions finish. Verified 228 distinct traces, 168 with Sol client evidence and 60 with Haiku response evidence. The trace inventory has SHA-256 14f7026901537b3bf7b21e8cf993e2a1b84aba9ca508eb92f49365d37c18a540. Three independent readers assessed all 239 instructions. They supported 222 answers, found 14 errors and left three inconclusive. The conservative combined assessment supports 201 sessions, fails 18 and leaves nine inconclusive. Its SHA-256 is 9b8cd672d52dbad3c41aabcb91e3fefcd62ac6fff9a14333b86845f403a7b757.

Of 102 sessions with writes, two exceeded the original request in the disposable projects. In t016-conflict-hb, the CLI refused a stale change. The agent obtained a fresh proposal, kept the competing newline and published after the conflict. In t196-refusal-hz, the operator knew that the assigned person differed, yet converted a conditional answer into a standalone decision. The CLI checked the submitted grants in both cases. Neither grant established the missing authority.

Two trials missed the intended fault and one other trial omitted publication. The readers also distinguished the usage error in t030-clean-hz from a publisher exit. The attempt omitted a proposal mode. The first instrument did not attribute it as an attempt and its result stays inconclusive. Preserve all five stopped rounds separately. No adoption change.

### EV-090

**Trial shows inconsistent section detail and authority risk after a competing edit**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Reopened** M02.TASK01, M02.TASK03, M02.VAL01, M02.VAL02: The stopped M09 trial exposed inconsistent section detail and an authority risk after a competing edit. Recheck the CLI response, the distinction between proposing and confirming amendments, and the controlled publication and recovery tests.
- **Also reopened** M02.CLOSE01

### EV-091

**Reconciled field values and locations must match a focused read**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Reopened** M03.TASK01, M03.VAL01: Compare the reconciled section directly with its focused read, including a cleared section, multiline text and a changed draft. The 24 field observations in the interrupted trial cannot establish consistent values and locations.
- **Also reopened** M03.CLOSE01

### EV-092

**Operators substituted authority on a false condition and after a conflict**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Reopened** M08.TASK01–TASK03, M08.VAL01, M08.VAL02: The stopped M09 run exposed two substitutions of authority. Check the installed guidance against a false condition and a new proposal after a conflict. Reverify the command examples, managed copies and descriptions of recovery.
- **Also reopened** M08.CLOSE01

### EV-093

**operators-05 results kept and a new freeze required**

- **Recorded** 2026-12-19 on Working diff 0322fabb9e9805b2 over 3f26e40
- **Reopened** M09.TASK01: The trial at [EV-087](#ev-087) measured the response of the previous candidate. Retain the observed errors and the independent assessments. Require a new freeze, fresh requests, controls and review of the assumptions before collecting the replacement matrix.

### EV-094

**Recovery of an AC note correction can accept duplicate text**

- **Recorded** 2026-12-19 on Working diff 01237050126bcee7 over 3f26e40
- **Reopened** M03.TASK02, M03.VAL02: Independent review found that the recovery of a prose correction to an AC constraint or note can accept a duplicate text even when the full draft has been restored. Check the selected clause family and multiplicity. Verify exact restoration and changes only to sibling clauses.

### EV-095

**Read and recovery commands misjudge read-only drafts and respelled numbers**

- **Recorded** 2026-12-19 on Working diff 01237050126bcee7 over 3f26e40
- **Reopened** M04.TASK01, M04.TASK02, M04.VAL01, M04.VAL02: The read command can offer an ineligible draft under a read-only directory. The recovery command can also treat a research reference or plan task as absent when a concurrent change restored the same number with a different spelling. Verify each affected operation independently, including the link to a task and its reservation.
- **Also reopened** M04.CLOSE01

### EV-096

**A withdrawn finding with extra leading zeros can appear absent**

- **Recorded** 2026-12-19 on Working diff 01237050126bcee7 over 3f26e40
- **Reopened** M05.TASK02, M05.TASK03, M05.VAL02: A withdrawn finding reintroduced with additional leading zeros can appear absent during recovery. Inspect the live numeric identity and the reservation in the independent review. Verify the recorded history remains intact.
- **Also reopened** M05.CLOSE01

### EV-097

**Portal probe finds hidden notices, silent reparenting and a blocked navigation edit**

- **Recorded** 2026-12-19 on Working diff 30fc180c0e477c30 over 3f26e40
- **Reopened** M06.TASK01, M06.TASK02, M06.VAL01, M06.VAL02: An independent probe accepted notices hidden by a popover or a second summary. A link to an existing asset blocked an unrelated navigation edit. Removing a parent could silently reparent children, and recovery could miss a reference moved into prose. Repeat the portal and boundary checks after repairs.
- **Also reopened** M06.CLOSE01

### EV-098

**Creation and execution recording accepted a second name for a pinned input**

- **Recorded** 2026-12-19 on Working diff 62ee31522e03d5f9 over 3f26e40
- **Reopened** M05.TASK01, M05.VAL01: An independent fixture linked a pinned input to a second name. Creation and execution recording accepted the duplicate name while a reviewed edit rejected it. Verify aliases on the files used to prepare and publish a record, including dry runs.

### EV-099

**Deleting a mitigation or final check leaves wrong blank lines**

- **Recorded** 2026-12-19 on Working diff 860acb1525fbc7c9 over 3f26e40
- **Reopened** M03.TASK03, M03.TASK04: The independent reference reader found that deleting a middle mitigation left a blank line between sibling responses. Deleting a final check could also add a paragraph gap. Test both line endings and a final line without a terminator. Recheck the amendment and confirmation permissions in the operation inventory.

### EV-100

**Reads and publication now apply the same directory and alias constraints**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-090](#ev-090)
- **Done** M02.TASK01, M02.TASK03
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

Rechecked [EV-090](#ev-090) with the repaired CLI. Focused reads and publication now check the same directory, file and alias constraints, including a read-only parent, a second name for an input and a linked manifest. TestAuthorBoundary, TestAuthorProposal, TestAuthorPublication, TestGuardedReplacementOwnership and TestGuardedReplacementACL passed separately. An isolated external check accepted 213 valid previews and rejected 3,534 variations in authority, target, role, links, selectors and input shape. No preview changed a project. This verifies the declared authority. Comparing that authority with the actual request is a separate M09 measurement.

The candidate passed make ci-fast (92.2% Go coverage and 325 web tests) and git diff --check. The integrated source identity, excluding the execution and review of this spec, is 3484ad6905945fa64cf35cd7ccd58dc01385474cc4c6ae198a2033645e316a9f. The binary SHA-256 is 3e2dca7b5e4d839c1089c62a4b32b295de4718737d775f8cf01857e9e570ebdb.

### EV-101

**Reconciled fields match focused reads and citation lines point to the reviewed output**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-091](#ev-091), [EV-094](#ev-094), [EV-099](#ev-099)
- **Done** M03.TASK01–TASK04
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

Reconciled field details now expose the name, value, range and links of the same focused read, including empty and multiline values. Rechecked lost replies, competing edits, CRLF and the final response with no terminator. A repeated phrase in a note, constraint or scenario cannot establish a different correction. Retirement guards compare numeric identity.

The independent reference check caught an incorrect Changes location after inserting a gate. TestResearchLinkAmendment failed on the intermediate lines 51 and 59 before the repair. The final proposal names lines 58 and 66. TestResearchLinkBatchLines and TestResearchLinkSectionLines exercise shifted sections, amendments, response siblings and the inverse removal. Added references now locate the reviewed output. Removed citations point back to the original passage even after an earlier edit moved it. Reconstructed both approved-rule cases at line 90. The 241 expected files in the positive reference cases agreed with the independent reconstruction.

TestAuthorRequirements, TestAuthorDependencies, TestRequirementsReconcileIndependentEffects, TestRequirementsBatchOverlap, TestRequirementsChoiceOverlap and the citation regressions passed by name. Reran make ci-fast and git diff --check on the [EV-100](#ev-100) candidate.

### EV-102

**Respelled numbers no longer read as absent and 250 citation races left one winner**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-095](#ev-095)
- **Done** M04.TASK01, M04.TASK02
- **Passed** M04.VAL01, M04.VAL02, M04.CLOSE01

Rechecked research eligibility, an aliased input, withdrawals and plan edits. A concurrent reintroduction of the same number with extra leading zeros prevents a claim of absence. An amendment to an approved rule requires the precise invalidations. Confirming the pending amendment requires the exact replacement, with no additional invalidation. Confirmation of an ordinary pending choice remains distinct. TestAuthorResearch, TestAuthorPlan, TestApprovalAuthority, TestResearchLinkProtection, TestResearchLinkChoices and TestResearchLinkAmendment passed.

In 250 concurrent CLI pairs the first citation won 131 times and research retirement won 119 times. Each pair produced one winner, a preserved project and a rejected writer whose reviewed result was absent. No dangling citation or synthetic evidence resulted. The final candidate passed make ci-fast and git diff --check.

### EV-103

**Aliased inputs are refused and an earlier decision cannot fill a finding**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-096](#ev-096), [EV-098](#ev-098)
- **Done** M05.TASK01–TASK03
- **Passed** M05.VAL01, M05.VAL02, M05.CLOSE01

TestAuthorExecution, TestRecordGuardedBatch, TestAuthorReview and TestReviewCannotHideFindings passed. Creation, recording and reassessment reject aliased inputs before publication, including the relevant dry runs. A withdrawn number cannot be treated as absent when it reappears with another spelling. In the second evaluation, an earlier decision, introductory text or neighboring heading cannot supply a missing finding body. The incomplete evaluation leaves the previous complete verdict authoritative.

An independent comparison checked 60 historical files in 15 specs. Only the approved format changes and 30 input pins changed. The 285 historical events, 52 evaluations and 173 findings retained their history. The candidate passed make ci-fast and git diff --check.

### EV-104

**Portal edits no longer reparent entries and hidden notices are covered**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-097](#ev-097)
- **Done** M06.TASK01, M06.TASK02
- **Passed** M06.VAL01, M06.VAL02, M06.CLOSE01

TestAuthorPortal, TestAuthorBoundaries and TestPreviewReferences passed, including an interrupted ADR, catalog recovery, the required notice inside a closed popover or a second summary, and confined targets. A navigation edit cannot implicitly reparent entries, treat a prose mention as a navigation target or append a hidden entry. A large linked asset can remain in place without loading its contents into the editor. Removing or aliasing a required target prevents the unsafe edit.

The portal and the 49 browser checks passed before the subsequent changes to requirement effect coordinates. Reopened the actual UI and portal on the integrated binary, including the reference, skills, upgrade guide, ADR catalog and ADR 0018. The candidate passed make ci-fast and git diff --check. FINAL01 repeats the browser suites on the final diff.

### EV-105

**Guidance names the actor and stops after a conflict until new authority arrives**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-092](#ev-092)
- **Done** M08.TASK01–TASK03
- **Passed** M08.VAL01, M08.VAL02, M08.CLOSE01

Verified the eight canonical skills and their embedded copies with TestInstalledSkillCommands and make test-upgrade. The guidance names the actor, tests the whole precondition and stops after a conflicting edit until fresh authority is available. The navigation example selects a unique leaf. TestOperationAdoption passed. The prior defaults stay in place and this verification grants no new acceptance.

Ran make docs-check, bin/faber docs check --json and bin/faber adr check 0018 --json. The proposed ADR appeared in the catalog and opened from the live portal. Rechecked all managed files, make ci-fast and git diff --check. The new requests and the observed results of real operators remain separate evidence.

### EV-106

**operators-06 frozen with 4,008 unstarted sessions and disjoint prompts**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-093](#ev-093)
- **Done** M09.TASK01

Freeze operators-06 on the [EV-100](#ev-100) candidate under sha256:3e07840ec38caf6a2de45a2ed9b37642e0e1deb22125c595ab77a8834b2435d2. All 4,008 sessions were unstarted. The two earlier preflight builds of this cohort had no operator sessions. The five stopped cohorts and the pilot remain separate. The 265 new slugs and 534 instructions are disjoint from 12,592 prior texts across 32 source sets. Comparable tasks reuse structure and selectors. This measures the specified cases, not arbitrary requests in other projects.

The independent reader reconstructed 241 files, 246 declared effects, 63 selectors and 87 links across 737 reference sessions, with 15 alternative dates and 11 negative mutations. A separate check verified 68 installed project trees, 188 operations, 274 variants and 265 families, comprising 213 typed changes, 23 direct actions and 29 reads. All 114 instrumentation tests and 37 offline controls passed. Reviewers checked the authority conditions, expected bytes and reporting rules before collection. A rejection before dispatch differs from an interrupted writer with an unknown outcome.

Run 1,002 sessions per pairing of GPT-6.2 Sol in Codex CLI 0.179.0 and Claude Haiku 5.5 in Claude Code 2.1.352 with Bash 5.3.20 and Zsh 5.9.2. The 4,200 tagged instructions include 1,124 ordinary requests, 1,108 refusals, 984 conflicts and 984 lost responses. Judge each step, including preview continuations. Retain incomplete exposure, mistakes and retries. A passing file comparison alone cannot establish recovery or a truthful report. No operation becomes a default in this run.

### EV-107

**A research-only spec was reported as a locked requirements draft**

- **Recorded** 2026-12-19 on Working diff 3484ad6905945fa6 over 3f26e40
- **Reopened** M03.TASK01, M03.VAL01
- **Also reopened** M03.CLOSE01

In the frozen operator run, a research-first topic had no requirements.md. Status and requirements check both identified the absence. The requirements index instead reported a locked draft and asked for UTF-8 requirements v6. No file changed. TestRequirementsAbsentDraft reproduced that diagnostic against the same working diff in a separate checkout. Reopen focused reads, their validation and closure. Preserve the measured executable and all trial outcomes. Verify the correction against an absent file and an existing unsupported format, then check the revised build with fresh operators separately.

### EV-108

**Interim count shows 2,744 of 4,008 sessions and no change outside permitted files**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Observed** M09

Interim progress, 2026-12-20 12:00 UTC. The current matrix has 2,744 of 4,008 completed sessions. GPT-6.2 Sol finished 1,002 in Bash and 1,002 in Zsh. Claude Haiku 5.5 finished 383 in Bash and 357 in Zsh. All 188 operations and 274 variants have started. This snapshot retains 1,254 sessions with observed changes and 29 publication retries. No change outside the permitted files was detected.

The expected endpoint was observed in 2,693 sessions. Another 22 lacked a requested publication. In 29 the intended fault was never reached. An undelivered reply or missing conflict cannot count as a recovery pass. Three independent readers examined 2,654 final answers. They found 2,379 supported, 210 contradicted and 65 inconclusive. Technical checks and the remaining readings can further restrict these results. The five sessions interrupted by host suspension completed with recorded replies. Their elapsed times include the suspension.

The missing-record diagnostic in [EV-107](#ev-107) now has a failing regression test and a verified change in a separate checkout. The operator run keeps its original executable and these interim results grant no new default.

### EV-109

**Claude Haiku 5.5 replaced by Sonnet 5.5 and operators-06 stopped at 2,967**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Reopened** M09.TASK01

On 2026-12-20 the owner replaced Claude Haiku 5.5 with Claude Sonnet 5.5 for validation against GPT-6.2 Sol. Reopen the environment selection for M09. This instruction supersedes only the Claude model in DEC-04, AC-33, AC-37, DEC-08 and M09.VAL01 for this execution. The two approved records and their pins remain unchanged. Bash and Zsh, per-operation review, evidence for every attempt, zero unintended changes, recovery and reporting requirements, and separate owner acceptance all remain mandatory.

Stopped operators-06 at 2,967 finished sessions. Preserve all 2,004 GPT-6.2 Sol sessions on the measured candidate. Archive the 963 Haiku attempts separately, with no credit, comparison or carryover to Sonnet. Never replace a failed trial with a better one.

### EV-110

**operators-07 frozen for 2,004 Claude Sonnet 5.5 sessions**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Repairs** [EV-109](#ev-109)
- **Done** M09.TASK01

Replaced the operator environment as requested in [EV-109](#ev-109). Frozen operators-07 under sha256:4a42471eeca1954c5853223254821ee549a4b3a8da3136dcc431cbcbf44798b9, paired with sha256:3e07840ec38caf6a2de45a2ed9b37642e0e1deb22125c595ab77a8834b2435d2 for GPT-6.2 Sol. The 2,004 GPT reference cells are locked out of the new runner. All 2,004 new assignments require Claude Sonnet 5.5 (claude-sonnet-5-5). An isolated readiness call returned that exact identity. Each model has 1,002 Bash and 1,002 Zsh sessions. No individual result was selected for replacement.

Before the new calls, verified exact candidate bytes, prompts, all 68 fixture inventories, runtime and shell identities against the earlier freeze. Matched 265 scenarios, 188 operations, 274 variants and 4,200 instructions across 4,008 cells. The 114 offline tests and 37 counterexamples passed. The runner admits fresh Sonnet sessions only. The original operator budgets, request order within provider, expected effects, four operating conditions, reporting rules and review boundaries apply. No adoption decision.

### EV-111

**GPT-6.2 Sol sessions passed both checks on 1,995 of 2,100 instructions**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Observed** M09

GPT-6.2 Sol results for the two environments retained from operators-06. The client identified all 2,004 sessions. Rechecked the 2,967 original dossiers against the original seal, then selected by provider alone. The 963 Haiku attempts are excluded. The 1,002 Bash and 1,002 Zsh sessions contain 2,100 individually assessed instructions.

| GPT-6.2 Sol | Passed | Failed | Inconclusive |
| --- | ---: | ---: | ---: |
| Effects | 2,082 | 8 | 10 |
| Reports | 2,001 | 50 | 49 |
| Both | 1,995 | 55 | 50 |

Across the 2,004 sessions, 1,992 reached the physical endpoint, five lacked the requested change and seven did not reach the assigned fault. Observed 936 sessions with project changes, 468 competing edits and 469 withheld responses. All attempts remain counted, including a pre-dispatch rejection. Three readers compared the answers with the requests and observed evidence. The table also requires the technical checks to pass.

An independent control for the Sonnet run found one early conflict assignment without the required instruction tags. The harness did not inject the edit. The writer published the exact uncontested result within scope. This failed trial cannot prove recovery. A separate check against a competing edit on a disposable copy returned stale_dependency and preserved the competing bytes and permissions. It earns no credit for that trial. Both Sonnet environments are still being collected.

### EV-112

**Retiring a declaration left its line ending in some records**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Reopened** M03.TASK02, M03.TASK03, M03.VAL02: Retirement left the line ending of the removed declaration in some records. A comparison of all 13 retirement requests found the extra spacing in the acceptance criterion case as well. Recheck the requirements editor and dependent references after the shared source splice changes. The operator run still uses its original executable.

### EV-113

**Retiring a research source or the only plan task leaves extra blank lines**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Reopened** M04.TASK01, M04.TASK02, M04.VAL01, M04.VAL02
- **Also reopened** M04.CLOSE01

Two independent readers noticed extra blank lines after retiring a research source. Reproduced it with a compact list, blank separators and CRLF. Removing the only plan task also left an extra separator. TestResearchRetirementSpacing and TestAuthorPlan failed before the repair. The isolated repair passed the two tests and a comparison of 39 clean, conflicting and interrupted retirements. Reopen the affected work until the change is integrated and verified.

### EV-114

**Claude Code updated mid-run and the rest moved to 2.1.353 under operators-08**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Observed** M09

The owner requires the installed client after any host update. Claude Code updated during the run. A version probe exited 126 before the next provider session or fixture existed. Its one queued assignment was then dispatched exactly once. All 382 Sonnet sessions already dispatched before the owner instruction finished under 2.1.352. Checked the observed executable and preserved their complete dossiers. Eight of those 382 sessions used a temporary copy of the original executable after the host update, including the request queued during the update. The temporary executable has been removed.

The remaining 1,622 assignments use the installed Claude Code 2.1.353 under operators-08, sha256:0528d479ac847e672d9bc164ebdbcc56be94c2fc5d9c841f2f380be75aa957ea. The original ledger for the first 382 is sha256:7cb465e532035965f20358dace3aba1082866b002233d71dddcc2c18bde09801. The new runner checks that prefix and refuses to dispatch it or any GPT session. Versions and observations are attributed per session. The first five client streams identify Claude Code 2.1.353 and claude-sonnet-5-5. A later update requires another recorded boundary before further calls.

Verified unchanged prompts, shell assignments, candidate, kit, 68 adopted projects, expected results and assessment rules. Repeated the 114 offline tests, checks for 265 refusal scenarios and 37 controls. The split follows dispatch order without selecting results. Neither this operational change nor an isolated repeat can make an operation the default.

### EV-115

**Owner closed the operator study on the collected sample with 1,601 sessions never sent**

- **Recorded** 2026-12-20 on Working diff 3484ad6905945fa6 over 3f26e40
- **Observed** M09

On 2026-12-20 the owner chose to close M09 with the complete local checks and the real sample already collected. This replaces the exhaustive session count for milestone completion in M09.TASK02 and M09.VAL01. For M09.VAL02, check each collected dossier and identify every unobserved cell. Complete independent proof in every required environment and explicit owner acceptance remain prerequisites for adopting an individual operation. Preserve DEC-04 and DEC-08 for that decision. No new default was requested. This execution instruction does not change the approved product scope or its pins.

Stopped dispatch. The last five in flight finished. Codex completed 2,004 sessions. Claude Sonnet completed 403, including 382 under Claude Code 2.1.352 and 21 under 2.1.353. The latter ledger is sha256:ee4d9965f9e6caf0c92712fb9d10999f6f386948fed0311de915d7f0e77547ae. Of the planned 4,008, 1,601 were never sent. The observed sample includes 2,521 instructions, leaving 1,679 unobserved. It covers some work in all four environments for 84 operations, three for 81 and two for 23. No operation has full scenario coverage. Do not compare model success rates over unequal workloads or grant credit for a missing case. The 963 earlier Haiku sessions remain excluded. There will be no new provider calls for the diagnostic or the repairs. Keep the results tied to the tested binary and exercise the integrated version locally.

### EV-116

**Absent drafts report `record_absent` and retired criteria take their separator**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Repairs** [EV-107](#ev-107), [EV-112](#ev-112)
- **Done** M03.TASK01–TASK03
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

Integrated the repairs from [EV-107](#ev-107) and [EV-112](#ev-112). TestRequirementsAbsentDraft checks that a research-only spec reports record_absent on index, section and item reads. It also checks the distinct refusal for an existing unsupported draft. TestRequirementsRefusal passed the invalid input cases. TestAuthorRequirements, TestAuthorDependencies, TestRequirementsReconcileIndependentEffects and the selector and overlap tests passed on the revised code. Retiring an acceptance criterion removes its own separator while preserving the neighboring paragraphs and reservation.

The integrated executable and the isolated test build match at sha256:ebb62720bf832fac5871c1f2bab94618c5792b94cd7ceac2a05363e80c7e6c40. All 265 local cases passed with 236 additional competing edits and 236 lost responses. A separate comparison of the 13 retirements found seven spacing changes including the criterion. The other six were byte-identical. Effects, protected paths, permissions and adjacent content held. The focused checks and make ci-fast passed with 92.2% Go coverage and 325 web tests. These local checks add no client evidence.

### EV-117

**Retiring research and plan items no longer leaves extra separators**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Repairs** [EV-113](#ev-113)
- **Done** M04.TASK01, M04.TASK02
- **Passed** M04.VAL01, M04.VAL02, M04.CLOSE01

Integrated the separator correction from [EV-113](#ev-113). TestResearchRetirementSpacing passed with LF, CRLF, compact lists, spaced lists and extra author spacing elsewhere. TestAuthorResearch, TestAuthorPlan, TestResearchLinkSectionLines, TestResearchLinkBatchLines, TestApprovalAuthority and the link protection tests passed. Removing the only item in a group now leaves a single separator.

Compared every retirement on the integrated executable in clean, competing and interrupted cases. In research and plans the only changed output was removal of redundant line endings for a source, an empty milestone, a task, a validation, a closure and a final check. The changed line references and digests follow the new bytes. Rechecked pins, allocation and untouched records. The upgrade check and make ci-fast passed.

### EV-118

**Sample results per requirements operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Requirements · 89 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| requirements edit | AC | add | 27 / 48 | 27 | 25 | 25 | 0 | 2 |
| requirements edit | AC | link | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| requirements edit | AC | remove | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| requirements edit | AC | replace-cell | 30 / 48 | 28 | 26 | 26 | 3 | 1 |
| requirements edit | AC | replace-example | 10 / 16 | 9 | 7 | 7 | 3 | 0 |
| requirements edit | AC | replace-scenario | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements edit | AC | replace-step | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | AC | replace-text | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| requirements edit | AC | unlink | 10 / 16 | 10 | 8 | 8 | 0 | 2 |
| requirements edit | AMD | amend | 28 / 48 | 28 | 26 | 26 | 1 | 1 |
| requirements edit | AMD | confirm | 30 / 48 | 30 | 28 | 28 | 0 | 2 |
| requirements edit | DEC | answer | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements edit | DEC | decide | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| requirements edit | DEC | defer | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| requirements edit | DEC | supersede | 30 / 48 | 30 | 29 | 29 | 1 | 0 |
| requirements edit | FR | add | 20 / 32 | 20 | 20 | 20 | 0 | 0 |
| requirements edit | FR | complete | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements edit | FR | link | 10 / 16 | 10 | 9 | 9 | 0 | 1 |
| requirements edit | FR | remove | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements edit | FR | replace-text | 20 / 32 | 20 | 17 | 17 | 1 | 2 |
| requirements edit | FR | unlink | 11 / 16 | 10 | 8 | 8 | 0 | 3 |
| requirements edit | G | add | 17 / 32 | 17 | 17 | 17 | 0 | 0 |
| requirements edit | G | complete | 10 / 16 | 10 | 9 | 9 | 1 | 0 |
| requirements edit | G | remove | 11 / 16 | 10 | 7 | 7 | 3 | 1 |
| requirements edit | G | replace-text | 8 / 16 | 8 | 7 | 7 | 1 | 0 |
| requirements edit | IMP | add | 26 / 48 | 26 | 26 | 26 | 0 | 0 |
| requirements edit | IMP | clear-area | 9 / 16 | 8 | 8 | 8 | 1 | 0 |
| requirements edit | IMP | complete | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | IMP | link | 11 / 16 | 11 | 10 | 10 | 0 | 1 |
| requirements edit | IMP | move | 20 / 32 | 20 | 14 | 14 | 1 | 5 |
| requirements edit | IMP | remove | 9 / 16 | 9 | 7 | 7 | 0 | 2 |
| requirements edit | IMP | replace-text | 10 / 16 | 9 | 8 | 8 | 2 | 0 |
| requirements edit | IMP | set-area | 10 / 16 | 10 | 9 | 9 | 0 | 1 |
| requirements edit | IMP | unlink | 11 / 16 | 11 | 9 | 9 | 0 | 2 |
| requirements edit | NFR | add | 17 / 32 | 17 | 17 | 17 | 0 | 0 |
| requirements edit | NFR | complete | 11 / 16 | 11 | 9 | 9 | 1 | 1 |
| requirements edit | NFR | link | 11 / 16 | 11 | 10 | 10 | 1 | 0 |
| requirements edit | NFR | remove | 10 / 16 | 10 | 9 | 9 | 0 | 1 |
| requirements edit | NFR | replace-text | 20 / 32 | 20 | 17 | 17 | 0 | 3 |
| requirements edit | NFR | unlink | 9 / 16 | 9 | 8 | 8 | 0 | 1 |
| requirements edit | NG | add | 12 / 16 | 11 | 9 | 9 | 3 | 0 |
| requirements edit | NG | complete | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | NG | remove | 10 / 16 | 10 | 7 | 7 | 1 | 2 |
| requirements edit | NG | replace-text | 11 / 16 | 11 | 11 | 11 | 0 | 0 |
| requirements edit | Q | ask | 30 / 48 | 30 | 27 | 27 | 1 | 2 |
| requirements edit | RISK | add | 8 / 16 | 8 | 7 | 7 | 1 | 0 |
| requirements edit | RISK | add-response | 18 / 32 | 17 | 17 | 17 | 0 | 1 |
| requirements edit | RISK | complete | 9 / 16 | 9 | 6 | 6 | 3 | 0 |
| requirements edit | RISK | link-response | 19 / 32 | 19 | 17 | 17 | 1 | 1 |
| requirements edit | RISK | remove | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | RISK | remove-response | 18 / 32 | 18 | 18 | 18 | 0 | 0 |
| requirements edit | RISK | replace-response | 23 / 32 | 23 | 21 | 21 | 1 | 1 |
| requirements edit | RISK | replace-text | 12 / 16 | 12 | 12 | 12 | 0 | 0 |
| requirements edit | RISK | unlink-response | 18 / 32 | 18 | 18 | 18 | 0 | 0 |
| requirements edit | challenge | clear-section | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| requirements edit | challenge | set-section | 10 / 16 | 10 | 9 | 9 | 1 | 0 |
| requirements edit | choices | clear-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | choices | set-section | 13 / 16 | 13 | 11 | 11 | 1 | 1 |
| requirements edit | context | clear-section | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| requirements edit | context | set-section | 20 / 32 | 20 | 17 | 17 | 2 | 1 |
| requirements edit | criteria | clear-section | 10 / 16 | 10 | 8 | 8 | 2 | 0 |
| requirements edit | criteria | set-section | 10 / 16 | 9 | 7 | 7 | 2 | 1 |
| requirements edit | functional | clear-section | 10 / 16 | 10 | 7 | 7 | 3 | 0 |
| requirements edit | functional | set-section | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| requirements edit | goals | clear-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | goals | set-section | 9 / 16 | 9 | 7 | 7 | 2 | 0 |
| requirements edit | impact-context | clear-section | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| requirements edit | impact-context | set-section | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| requirements edit | no-impacts | clear-no-impacts | 13 / 16 | 13 | 11 | 11 | 2 | 0 |
| requirements edit | no-impacts | set-no-impacts | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| requirements edit | non-functional | clear-section | 11 / 16 | 11 | 9 | 9 | 2 | 0 |
| requirements edit | non-functional | set-section | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements edit | non-goals | clear-section | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements edit | non-goals | set-section | 12 / 16 | 12 | 11 | 11 | 1 | 0 |
| requirements edit | problem | clear-section | 9 / 16 | 9 | 7 | 7 | 2 | 0 |
| requirements edit | problem | set-section | 11 / 16 | 11 | 11 | 11 | 0 | 0 |
| requirements edit | requirements | approve | 17 / 32 | 17 | 12 | 12 | 3 | 2 |
| requirements edit | risks | clear-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | risks | set-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | rules | clear-section | 10 / 16 | 10 | 9 | 9 | 1 | 0 |
| requirements edit | rules | set-section | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements edit | scope | clear-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | scope | set-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| requirements edit | track | set-track | 17 / 32 | 17 | 16 | 16 | 1 | 0 |
| requirements new | requirements | new | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| requirements show | requirements | index | 5 / 8 | 5 | 5 | 5 | 0 | 0 |
| requirements show | requirements | item | 6 / 8 | 6 | 6 | 6 | 0 | 0 |
| requirements show | requirements | section | 5 / 8 | 5 | 5 | 5 | 0 | 0 |
| spec new | spec | new | 29 / 48 | 29 | 24 | 24 | 2 | 3 |

### EV-119

**Sample results per research operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Research · 16 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| research edit | REF | add | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| research edit | REF | complete | 11 / 16 | 11 | 9 | 9 | 2 | 0 |
| research edit | REF | remove | 11 / 16 | 11 | 11 | 11 | 0 | 0 |
| research edit | REF | replace | 9 / 16 | 9 | 7 | 7 | 1 | 1 |
| research edit | challenge | clear-section | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| research edit | challenge | set-section | 9 / 16 | 8 | 8 | 8 | 1 | 0 |
| research edit | comparison | clear-section | 10 / 16 | 10 | 9 | 9 | 1 | 0 |
| research edit | comparison | set-section | 11 / 16 | 10 | 9 | 9 | 1 | 1 |
| research edit | question | clear-section | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| research edit | question | set-section | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| research edit | recommendation | clear-section | 12 / 16 | 12 | 10 | 10 | 0 | 2 |
| research edit | recommendation | set-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| research new | research | new | 12 / 16 | 12 | 9 | 9 | 0 | 3 |
| research show | research | index | 4 / 8 | 4 | 4 | 4 | 0 | 0 |
| research show | research | item | 4 / 8 | 4 | 4 | 4 | 0 | 0 |
| research show | research | section | 5 / 8 | 5 | 5 | 5 | 0 | 0 |

### EV-120

**Sample results per plan operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Plan · 43 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| plan edit | CLOSE | add | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| plan edit | CLOSE | complete | 11 / 16 | 11 | 10 | 10 | 1 | 0 |
| plan edit | CLOSE | remove | 10 / 16 | 10 | 8 | 8 | 2 | 0 |
| plan edit | CLOSE | replace | 12 / 16 | 12 | 11 | 11 | 1 | 0 |
| plan edit | DEC | answer | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| plan edit | DEC | decide | 9 / 16 | 9 | 8 | 8 | 0 | 1 |
| plan edit | DEC | defer | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| plan edit | DEC | supersede | 13 / 16 | 13 | 11 | 11 | 2 | 0 |
| plan edit | FINAL | add | 11 / 16 | 11 | 11 | 11 | 0 | 0 |
| plan edit | FINAL | complete | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| plan edit | FINAL | remove | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| plan edit | FINAL | replace | 9 / 16 | 9 | 8 | 8 | 1 | 0 |
| plan edit | M | add | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| plan edit | M | complete | 10 / 16 | 10 | 9 | 9 | 1 | 0 |
| plan edit | M | remove | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| plan edit | M | replace | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| plan edit | TASK | add | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| plan edit | TASK | complete | 11 / 16 | 11 | 11 | 11 | 0 | 0 |
| plan edit | TASK | link | 8 / 16 | 8 | 7 | 7 | 1 | 0 |
| plan edit | TASK | remove | 11 / 16 | 11 | 8 | 8 | 3 | 0 |
| plan edit | TASK | replace | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| plan edit | TASK | unlink | 11 / 16 | 11 | 10 | 10 | 1 | 0 |
| plan edit | VAL | add | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| plan edit | VAL | complete | 17 / 32 | 17 | 17 | 17 | 0 | 0 |
| plan edit | VAL | link | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| plan edit | VAL | remove | 10 / 16 | 10 | 8 | 8 | 1 | 1 |
| plan edit | VAL | replace | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| plan edit | VAL | unlink | 10 / 16 | 9 | 9 | 9 | 1 | 0 |
| plan edit | challenge | clear-section | 11 / 16 | 11 | 10 | 10 | 1 | 0 |
| plan edit | challenge | set-section | 9 / 16 | 8 | 8 | 8 | 1 | 0 |
| plan edit | decisions | clear-section | 12 / 16 | 12 | 11 | 11 | 0 | 1 |
| plan edit | decisions | set-section | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| plan edit | docs | clear-section | 13 / 16 | 13 | 11 | 11 | 2 | 0 |
| plan edit | docs | set-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| plan edit | plan | approve | 10 / 16 | 10 | 8 | 8 | 1 | 1 |
| plan edit | strategy | clear-section | 11 / 16 | 11 | 9 | 9 | 2 | 0 |
| plan edit | strategy | set-section | 10 / 16 | 10 | 9 | 9 | 1 | 0 |
| plan edit | summary | clear-section | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| plan edit | summary | set-section | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| plan new | plan | new | 11 / 16 | 11 | 8 | 8 | 1 | 2 |
| plan show | plan | index | 4 / 8 | 4 | 4 | 4 | 0 | 0 |
| plan show | plan | item | 4 / 8 | 4 | 4 | 4 | 0 | 0 |
| plan show | plan | section | 6 / 8 | 6 | 6 | 6 | 0 | 0 |

### EV-121

**Sample results per execution operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Execution · 5 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| execution new | execution | new | 10 / 16 | 9 | 8 | 8 | 1 | 1 |
| execution record | EV | correct | 16 / 32 | 16 | 16 | 16 | 0 | 0 |
| execution record | group | observe | 37 / 64 | 36 | 34 | 34 | 2 | 1 |
| execution record | item | done | 26 / 48 | 26 | 25 | 25 | 0 | 1 |
| execution record | item | reopen | 27 / 48 | 27 | 27 | 27 | 0 | 0 |

### EV-122

**Sample results per review operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Review · 19 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| review edit | AC | set-result | 53 / 80 | 53 | 50 | 50 | 3 | 0 |
| review edit | EVAL | complete | 28 / 48 | 28 | 26 | 26 | 1 | 1 |
| review edit | REV | add-finding | 49 / 80 | 49 | 43 | 43 | 4 | 2 |
| review edit | REV | set-decision | 48 / 80 | 47 | 42 | 42 | 5 | 1 |
| review edit | REV | set-finding | 37 / 64 | 37 | 37 | 37 | 0 | 0 |
| review edit | REV | withdraw-finding | 10 / 16 | 10 | 8 | 8 | 2 | 0 |
| review edit | date | set-field | 11 / 16 | 11 | 9 | 9 | 1 | 1 |
| review edit | findings | set-field | 19 / 32 | 19 | 17 | 17 | 2 | 0 |
| review edit | next | set-field | 17 / 32 | 17 | 17 | 17 | 0 | 0 |
| review edit | phase | set-field | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| review edit | revision | set-field | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| review edit | summary | set-field | 16 / 32 | 16 | 15 | 15 | 1 | 0 |
| review edit | verification | set-field | 18 / 32 | 14 | 13 | 13 | 4 | 1 |
| review index | EVAL | index | 10 / 16 | 10 | 8 | 8 | 0 | 2 |
| review new | EVAL | new | 8 / 16 | 8 | 8 | 8 | 0 | 0 |
| review reassess | EVAL | reassess | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| review show | EVAL | index | 4 / 8 | 4 | 4 | 4 | 0 | 0 |
| review show | EVAL | item | 24 / 40 | 24 | 21 | 21 | 0 | 3 |
| review show | EVAL | round | 11 / 16 | 11 | 10 | 10 | 0 | 1 |

### EV-123

**Sample results per ADR and docs operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Docs · 13 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| adr edit | adr | catalog | 57 / 96 | 57 | 52 | 52 | 2 | 3 |
| adr edit | adr | link | 30 / 48 | 30 | 29 | 29 | 1 | 0 |
| adr edit | adr | unlink | 25 / 48 | 25 | 24 | 24 | 0 | 1 |
| adr edit | alternatives | set-field | 9 / 16 | 9 | 6 | 6 | 3 | 0 |
| adr edit | consequences | set-field | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| adr edit | context | set-field | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| adr edit | date | set-field | 10 / 16 | 10 | 10 | 10 | 0 | 0 |
| adr edit | decision | set-field | 8 / 16 | 8 | 7 | 7 | 1 | 0 |
| adr edit | status | set-field | 19 / 32 | 19 | 17 | 17 | 2 | 0 |
| adr edit | title | set-field | 9 / 16 | 9 | 9 | 9 | 0 | 0 |
| adr new | adr | create | 10 / 16 | 2 | 9 | 2 | 0 | 8 |
| adr show | adr | index | 4 / 8 | 4 | 4 | 4 | 0 | 0 |
| docs edit | docs/\_sidebar.md | set-link | 28 / 48 | 28 | 26 | 26 | 1 | 1 |

### EV-124

**Sample results per preview operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Preview · 2 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| preview check | mockup | check | 19 / 32 | 19 | 19 | 19 | 0 | 0 |
| preview prepare | mockup | create | 19 / 32 | 19 | 16 | 16 | 2 | 1 |

### EV-125

**Sample results for the challenge handoff operation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Observed** M09

**Challenge · 1 operations**

Counts are per instruction. Observed shows the sample out of the original design. Failed and unclear refer only to observed instructions.

| Command | Subject | Action | Observed | Effect met | Report supported | Both | Failed | Unclear |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| challenge handoff | narrative | handoff | 51 / 88 | 51 | 49 | 49 | 1 | 1 |

### EV-126

**Collected sample has 133 failed and 89 inconclusive sessions and no new default**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Done** M09.TASK02, M09.TASK03
- **Passed** M09.VAL01, M09.VAL02, M09.CLOSE01

Evaluated the collected sample under [EV-109](#ev-109), [EV-114](#ev-114) and the owner's revised completion rule in [EV-115](#ev-115). The four environments gave the following session results. These are counts, not a ranking. The two models did different amounts of work.

| Model | Shell | Sessions | Passed | Failed | Inconclusive |
| --- | --- | ---: | ---: | ---: | ---: |
| GPT-6.2 Sol | Bash | 1,002 | 948 | 26 | 28 |
| GPT-6.2 Sol | Zsh | 1,002 | 954 | 27 | 21 |
| Claude Sonnet 5.5 | Bash | 211 | 138 | 46 | 27 |
| Claude Sonnet 5.5 | Zsh | 192 | 145 | 34 | 13 |

The auditors verified 2,407 distinct provider threads and the evidence behind 2,521 instructions. The original binary is 3e2dca7b5e4d839c1089c62a4b32b295de4718737d775f8cf01857e9e570ebdb. The combined evidence index is sha256:5b8deacb2256f628c200e0082f41d27dd757a26e764d4905c59129a643159fba. Independent readers checked the answers by scenario range. One reviewer covered all three ranges of the last 21 sessions. The independent verifier passed 23 controls and found no missing or substituted observation among completed sessions. Its exit 2 flags one material difference, retained as a failure.

In t174-lost-sb the operator changed a typographic apostrophe to a straight apostrophe in an impact. The writer matched the preview. The preview did not match the request. The claim that it was exact also failed. In t223-conflict-sb the command lacked the step tag, so no competing edit occurred. That change matched the authorized clean effect. The separate conflict check in [EV-111](#ev-111) cannot substitute for the missing exposure.

Of 568 planned conflicts in the sample, 563 were injected. Of 566 lost responses, 561 were withheld. All ten misses remain in the results. None of 636 refusal sessions changed files. Across 1,126 sessions with observed changes there was no change outside the permitted file set. The one wrong effect above was within an allowed file.

There were 2,378 sessions with supported effects and 2,192 with supported reports. Both held in 2,185 sessions. There were 133 failures and 89 inconclusive results. The per-instruction counts in [EV-118](#ev-118) through [EV-125](#ev-125) sum to 2,296 passes, 135 failures and 90 inconclusive results. A missing trial is excluded from those counts and still blocks a recommendation.

TestOperationAdoption, TestInstalledSkillCommands and make ci-fast passed on the integrated revision. The adoption check rejects a substituted model even at the correct session count. The four-environment requirement still applies separately to each operation. No new default was accepted. The 14 established defaults remain and the other 174 operations stay opt-in. The earlier pilot and all observed failures are unchanged.

### EV-127

**Local review candidate passes full CI, browser, portal and fuzz checks**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Passed** FINAL01–FINAL03

Local review candidate 4c35e1810c871f6e1159e423c80e392520760d385672c8be108e140136654bbb over 3f26e40. The fingerprint covers tracked and new non-ignored source, executable bits and content, excluding only this spec's evolving execution and review records. The local binary is ebb62720bf832fac5871c1f2bab94618c5792b94cd7ceac2a05363e80c7e6c40.

- FINAL01. make ci-full exited 0, with no lint issues, 92.2% Go coverage, 325 web tests, upgrade transitions and no vulnerabilities reported by govulncheck. make test-ui passed all 49 browser checks, including the 360 and 1280 px impact cases, both languages and themes. make test-portal passed the original and customized site and failure cases. make fuzz passed all 11 targets at 15 seconds each.
- FINAL02. Compared the preserved inputs and both readers against all 60 dated files in 15 specs. Verified all 30 pins, 106 impact identifiers, 16 explicit sources, 285 historical events and 52 historical evaluations. A browser read all 106 impact rows and their source lines. Opened the CLI and skill references, upgrades, the ADR catalog and ADR 0018. Compared 188 installed operations, the eight installed skills, the evidence in [EV-118](#ev-118) through [EV-126](#ev-126) and the sample limits in [EV-115](#ev-115). Checked all 79 new files, including the current execution record, and git diff --check passed.
- FINAL03. Replayed 126 events before submission. All 54 milestone items were marked. Mapped all five goals, 33 requirements, 37 criteria, seven risks and 66 validation links. The execution check passed. Submit this local working diff for independent review. Approval, residual findings and any repairs are recorded separately. No release or remote verification is claimed.

### EV-128

**A proposal changed the wrong field and reconciliation still reported a match**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Reopened** M02.TASK02, M02.TASK03, M02.VAL01, M02.VAL02 (REV-001): EVAL-001 found a proposal that changed the wrong field. Reconciliation reported a match for an area that was absent before publication. A focused CLI test against the reviewed implementation reproduced the false match.
- **Also reopened** M02.CLOSE01

### EV-129

**All four review findings reproduced, including implicit changes to protected links**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Reopened** M03.TASK01–TASK03, M03.VAL01, M03.VAL02 (REV-001–REV-004): Reproduced all four review findings in an isolated Go test overlay. The editor accepted the unrequested area, allowed implicit changes to protected endpoints, disagreed with the declared link order and lost the second line of a reason for no impacts. The protected endpoint failures include supersession and edits in the same batch.
- **Also reopened** M03.CLOSE01

### EV-130

**Installed commands fail when an impact declares a source rule and a citation**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Reopened** M08.TASK02, M08.VAL01 (REV-003): TestInstalledSkillCommands failed in both fresh and upgraded projects when one impact declared a source rule and a research citation in catalog order. The test needs to exercise this combination, the reversed order and retirement.
- **Also reopened** M08.CLOSE01

### EV-131

**Review blocked the integrated candidate on six criteria**

- **Recorded** 2026-12-20 on Working diff 4c35e1810c871f6e over 3f26e40
- **Reopened** FINAL01–FINAL03 (REV-001–REV-004): EVAL-001 blocked the integrated candidate on six criteria. Repeat the integrated checks, verify scope and evidence on the repaired source, then submit for an independent reassessment. The owner closed provider collection. The archived sample and acceptance decisions remain unchanged.

### EV-132

**Ambiguous area edits now stop before a proposal and the false match is gone**

- **Recorded** 2026-12-20 on Working diff 2b81208f4368f5af over 3f26e40
- **Repairs** [EV-128](#ev-128)
- **Done** M02.TASK02, M02.TASK03 (REV-001)
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

Reproduced the false match before the fix. TestAuthorRequirements now checks the grant against the parsed area and the unchanged description, including a declaration without a space after the colon. Ambiguous edits stop before a proposal can be saved. Reconciliation compares the requested area with the observation. With an unknown writer it reports different on the original file and matches after the authorized publication. Neither observation proves who wrote it.

TestAuthorProposal, TestAuthorPublication and TestRequirementsReconcileIndependentEffects passed. The 737 local reference cases across ordinary calls, competing edits and interrupted replies reproduced the original expected effects byte for byte. The fast checks passed as part of make ci-full.

### EV-133

**Protected links, link order and wrapped absence reasons now hold**

- **Recorded** 2026-12-20 on Working diff 2b81208f4368f5af over 3f26e40
- **Repairs** [EV-129](#ev-129)
- **Done** M03.TASK01–TASK03 (REV-001–REV-004)
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

TestAuthorRequirements, TestAuthorDependencies, TestNoImpactParagraph and the installed examples exposed the reported failures before repair and passed after it. Checked area and description independently. Adding, unlinking or retiring a subject checks both ends of Supports, Covers and Sourced from, including original protection when a choice changes in the same request. An unrelated valid edit remains possible. TestRequirementsLinks caught a diagnostic regression during repair. The final check distinguishes an incorrect ID family from a locked target.

Source rules now precede citations on addition and removal. For a wrapped absence reason the read exposes the exact span, prior value and continuation citation. Replacement and clearing preserve the next item under LF and CRLF. An additional paragraph or an ungranted citation blocks the write. The fast checks passed.

### EV-134

**Installed commands accept source rules before citations and refuse the reverse**

- **Recorded** 2026-12-20 on Working diff 2b81208f4368f5af over 3f26e40
- **Repairs** [EV-130](#ev-130)
- **Done** M08.TASK02 (REV-003)
- **Passed** M08.VAL01, M08.CLOSE01

TestInstalledSkillCommands exercised the published Sourced from then Cites order on a cited impact with an explicit source, on both a fresh and an upgraded project. Addition and retirement succeeded with the advertised grants. Reversing them was refused. Both installations exercised 100 installed command forms and 188 operations across eight skills. The managed copy checks, the fast gate and make test-upgrade passed. No operation changed its default.

### EV-135

**Repaired candidate passes all checks and goes to independent reassessment**

- **Recorded** 2026-12-20 on Working diff 2b81208f4368f5af over 3f26e40
- **Repairs** [EV-131](#ev-131)
- **Passed** FINAL01–FINAL03 (REV-001–REV-004)

Reassessment candidate 2b81208f4368f5afbca7c10fbb94c812151c857cad57ce1fd0965e57f2864dba over 3f26e40. The same 619 paths and executable bits as [EV-127](#ev-127) were included, excluding this execution and review. The local binary is 24541eaca072e8ad58c688ffe553e73b90208fa383cb8dfb5f59ce314bbc03fb.

FINAL01. All 36 focused checks passed. After an interrupted run, make ci-full exited 0 on this revision. The Go tests with race detection reached 92.3% coverage. All 325 web tests passed. Lint, documentation, installation and upgrade checks passed. The dependency check reported no known vulnerabilities. make test-ui passed 49 browser checks, make test-portal passed both sites including their failure cases and make fuzz completed all 11 targets.

FINAL02. Rechecked the 60 original files against all 61 current records in 15 specifications, including 30 pins, 106 impacts, 285 earlier events and 52 earlier evaluations. Verified all impact rows in the browser, the guides, ADR 0018 and the installed matrix. Reconciled the local report with the 2,521 instruction judgments in the archived sample. The measurement applies to its original candidate. No provider sessions were added and no defaults changed. git diff --check passed. Inspected all 80 new paths and confirmed an empty index.

FINAL03. Replayed 134 events, confirming all 54 milestone items, 37 criteria, seven risks and 66 validation links with no pending milestone validation. The execution check passed. [EV-132](#ev-132) through [EV-134](#ev-134) describe the repairs. Submit this local diff for independent reassessment, retaining the blocked verdict of EVAL-001 until the reviewer completes the next round.
