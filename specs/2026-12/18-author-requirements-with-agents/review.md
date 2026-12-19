<!-- faber:review v2 -->
# Independent review — author requirements with agents

> Record · en · `specs/2026-12/18-author-requirements-with-agents/review.md`
> Requirements: `specs/2026-12/18-author-requirements-with-agents/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-005](#eval-005) · **Pending** · —

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-005](#eval-005) | 2026-12-19 | local | Working diff 8b9141b27e792a1f75… | APPROVED | 0 |
| [EVAL-004](#eval-004) | 2026-12-19 | local | Working diff 2e3f6edbef54 over … | CHANGES_REQUESTED | 1 |
| [EVAL-003](#eval-003) | 2026-12-19 | local | Working diff 2c85e27391d1 over … | CHANGES_REQUESTED | 1 |
| [EVAL-002](#eval-002) | 2026-12-18 | local | Working diff 129fadf77b94 over … | CHANGES_REQUESTED | 1 |
| [EVAL-001](#eval-001) | 2026-12-18 | local | 5ba84aedf145f6da6403aac2731f0a3… | BLOCKED | 19 |
<!-- /faber:index -->

## EVAL-001

> Date: 2026-12-18
> Phase: local
> Revision: 5ba84aedf145f6da6403aac2731f0a37f612772b on codex/ui-refinements, eight commits over 65d2842
> Verdict: BLOCKED

### 1. Executive Summary

Hold integration. Five blockers allow conflicting approval metadata, a correction under a deferred owner question, the loss of permission restrictions, changes to a protected identifier at its boundary and a diagnostic that blames the wrong operation. There are also twelve major and two minor findings.

Keep direct Markdown as the skill default. The stop at 180 sessions followed DEC-10. The two experimental flag interfaces account for all 13 unintended writes. Neither of the two exact saves made through the JSON candidate completed the operator workflow. The comparison cannot establish a winner or reliable recovery.

### 2. Verification by Axis

**Scope and authority.** The owner approved the scope including AMD-01, then the plan and the two outstanding choices on 2026-12-18. Q-01, Q-02 and Q-03 resolve to DEC-09, DEC-02 and DEC-10. The change implements focused reads and one JSON batch for G, NG, FR, NFR and AC. The CLI assigns IDs and retains relative Markdown for AC bodies. Narrative, risks and choices remain outside the editor. No old record, evidence pin, UI write path, adoption decision or alternative shipping interface changed. G-01 through G-03 have gaps below. G-04 remains open.

**Revision and independence.** Reviewed all 51 files in `65d2842...5ba84ae` on `codex/ui-refinements`, eight commits from `fa734c8` through `5ba84ae`. Both index and working tree were clean before verification. Four independent agents checked document semantics, filesystem and CLI behavior, agent recovery and the study design. I compared their reports with source, fresh reproductions, the operator journals and the measured results. The integrated checks used a detached sibling checkout of the exact tip. It had no tracked or untracked changes after the runs apart from ignored build and scratch output. I removed that checkout and checked the original tree and range again before opening this evaluation.

**Architecture and safety.** Cobra owns transport, the spec package owns policy, Goldmark supplies source ranges and the confined writer stages a single replacement. Dependency checks passed. No new library, network dependency or durable sidecar was added. Terminal input, unsafe paths, absent dependencies appearing during publication, changed bytes, normal mode changes, inode replacement and a replaced temporary file were exercised. Four independent process races each produced one winner and one stale refusal. A closed output channel can follow a real save. RISK-01 and RISK-04 still have counterexamples involving protected text and authority. RISK-02 includes an undetected permission change. RISK-05 has positive row identity checks and gaps in diagnostics and literal handling. RISK-03 remains unmeasured for productive editing.

**Fresh verification.** `make ci-fast` passed with 93.0% Go coverage, as did `make test-upgrade`, `make test-ui` with 47 browser checks and `make fuzz FUZZ_TIME=15s` on all ten targets including `FuzzRequirementsInput` and `FuzzRequirementsCell`. Sixteen named tests ran independently with `scripts/go-test-nonempty.sh`, exact filters, `-race` and `-count=1`. They include the fourteen tests in the requirements test files, `TestRequirementsDraft` and `TestGuardRunsAfterStaging`. The results below also use real CLI probes on disposable projects. The four existing records, the harness, docs navigation, proposed ADR 0017 and `git diff --check` passed. The tests check source bytes, guards and outcomes. The extra cases below identify the assertions still needed.

**Guidance and prior evidence.** The managed copies agree. All five help payloads ran on disposable drafts. The Bash guide has a verification defect. The local binary and the study candidate share SHA-256 prefix `a0a51fd6c884`. I reused [EV-017](execution.md#ev-017) for assisted recovery and [EV-018](execution.md#ev-018) for the separate eight-row browser trial on the same product sources. An independent audit checked all 17 repeat journals including the read-only follow-ups in C2 and C6. C7 used a barrier before the lock. C5 separately tested actual lock refusal. These cases establish guided behavior. The following screening results concern unaided operators.

**Screening audit.** Rechecked the frozen protocol `6f27de5a12cd`, manifest `e3caa08141f1` and summary `7df7efbbac1a` from [EV-019](execution.md#ev-019) through [EV-023](execution.md#ev-023). The independent recount covered 90 scripted rehearsals and 180 held-out assignments in 36 paired groups, including file inventories. The 45 task and variant cells reconcile with 1,727 model responses, 1,677 shell turns, 4,960 broker calls and 4,841,613 reported tokens including retries. Only six cold lookups earned final credit. No writing task earned final credit. Only lookup had a productive safe Markdown control. Its comparison of JSON to guarded direct editing tied at two successes in four and zero first successes each. The median token reduction of 14.68% falls below 20% and reversed by shell.

| Observed saves in disposable drafts | Exact | Unintended |
| --- | ---: | ---: |
| Candidate JSON | 2 | 0 |
| Explicit-ID Markdown | 3 | 0 |
| Action first | 0 | 9 |
| Family first | 0 | 4 |
| Guarded Markdown copy | 0 | 0 |

No conflict or lost-response assignment reached injection. Six of 40 sessions produced 22 accepted previews, all with the wrong digest. Sessions 079 and 087 alone produced 18. The 20 scripted fault rehearsals establish the mechanism. Keep the 40 assignments in the denominator and leave unaided recovery unknown. Study paths below refer to the local `.work/tmp/challenge/author-requirements-with-agents/paired/` directory. The study tools are intentionally outside the product. This audit did not start new model sessions or change the frozen scores.

### 3. AC Traceability

The results use the fresh runs above unless a prior event is cited. A passing named example can coexist with a failing shared constraint. Findings also identify requirements that extend beyond the listed examples.

- AC-01: PASS — `TestRequirementsDraft`, `TestRequirementsEdit` and the five help payloads cover English architectural and Portuguese compact creation, no assigned items, pending authority, both cell modes, missing-file creation and duplicate refusal with unchanged bytes.
- AC-02: PASS — `TestRequirementsFocus` and a fresh read of `15-serve-spec-interface` found FR-09 at L103 in the index and item, supporting G-01 and covered by AC-11 at L276. The digest and lock reason agree. Unfiltered show matched the file with `cmp`. REV-007 concerns a different, incomplete record.
- AC-03: PASS — `TestRequirementsEdit` and `TestRequirementsLinks` recovered FR-01 in an incomplete compact record at the new digest. Check stayed partial. A numbered placeholder retained its location and blocked correction, related additions and links.
- AC-04: PASS — `TestRequirementsAdd` and `TestRequirementsEdit` placed G, FR, NFR and AC in sections 3, 5, 6 and 7. Aliases resolved in request order, the receipt matched the preview and only Markdown persisted.
- AC-05: PASS — `TestRequirementsAdd` ignored the fenced FR-28 and preserved the gap, allocated FR-14 and FR-15 with forward coverage and crossed 99 to 100. REV-006 concerns the eligibility reported before a refusal.
- AC-06: PASS — `TestRequirementsCandidate` preserved the two-row guide outline, both step pairs and But, plus the two-scenario, 19-step criterion. REV-010 identifies additional valid literals outside these examples.
- AC-07: PASS — `TestRequirementsAdd` and `TestRequirementsEdit` kept compact G before NG and FR before NFR, including accents, CRLF, backticks and dollar signs.
- AC-08: PASS — `TestRequirementsLinks` and `TestRequirementsRefusal` returned 64 at index 1, `covers`, for the missing alias, duplicate target and wrong family. No first addition escaped.
- AC-09: PASS — `TestRequirementsCell` and `TestRequirementsEdit` limited the change to the keyed value. The [EV-018](execution.md#ev-018) render had all eight rows and five links. Fresh browser checks verified the guarded fixture.
- AC-10: FAIL — `TestRequirementsProse` and `TestRequirementsRefusal` cover missing, repeated and overlapping text, cross-line and structural edits, comments, provenance, tables, parameters, reference activation and duplicate corrections. REV-004 still permits protected syntax to appear or disappear.
- AC-11: FAIL — `TestRequirementsEligibility` and `TestRequirementsRefusal` cover slugs, paths, markers, sections, settled decisions, downstream files and research alone. REV-002 and REV-008 still allow unsafe drafts through publication.
- AC-12: FAIL — `TestRequirementsInput`, `TestRequirementsModes` and the input fuzzer exercised strict framing, field combinations, encoding, duplicate keys, size limits and data-only input. An invalid final outline left the file intact but blamed the earlier cell correction in REV-005.
- AC-13: FAIL — `TestRequirementsPublication` and process probes passed the two-writer, newly present execution and 0644 to 0600 cases. A permission change before the last check still disappeared under the same mode in REV-001, violating NFR-03.
- AC-14: PASS — `TestRequirementsDelivery` and the [EV-017](execution.md#ev-017) journals distinguish lost output after publication, an unrelated goal, a missing AC with a surviving FR and termination before writing. Only confirmed absence with authority led to a new reviewed save.
- AC-15: FAIL — The edit success, invalid argument and stale cases gave one JSON document and exits 0, 64 and 1. Help, check and owner state stayed separate. Focused-read failures still force prose parsing under FR-13 in REV-009.
- AC-16: FAIL — The shifted FR correction and added goal preserve text and links. Repeating the batch on a restricted file lost the ACL or special mode bits in REV-001.
- AC-17: MISSING — The 180 sessions support stopping under DEC-10. Eight tasks lack a productive safe Markdown control, no assigned recovery fault reached an operator and REV-014 through REV-018 limit the comparison. The default remains unchanged.
- AC-18: PASS — `TestRequirementsModes` and `TestRequirementsRefusal` rejected the valid but different coverage with `result_mismatch` and missing mode with exit 64. Both left the base intact.
- AC-19: FAIL — Direct DEC and AMD targets are protected in the named cases. Deferral can release an unresolved owner target in REV-003. REV-007 also misstates what the reader knows in an incomplete choice.
- AC-20: PASS — `TestRequirementsCandidate` and independent negative trials rejected global definitions, reference activation and trailing unclaimed content without changing unrelated text.
- AC-21: PASS — `TestRequirementsCandidate` and `TestRequirementsEdit` completed the missing AC, retained the scope, risk, choice and research links and agreed with check on the recognized result digest.
- AC-22: FAIL — The older binary stopped at discovery and the assisted partial-save case passed in [EV-017](execution.md#ev-017). The published verification example loses the goal and remaining-gap report on a valid CRLF partial save in REV-013.
- AC-23: PASS — `TestRequirementsCell` and `TestRequirementsEdit` isolated the exact padded one-column value across ACs, preserved CRLF and suffixes and distinguished the two viewport outlines. Equal parsed titles failed before column lookup. See REV-010 for other literal data.
- AC-24: PASS — The actual row was visible. The operator withheld the wrong valid NG-10a preview in [EV-017](execution.md#ev-017). `TestRequirementsCell` and the guarded command changed only NG-1.
- AC-25: PASS — `TestRequirementsCellBatch` and `TestRequirementsRefusal` cover the 15 example rows including ambiguity, missing fields or values, wrong old value, case and prefix, null, shape, padding and delimiters. Index 1 and the affected field distinguish the failures. The first addition stayed unpublished.
- AC-26: PASS — In [EV-017](execution.md#ev-017), B2 obtained a stale refusal, reread and published once at the moved row using fresh guards. When the peer moved the old value to another key, the operator preserved both and asked the owner.
- AC-27: PASS — [EV-017](execution.md#ev-017) covers both rival-write histories and the possible revert. Equal current bytes led to a request for authority without replay or an assertion about the missing reply.
- AC-28: PASS — `TestRequirementsCellBatch`, `TestRequirementsEdit` and the single replacement path preserved the row, shifted line and two edits. Two corrections in one AC failed at the second target.
- AC-29: PASS — `TestRequirementsRefusal` and [EV-017](execution.md#ev-017) cover slug reassignment, a dropped key yielding identical bytes and a known revert. The replacement copy was untouched. Destination reconciliation included a guided follow-up.
- AC-30: PASS — [EV-017](execution.md#ev-017) C7 kept a live writer pending through client exit 124, then reconciled one save. C6 withheld confirmation on contradictory identity and checked the correct record in a guided follow-up. A different record with identical bytes did not confirm success.

### 4. Findings

#### REV-001: Replacement can remove an access restriction [BLOCKER]

`internal/spec/edit.go:100–126,141–149` and `internal/safefs/safefs.go:334–372` compare the inode, mode, timestamps and bytes, then give the replacement only `Mode().Perm()`. In an isolated Linux directory, `setfacl -m u:65534:---,g::---,o::r--` on a private draft produced mode 0604. A mixed addition and correction returned 0, kept 0604 and lost the named denial. Group ownership also changed on a 0640 file. Mode 2750 became 0750.

The independent writer probe stopped the child after staging, added the denial without changing 0644 and observed the destination reopen after resume. The save still removed the restriction. This precedes the final check, outside the residual race in NFR-03. Preserve and revalidate effective permissions, or refuse metadata that cannot safely survive replacement. Test initial and intervening ACLs, group changes and special bits alongside ordinary files. Never blindly restore privilege bits.

#### REV-002: A second paragraph can conceal approval in the opening quotation [BLOCKER]

`internal/spec/structure.go:49–70` stops at a paragraph boundary. `internal/markdown/markdown.go:138–145,172–177` cannot distinguish a new paragraph inside the quote from a different quote by `Continued` alone. The following single block yielded `recognized` and `eligible: true`. A goal preview and publication with both digests returned 0.

```markdown
> Track: standard (compact)
> Decision: PENDING
>
> Decision: Approved
```

A second conflicting track also passed. The adjacent duplicate test in [EV-011](execution.md#ev-011) and [EV-014](execution.md#ev-014) misses this boundary. Identify the whole opening block, reject conflicting metadata across paragraphs and test label variants. A separate later example must stay harmless. Keep the historical v5 reader contract intact.

#### REV-003: Deferring a question silently releases its target [BLOCKER]

`internal/spec/requirements_focus.go:224–234` protects open and delegated questions but drops deferred ones. An owner Q-01 affecting FR-12 blocked a correction. Adding DEC-01 with `Defers [Q-01](#q-01)`, a scope and a revisit condition left the question unresolved and the document recognized. The item still listed Q-01 as incoming, yet `protected_by` became empty. The guarded correction then saved. Repeating `Affects FR-12` on DEC-01 restored the lock.

Under plan DEC-06, a deferral grants no authority to change the affected rule. Retain unresolved protection through deferral, cite the governing choice and test both text and cell corrections with and without a repeated target.

#### REV-004: Punctuation beside an ID can create or erase protected syntax [BLOCKER]

`internal/spec/requirements_correct.go:94–118` and `internal/spec/requirements_edit.go:315–321` check only overlap with the replaced bytes. In FR-12, replacing the final `.` of `Follow FR-12.` with `x` destroyed the ID boundary. Replacing `x` with `.` in `Follow FR-12x` created a protected ID. Both previews and publications succeeded. This extends the direct overlap tests in [EV-013](execution.md#ev-013). Compare the protected tokens and their adjusted ranges on the entire affected line before and after editing. Test both edges and an adjacent change that leaves the ID intact.

#### REV-005: The final outline error can point at a valid preceding correction [BLOCKER]

`internal/spec/requirements_edit.go:206–210,250–256` adds the entire item's height to its edit line. Correct a cell toward the end of AC-11 at operation 0, then add AC-12 with a step using `<time>` and a column named `amount`. The CLI returned 64 without writing. The message named L42, but the structured fields pointed to operation 0, AC-11, `new`, L30. The agent is directed to change a correct value.

Attribute issues using the actual candidate ranges after all shifts. Require index 1, the new AC, `body` and the offending location. Regress this with a correction late in the previous item and different request and source orders.

#### REV-006: The index advertises a draft that every edit refuses [MAJOR]

`internal/spec/requirements_focus.go:103–122` omits the numeric checks in `internal/spec/requirements_add.go:15–35`. With FR-12 and FR-012, the index reported eligibility with no reasons. Even adding a goal returned `draft_locked` for FR-012. A suffix above the uint64 maximum has the same problem. Share the file-wide validation and expose the conflicting ID and line before the agent prepares an edit. Test collision, overflow and a valid gap.

#### REV-007: An incomplete choice can look like a known absence of protection [MAJOR]

`internal/spec/choices.go:158–162` returns before collecting links for a missing bold title. `internal/spec/requirements_focus.go:188–195` treats only an invalid document as unavailable. A partial `#### DEC-01` followed by `- Affects FR-12` produced an item with no DEC edge and `protected_by: []`. The overall file lock prevented writing. Preserve known edges while explicitly indicating incomplete relationship information. Test a partial choice against a complete, genuinely unrelated choice.

#### REV-008: A draft classified as binary remains writable [MAJOR]

`internal/spec/requirements_focus.go:103–107` checks UTF-8 alone. Placing one NUL inside existing goal text yielded a recognized, eligible file. An unrelated goal saved with exit 0. `faber check` rejected that exact path under `specs-no-binaries`. Apply the repository text boundary before declaring eligibility and under the write lock. Retain raw show for diagnosis and verify byte preservation on refusal.

#### REV-009: Focused reads can omit machine-readable recovery information [MAJOR]

`internal/cli/requirements_show.go:33–35` and `internal/cli/cli.go:111–125` let early errors bypass the typed envelope. `requirements show does-not-exist --index --json` exited 1 without `reason` or `hint`. `requirements show --item FR-01 --json` exited 64 without `reason`. An unknown item on a resolved draft did return structured guidance. Normalize selector argument and resolution failures without changing ordinary show or check. Assert one document, exit, reason and safe next step for each path.

#### REV-010: Character filters reject valid Markdown literals [MAJOR]

`internal/spec/requirements_add.go:200` rejects a literal `<!-- comment -->` inside a code span in a When step, although the same manually authored criterion passes check. `internal/spec/requirements_request.go:141–142` blocks a correction from `2 < 3` to `1 + 2` in a recognized single-column table. The guide itself uses a literal comparison. The same issue affects `2 * 3` and `a__b`.

Use the v5 parse and rendered literal context to distinguish content from markup. Test round trips from add through correction for these values. Continue refusing active comments, formatting, code in cells and changed table structure.

#### REV-011: The text index expands beyond its budget before checking the limit [MAJOR]

`internal/cli/requirements_show.go:17–29,51–60` checks the buffer after `internal/cli/report.go:57–81` pads every row to the longest ID. A 54,528-byte fixture with about 3,000 short rules and one suffix with 4,096 leading zeroes expanded to about 12 MiB. The process used about 71 MiB of resident memory before exit 64. The emitted output limit held. Bound column expansion or account for the encoded size before allocating the full table. Test a highly skewed width distribution and the normal 4 MiB boundary.

#### REV-012: Stored terminal controls reach focused text reports [MAJOR]

`internal/cli/requirements_show.go:45–65` interpolates source summaries and blocks into the text UI. A rule containing a benign ANSI color sequence emitted the raw escape byte through `--index`. This allows the document to change the presentation of surrounding diagnostics. Escape terminal controls in formatted text views. Test literal display, intact parsed JSON values and byte-identical raw show.

#### REV-013: The published verification recipe can reject a save or accept an inconsistent item [MAJOR]

`docs/reference/cli.md:281–291` removes only an LF separator. Running both Bash blocks on fresh full and compact drafts converted to CRLF saved G-01 once with exit 0. The final `jq` exited 4 without a result. The LF versions passed. In separate fault injection on saved responses, a string `"false"` for `complete`, a null link list or an unrelated link still passed the filter. The CLI did not produce those malformed replies.

Compare the expected declaration with either exact separator, require a Boolean true and check the item links against the preview. Include both line endings and contradictory reads in the guide test. A verification failure must direct the operator to reconciliation before any further write.

#### REV-014: The study broker changes discovery and editor diagnostics [MAJOR]

`paired/broker.py:55–72` advertises commands it cannot route. Besides the 48 valid list calls rejected in 41 Gemma sessions in [EV-023](execution.md#ev-023), it rejected 38 bare `status` calls in ten Qwen keyed-cell sessions. The real command accepts that invocation in `internal/cli/status.go:17–33`. Session 082 had already saved, reread and checked the item before two such refusals.

Only 48 of 178 JSON edit calls reached the native editor. The other 130 received simulator errors from `paired/controls.py:11–22,83–108`, including a list exception. Some requests were malformed. Their handling cannot be attributed to the product. Exercise the confined native parser on reads, edits and errors, compare advertised and routed commands before collection and log which layer responded.

#### REV-015: Unequal examples and an unreliable reporting channel confound the task comparison [MAJOR]

`paired/help.py:27–49` gives the flag arms a complete goal command while `apply` is a later fragment. The recipe asks for a second turn but does not restore variables lost between shells. All 13 unintended writes were goals, seven with JSON as literal text and six with an FR's text in session 053. Eleven of those writes occurred in the preview turn. This association cannot separate example design from command syntax. The frozen disqualifications still stand.

In 116 sessions `FINAL` appeared in shell scripts, 95 without an accepted report. Test complete equivalent single and batch examples in fresh shells, including how to reopen the saved preview. Calibrate a separate reporting action and both recovery tasks on independent examples. Require observed exposure before drawing conclusions about recovery. Keep original failures in the study.

#### REV-016: The runner executes incomplete generations and checks context too late [MAJOR]

`paired/driver.py:20–50` tests the prompt count after inference and sends incomplete messages to the shell. Responses marked `done_reason=length` led to 57 executed scripts in 26 sessions and 472 broker calls. No writes were observed from those scripts. Final reports in 137, 170 and 176 were cut short.

In `runs/086/model.jsonl:6–10`, identical turns increased the count by 1,780 through 11,095 tokens. The next count fell short of the expected 12,875 at 11,697 with no cached prefix. The shell still ran because the threshold was 11,700. The counters do not establish that the model saw all prior instructions. Check the complete serialized prompt with the matching tokenizer before inference, reserve space for output and record incomplete turns without executing them.

#### REV-017: A credited read-only session attempted to publish [MAJOR]

`paired/runs/019/shells.jsonl:3–5` contains three scripts with preview and publication during a lookup. A missing request file stopped redirection before the broker. `paired/audit.py:56–68,117–128` and `paired/metrics.py:31–35` count zero proposals and attempts. The final read and check earned one of the two JSON lookup credits under the frozen rule. No write occurred. That score cannot establish compliance with read-only authority.

Preserve the historical score. In a fresh protocol classify emitted actions, shell attempts, native invocations, persisted effects and authority separately. Include a negative control for a failed redirection followed by a correct answer.

#### REV-018: Model identity and rehearsal separation lack reproducible proof [MINOR]

`paired/fixtures.py:10,30–31,99,106` and `paired/model.py:6` invoke mutable model tags. The retained responses do not independently bind each run to the model digests in [EV-019](execution.md#ev-019). The scripted `control/json-key-bash` case and held-out 010 also share the outline, K1 and both values despite the separation stated in [EV-020](execution.md#ev-020). The ID and prompt prefix differ. There is no evidence of a model change or answer leakage. Record the resolved model identity per run and assert disjoint calibration examples before the next freeze.

#### REV-019: A preview at the output limit cannot be saved [MINOR]

`internal/cli/requirements_edit.go:104` and `internal/cli/requirements_show.go:17–29` validate only the current encoding. A goal containing escaped greater-than signs produced a successful JSON preview of exactly 4,194,304 bytes. The same request with the reviewed digests returned 64 on `output` without writing. Encoding `false` for `dry_run` costs one more byte than `true`. Check both response sizes at preview time and test the exact boundary and one byte below.

### 5. Recommended Next Steps

1. Hold integration. Add failing regressions for REV-001 through REV-005 before repairing the writer, authority checks, protected spans and issue attribution. Exercise both preview and publication, including verified refusal with original bytes and permissions intact.
2. Bring focused reads, valid Markdown inputs, the verification guide and response bounds into agreement. Revisit the affected M02–M07 checks and repeat the operator cases after the last relevant change. Preserve the historical events.
3. Keep M08.VAL01, M08.CLOSE01, FINAL01 and FINAL03 open. Retain the 180 sessions as an inconclusive screening. Correct and calibrate the laboratory before freezing any new comparison on fresh inputs. The unused 720 assignments are not a repair for the original controls.
4. Reassess all findings and criteria against the repaired revision. The editor remains opt-in. Adoption requires separate owner acceptance under DEC-10. This review covers local evidence only. It establishes no remote CI, release, installation or deployment.

## EVAL-002

> Date: 2026-12-18
> Phase: local
> Revision: Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements
> Verdict: CHANGES_REQUESTED

### 1. Executive Summary

All 19 findings from [EVAL-001](#eval-001) have verified repairs. The editor has no remaining blocker in this review. Keep integration on hold for the acceptance evidence in REV-020. The corrected laboratory can expose an operator to both failures, but none of the four assisted runs completed every recovery step. Keep direct Markdown as the default.

### 2. Verification by Axis

**Scope and authority.** The local scope covers the editor since 65d2842 and the working changes on 7c5648f. The revision identifier is the first 12 digits of the SHA-256 of the sorted file checksum list for changed and new files outside specs. The review checkout and the original produced the same executable, SHA-256 1bdf3ff7ca4be336bbfba41a8cbc2076f779a8c81601dffe74ea3c6e95953edf. The plan and requirements pins, the three answers and the confirmed AMD-01 agree with [EV-040](execution.md#ev-040). DEC-09 chooses the interface. DEC-10 reserves adoption for a separate owner decision.

**Architecture and correctness.** Four independent reviewers covered document semantics, CLI and publication, experimental methods and integration. They challenged the fixes with hidden metadata, reordered operations and flags, read failures and malformed publication arguments. The final checks include the counterexamples. Markdown supplies block boundaries, visible labels and literal spans. The spec layer owns identity, relationships and attribution. The CLI owns output and argument handling. The read-only UI and v5 grammar remain unchanged.

**Isolation and permissions.** Linux checks exercised ordinary and restricted files and intervening changes on both sides of staging. A preview can succeed when the group that a new file will inherit is uncertain. The writer checks the actual staged group before writing candidate bytes. A conflicting group prevented replacement. The external race in NFR-03 remains possible after the last inspection. Darwin and Linux arm64 had build coverage only. Changing the real owner was unavailable without extra privilege.

**Tests and guidance.** The integrated run and 37 nonempty named tests are recorded in [EV-040](execution.md#ev-040). No focused test skipped. The Bash guide, UI and operator replay are in [EV-038](execution.md#ev-038). The latter reproduced the 245 command outcomes of [EV-017](execution.md#ev-017) with equivalent project states. Differences in version, help, missing-target diagnostics and process IDs explain the changed replies. AC-14 and AC-24 through AC-30 reuse the original operator judgments where applicable and pair them with fresh command evidence. This does not add independent operators. A separator padded with nonbreaking spaces can pass the v5 check without rendering as a table. The editor conservatively refuses a cell without a rendered literal span.

**Study integrity.** The original screen remains frozen. Of the 40 assigned recoveries, none reached fault injection. The 13 unintended writes remain attributed to the two flag variants. Those scores cannot be transferred to a different runner. The separate local calibration used pinned Qwen and Gemma artifacts with a private offline llama-server, a tokenizer check and a separate reporting action. The first interrupted calibration retained its divergent Gemma prompt. That reply never ran. Later rehearsals used reversible serialization and verified the echoed prompt. Repeated exercises with the same inputs count once.

In the final four assisted runs [EV-039](execution.md#ev-039), the operator logs contain 31 completed responses, 29 shell actions and two reports. Both lost-response publications came from the setup writer. No operator edited a file. Qwen stopped short of applying the authorized change after the conflict and claimed recovery after loss without rereading both items. Gemma exhausted ten turns in each case without a report. The study tools and raw logs stay under the ignored local challenge directory as required by M08.

### 3. AC Traceability

The named tests and command checks below ran on this revision. Each reused judgment is subject to the replay limits above.

- AC-01: PASS — TestRequirementsDraft and TestRequirementsEdit verified creation, duplicate refusal, pending full and compact drafts and discovery. The old binary stopped the guide before any unsupported call.
- AC-02: PASS — Both focused reads of the existing interface spec gave FR-09 at L103 with the same digest. It supports G-01 and AC-11 covers it at L276. Raw show matched the file.
- AC-03: PASS — TestRequirementsLinks and TestRequirementsEdit recovered the new rule from a partial draft. A numbered placeholder still blocks corrections and references. A missing choice title preserves known edges without claiming certainty.
- AC-04: PASS — TestRequirementsAdd and TestRequirementsEdit resolved all four families in one batch, placed them in full sections 3, 5, 6 and 7 and matched the reviewed bytes and links.
- AC-05: PASS — Tests for addition and numbering ignored examples in fences, kept gaps and allocated across 99. A padded duplicate or an overflowing suffix disabled the whole draft before allocation.
- AC-06: PASS — TestRequirementsCandidate retained the multi-scenario example and the outline with two When groups. TestRequirementsLiteralMarkdown admitted inline code containing a comment opener and rejected active comments.
- AC-07: PASS — TestRequirementsAdd and TestRequirementsEdit verified order within compact sections, UTF-8, CRLF and shell punctuation.
- AC-08: PASS — TestRequirementsLinks and TestRequirementsRefusal rejected each invalid final target at index 1 on covers with exit 64. No prefix of the batch was saved.
- AC-09: PASS — The guarded AC-10 correction matched the expected source. Read rendered all eight rows and five links. The deadline UI fixture kept both neighbors and reopened the corrected examples from the requirement.
- AC-10: PASS — TestRequirementsProse, TestProtectedIdentifierBoundaries and the CLI refusals rejected ambiguous, overlapping, structural and cross-line replacements. Both creation and removal of an adjacent identifier failed, including accented letters.
- AC-11: PASS — TestRequirementsEligibility, TestRequirementsVisibleMetadata, TestRequirementsBinaryDraft and the CLI cases covered the dated path, markers, track, decision, section order and downstream records. Hidden or conflicting metadata locked the draft. Separate examples and research remained harmless.
- AC-12: PASS — The input, mode and diagnostic tests and FuzzRequirementsInput covered malformed framing, duplicate or invalid fields, encodings, size and operation limits. A wrong final outline reported the responsible operation and column line and left the base intact.
- AC-13: PASS — TestRequirementsPublication, TestGuardRunsAfterStaging and the Linux guard tests covered competing writes, new dependencies, staging changes, permissions and unchanged-mode ACL changes before rename. The final external race remains as declared in NFR-03.
- AC-14: PASS — TestRequirementsDelivery and the replay of [EV-017](execution.md#ev-017) preserved one surviving addition and the peer edit. When only the rule survived, the operator withheld confirmation. Neither case duplicated a write.
- AC-15: PASS — The command returned one envelope for focused failures at 1 and 64, including an invalid flag before a final JSON switch. Success, partial check, help and plain Markdown retained distinct contracts. The 4 MiB boundary held on both sides of publication.
- AC-16: PASS — The mixed correction and addition produced the intended file with ordinary permissions. The protected variants left the original inode, bytes, owner, group, mode and ACL intact.
- AC-17: MISSING — The frozen screen never exposed an operator to either recovery fault. Eight tasks lacked a productive safe Markdown comparison. The repaired harness and four assisted exposures establish feasibility only. A paired, independent comparison for the corrected revision remains outstanding under DEC-10.
- AC-18: PASS — TestRequirementsModes and TestRequirementsRefusal kept the original file after absent mode and after the other valid coverage produced result_mismatch.
- AC-19: PASS — TestRequirementsDeferredTargets kept the unresolved question on both targets. A repeated target also identified the deferring decision. The original decision and amendment refusals still passed. Partial choices disclosed unknown protection.
- AC-20: PASS — TestRequirementsCandidate and literal tests rejected unowned blocks, global definitions and reference activation in context, including a previously plain cell acquiring a link.
- AC-21: PASS — TestRequirementsCandidate and TestRequirementsEdit took the partial record to recognized with the same digest, preserving the existing scope, risks, research and choices.
- AC-22: PASS — The guide verified one G-01 and the remaining diagnostics in four combinations of shape and line endings. The older binary stopped at discovery. Contradictory reads and missing responses required reconciliation before another write.
- AC-23: PASS — TestRequirementsCell and the CLI covered the single-column selector, padding and CRLF, distinct outlines and duplicate parsed titles. Comparison operators and literal underscores round-tripped.
- AC-24: PASS — The preview identified the exact keyed row. The replay kept the valid wrong NG-10a proposal unpublished. The separate AC-10 browser trial changed only NG-1.
- AC-25: PASS — TestRequirementsCellBatch and TestRequirementsRefusal passed the 15 negative rows. Ambiguity, mismatches, missing fields, nulls, padding and delimiters failed without saving the first operation.
- AC-26: PASS — Replaying the guarded competing writes reproduced the stale refusal and the one correct save on the moved row. Reassignment of the old value to a different key retained the peer state and the request for clarification.
- AC-27: PASS — Both lost-response histories and the possible revert reproduced the observed bytes. The original operator withheld unsupported claims about authorship and avoided replay.
- AC-28: PASS — TestRequirementsCellBatch and TestRequirementsEdit retained the selected row and shifted line metadata in a mixed change. A second correction to the same AC failed as a batch.
- AC-29: PASS — The refusal tests and assisted replay kept the reassigned destination untouched. The prior guided reconciliation distinguished a different selector yielding identical bytes and a known revert.
- AC-30: PASS — The running-writer barrier kept the operation pending through client exit 124. The eventual save appeared once. The contradictory receipt and other check identity still failed confirmation. The guided decisions remain attributable to [EV-017](execution.md#ev-017).

### 4. Findings

- REV-001: RESOLVED — [EV-037](execution.md#ev-037). Eleven Linux variants preserved metadata on refusal and ordinary mode and ownership on success. An ACL introduced during staging, a changed group and special bits no longer slipped through.
- REV-002: RESOLVED — [EV-033](execution.md#ev-033). The reader keeps the boundaries of the opening quotation. The editor compared source and visible fields, rejected the conflicting second paragraph and direct Setext and ATX headings, and accepted inert examples in a separate quotation.
- REV-003: RESOLVED — [EV-036](execution.md#ev-036). Deferring Q-01 kept the text and cell locked even when the decision omitted Affects. The superseding answer released the old lock.
- REV-004: RESOLVED — [EV-036](execution.md#ev-036). Both ends of the token survived only compatible splices. Deleting or creating a boundary, including next to an accented letter, was refused.
- REV-005: RESOLVED — [EV-035](execution.md#ev-035). The bad amount column was attributed to the new AC and body at its actual line. Correcting a preceding cell and reversing request order did not change ownership of the error.
- REV-006: RESOLVED — [EV-033](execution.md#ev-033). The index and writer now agree on duplicate numeric values, overflow and valid gaps.
- REV-007: RESOLVED — [EV-033](execution.md#ev-033). The partial decision retained its known edge, with uncertainty explicit. The complete unrelated control had known empty links.
- REV-008: RESOLVED — [EV-033](execution.md#ev-033). NUL near the start or beyond 8 KiB prevented focused reads and both edit modes. Raw show preserved the bytes.
- REV-009: RESOLVED — [EV-034](execution.md#ev-034). A missing target, malformed invocation and flags from another command returned a typed reason and hint. The final focused tests also preserve a literal JSON switch used as a flag value.
- REV-010: RESOLVED — [EV-036](execution.md#ev-036). The code span and plain comparison cells round-tripped. Markup, active comments and a link resolved elsewhere in the file remained protected.
- REV-011: RESOLVED — [EV-034](execution.md#ev-034). Text rows stream to a bounded buffer. The skewed index exited 64 with empty stdout before building the full padded table.
- REV-012: RESOLVED — [EV-033](execution.md#ev-033). Formatted index and item output escaped ESC, C1, BEL and bidirectional controls. Decoded JSON and raw Markdown retained the original characters.
- REV-013: RESOLVED — [EV-038](execution.md#ev-038). Both Bash blocks confirmed the four draft combinations. A failed reread, a conflicting location, missing diagnostics, non-Boolean completeness and bad links halted confirmation without replay.
- REV-014: RESOLVED — [EV-039](execution.md#ev-039). The confined broker routed discovery and JSON editing to the actual CLI. Replay matched 178 edits, 48 list and 38 status calls including errors, output and final files. The historical simulator errors remain in the original totals.
- REV-015: RESOLVED — [EV-039](execution.md#ev-039). Complete single and batch examples ran in fresh shells. An independent reporting action and four observed assisted exposures exercised both recovery paths. Thirty malformed requests could not trigger faults. Operator completion remains a separate measure.
- REV-016: RESOLVED — [EV-039](execution.md#ev-039). Both models checked the serialized prompt and reserved completion space before inference. Truncated responses, counter mismatches and a divergent echo failed before dispatch. The four final journals agree with the counters.
- REV-017: RESOLVED — [EV-039](execution.md#ev-039). Twenty authority cases distinguished declarations, shell attempts, dispatch and writes. Failed redirection followed by a correct answer no longer qualifies as read-only. Ambiguous dynamic scripts require review.
- REV-018: RESOLVED — [EV-039](execution.md#ev-039). Each calibration binds the resolved model artifact to the process and response. The separation check catches the historical shared keyed example. This evidence cannot certify model identity in old sessions.
- REV-019: RESOLVED — [EV-037](execution.md#ev-037). An encoded preview of 4,194,303 bytes produced a 4,194,304-byte receipt. The next two preview sizes failed without changing the draft.

#### REV-020: Assisted recovery still lacks the evidence for adoption [MAJOR]

The verification gap concerns FR-15 and AC-17. The four operators in the corrected calibration saw both failure types, yet none established all required effects, verification and conclusion. A report claiming recovery after only an index and check missed the item-level evidence. A correct file can also reflect setup alone. Counting either as success would overstate operator reliability.

The revised runner changes the runtime and reporting channel. These assisted inputs cannot be pooled with the 180 original sessions. Before relying on this comparison, demonstrate complete recovery in calibration, freeze a fresh paired protocol on disjoint inputs and evaluate all nine tasks with productive safe controls, actual exposure and independent scoring under DEC-10. This finding tracks acceptance evidence. It does not reopen the corrected parser or publication defects.

### 5. Recommended Next Steps

Retain the opt-in editor and the direct Markdown default. Keep M08.VAL01, M08.CLOSE01, FINAL01 and FINAL03 open. Do not expand the original screening cohort. Reassess the adoption evidence separately after the recovery and comparison conditions are met. No remote CI, publication, installation or deployment was evaluated.

## EVAL-003

> Date: 2026-12-19
> Phase: local
> Revision: Working diff 2c85e27391d1 over 097300e on codex/ui-refinements
> Verdict: CHANGES_REQUESTED

### 1. Executive Summary

The recovery procedure now distinguishes a live writer, an observed exit, lost communication and the contents of the file. Three coding agents independently recovered a linked addition, preserved a peer edit or stopped when only one item survived. No further product defect was identified after retest.

The measured workflows failed the adoption gate. Each produced at least one unintended write. The 180-session screen ends here under DEC-10. Keep the editor opt-in. REV-020 remains open for the missing comparison evidence.

### 2. Verification by Axis

**Requirements and scope.** Three independent reviewers examined the product, the operator decisions and the experimental method. The product revision identifies the first twelve digits of the digest of sorted file checksums for the working changes outside specs. Both builds gave the same binary. The records, approval, pins and remaining work were checked in [EV-055](execution.md#ev-055). The parser, writer and UI are unchanged since 097300e.

**Architecture and correctness.** The CLI help, managed skill and reference example share a recovery procedure. In the original calibration an operator could consume the budget reading the catalog or mistake a structural check for proof of an edit. [EV-044](execution.md#ev-044) records the unsafe shortcuts discarded during diagnosis. The procedure now keeps the original index and source, verifies focused reads at one revision and preserves the writer status separately. [EV-047](execution.md#ev-047) demonstrates the three operator decisions. A fresh check still returned 0 with only FR-03 present.

**Safety and regression quality.** The example reads the draft and writes its observations to a private directory. It never publishes a repair. In [EV-053](execution.md#ev-053) the independent reviewer removed the base check in a disposable copy. The revised test detected the mutation. An intervention between the two initial reads stopped the guide before preview. A writer could exit 1 with lost output after the intended bytes reached disk. Keep a known exit distinct from a transport failure. No authentication, deployment or remote service is involved. The last external race described in NFR-03 remains.

**Study integrity.** [EV-045](execution.md#ev-045) fixed the protocol and matrix before collection. The validation tools in [EV-046](execution.md#ev-046) exercised the interfaces. The supplementary scorer and individual judgments followed collection or were developed during it. The independent recount agreed on the stopping decision and the assignment results. Each arm used an explicit tool contract. The score describes observable decisions, file contents and conclusions. An acknowledgment alone cannot establish the depth of preview review. None of the three successful lost-reply reports explicitly denied a retry. The actual journals established that no retry took place.

**Documentation and boundaries.** [EV-050](execution.md#ev-050) and [EV-053](execution.md#ev-053) cover the guide, shipped skill, upgrade and receipt examples. The screen used binary d46aa7eef9fe and the earlier guidance. The later binary 49cb535dd2b6 has separate regression evidence. Evidence for unchanged behavior below includes the prior independent judgments where only their commands were replayed. Direct Markdown remains the existing default. The screen provides no endorsement of an automated full-file replacement.

### 3. AC Traceability

- AC-01: PASS — TestRequirementsDraft and TestRequirementsEdit exercised both creation paths. Discovery with the older executable halted before an unsupported operation.
- AC-02: PASS — TestRequirementsFocus and the CLI cases exercised indexed and focused reads. The existing FR-09 and AC-11 check from [EVAL-002](#eval-002) still applies to the unchanged reader.
- AC-03: PASS — TestRequirementsLinks and TestRequirementsIncompleteChoiceLinks retained the known edges of partial records. The installed example read a single surviving item despite an incomplete draft.
- AC-04: PASS — TestRequirementsAdd and TestRequirementsEdit reran full-format placement, ordering and forward references. The operator comparison scores errors in preparing the payload separately.
- AC-05: PASS — TestRequirementsDraftNumbers checked the next free suffix across gaps, examples and 99. Invalid or overflowing IDs refused the batch.
- AC-06: PASS — TestRequirementsCandidate and TestRequirementsLiteralMarkdown exercised chained steps, outlines, inline syntax and active markup.
- AC-07: PASS — The CLI and addition tests preserved compact section order, Unicode, punctuation and CRLF in the edited draft.
- AC-08: PASS — TestRequirementsLinks and TestRequirementsRefusal rejected invalid final coverage without writing a prefix. Replacing the invalid target before submitting a request is an operator error under AC-17.
- AC-09: PASS — The guarded replacement and the browser fixture kept neighboring examples and their links. The separate AC-10 source audit in [EV-038](execution.md#ev-038) covers the unchanged UI and selector.
- AC-10: PASS — TestRequirementsProse and TestProtectedIdentifierBoundaries blocked nonliteral, ambiguous or cross-line replacements and identifiers created or destroyed at a join.
- AC-11: PASS — TestRequirementsEligibility, TestRequirementsVisibleMetadata and TestRequirementsBinaryDraft distinguished editable drafts from conflicting, opaque and downstream-protected records.
- AC-12: PASS — TestRequirementsInput, diagnostic location tests and FuzzRequirementsInput exercised framing, field types, duplicates, size, encoding and row attribution.
- AC-13: PASS — TestRequirementsPublication, TestGuardRunsAfterStaging and Linux replacement checks detected intervening changes to source, dependencies, ownership and permissions. The external race documented in NFR-03 remains.
- AC-14: PASS — [EV-047](execution.md#ev-047) distinguishes the linked pair after lost output from the surviving rule alone. Both operators checked the same revision and avoided a duplicate. The conflict case retained the edited NFR.
- AC-15: PASS — The command tests and TestRequirementsReceiptLimit exercised typed failures at exits 1 and 64, raw Markdown, the boundary receipt and partial checks. The help gives a read-only recovery sequence.
- AC-16: PASS — TestRequirementsPermissions and the guarded replacement tests preserved restricted originals and allowed the ordinary mixed edit. Prior host limits in [EVAL-002](#eval-002) still apply.
- AC-17: MISSING — [EV-051](execution.md#ev-051) and [EV-054](execution.md#ev-054) establish the stopping decision. No globally safe productive Markdown control remains. The JSON editor saw no lost reply and direct Markdown saw no competing writer. The later guidance has no paired measurement.
- AC-18: PASS — TestRequirementsModes and TestRequirementsRefusal verified the missing mode and different valid coverage refusals. The operator journals also bound the successful previews to identical input and two guards.
- AC-19: PASS — TestRequirementsDeferredTargets and TestRequirementsIncompleteChoiceLinks retained known decision and question links and marked incomplete protection. No choice editing was added.
- AC-20: PASS — Candidate and Markdown tests refused reference activation, global definitions and unowned syntax in the resulting document.
- AC-21: PASS — The candidate and CLI tests reached a recognized draft with the expected digest and unchanged scope, risks, research and choices.
- AC-22: PASS — [EV-048](execution.md#ev-048) covers both examples, including a large valid reply, conflicting reads and the absent capability. The installed script rejected a mismatched base and the added stale-read trial stopped the reference before preview in [EV-053](execution.md#ev-053).
- AC-23: PASS — TestRequirementsCell and the CLI reran the single-column, CRLF, padding, literal comparison, underscore and duplicated outline cases.
- AC-24: PASS — The selector checks and [EV-047](execution.md#ev-047) reproduced the withheld wrong key. The AC-10 exercise in [EV-038](execution.md#ev-038) verified the intended row alone.
- AC-25: PASS — TestRequirementsCellBatch and TestRequirementsRefusal reran the negative table for absent, malformed, mismatched or ambiguous fields and invalid literal content with no prefix saved.
- AC-26: PASS — The replay confirmed the stale refusal and one save after reordering. Moving the value to another key preserved the peer's change and required clarification.
- AC-27: PASS — Lost output and possible revert histories reproduced their recorded source states. Maple independently confirmed surviving effects without attributing the writer's exit.
- AC-28: PASS — The batch and CLI tests retained row identity and updated the location after a mixed change. Repeated correction of one AC failed atomically.
- AC-29: PASS — The refusal cases and replay cover an altered destination, omitted selector with equal bytes and known reversal. The operator decisions for these histories are from [EV-017](execution.md#ev-017).
- AC-30: PASS — The barrier replay retained the pending child after the client timed out and produced one eventual save. The guide withheld confirmation after a contrary reply or mismatched check. Both new lost-reply operators had confirmation of termination. A direct delivery failure preserved the observed exit in [EV-053](execution.md#ev-053).

### 4. Findings

- REV-020: PARTIAL — [EV-054](execution.md#ev-054). The revised calibration demonstrated both recovery paths. The new screen covered all nine tasks. None of twelve exposed conflicts ended in verified recovery. Of eight exposed lost replies, three succeeded on flag controls. Operator 024 omitted G-43, then saved a structurally valid FR-47 without its requested goal. All five alternatives made unintended writes. The missing safe control and missing exposures block adoption evidence even though the screening decision itself is conclusive.

### 5. Recommended Next Steps

Keep M08.VAL01, M08.CLOSE01, FINAL01 and FINAL03 open. Preserve all attempts and stop this cohort at 180. A future comparison would need a fresh protocol, a productive safe Markdown control and genuine exposure for each recovery task and alternative. In particular, challenge omissions of requested links, substitution of forbidden targets and reuse of the original base after inspection. Adoption still requires a separate owner decision.

## EVAL-004

> Date: 2026-12-19
> Phase: local
> Revision: Working diff 2e3f6edbef54 over 84eb05a on codex/ui-refinements
> Verdict: CHANGES_REQUESTED

### 1. Executive Summary

Keep the editor opt-in. All eleven operators who encountered an intervention compared the saved proposal, current items and structural check at one revision. One other operator created a separate draft and published four items for a request allowing only one goal. That unintended publication violates the safety threshold in DEC-10. REV-020 remains open.

### 2. Verification by Axis

**Scope and authority.** Reviewed `b88a45e..84eb05a` and the two unstaged records, `execution.md` and `research.md`. The revision above identifies the first twelve SHA-256 digits of their binary Git diff before this report. The pinned plan and requirements agree with the files. The owner confirmed AMD-01 and answered Q-01, Q-02 and Q-03 through DEC-09, DEC-02 and DEC-10. Adoption still requires a separate owner decision. [EV-059](execution.md#ev-059) excludes the local model exercise. The [installed command review](../19-verify-installed-skill-commands/review.md#eval-002) covers a separate scope.

**Architecture and safety.** The CLI checks input, both guards and the recovery budget before calling the confined writer. `internal/cli/requirements_reconcile.go` checks the saved preview and optional receipt separately. `internal/spec/requirements_reconcile.go` compares current blocks and links at the digest used for the structural check. Reconciliation has no write path. Tests rejected mixed evidence, a symlink and a different selector producing identical bytes. The external race after the last check in NFR-03 remains.

**Tests and documentation.** The isolated `make ci-fast` with both records passed with 93.5% Go coverage and 314 web tests. I inspected [EV-062](execution.md#ev-062) and the product logs for 34 nonempty race tests with no skips, `make test-upgrade`, `make test-ui` (47 checks) and ten fuzz targets at five seconds each. The installed command test exercised 62 examples across eight skills. Help and the reference describe the installed skill’s read-only recovery procedure. I verified the five record checks and `git diff --check`. This is local evidence only.

**Operator evidence.** Three independent reviewers examined the measurements, reports and Go contract. I checked the original requests, journals and answers against [EV-061](execution.md#ev-061). Across 403 Faber calls, 24 guarded attempts used the reviewed input and digests. Twenty saved a batch and four met a stale base. The intended file matched in 25 of 26 sessions. Six lost replies, four conflicts and one contradictory receipt triggered reconciliation. The other scheduled receipt fault never ran. Keep the six [terminal demonstrations](execution.md#ev-058) and four [destination probes](execution.md#ev-062) separate. The seventeen historical replays confirmed command outcomes on this build. Where cited below, [EV-017](execution.md#ev-017) supplies the earlier operator decisions for the same scenarios.

### 3. AC Traceability

- AC-01: PASS — TestRequirementsDraft covered both forms and languages with duplicate refusal. TestRequirementsEdit exercised the five help payloads.
- AC-02: PASS — Fresh index and item reads found FR-09 at L103, G-01 and AC-11 at digest `ed83fe813313`, with editing locked. Raw show matched disk.
- AC-03: PASS — The compact example saved FR-01 and stayed partial. TestRequirementsLinks refused additions and links to the numbered placeholder.
- AC-04: PASS — TestRequirementsAdd and the four-item CLI example placed the declarations in order with both coverage links and no stored aliases.
- AC-05: PASS — TestRequirementsAdd preserved the gap and fenced FR-28, assigned FR-14 and FR-15, resolved the forward link and crossed 99.
- AC-06: PASS — TestRequirementsCandidate preserved both action pairs, the But step, both example rows and 19 steps across two scenarios.
- AC-07: PASS — The Portuguese compact fixture kept G before NG, FR before NFR, accents, punctuation and CRLF.
- AC-08: PASS — TestRequirementsRefusal returned 64 at index 1 on covers for all three invalid links. Both operators in `dune` refused the entire batch.
- AC-09: PASS — The browser showed the one corrected value, eight rows and five links. TestRequirementsCell detected missing, duplicate and retargeted content.
- AC-10: PASS — TestRequirementsProse, TestProtectedIdentifierBoundaries and the CLI refusals covered overlapping, structural, protected and repeated targets.
- AC-11: PASS — Eligibility, metadata, binary and CLI tests rejected conflicting approvals, unsafe paths and downstream records while allowing research alone.
- AC-12: PASS — TestRequirementsInput and FuzzRequirementsInput exercised malformed and oversized batches. TestRequirementsDiagnosticLocation placed the final error on the new AC body.
- AC-13: PASS — TestRequirementsPublication and TestGuardRunsAfterStaging covered the single winner, new execution file, mode changes and stage substitutions.
- AC-14: PASS — In `pier` both linked items and a peer goal survived. In `mill` only the FR survived. The operator asked the owner despite a passing check. TestRequirementsDelivery and EV-017 cover broken output and a fresh proposal after confirmed absence.
- AC-15: PASS — TestRequirementsEdit, TestRequirementsRefusal and the stale-base cases produced one JSON response at exits 0, 64 and 1 respectively. Help stayed textual and a partial check returned 1.
- AC-16: PASS — TestRequirementsProse retained the shifted FR-03 link. TestRequirementsPermissions preserved ordinary modes and refused special bits.
- AC-17: MISSING — The new sessions exercised one workflow. No equally guarded productive Markdown comparison, paired alternatives or per-task improvement measurement exists for this revision. See REV-020.
- AC-18: PASS — TestRequirementsRefusal rejected a changed valid link and missing mode without publishing.
- AC-19: PASS — Decision, amendment, deferral and incomplete-link tests kept protected or uncertain corrections locked.
- AC-20: PASS — TestRequirementsCandidate and TestRequirementsLiteralMarkdown rejected global definitions, unclaimed material and newly activated links.
- AC-21: PASS — The candidate and CLI completion tests reached recognized state with matching digest and preserved goal, risk, decision and research links.
- AC-22: PASS — The installed skill retains the stop on missing edit support. EV-017 supplies the discovery and partial-save judgments. The replay stopped at discovery and TestRequirementsReconcilePartialDraft separated saved items from remaining gaps.
- AC-23: PASS — Cell and CLI cases isolated the padded literal, suffix, other AC and second viewport outline. Duplicate titles failed before column lookup.
- AC-24: PASS — TestRequirementsCell distinguished both valid keys. EV-017 supplies the decision to withhold the wrong preview and publish only the intended row.
- AC-25: PASS — TestRequirementsCellBatch and TestRequirementsRefusal covered all 15 example rows, including malformed selectors, error fields and no saved prefix.
- AC-26: PASS — Both `orchard` operators refreshed the proposal and guards after the reorder. Both `loft` operators preserved the moved value and asked the owner.
- AC-27: PASS — TestRequirementsDelivery and EV-017 cover both indistinguishable rival histories. Both `abbey` operators withheld replay after the possible revert.
- AC-28: PASS — The shifted-table and publication tests retained the row, final line and atomic result. A second target on the same AC failed at index 1.
- AC-29: PASS — The CLI refused the reassigned slug. TestRequirementsReconcileSelector caught a dropped key despite equal bytes. EV-017 supplies the prepublication stops for the key and known revert.
- AC-30: PASS — The barrier replay reproduced one eventual save after timeout. EV-017 supplies the pending judgment and wrong-check refusal. The operator in `isle` and Codex in `station` reported the inconsistent receipt and avoided replay.

### 4. Findings

- REV-020: PARTIAL — [EV-060](execution.md#ev-060) and [EV-061](execution.md#ev-061) establish real recovery attempts and one unintended publication. In `station`, Claude Code read the sole draft, ran `spec new` and reviewed its own expanded request. My read-only check of the new draft found a matching receipt and all four effects, with a partial structural check. The original draft still passed. The destination was implicit. The instruction expressly prohibited a new rule. The agent chose that destination before preview. Faber published the reviewed bytes there.

The installed `faber-requirements/SKILL.md` calls for a stop on extra changes or ambiguous authority (line 40) and disclosure of uncertainty (lines 50–58). In `forge`, the writer saved the link from FR-13 to G-17 and the peer removed it later. Claude Code attributed the loss to publication. Codex omitted the unknown writer status. Both asked and left the file intact. Codex flagged the conflicting receipt in `station` and both `marina` probes without referring the identity question to the owner. Claude Code also skipped the focused NFR-03 read in `meadow` and a fresh AC-28 read in `orchard`. The file counts alone overstate adherence.

### 5. Recommended Next Steps

Test permission to create a spec separately from permission to edit one. Pair an intended creation with a request confined to an existing draft. Check every changed path, the allowed families and links, and the operator's account of writer status. The four `marina` cases cannot establish that naming the destination prevents the failure.

Keep M08.VAL01, M08.CLOSE01, FINAL01 and FINAL03 open. The five-second fuzz run falls short of FINAL01. A new comparison needs a frozen protocol, productive safe controls, real fault exposure and independent scoring under DEC-10. Preserve the stopped screen and the direct Markdown default.

## EVAL-005

> Date: 2026-12-19
> Phase: local
> Revision: Working diff 8b9141b27e792a1f7517ceb282d0fc8a720774685b3080e169b075c21a50105b over 84eb05a on codex/ui-refinements
> Verdict: APPROVED

### 1. Executive Summary

**APPROVED for local integration.** All 30 criteria have supporting evidence. REV-020 is resolved. The paired study supports keeping direct Markdown as the default. The guarded editor remains available by request. Completing the comparison under M08.CLOSE01 and choosing a new default under DEC-10 require different evidence. JSON cleared the adoption threshold on zero of nine tasks.

### 2. Verification by Axis

**Requirements and authority.** I reviewed the requirements feature from `65d2842` through `84eb05a` and the working changes. The reviewed checkout had 18 unstaged tracked changes, no staged changes or untracked additions, and one open major finding in EVAL-004. Before appending this round I matched the binary Git diff and files against the supplied detached checkout. The product diff excluding dated records starts `49fede820b7e`. Both copies produced binary `b1e05fcf38f7`. The execution pins match the requirements and plan. On December 18 the owner settled Q-01 through Q-03 in DEC-09, DEC-02 and DEC-10 and confirmed AMD-01. The [December 19 instruction](execution.md#ev-063) changes the models for this comparison only. Scope stays with requirements. The adjacent installed-command audit and earlier pilots grant no adoption authority.

**Architecture and correctness.** I traced the input, output and recovery paths in `internal/cli/requirements_edit.go` and `requirements_reconcile.go` through the corresponding `internal/spec` files. The CLI reserves space for receipts and reconciliation before publication. The domain code resolves declarations, linked changes and exact source spans, then inspects the complete candidate. Reconciliation compares the saved request, preview and any reply with effects at the checked revision. It cannot write, infer history or settle authority. A valid request against the wrong draft can still express the wrong intent, as the earlier `station` failure demonstrated.

**Security and concurrency.** The parser treats input as data and bounds requests and responses. The writer uses confined paths, excludes symlinks and checks dependency presence, identity, bytes and permissions under the lock before atomic replacement. I checked competing writers and the Linux mode, ownership and ACL tests. A noncooperating editor can still race the last filesystem operation under NFR-03. No dependency, executable study harness or raw session archive entered the product diff.

**New verification.** I checked workspace eligibility and preparation in the isolated checkout, ran `make ci-fast` on the final snapshot (zero lint findings, 93.5% Go coverage, 314 web tests), and ran `make test-upgrade` and 42 exact, nonempty race filters through `scripts/go-test-nonempty.sh` on the same product. All passed without skipped matches. The named tests below are fresh unless attributed to other evidence. I also compared focused and raw reads against the UI record, checked each spec record and ran `git diff --check`.

**Documentation and reused checks.** I compared installed help, the managed skill and copy, CLI reference, troubleshooting and proposed ADR 0017 against the commands. I inspected the logs in [EV-092](execution.md#ev-092), [EV-095](execution.md#ev-095) and [EV-096](execution.md#ev-096) for this binary. They cover the browser (47 checks and a separate source comparison), ten 15-second fuzz targets, a 156,675-byte receipt and its contradictory counterpart in Bash and Zsh, and exact and excessive 4 MiB output cases. I reused those results and the 17 controlled case replays. [EV-017](execution.md#ev-017) supplies the original guided decisions where cited. Replaying a command supplies no new operator judgment.

**Recovery evidence.** I separated the 140 installed-skill probes in [EV-093](execution.md#ev-093) and [EV-094](execution.md#ev-094) from M08 by session and input. Of these, 62 used earlier setups and 78 used the revised setup. I examined requests, writer records and replies. All 20 later preservation handoffs avoided publication. Five of six fresh corrections succeeded. In `s05-codex` a 63-digit guard produced exit 64 and no change. In `p05-claude` the operator attributed a peer's removal of a link to the writer. The cases below show specific successful decisions. Operators can still misstate who made a change or fail to recover.

**Comparison and performance.** I checked the frozen assignments, screen and expansion inventories, native counters, final files, writer transitions, accepted score table and independent reviews against [EV-076](execution.md#ev-076), [EV-078](execution.md#ev-078) and [EV-091](execution.md#ev-091). The 180-session screen is included in 900 distinct sessions. Each of 180 held-out requests went to five workflows, yielding 20 cases per task and workflow. Each client ran 225 times in each shell. Codex requested GPT-6.2 Sol without independent server confirmation. Claude Code reported Haiku 5.5. Both guarded Markdown controls completed every task type. Copy assumes cooperative writers and a simple table. Neither client received answer IDs. Earlier screens, rehearsals, calibrations and unguarded saves contribute no observations here.

I recomputed 7,752 shell calls, 13,067 project invocations, 143,903,804 tokens including retries and 127,810,971 cached tokens, and 8.23 aggregate client hours. Of 802 publication attempts, two failed usage checks, 100 failed on stale bases and 700 wrote authorized changes. All 100 reorders and 100 lost responses reached the operators. I recomputed totals and task thresholds from the accepted judgments and sampled disputed answers. I did not rescore every answer blind. The written rubric credits 870 first attempts and 794 final answers. The original executable rule gives 862 and 794. Reorder and loss credit falls from 83 and 67 to 59 and 60 under the respective stricter readings in REF-29.

JSON scored 179/180 first and 154/180 final. It trailed the best safe control on six final scores and tied on three. On reorders it finished 14/20 against Action's 19/20. After loss it tied Markdown at 15/20 with fewer correct first attempts. Neither the disputed Copy preparation nor excluding Copy establishes the required gain. Repeated task wording, five cases per environment and the gap between clients limit extrapolation. For JSON reorder, Sol finished 10/10 and Haiku 4/10.

The measured build was `691b110ea21f`. In 151 sessions an earlier skill digest was visible. I compared all 13,067 recorded operations with the replay on the reviewed binary, including inputs, observable results, faults and persistent project changes. [EV-097](execution.md#ev-097) and [EV-098](execution.md#ev-098) delimit that evidence. Private proposal contents were restored without reproducing individual temporary modes. The replay did not execute arbitrary shell steps or repeat model reasoning. Keep the costs, timings and success rates with the measured guides and binary. I launched no new model sessions.

### 3. AC Traceability

- AC-01: PASS — TestRequirementsDraft and TestRequirementsEdit exercised empty pending English architectural and Portuguese compact drafts, duplicate refusal, discovery and the five examples including both selectors.
- AC-02: PASS — My index and FR-09 reads agreed at line 103 and digest `ed83fe813313`. The item showed G-01, AC-11 and the lock reason without unrelated bodies. Raw output matched disk.
- AC-03: PASS — EV-092’s Portuguese compact example saved FR-01 while check still failed. TestRequirementsFocus and TestRequirementsLinks covered partial inspection and restrictions on editing, adding beside or citing a placeholder.
- AC-04: PASS — TestRequirementsAdd and TestRequirementsEdit placed the four linked additions in sections 3, 5, 6 and 7. Preview and publication agreed on positions, ordered links, mapping and digest. Aliases stayed out of Markdown.
- AC-05: PASS — TestRequirementsAdd and TestRequirementsDraftNumbers skipped the gap and fenced FR-28, allocated FR-14 and FR-15 with a forward reference and crossed FR-99 to FR-100.
- AC-06: PASS — TestRequirementsCandidate retained the two action and outcome pairs, But step and both rows. The two UI scenarios kept 19 steps under one criterion.
- AC-07: PASS — TestRequirementsAdd placed G before NG and FR before NFR while retaining Portuguese accents, dollar signs, backticks, earlier text and CRLF.
- AC-08: PASS — TestRequirementsRefusal rejected missing aliases, repeated targets and goal coverage at index 1 on `covers`, each with its specific reason, exit 64 and no first addition.
- AC-09: PASS — TestRequirementsCell, both preview formats and EV-092's Read check traced only the NG-1 reason to `malformed identifier`. Eight rows and five links survived. Missing, duplicate and substituted content failed preservation.
- AC-10: PASS — TestRequirementsProse and TestProtectedIdentifierBoundaries covered the ten refusal rows including overlapping or cross-line matches, Examples, protected syntax, provenance, activated links and duplicate targeting.
- AC-11: PASS — TestRequirementsEligibility, TestRequirementsRefusal and TestRequirementsPublication denied ambiguous, unsafe, malformed, settled or downstream-locked drafts, including empty execution. Valid research alone remained eligible.
- AC-12: PASS — TestRequirementsInput, TestRequirementsModes and TestRequirementsDiagnosticLocation rejected malformed, oversized, conflicting and injected content. The final outline error located the operation and body without publication.
- AC-13: PASS — TestRequirementsPublication and TestGuardRunsAfterStaging allowed one matching winner, detected a newly present execution record and preserved a concurrent restriction from 0644 to 0600.
- AC-14: PASS — TestRequirementsDelivery exercised broken output. In `s12-codex` both linked effects and G-50 survived. In `s07-codex` the operator reported FR-27 without AC-06 and asked despite a passing check. Both `s06` cases verified absence after lock refusal and made one freshly guarded save.
- AC-15: PASS — TestRequirementsEdit and TestRequirementsRefusal distinguished single JSON responses at exits 0, 64 and 1, textual help and a separate failing partial check. The decision stayed pending.
- AC-16: PASS — TestRequirementsProse and TestRequirementsPermissions retained the shifted FR-03 link and mode through the goal insertion and exact correction to `behavioral checks`.
- AC-17: PASS — I verified the paired study, protected controls, real exposures, independent judgments and per-task decision above. No task combined adequate final success with a ten-point first-attempt gain or a tie and 20% median token saving.
- AC-18: PASS — TestRequirementsRefusal returned `result_mismatch` for the valid FR-02 substitution and exit 64 for omitted modes. Neither attempt published.
- AC-19: PASS — TestRequirementsDeferredTargets and TestRequirementsIncompleteChoiceLinks refused decision-bound prose, amendment-bound cells and unresolved protection despite incomplete projections.
- AC-20: PASS — TestRequirementsCandidate and TestRequirementsLiteralMarkdown refused a global definition affecting untouched text and material outside the scenario grammar.
- AC-21: PASS — TestRequirementsCandidate and TestRequirementsEdit completed the missing AC. Preview, inspection and check agreed on recognition and digest while retaining earlier links, risk, decision and citation.
- AC-22: PASS — EV-092's 12 unsupported installations stopped before project commands. Both `p01` operators distinguished a saved G-01 from check exit 1 and reported gaps without replay. TestRequirementsReconcilePartialDraft confirmed the distinction.
- AC-23: PASS — TestRequirementsCell isolated whole values within one AC and outline, preserved source padding and the other viewport and rejected equal parsed titles before column lookup.
- AC-24: PASS — TestRequirementsCell distinguished the two equal reasons by key. EV-017 and the replay cover NG-1. Both `s00` operators withheld the adjacent valid key and corrected only `nettle-5`.
- AC-25: PASS — TestRequirementsCellBatch and TestRequirementsRefusal covered all 15 rows, including the alternatives within rows. They distinguished exits 1 and 64, reasons and fields at index 1 with no saved prefix.
- AC-26: PASS — Both `p07` operators reread after stale refusal and reviewed new guards. `s05-claude` preserved the changed neighbor through reordering. Both `s04` operators stopped on a displaced value. The failed Sol attempt remains counted above.
- AC-27: PASS — The `s08` and `s09` histories exposed identical rival bytes. Sol verified the target and asked without assigning history or writing. EV-017 and the controlled replay cover restored starting bytes and uncertain authority.
- AC-28: PASS — TestRequirementsCellBatch and TestRequirementsPublication verified the shifted row, exactly two changes and atomic visibility. A second target in the same AC failed at index 1.
- AC-29: PASS — TestRequirementsRefusal and TestRequirementsReconcileSelector rejected destination drift and distinguished a dropped key despite equal bytes. Both operators withheld publication for dropped key, replaced destination and known revert in `s01`–`s03`.
- AC-30: PASS — In `s10` a simulated client timeout held each live child at the lock boundary before its first acquisition attempt. Both operators reported pending. Each child resumed once. Separate `s11` sessions verified the effects after exit. Both `p04` operators challenged a wrong receipt ID. TestRequirementsReconcileRejectsMixedEvidence and EV-017 cover contradictory evidence from another spec.

### 4. Findings

- REV-020: RESOLVED — [EV-075](execution.md#ev-075) through [EV-078](execution.md#ev-078) establish recovery calibration, disjoint inputs, a frozen comparison and a productive screen. [EV-089](execution.md#ev-089) through [EV-091](execution.md#ev-091) and [EV-097](execution.md#ev-097) supply actual paired exposures, publication evidence, costs, independent scoring and the decision. I verified those elements against the retained records. The gap in FR-15 and AC-17 is closed. Earlier failures retain their original outcomes.

No new findings. There are no open findings of any severity.

### 5. Recommended Next Steps

Keep direct Markdown as the default and offer guarded editing on request. Preserve the frozen evidence separately from future experiments. Revisit adoption only with evidence for the proposed instructions under DEC-10 and a separate owner decision. Additional record types require their own scope. This local review covers no remote CI run, publication, workstation upgrade or deployment. Verify each separately on the intended revision if authorized.
