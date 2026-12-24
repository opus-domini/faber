<!-- faber:review v8 en -->

# Review — trace goals and risks

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The eight findings are resolved**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-18 on a3b2f3f, uncommitted
- **Limit** Remote CI, publication and installation on the workstation are outside this assessment.

### Findings

- [x] [REV-001](#rev-001) (blocker): Comments split across lines make empty declarations usable · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): Ordinary challenge bullets invalidate the entire record · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (blocker): A mistyped non-goal disappears without a diagnostic · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (blocker): Read drops inspected links when Markdown changes the first node · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) (blocker): A long popover hides the focused link on a narrow screen · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) (major): A rule preview can omit the exception that changes its meaning · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) (major): The conversion makes example filtering a safeguard for slug resolution · resolved in [EVAL-002](#eval-002)
- [x] [REV-008](#rev-008) (major): The server check overstates what a failed request proves · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-20

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) The eight findings are resolved | 2026-12-18 on a3b2f3f, uncommitted | approved | — |
| [EVAL-001](#eval-001) The inspector accepts empty content, and Read can lose links | 2026-12-18 on a3b2f3f | blocked | 8 |

## 2. Evaluations

### EVAL-001

**The inspector accepts empty content, and Read can lose links**

- **Verdict** blocked
- **Reviewed** 2026-12-18 on a3b2f3f
- **Limit** The verdict covers local integration only. No remote CI, push, release, deployment or system installation was performed.

<!-- faber:reviewed content sha256:c67efaa5a2860cf4d3bbf2831936f9f7a7383eea58263584df9ae3e2c8d9b193 -->

Hold integration. Five blockers and three major findings remain open. The inspector accepts empty content and misses some malformed IDs. It also rejects ordinary discussion. Read can lose links, hide the focused control or omit a qualification from the rule it previews. Two historical annotations attach stronger claims to their evidence than the original records support.

Three independent reviewers examined Go and CLI behavior, browser interaction and the eleven conversions. I reproduced the disputed cases on the committed build and checked the records against a separate build of the parent revision. All eight findings below concern the change under review. The historical review files and event bodies survived intact.

#### Findings

##### REV-001

**Comments split across lines make empty declarations usable**

- **Severity** blocker

`internal/spec/scope.go:78–81,87–99` checks only the first physical line for missing text. Replace a compact goal's description with `<!-- to do` and continue on the next line with `  later -->`. A single-line comment yields `partial`. The wrapped comment instead yields `recognized`, exit 0 and active rule links. A risk and its check containing only wrapped comments also pass. This defeats the incomplete-draft guard in FR-08.

Validate the complete paragraph with Markdown-aware comment handling before exposing links. Keep literal examples inside code spans intact. Test comments alone, comments with real text and both line endings on declarations and responses.

##### REV-002

**Ordinary challenge bullets invalidate the entire record**

- **Severity** blocker

`internal/spec/scope.go:34–36,58–67` accepts a broad prefix as sufficient evidence of intent. In a valid compact draft under a challenge heading, `- Check (before launch) whether the users have access.` gave a response error at line 34. Replacing that line with `- Risk-based: test refunds more often.` gave a scope error. Each check exited 1. This makes ordinary commentary disable unrelated navigation, contrary to FR-02 and NFR-01.

Distinguish natural language from a declaration or response using the whole candidate and its context. Test both examples between valid items and retain rejection of a detached `- Check (AC-01): ...`.

##### REV-003

**A mistyped non-goal disappears without a diagnostic**

- **Severity** blocker

At `internal/spec/scope.go:34,62–68` the candidate pattern skips mixed letter and digit suffixes. In section 1 of a compact record `- NG-O1: Bad ID.` at line 12, with the letter O, returned `recognized` and exit 0. Status and the API silently omitted the boundary. The existing malformed-ID test covers `NG-1` and `NG-abc`.

Recognize malformed ID-shaped tokens before checking the exact numeric grammar. Require a diagnostic on that line even if no rule refers to it. Cover mixed suffixes for all three families alongside the ordinary prose controls of REV-002.

##### REV-004

**Read drops inspected links when Markdown changes the first node**

- **Severity** blocker

`internal/markdown/markdown.go:96,173–176` and `internal/ui/render.go:22,69–87` can give the same line different block shapes. `web/src/views/read/use-declaration-targets.ts:47–52,80–81` expects text or a paragraph first. `record-scope.tsx:44–46` silently skips a missing slot.

In the compact browser fixture, replace the first response with the following three lines.

```markdown
  - Mitigation (FR-01, NFR-01): Check the deadline | Protect the seat
    --- | ---
    On time | Keep the original booking.
```

The CLI and API recognized both targets. In the browser the first child of the response was a table. Its label and both links were absent. The neighboring prose response and check mounted. A four-space-indented `----` after a check likewise produces a Setext heading in the API HTML while inspection retains the response.

Agree on which blocks can own declarations and responses. Preserve links for valid blocks or reject unsupported shapes at the source line. Test the same input through inspection, HTML and browser navigation, including the reverse path.

##### REV-005

**A long popover hides the focused link on a narrow screen**

- **Severity** blocker

`web/src/styles/record.css:401–425` lets the hint grow beyond the available height. In the browser fixture use `Never extend ` followed by 900 unbroken letters and ` reservation.` as NFR-01. Focus the source link of RISK-01 and press Tab twice. At 360 × 900, the focused NFR link occupied y=484–528 and the popover y=0–534. Hit testing the link's center returned the popover. Both themes reproduced the obstruction at 360 × 800. Escape uncovered the link. The 1280 px control passed.

Constrain the hint to space clear of the focus indicator. Keep the full destination readable with the keyboard. Extend `scripts/test-ui.sh:515–545` to vary the destination length, focus the link and check actual occlusion in both themes.

##### REV-006

**A rule preview can omit the exception that changes its meaning**

- **Severity** major

`web/src/views/read/related-link.tsx:39–42` takes one source line as the entire FR or NFR description. A recognized NFR reading `Never extend a reservation` followed on the next line by `  except on Saturdays and Sundays.` displayed the exception in Read. Hover and keyboard focus from the mitigation showed only the unconditional prohibition. Goal links use the same helper.

Use the inspected rule paragraph, retaining its soft wraps and stopping before distinct notes or later items. Test a condition on the continuation line via both a goal and a mitigation.

##### REV-007

**The conversion makes example filtering a safeguard for slug resolution**

- **Severity** major

`specs/2026-12/12-consistent-artifact-commands/requirements.md:93–96` turns the last sentence of the original paragraph at line 92 into a second mitigation of silent retargeting. The original merely placed the sentences together. The plan separates dated selection at line 45 from example validation at line 60. Review lines 83, 87 and 97 likewise separate ambiguous names from fenced examples. Filtering code samples cannot select the intended dated record.

Keep the original sentence as independent prose unless the record supports a particular risk relationship. Preserve the verified FR-01 and AC-01 references. Check that the unrelated sentence survives conversion without appearing among the responses of RISK-01.

##### REV-008

**The server check overstates what a failed request proves**

- **Severity** major

`specs/2026-12/15-serve-spec-interface/requirements.md:659–661` promotes the generalization at original line 647 into a structured check under RISK-06. It attributes every protection, including absence of writes, to FR-02 and a request that must fail under AC-03. In the review lab, a GET of `/api/specs` with `Origin: https://example.com` returned HTTP 200 and no `Access-Control-Allow-Origin`. This is precisely the outcome allowed by lines 215–216. FR-03 and AC-04 cover absence of writes. The original evaluation at `review.md:201–202` distinguishes the two.

Preserve the original wording as a historical note. Limit the AC-03 response to the actual checks of host, method, origin and path. Identify the no-write rule and its separate example explicitly. Keep the original verdicts, events and decision dates intact.

#### Criteria

- **Passed** AC-01: Moved G-02 above G-01 in a copy of the palette requirements and changed its text. Status returned the new wording and the backlink to the current FR-03 line.
- **Passed** AC-02: Full and compact Portuguese examples retained the five declarations in source order, their surrounding prose and exact source bytes. The browser also rendered the compact declaration and response groups.
- **Passed** AC-03: `TestScopeExamples` and `TestScopeOptionalFamilies` accepted prose without a new family and an isolated NG-99. REV-002 covers the distinct commentary boundary.
- **Passed** AC-04: `TestScope` checked the two incoming rule references. In the compact Portuguese example FR-01 named both goals, NFR-01 named the second and FR-02 stayed independent. The historical criterion coverage maps were unchanged.
- **Passed** AC-05: The palette guide and Read agreed on NG-01. I opened AC-06 from FR-07 in the browser and verified the explicit `classDef` rule. NG-01 had no criterion result.
- **Passed** AC-06: The first risk in `14-update-docs-portal` retained three mitigations and the AC-08 check in order. In a copy with a prose mitigation and a repeated FR-02 on the second risk, the rule listed both risks once in order.
- **Passed** AC-07: In a compact copy, an unanswered risk exposed Q-01 and zero responses. Another risk retained one check with AC-02 and AC-01 in that order and no mitigation.
- **Passed** AC-08: The interface record keeps DEC-18, Owner, 2026-12-15, the export wording and NG-01/RISK-02 together. DEC-17 in the plan links to RISK-01 with actor and date still unrecorded. Neither risk acquired a computed disposition.
- **Passed** AC-09: Compared identical requirements bytes with and without a plan. AMD-01 changing NG-01 retained Before, After and Confirmation. Only the version with the plan had DEC-17 under G-01. `TestScopeAuthority` also withheld a broken plan's backlinks.
- **Failed** AC-10 ([REV-001](#rev-001), [REV-003](#rev-003)): Duplicate, placement, single-line comment, indentation, missing-target and repeated-target controls reported their own lines. Splitting the comment across lines bypassed the check. A mixed letter and digit ID disappeared. See REV-001 and REV-003.
- **Passed** AC-11: Individual invalid edits for NFR to NG, AC to G, mitigation to AC, check to FR, decision to a risk present only elsewhere and amendment to a missing goal all failed at their source lines. No usable scope map remained.
- **Failed** AC-12 ([REV-002](#rev-002)): The quote, fenced example and diagram stayed inert, but ordinary challenge bullets produced structural errors. See REV-002.
- **Passed** AC-13: Compared the Portuguese drafts through `requirements check`, `requirements show`, status JSON and the loopback API. Exact text, scope and both directions agreed. A missing AC in a check failed at line 53 in compact and 67 in full. REV-004 concerns the later HTML presentation.
- **Failed** AC-14 ([REV-004](#rev-004), [REV-006](#rev-006)): Desktop left edges and 24 px pill heights matched for all six families. Stacked targets, return through Source and Back, and the reverse link worked for normal rows. Table-shaped rows lost targets and a wrapped rule lost its exception in the popover. See REV-004 and REV-006.
- **Failed** AC-15 ([REV-005](#rev-005)): Inert content and horizontal bounds passed at 360 and 1280 in both themes. A long destination covered the focused link at 360. See REV-005.
- **Passed** AC-16: In the browser I followed RISK-01 to AC-33, its document at line 600, Trace, M04.VAL10 and EV-006 at execution line 171. The loaded Plan passed at review line 231, the unloaded view failed at line 235, and the resolution remained at line 480. No outcome was assigned to the risk.
- **Passed** AC-17: Paired reservation fixtures with and without optional declarations kept 4 of 6 plan items, 0 of 2 final checks, five events and the same three evaluation states. The eleven historical comparisons also preserved the results.
- **Passed** AC-18: `TestDocumentedChoices` and `TestDocumentedWorkflow` checked the installed and tutorial examples. Plain lists retain the shared control and unanswered RISK-03. DEC-01 limits acceptance to the delay in RISK-02. The guide identifies retrospective additions as editorial.
- **Passed** AC-19: Changing G-01 and RISK-01 separately invalidated pinned execution. Each attempted observation exited 1 with unchanged execution bytes. I inspected the one-time preflight used for [EV-003](execution.md#ev-003) and challenged its original-pin check with each of 22 changed inputs. It rejected every mismatch before the conversion write step.
- **Failed** AC-20 ([REV-007](#rev-007), [REV-008](#rev-008)): Structural comparison preserved all counts, dates, unknowns and earlier judgment bytes. Two retrospective relationships overstate the original support. See REV-007 and REV-008.

#### Checks

**Revision.** A3b2f3fde9ec90320a1eaeb0b645941bf05f46c7 on codex/ui-refinements, five commits over 31d0152.

**Scope and authority.** The owner approved implementation of the illustrated layout and conversion of the whole repository on 2026-12-18. The requirements header, DEC-02 answering Q-01 and DEC-03 answering Q-02 agree. DEC-01 describes the earlier proposal. There are no pending questions or amendments for this spec. The conversation authorizes implementation and subsequently local commits and review. It records no separate approval of the technical plan. The three milestones implement G-01 through G-03 within the two exclusions. No new register, completion state, inferred acceptance or compatibility reader was introduced.

**Reproduction.** The original checkout was clean before review. I compared `git diff 31d0152...a3b2f3f` across 86 files, including the managed copies, tests, records and API contract. The detached sibling worktree had the same tree `40dcb5d6cca95dc432cae9d06626a415cf87058c` and diff SHA-256 `8836bdcac31f9f75d0248a8b37a3910b82cdab7c7c6da88cd2bef87af11e32d0`. Both checks and the original clean status held after verification. I removed the disposable checkout after inspecting it. The report is the sole tracked-scope addition after the five commits.

**Requirements and execution.** `faber execution check` recognized the record. The file set excluding this spec's execution record matched the fingerprint `96bba358ef76` of EV-001 through EV-004 before commit. I reran the relevant checks on the commit. A green suite did not settle the invalid-input, reading and editorial cases below. The outage example addresses RISK-01. REV-002 and the historical findings leave RISK-02 and RISK-03 exposed.

**Architecture and security.** Inspection owns the typed targets and backlinks. The read-only API and the CLI share its output. The renderer uses a Markdown extension the inspector lacks, and Read assumes a particular DOM structure. See REV-004. No new writer, executable Markdown path, dependency or network client appeared in the diff. Browser checks exercised inert tags and images. A loopback request carrying an external Origin returned 200 with no cross-origin permission, consistent with the server contract.

**Correctness and tests.** `make ci-fast` passed, including lint, 92.9% Go coverage, 314 web tests and six repository checks. `make test-ui` passed 45 checks. `git diff --check` passed. The nonempty Go runner passed all five `TestScope` tests, `TestScopeStatus`, `TestRenderedRequirementDeclarations`, `TestDocumentedChoices` and `TestDocumentedWorkflow`. The negative cases do check result, line and suppression of scope links. They miss multiline comments, mixed letter and digit typos and natural language near the syntax. The browser test puts a long value in the response body and does not test a long destination in its popover.

**Documentation and installation.** `make docs-check` ran inside the fast gate. `faber docs check` and `faber adr check 0016` passed. Fresh installation in a disposable repository passed all six checks. The installed example, record guide, skills, manifest digests and ADR describe one format. The former requirements and plan markers are unrecognized. Execution and review retain v2.

**Historical comparison.** I built the original Go CLI from a Git archive of `31d0152`. I compared checks, `requirements show` bytes and `status --json` on each side of all eleven conversions. All 44 historical records passed their own checks on each version. All 22 original and 22 converted input hashes matched. Replacing just the two hashes reproduces each execution file byte for byte. All review files are byte-identical. The only change to the plan bodies adds RISK-01 to DEC-17 in `15-serve-spec-interface`.

After accounting for digests, source positions, new scope data and explicit scope references, both versions agree on 150 criteria, 291 plan items, 30 final checks, 168 events, 43 evaluations, 138 findings and 116 choices. The historical records gained 34 goals, 43 non-goals, 48 risks, 49 mitigations and 25 checks. All 30 check targets have validation, evidence and evaluation paths. REV-007 and REV-008 explain why reachable links alone do not establish editorial fidelity. Historical judgments were compared at their recorded revisions. This review did not re-execute every former project workflow.

**Recommended next steps.** Repair the classifier and paragraph validation together, then exercise the resulting blocks in Read with the keyboard and pointer. Revisit the two editorial links against the verified historical inputs. Before replacing any affected pin, verify both existing digests and compare the unchanged event and judgment bodies again. Repeat the focused cases, fast checks and browser suite on the repair revision. Reassess all eight findings and twenty criteria in a new evaluation.

### EVAL-002

**The eight findings are resolved**

- **Verdict** approved
- **Reviewed** 2026-12-18 on a3b2f3f, uncommitted
- **Limit** Remote CI, publication and installation on the workstation are outside this assessment.

Approve the local repair. The three independent reviewers closed all five blockers and three major findings from [EVAL-001](#eval-001). All 20 criteria passed. Retesting also exposed a hidden hint in a tall group, Setext headings that lost goal references and two overbroad statements about version holds. The final checks cover those cases.

#### Findings

- **Resolved** [REV-001](#rev-001): [EV-011](execution.md#ev-011) distinguishes multiline comments from real content, including inline code, autolinks and visible text following a comment. Both line endings passed.
- **Resolved** [REV-002](#rev-002): [EV-011](execution.md#ev-011) covered 64 ordinary discussion cases and 24 detached responses. A real misplaced check still fails, including a missing delimiter after its target.
- **Resolved** [REV-003](#rev-003): [EV-011](execution.md#ev-011) identified 44 malformed IDs in each of the three families. The unreferenced NG-O1 and separated number cases now produce diagnostics.
- **Resolved** [REV-004](#rev-004): [EV-011](execution.md#ev-011) and [EV-013](execution.md#ev-013) verified table-first labels, both target columns and return paths. Setext forms that cannot own a link fail on their opening line, including an unreferenced rule.
- **Resolved** [REV-005](#rev-005): [EV-013](execution.md#ev-013) verified focus and visible hint text with a 900-character destination, tall groups and long IDs. The regression checks both rectangles within the viewport.
- **Resolved** [REV-006](#rev-006): [EV-013](execution.md#ev-013) confirmed the second-line exception in the goal and mitigation previews by pointer and keyboard. A separate nested note remained outside the preview.
- **Resolved** [REV-007](#rev-007): [EV-012](execution.md#ev-012) verified FR-01 and AC-01 as the only responses under the selection risk. The original sentence about filtering examples survives independently.
- **Resolved** [REV-008](#rev-008): [EV-012](execution.md#ev-012) verified FR-02 and NFR-05 with AC-03, and FR-03 with AC-04. The actual foreign Origin request succeeded without cross-origin permission. Traversal returned 404 for the API spec ID. The version history now also preserves the immediate advisory fix and the narrower portal hold rule.

#### Criteria

- **Passed** AC-01: Reordered and rewrote G-02 in a palette copy. FR-03 followed the revised goal and the reverse link still named the rule at its source.
- **Passed** AC-02: Full and compact Portuguese fixtures with both line endings preserved order, source and the numbered sections in the CLI and API.
- **Passed** AC-03: The compact tutorial passed with prose alone and with one NG. `TestScopeDiscussion` kept ordinary bullets between valid declarations.
- **Passed** AC-04: The compact fixture returned only FR-01 and NFR-01 for G-02. FR-02 stayed unlinked and AC-01 still cited only FR-01.
- **Passed** AC-05: Checked the palette guide and Read. NG-01 excludes the light theme. AC-06 links to FR-07 and its `classDef` guarantee. No result belongs to NG-01.
- **Passed** AC-06: The portal fixture retained three mitigations followed by AC-08. Adding prose and a shared FR-02 to the next risk gave exactly two reverse risk links.
- **Passed** AC-07: In a compact copy RISK-01 had Q-01 and zero responses. RISK-02 kept AC-02 followed by AC-01 in one check without a mitigation.
- **Passed** AC-08: The server record retained Owner, 2026-12-15, the export decision and the NG-01 and RISK-02 links on DEC-18. The RISK-01 link to DEC-17 still has unrecorded actor and date.
- **Passed** AC-09: In paired copies AMD-01 retained Before, After and Confirmation for NG-01. Only adding the plan exposed DEC-17 on G-01. Requirements digests and choices stayed identical.
- **Passed** AC-10: `TestScopeInvalid`, `TestScopeParagraphs` and the independent mutation tests diagnosed duplicates, location, malformed IDs, empty fields, orphan responses, repeated and missing targets on the offending line.
- **Passed** AC-11: Wrong goal, exclusion, criterion, rule, decision and amendment endpoints failed. A broken plan lost its references without altering valid requirements. The 280 negative inspector cases exposed no scope links.
- **Passed** AC-12: The Portuguese challenge included quoted IDs, a fenced risk and a diagram. The real risk kept its source line. Prose containing dates, technical abbreviations and parenthetical instructions passed.
- **Passed** AC-13: In 520 comparisons the CLI, source and UI API agreed on 240 recognized, 72 partial and 208 invalid inputs. A missing AC-99 produced the same diagnostic at line 50 across surfaces.
- **Passed** AC-14: `read_scope` and `read_scope_tables` preserved desktop alignment, target colors, link order and per-response ownership. Hover, Tab, Enter, Source, Back and reverse navigation preserved the rule qualification and restored focus.
- **Passed** AC-15: The browser reviewer checked 72 combinations at 360 and 1280 px, heights 800 and 900, in light and dark. Link and hint passed hit testing. Page Down and Page Up reached the text. Escape retained focus. Image and raw tag controls made no external request.
- **Passed** AC-16: Followed RISK-01 to AC-33, M04.VAL10 and EV-006 in Read and Trace. The pass at review line 231 and the unloaded view finding remained visible alongside the separate resolution at line 480.
- **Passed** AC-17: Paired examples retained four of six plan items, zero of two final checks, five events, both completed judgments and the pending evaluation.
- **Passed** AC-18: A fresh adoption passed six checks. The installed full example and compact Portuguese example passed inspection and rendered in Read. DEC-01 covered the delay under RISK-02 while RISK-03 had no response.
- **Passed** AC-19: Independent edits to G-01 and RISK-01 on a pinned copy each made recording exit 1 without changing execution bytes. The conversion preflight rejected mismatched requirements and plan inputs before writing.
- **Passed** AC-20: Eleven histories retained 150 criteria, 291 work items, 30 final checks, 168 events, 43 evaluations, 138 findings, 116 choices and 167 unrecorded markers. The audit checked 34 goals, 43 exclusions, 48 risks, 49 mitigations and 26 checks. All 31 check targets led to validation, evidence and judgment. Three historical quotations matched their original texts and dates.

#### Checks

**Revision.** Working diff 9f0f5250d5f8 over a3b2f3f on codex/ui-refinements.

**Scope and authority.** The owner authorized the implementation, historical conversion and correction of all eight findings. DEC-02 and DEC-03 answer Q-01 and Q-02. The repair leaves the approved requirements and the plan unchanged. No separate plan approval was inferred. G-01 through G-03 remain within NG-01 and NG-02. RISK-01 has distinct outage outcomes, RISK-02 has prose controls and RISK-03 has source comparisons. No link implies acceptance or completion.

**Revision and independence.** Three reviewers challenged the inspector, browser behavior and historical meaning separately. They confirmed the final diff and their results after the last edits. I reproduced the 28 tracked changes and the untracked prior review in a detached sibling worktree. The SHA-256 of `git diff --binary HEAD` was `9f0f5250d5f854137e9426be3dbe4386aed0128aa7a2138a4e79de45d9bbbbbb`. All 29 file hashes matched before and after verification. Both builds produced the same binary with SHA-256 `02f2b0cba36956b6fb82782af72ed5e3e7e141599dec8f782c9a96acb69283c8`. The earlier review had digest `132a372097c6373f224a842817329cdf174c2eb88bac561e530b9b36df4ffc06` before reassessment.

**Architecture and safety.** The Markdown reader distinguishes text, literals and nested items. The inspector owns rule paragraphs, references and diagnostics. Read consumes the inspected text and marks the source list item even when its first child renders as a table. The generated API and consumers changed together. No new dependency, write path or compatibility reader was added. The race checks, lint, hostile input cases, policy checks and read-only server tests passed.

**Verification.** The results below use fresh checks on the repaired sources. [EV-011](execution.md#ev-011) covers the inspector, [EV-012](execution.md#ev-012) the history, [EV-013](execution.md#ev-013) navigation and [EV-014](execution.md#ev-014) the combined checks. The new tests first showed failures for empty text, ambiguous prose, malformed IDs, missing slots and an offscreen hint. The final `make ci-fast` passed twice with 93.0% Go coverage and 314 web tests. All 46 checks in `make test-ui` passed. The isolated checkout repeated `read_scope_tables`. All eight fuzz targets passed at three seconds each. ShellCheck, documentation, ADR 0016 and 19 managed file checks passed.

**Conversion.** The history reviewer compared 44 records at `31d0152`, `a3b2f3f` and the repair. The preserved v4 binary identified itself as `e825799+dirty`. Its outputs matched the eleven original inspection reports, and the original files matched Git. The independent checks compared 132 record validations, 132 source readings and 66 input digests. The three edited histories change only the requirements digest in each execution file. Their archived evidence is historical. No historical approval is being issued again.

No new finding remains open.

**Recommended next steps.** The local repair is ready for integration. Keep the original evaluation for the audit trail.
