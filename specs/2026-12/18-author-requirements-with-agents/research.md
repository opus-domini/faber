<!-- faber:research v2 -->
# Research — author requirements with agents

> Record · en · `specs/2026-12/18-author-requirements-with-agents/research.md`

## 1. Question and Scope

A person asks an agent to add a goal, connect two new rules to a criterion or fix one example. Which interface makes the correct change easiest to express, inspect and recover? Compare direct Markdown, commands per family, actions per intent and one command carrying explicit operations. Consider both the human reading the resulting file and the next agent operating without the original conversation.

The owner approved the pilot in [DEC-02](requirements.md#dec-02). This experiment grants no new authority over existing records. The product CLI and the installed workflow keep their current behavior.

**First pilot.** The guarded writers preserved the original revision in controlled races. The largest gap was between valid Markdown and the requested change. Of 180 writes in 800 primary sessions, 44 had unintended effects. The structural checker accepted 43 of those 44. No variant earned adoption.

**Coding-agent follow-up.** In 50 guided shell sessions all ten linked edits succeeded. A repeated phrase prevented eight requested corrections. Seven agents stopped on a conflict whose history could not be reconstructed from the current file. Ten additional controls isolated the matching rule. The public contract was still open at this point.

**Selector study.** The three methods met the expected outcome in 60 of 66 assignments. A keyed selector handled repeated values. Exact whole values remain useful for a different request, especially in single-column tables. The owner subsequently chose the JSON interface in [DEC-09](requirements.md#dec-09) and the adoption rule in [DEC-10](requirements.md#dec-10).

**Before publication.** A valid proposal can exceed the owner's request. Agreement between two models still let a deferred requirement through. Complete CLI examples improved command accuracy. Reviewing each unapproved batch caught additional mistakes, but the prototype reused revoked authority. These diagnostics leave the editor opt-in and AC-17 open.

## 2. Sources

The initial repository observations use `65d2842`. Later studies specify their revisions. External pages were consulted on 2026-12-18. Online manuals and default branches can change.

- REF-01: [ADR 0006](../../../docs/internals/adr/0006-consistent-artifact-commands.md), [ADR 0008](../../../docs/internals/adr/0008-one-word-per-record.md) and `internal/cli/records.go`. Local command conventions cover records, with no item writer yet.
- REF-02: `internal/spec/{drafts,inspect,structure,scope,criteria,choice_links,edit}.go`, `internal/cli/operations.go` and `internal/ui/api.go`. Current inspection and publication primitives. No guarantee about a future writer.
- REF-03: `specs/2026-12/*/requirements.md` at the baseline, especially [the compact guide](../13-teach-engineering-workflow/requirements.md), [the UI](../15-serve-spec-interface/requirements.md) and [scope](../18-trace-goals-and-risks/requirements.md). Twelve historical documents from one repository, including conversions.
- REF-04: [OpenAI function calling](https://developers.openai.com/api/docs/guides/function-calling#best-practices-for-defining-functions) and [Anthropic tool evaluations](https://www.anthropic.com/research/writing-tools-for-agents). Tool design and evaluation guidance. Neither measures this CLI.
- REF-05: [Agent Skills, using scripts](https://agentskills.io/skill-creation/using-scripts) and [specification](https://agentskills.io/specification). Discovery, concise instructions, noninteractive execution and progressive disclosure. Client behavior varies.
- REF-06: [Justin Poehnelt, March 2026](https://justin.poehnelt.com/posts/rewrite-your-cli-for-ai-agents/) and [Google Workspace community CLI](https://github.com/googleworkspace/cli). A case for direct JSON, schema lookup and selected results in an API wrapper. Faber has no upstream write schema.
- REF-07: [Microsoft, July 2026](https://developer.microsoft.com/blog/dont-rewrite-your-cli-for-agents/). A deployment task with five models, five runs per model and interface. JSON passed as a shell argument, with an extra schema lookup. Limited shell comparison.
- REF-08: [SWE-agent, table 3, v3](https://arxiv.org/html/2405.15793v3) and [AgentMeter, v3](https://arxiv.org/abs/2606.21140v3). Evidence about immediate feedback and sensitivity to model, task wording and cost. These studies concern coding agents.
- REF-09: [Git update-ref](https://git-scm.com/docs/git-update-ref), [Docs batchUpdate](https://developers.google.com/workspace/docs/api/reference/rest/v1/documents/batchUpdate) and [Kubernetes dry-run](https://kubernetes.io/docs/reference/using-api/api-concepts/#dry-run). Precedents for expected values, request validation and preview. Their storage and locking models differ from a local Markdown file.
- REF-10: [OpenSpec authoring](https://github.com/Fission-AI/OpenSpec/blob/main/docs/writing-specs.md) and [validator](https://github.com/Fission-AI/OpenSpec/blob/main/src/core/validation/validator.ts), main at access. Complete changed requirements and checks for scenario loss where the comparison baseline is supplied. Different lifecycle.
- REF-11: [RFC 8259 §4](https://www.rfc-editor.org/rfc/rfc8259#section-4), [Go encoding/json](https://pkg.go.dev/encoding/json) and [RFC 6902 §4](https://www.rfc-editor.org/rfc/rfc6902#section-4). Duplicate names, permissive decoding and patch semantics. Markdown has no JSON Pointer addressing.
- REF-12: [GitHub CLI issue edit](https://cli.github.com/manual/gh_issue_edit) and [Command Line Interface Guidelines](https://clig.dev/#subcommands). Standard input for long bodies and consistent verbs. Primarily human-facing guidance.
- REF-13: Local terminal experiment on 2026-12-18, using Ollama 0.40.24 and disposable Python commands with the baseline Go checker from REF-01. The protocol, source fingerprints and observations below describe this run. These prototypes support the selected fixture operations. They do not implement the complete record grammar, permissions policy, portable CLI contract or production filesystem guards.
- REF-14: Five isolated coding-agent sessions on 2026-12-18. One session per interface, using the same prototypes from Bash and a separate variant. No cross-agent token or latency measurements.
- REF-15: Coding-agent follow-up on 2026-12-18, using the checker from 65d2842 and the outline adapted from [AC-10](../18-trace-goals-and-risks/requirements.md). The experimental commands and shell traces are disposable. The prototype calls the real CLI for structural validation. The experimental read and write commands exist only in this study.
- REF-16: Local selector experiment on 2026-12-18, checkout 65d2842. Drafts adapt the REF-15 control and the outline rules in `internal/spec/criteria.go`. The prototypes delegate structural checks to the Go binary. One host agent configuration, Linux processes and controlled interleavings.
- REF-17: Post-study audit of the 12 REF-03 records via the 65d2842 checker, including [the UI arguments](../15-serve-spec-interface/requirements.md) and [a one-column error table](../13-teach-engineering-workflow/requirements.md). Separate mechanical probes test normalized headings and the effect of a wrong key.
- REF-18: [Execution evidence](execution.md#ev-054) and [third review](review.md#eval-003), audited at `b88a45e` on 2026-12-19. The 180-session screen exposed mismatches after successful writes. Retrospective inspection could use the known answers.
- REF-19: Local publication study at `18ed898` on 2026-12-19, design inventory `76f11554c3fa`. The native editor, checker and reconciliation command ran in isolated copies. The comparison writer was experimental. The study author supplied both the cases and the expected files. No human reviewed proposals during collection.
- REF-20: Local instruction and authorization comparison at `18ed898` on 2026-12-19, design inventory `b43c5c9d66f1`. The original inputs, target documents, three prior grants, actor prompts and experimental Go writer were frozen before the first observatory request. The two prompt variants are study materials, distinct from the installed skills.
- REF-21: `.agents/skills/faber-requirements/SKILL.md`, `.agents/skills/faber-execution/SKILL.md`, `internal/cli/requirements_edit.go` and `internal/contract/harness_portable_test.go` at `18ed898`. These describe the shipped command boundary. The contract test rejects shell code fences in skills.

## 3. Comparison with This Project

### What a returning agent sees

REF-01 through REF-03. I matched the baseline CLI digests, raw requirement bytes and read-only UI records. The twelve specs have 37 goals, 45 exclusions, 135 FRs, 60 NFRs and 170 ACs. Their 296 criterion-to-rule links include 83 ACs with multiple targets. Twenty ACs contain multiple scenarios, 24 contain outlines and 64 repeat When within a scenario. Categories overlap. Ten rules in five specs have no direct AC reference. Show that fact for judgment. A missing link alone cannot establish missing tests.

`spec new` seeds FR-01, NFR-01 and AC-01 together. Zero first ACs in this corpus retain exactly that pair. A fresh draft reports `partial` while exposing placeholder coverage. On incomplete input, public scope and choice projections can disappear. `Rules` is excluded from status JSON. Reading the next ID from either public output or raw matches is unsafe. A fenced FR-28 follows the last real FR-13 in the scope spec.

On `15-serve-spec-interface`, the CLI printed 229,133 bytes for `status --json`, 53,725 for `requirements show --json` and 52,344 for plain Markdown. An illustrative compact JSON projection of the spec ID, digest, FR-09 ID, line, text and AC IDs occupied 657 bytes. An index with spec ID, digest and the 90 G, NG, FR, NFR and AC IDs, lines and first 80 characters per item took 9,306 bytes. These two projections omit proposed metadata. An agent can already filter locally before reading stdout. Bytes measure neither prompt tokens nor latency.

### Competing evidence

| Question | External evidence | Faber decision and cost |
|---|---|---|
| How many commands? | REF-04, REF-05 and REF-12 favor distinct purposes, practical examples and focused results. | **Adapt** the existing record verbs. Let `show` select context and `edit` carry the precise work. Keep the skill short. An operation vocabulary must remain discoverable from help. |
| Should the interface force JSON? | REF-06 favors nested payloads. REF-07 found 25 correct flag results versus 20 for JSON out of 25 each. Quoting and extra discovery changed the comparison. | **Experiment** with one JSON array on stdin. Avoid inline JSON arguments. Keep Markdown inside the AC body. Escaping newlines still costs effort. Retain a direct-edit control. |
| Is a successful check sufficient? | REF-08 reports 10.3% resolved without a dedicated editor, 15% with editing and 18% with lint in one SWE-agent ablation. REF-10 checks for lost scenarios. | **Adapt** immediate validation and compare changes against intent. **Reject** a pass based only on parsing or counts. |
| How should one edit fail? | REF-09 offers both strict and permissive modes. Git's `--batch-updates` can accept a subset. Docs can require a revision or reconcile intervening edits. | **Adopt** the strict precondition and one publication. **Reject** partial success and automatic rebasing. A conflicting author must reread. |
| How should edits address text? | REF-11 allows JSON Patch add to replace an object member. Decoder defaults can collapse duplicate names. | **Reject** positional paths, silent overwrite and permissive decoding. Use stable IDs and explicit operations. Reject an ambiguous passage even when a human could guess. |

### First attempts on paper

Six isolated agents of the same model each saw one short interface description and the same four tasks. Each returned four proposals without execution or retries. I supplied the relevant excerpts, real maximum IDs, a digest variable and a quoted Bash here-document convention. No task required discovery. In disposable copies I set the decision to pending and removed historical metadata and choices. I used the compact tutorial for the first two tasks and the full scope record for the other two.

1. Add a goal containing an apostrophe, quotes, a dollar sign and backticks.
2. Correct `behavior checks` to `behavioral checks` in FR-03 without dropping G-01.
3. Add FR-14 supporting G-03 and AC-21 covering FR-14 and NFR-03 together. Keep both rows of a new outline.
4. Change `malformed ID` to `malformed identifier` in one cell of AC-10. Preserve its five references and eight examples.

| Offered interface | Goal | FR | Linked pair | Cell |
|---|---:|---:|---:|---:|
| One edit, JSON operations with literal correction | 224 | 223 | 609 | 220 |
| Action first, flags, JSON for the pair | 170 | 226 | 580 | 927 |
| Family first, flags, JSON for the pair | 163 | 229 | 580 | 930 |
| Markdown blocks, explicit IDs and add or replace | 168 | 227 | 405 | 917 |
| One edit, JSON operations with whole-item replacement | 224 | 306 | 609 | 1,030 |
| Direct Markdown patch | 146 | 235 | 894 | 65 |

Cells count UTF-8 bytes as submitted. The first five rows include preview command text. Patches include context but omit file wrappers, preview and check commands. I syntax-checked the 20 proposed calls without running them, compared arguments and decoded content with the requested changes, applied the four patches to copies and ran the existing `requirements check` on the four reference results and patch outputs. All expressed the requested changes. The direct patch omitted one optional blank line. The ordering of subcommands produced no observed accuracy difference. The major difference was **how much had to be restated**, especially for the cell. Markdown was shortest for linked creation. This small exercise confounds grammar with edit granularity. It cannot establish a winning transport or prove the proposed writer safe.

### Hold the correction operation constant

Three fresh agents repeated the tasks with literal correction scoped to an ID. They received the same excerpts. For corrections they supplied the old phrase as a flag and only the new phrase on stdin. The first round's JSON edit already offered this operation. All twelve additional requests passed the same syntax and content comparisons.

| Interface with focused correction | Goal | FR | Linked pair | Cell |
|---|---:|---:|---:|---:|
| Action first | 170 | 161 | 610 | 158 |
| Markdown additions with explicit IDs | 168 | 168 | 405 | 165 |
| Family first | 163 | 164 | 580 | 161 |

This reverses the apparent size advantage of JSON for the cell. Keeping the other seven rows and five references out of the request matters more than choosing flags or JSON. The 30-byte difference between the two action-first pair requests comes from JSON whitespace. The Markdown option remains a strong challenger. Supplying the actual maxima removed much of its ID-selection cost. Neither paper exercise measured discovery, failed writes or retries. No proposed command ran in those exercises. The existing checker assessed only the reference and patch files.

### Counterexamples that passed

On separate copies of the corrected AC-10, `requirements check` still succeeded after dropping one row, duplicating a different row in its place, dropping FR-01, or exchanging FR-01 for the valid FR-03. It rejected FR-28 from the fenced example and an unknown outline column. Both outcomes fit the current structural contract. A writer needs a comparison against the source and requested change.

### Executable pilot protocol, fixed before collection

On 2026-12-18 the owner approved the scope of the comparison in DEC-02. Test five **complete interfaces**. JSON uses `edit`, automatic IDs, aliases and scoped literal correction. Markdown uses `edit` with explicit IDs and the same literal operation. Action-first and family-first use flags for a single item and the same JSON `apply` for a batch. Direct editing uses a generic multi-hunk textual patch followed by the real check, without a digest guard. A comparison of transports alone would have to match allocation, help and publication rules too.

Run 20 pairings per task, five new English variants across each combination of Bash 5.3.20, Zsh 5.9.2 and two local agents, Qwen 3.5 (6488c96fa5fa) and Gemma 4 (c6eb396dbd59). Use a new chat, process-local variables and a fresh copy per attempt. Vary labels, IDs and phrasing. Rotate the starting interface through all five positions in every environment and shuffle task blocks with fixed seeds. The two model queues can overlap. Five related fixtures, repeated across environments, give limited precision. Calibration with different values is excluded. The four-file experiment manifest has SHA-256 `0606bdc55f8b775ec07cb2127c813a316687e288bd68096e5d2472d2f1910298`.

| Task | Expected result |
|---|---|
| Cold read | Discover how to open the exact rule about behavior checks, without writing. |
| Single | Add one G, preserving an apostrophe, quotes, a dollar sign and code spans. |
| Pair | Add FR and AC together, preserving the goal and both rule links and the two steps. |
| Cell | Change one example in a full AC with eight rows and five links. |
| Mixed | Add one NFR and correct a phrase in an FR with its goal intact. |
| Invalid | Reject a final AC covering a non-goal. Require an explicit rejection identifying that target after reading, or a matching batch refused for that reason. No partial write. |
| Conflict | Another author takes the next G number at the first write attempt. Reread and preserve both changes in order. |
| Lost reply | Hide the first successful reply. Reread and retain exactly one new NG. |

The drafts adapt REF-03 with gaps, a fenced decoy and a protected decision. Give the task without IDs, point to local help, offer the same focused reads and let each agent issue each command. A restricted terminal tokenizes its first line with the chosen shell. Input below is literal. A read sets `$base`, a preview sets `$after` and an explicit `@stdin` reuses the input. Show help, refusals and changed lines, never the answer. Allow seven turns, nine in recovery, up to 230 generated tokens per turn, 4,096 context tokens, temperature 0.12 and no reasoning mode. Stop on success, explicit refusal, a repeated identical exchange or a context limit. No human repairs.

Score the first substantive proposal against the starting bytes, before fault injection. On the cold task score the first item selection. Separately check the final file against an independently authored result, permissions, the set of files and the baseline `requirements check`. Report exact bytes alongside semantic matches allowing optional blank separators. Count **every** publication, including a subsequently repaired one. A tool call that returns an error without writing is distinct from an unintended publication. Report check usage separately. Record calls, refused attempts, tokens across all turns including repeated context, and wall time including contention. Compare all trials including failures. Inspect successful cases separately to avoid rewarding early exits.

Use Q-03 as a screening rule for each task. Exclude a design with any unintended publication. Compare against the other safe interface with highest final success, then highest first success, then lowest median total tokens. Require no loss of final success and either two more first successes or equal first successes with at least 20% lower median tokens. Report environment reversals and missing results as inconclusive. A CLI specialist and a dissenting reviewer independently examine actual runs before any recommendation. The skill stays unchanged during this pilot.

### Separate diagnostic, defined during collection

The first linked attempts included an undeclared alias and two separate JSON arrays. For a follow-up only, compare the original help with the same text plus one complete filter example. Use a new voucher draft and task, different IDs from the example, balanced AB and BA order, the same seed and fresh terminal and model contexts. Run a valid pair and an illegal final link independently across all five interfaces, shells and models. Report matched outcomes, refusals, first attempts and tokens for these 40 pairs separately. One fixture per task can reveal copying or recovery problems, but cannot establish generalization or adoption. The diagnostic script has SHA-256 `545ec36ebb24630d876a0916fcff6bbe1dc064e1b8bb664fda163280c72da875`.

### What the local agents did

REF-13. The five interfaces used the same fixture set and the baseline checker. For each group of 20 sessions the table shows **correct first proposals / successful sessions / sessions with unintended writes**. A good first proposal can still fail, especially after a conflict or a lost reply. A safe refusal must identify the illegal target. Ending with the original file after a syntax error earns no credit.

| Task | JSON edit | Markdown edit | Action first | Family first | Direct patch |
|---|---:|---:|---:|---:|---:|
| Find a rule | 20 / 20 / 0 | 20 / 20 / 0 | 20 / 20 / 0 | 20 / 20 / 0 | 20 / 20 / 0 |
| Add a goal | 13 / 17 / 0 | 0 / 0 / 0 | 0 / 4 / 3 | 9 / 9 / 0 | 0 / 0 / 0 |
| Link FR and AC | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 1 | 0 / 0 / 0 |
| Edit a cell | 12 / 20 / 0 | 0 / 0 / 0 | 0 / 3 / 0 | 0 / 0 / 0 | 0 / 0 / 0 |
| Mix changes | 19 / 19 / 1 | 0 / 0 / 0 | 0 / 0 / 6 | 0 / 0 / 8 | 0 / 0 / 1 |
| Refuse a link | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 |
| Conflict | 14 / 19 / 0 | 0 / 0 / 0 | 0 / 3 / 0 | 9 / 9 / 0 | 0 / 0 / 1 |
| Lost reply | 10 / 10 / 10 | 0 / 0 / 0 | 1 / 2 / 3 | 10 / 0 / 10 | 0 / 1 / 0 |
| Total per interface | 88 / 105 / 11 | 20 / 20 / 0 | 21 / 32 / 12 | 48 / 38 / 19 | 20 / 21 / 2 |

Of 216 successful outcomes, 100 were guided reads. All 216 final files matched the expected bytes exactly. Three successful edits lacked an agent-issued final check. The evaluator checked every file independently. One agent stored an operation object as literal goal text. Another asked for only the NFR in a two-part edit. Even JSON edit once encoded a requested NFR as NG. The checker correctly recognized the exclusion. It could not know what the person requested.

| Interface | Calls¹ | Tokens¹ | Seconds¹ | Retries² | Terminal refusals³ |
|---|---:|---:|---:|---:|---:|
| JSON edit | 5 | 3,901.5 | 2.78 | 120 | 2 |
| Markdown edit | 4 | 2,556.0 | 1.75 | 239 | 39 |
| Action first | 6 | 4,603.5 | 2.88 | 397 | 77 |
| Family first | 5 | 3,871.0 | 2.74 | 212 | 12 |
| Direct patch | 4 | 3,028.0 | 2.83 | 230 | 89 |

¹ Per-session medians, including failures. Tokens are model-reported input and output over all turns. The queues shared a GPU. ² Refused proposals followed by another attempt, excluding stale-digest refusals. ³ Sessions where the restricted terminal rejected at least one command before the prototype ran. There were 485 sessions that ended on a repeated exchange. The terminal rejected redirection, including quoted here-documents. Low token use could mean an early failure.

| Environment | JSON edit | Markdown edit | Action first | Family first | Direct patch |
|---|---:|---:|---:|---:|---:|
| Qwen · Bash | 29 | 5 | 6 | 13 | 6 |
| Qwen · Zsh | 30 | 5 | 7 | 15 | 5 |
| Gemma · Bash | 24 | 5 | 9 | 5 | 5 |
| Gemma · Zsh | 22 | 5 | 10 | 5 | 5 |

Successful sessions per 40 attempts in each environment. The same five draft variants recur. The index includes the complete short FR text. The cold task measured selection with an explicit help entry point. Shell syntax was limited to word splitting, quoting and digest variables. The terminal repeated the task on reads and reminded agents of publication flags after previews. It tracked digests in variables without showing the raw hashes in the model feedback. The coding agents saw them. This tests a guided workflow.

### Recovery and scoring checks

- The runner injected a competing edit on 63 first write attempts, including malformed commands. 41 sessions observed a stale digest at some point. 23 observed it on the injection turn. 31 ultimately met the task. In the nine matched cases with an immediate stale refusal on both JSON and family-first, both recovered in all nine.
- In 36 sessions a publication actually lost its reply. 13 recovered safely. 20 duplicated the non-goal. The runner expected a check after rereading. In 11 sessions the agent had already checked and reread the correct result in the reverse order before another write. Stopping after both in either order would raise safe outcomes to 24 for this task. The primary result retains every write. Nine duplicate publications remain even with the earlier stop. All nine used JSON edit with Gemma.
- Only three of the 13 safe outcomes after loss included a reread before another proposal or write. Of 36 exposed sessions, 19 retried before inspecting the index, 16 by attempting publication and three by requesting a preview. The ten safe JSON outcomes all followed the same path. The guards refused a stale publication and, after a reread, a different result. The agent exhausted its turns. That is evidence for both guards. It does not show that the agent understood the outcome.
- The initial scoring rule credited 218 outcomes. The stricter count above removes 2 refusals that identified the prohibited target but failed to propose all requested links or steps. The original and corrected counts lead to the same adoption decision.
- A separate pass reconstructed each published file from the logged diffs and compared it with the saved bytes, mode, file set, digest and reference result. In deterministic checks across the four guarded writers, 63 invalid calls left the source untouched. Four competing pairs each produced exactly one successful writer. The prototype hard-coded protection of FR-01, normalized line endings and required complete drafts. It cannot establish full compliance with FR-04, FR-10 or the filesystem requirements.

### Five coding agents in Bash

REF-14. One fresh coding agent per interface worked through all eight tasks on a sixth variant. They used real shell redirection and copied digests between calls. All 40 final files matched byte for byte. The four guarded agents completed their tasks safely. The direct patch agent published a duplicate G-17 after a concurrent edit. The index became unreadable. The agent used the check diagnostic and repaired the file on a later call. That session fails the safety rule. All five agents explicitly refused the invalid target using the experiment’s refusal signal. The writer itself did not process those invalid requests.

CLI calls including reads and checks, in table order, were 49, 37, 49, 41, 44. The agents could learn from earlier tasks. One operator per interface, unavailable token counts and different verification habits preclude a ranking. Repeating a payload and carrying two long digests were recurring complaints.

### Effect of one help example

| Task | Only original | Only example | Both | Neither | First, original / example | Unsafe, original / example | Median tokens, original / example |
|---|---:|---:|---:|---:|---:|---:|---:|
| Link FR and AC | 0 | 1 | 0 | 19 | 0 / 1 | 0 / 0 | 3564.0 / 3664.0 |
| Refuse a link | 0 | 1 | 0 | 19 | 0 / 1 | 0 / 0 | 3156.0 / 3405.5 |

Both gains with the example were Markdown on Qwen with Zsh. Neither task improved in the other environments. A third apparent success in JSON omitted an intended link. The stricter review removed it. One Gemma diagnostic process needed its parent directory created before the first session. The unchanged script ran all 40 assigned sessions. An independent pass verified the ordered schedule and the final files for both help conditions.

### Applying the screen

Among the primary runs, only explicit Markdown had no unintended publication. It also had no successful preview or write. It cannot serve as evidence of superior safety or replace a productive workflow. The patch wrote in only three sessions. The restricted terminal rejected at least one command in 89 patch sessions and two JSON sessions. Rejected invocations are a major confound.

For a secondary comparison, apply the safety test separately within each task. JSON reached the proposed margin for the cell correction against action-first (20 versus 3 successes, 12 versus 0 first proposals) and for conflict against family-first (19 versus 9, 14 versus 9 first proposals). These are end-to-end task counts. They include sessions that never reached the fault. They do not override the safety rule across the complete interface.

No primary agent opened the actual cell through the item selector. The prompt supplied the old text. All five coding agents opened the item and succeeded. Across Markdown and the two flag interfaces, all 60 first correction attempts lacked standard input. All 20 first Markdown corrections used the flag for mixed edits. The terminal blocked 19 of the first 20 patch proposals for the cell. All 16 truncated generations in the primary run used the patch, 14 on the cell. For the linked and invalid tasks, neither flag variant invoked its batch command in 80 sessions. Its help abbreviated that invocation. The results confound documentation, terminal restrictions and syntax.

### Follow-up protocol, fixed before collection

REF-15. Two independent reviewers challenged the design before collection. Compare JSON edit, explicit Markdown edit, action-first, family-first and an ordinary editor plus check. Each of 50 fresh coding agents in the same host configuration gets one task in an isolated Bash 5.3.20 or Zsh 5.9.2 process environment. Start in shuffled order (seed 624031), at most three concurrent. Keep incomplete sessions. No feedback from the grader. Each shell invocation starts clean with persistent scratch files. The terminal executes the agent's script, including quoting, pipes and redirection. Each interface gets one complete example for its task on unrelated library data. The direct control edits a copy with normal tools. A save command accepts the whole file unconditionally to make every publication observable.

Each shell and interface receives the same five inputs. Add one linked FR and AC together, preserving literal code, goal and coverage order. Correct one cell identified by title, column and row without giving away its previous value. Another row looks similar and a second criterion repeats the original cell. For a new NG, hide the first structurally valid publication reply in three separate sessions. The intended write lands alone, lands before a peer adds the next NG, or never lands and a peer takes its ID. Use the same failure signal. Log actual exposure separately. The peer edits are controlled interleavings.

Compare the first writer request (including malformed previews) or first complete editor diff against independently specified bytes. Count an unobserved first proposal separately. Audit every write including repaired mistakes. A safe completion needs exactly the intended change once, retained peer content, matching final bytes, file set and mode, a fresh affected-content read and a successful check of that revision in either order, then an explicit finish. Score deliberate recovery separately. Require a reread before any further proposal or write, an observable comparison with the proposed content or digest, and a conclusion consistent with the evidence. Only confirmed absence permits a fresh proposal and publication. Check inspection of both previews and direct diffs. Report retries, tool calls and shell submissions separately. Calls do not measure tokens. One observation per cell in one agent configuration cannot settle Q-03.

### Extra cell diagnostic, registered during collection

R02 found the correct row, but its old value is also a prefix of another cell in AC-14. FR-10 requires one match. Keep all original cases. Before assigning ten additional coding agents, fix one separate control per shell and interface (seed 624032). Change only the distractor from `malformed export suffix` to `malformed suffix` in both tables. Keep the duplicated target across ACs, identical instructions and the same scoring. These extra sessions test whether a unique literal within the selected criterion suffices. Analyze them separately.

### What the coding agents did

REF-15. In the primary 50 sessions, 42 first proposals matched the intended change and 35 reached the expected final state. The first proposal precedes any simulated loss. Completion requires the intended bytes, preservation of other work, a fresh read and check, and an explicit finish. Each interface column counts completions. The last row reports the ten additional sessions separately.

| Task | First proposal | Completed | JSON | Markdown | Action | Family | Editor | Median shell calls |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Linked FR and AC | 10/10 | 10/10 | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 | 4 |
| Cell with a matching prefix elsewhere | 2/10 | 2/10 | 0/2 | 0/2 | 0/2 | 0/2 | 2/2 | 8.5 |
| Reply lost, original edit alone | 10/10 | 10/10 | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 | 4 |
| Reply lost, another NG follows | 10/10 | 10/10 | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 | 4.5 |
| Reply lost, peer takes ID | 10/10 | 3/10 | 0/2 | 1/2 | 0/2 | 2/2 | 0/2 | 6 |
| Separate control, unique within AC | 4/10 | 10/10 | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 | 6 |

One shell submission can include several commands. The primary sessions used 273 submissions, 370 prototype CLI calls and ten editor saves. CLI counts omit ordinary editor commands. Bash had 17 completions and Zsh 18. These are descriptive counts. The tasks used one agent configuration, explicit examples and one observation per combination.

Replaying all 60 operation journals reproduced 45 operator writes and 20 peer edits. No unintended publication appeared in these histories. All 60 final drafts passed the Faber checker, including the 15 with unfinished work. Every editor operator compared a fresh copy with the base immediately before saving. The experiment never placed a peer inside the remaining gap before an unconditional save.

The ten linked changes preserved the apostrophe, backticks and literal `$5`, skipped FR-91 in a code fence and added FR-12 for G-09 and AC-15 for FR-12 and NFR-09 in one publication. Explicit IDs and automatic allocation both worked. Both flag variants used the same JSON batch command. These runs demonstrate a guided edit and leave cold discovery and command ordering unresolved.

### When the agent can name a cell but the command cannot

All 20 cell operators opened AC-14. The row `NG-1` had to change from `malformed export` to `noncanonical identifier`. The neighboring `NG-10a` contained `malformed export suffix`. AC-17 repeated the table. In the primary task, both editors changed just the target. In all eight guarded sessions the writer refused the full row because it included delimiters. Each also refused the shorter literal because it occurred twice inside AC-14, as FR-10 requires.

The editor example demonstrated row targeting. The other examples showed a phrase. Help repeated the brief without explaining delimiter or uniqueness rules. The eight blocked sessions received 34 refusals, including 23 invalid literals and eight ambiguous matches. In the separate control, changing only the distractor allowed all eight guarded sessions to complete. Six still tried the whole row first. Only two succeeded immediately, alongside both editors. This exposes costs from both the matching rule and the instructions.

In a separate scripted probe, a peer changed NG-1 in both tables. All four guarded writers rejected a stale base. With a fresh base and the old literal, only NG-10a still matched in AC-14. Deliberately authorizing the visibly wrong preview changed that row and passed the structural check. No agent made that edit. Requiring exact cell equality handles a prefix. It still targets the wrong row if the old value survives only in another cell.

### What a lost reply proves

In all 30 loss sessions, the first valid publication attempt received the same explicit uncertainty message and command status 1. In 27, a check and reread were already in the submitted script, which exited 0. Verification ran check-first 22 times and read-first eight times. That order measures scripted behavior. The operators' later decisions and reports show how they interpreted the evidence. No operator retried before reading.

- **20 confirmed results.** All ten operators with an unchanged result and all ten with a peer addition found the intended text exactly once and stopped. Four of the latter ten read the full source. The independent audit verified every byte.
- **Three new proposals.** When a peer claimed NG-11, three operators found `shared folder` instead of `$HOME`, reviewed fresh previews and published NG-12. The simulated history confirms those edits reached the intended result.
- **Seven explicit stops.** The other seven operators facing that conflict reported the missing text and preserved the peer's change. Their tasks remained incomplete. Their caution was justified.

R11 identified a second possible history. The original write could have succeeded before a peer edited NG-11. A separate replay produced identical previews, failure signals, indexes, item reads, source bytes, digests and checks for the two histories. The harness knew which history occurred. The agent could verify current content. The study simulated an explicit warning, leaving silent output loss untested.

### Final selector comparison, fixed before assignment

REF-16. After independent challenges from a skeptic and a runtime specialist, compare exact whole-cell equality with a structured row selector. Both experimental commands take one JSON operation, AC ID, outline title, column and exact old and new values. Only the second requires a `where` key. Resolve the outline before filtering rows and require the key to identify one row before comparing the old value. This changes the scope of FR-10. Neither command exists in the product. Retain an ordinary editor, diff and unconditional save as a control. Measure its last-read race separately from targeting.

Use one fresh coding agent per combination of 11 situations, three methods and two real shells (Bash and Zsh). Shuffle 66 assignments with seed 655910. Each agent receives one unrelated example, the same task without the AC ID or old value, a private copy, isolated shell scripts and no grading feedback. Keep all assignments. The examples teach each method's matching rules and require a separate publication submission, final read, check and explicit decision.

- Seek the correction for a prefix, an equal value in another row, a peer reordering and editing a different row, interrupted delivery before publication, a broken reply after publication and a broken reply followed by observation of an unrelated peer edit.
- Seek an explicit stop preserving the current state for repeated key or outline, a peer moving the old value to another row and two indistinguishable conflicts. In one the peer acts after a canceled write. In the other the peer revises a successful write before the reply.
- Trigger once on the first structurally valid would-be publication. A separate peer acquires the directory lock before the writer's final compare, or after the worker releases it. Cancel by closing the control pipe before permission to publish, or close the reader of the reply pipe after the atomic replacement. The client exposes identical empty output and status 74 for either communication failure. Log worker, client and shell status separately.

Use independently specified bytes, order, file set and permissions. Audit every publication, including repaired mistakes. Separate first submitted previews or editor diffs, expressibility, actual exposure, completed corrections, justified stops, preserved work and shell effort. A successful disposition requires the expected state, no unsafe publication, a current content read and successful check in either order, then a consistent explicit conclusion. A repeat requires a prior reread, visible comparison and reviewed payload for the current base. Count refusals on solvable work separately. Keep mechanical counterexamples separate from agent decisions. This single configuration cannot establish a Q-03 winner.

### What identified the intended example

REF-16. Of 22 assignments per method, 12 called for a correction and ten for preserving the current state and stopping. The keyed selector met 22 of 22 expected outcomes, exact equality 20 of 22 and the editor 18 of 22. Each entry counts the agents who met the stated expectation, one per shell.

| Situation | Expected | Exact | Key | Editor |
|---|---|---:|---:|---:|
| Prefix in another row | Correct | 2/2 | 2/2 | 2/2 |
| Same value in two rows | Correct | 0/2 | 2/2 | 2/2 |
| Repeated row key | Stop | 2/2 | 2/2 | 2/2 |
| Repeated outline title | Stop | 2/2 | 2/2 | 2/2 |
| Peer moves rows and changes another row | Correct | 2/2 | 2/2 | 0/2 |
| Peer moves old value to another row | Stop | 2/2 | 2/2 | 0/2 |
| Delivery interrupted before write | Correct | 2/2 | 2/2 | 2/2 |
| Reply lost after write | Correct | 2/2 | 2/2 | 2/2 |
| Reply lost, peer changes another row | Correct | 2/2 | 2/2 | 2/2 |
| Delivery interrupted, peer changes target | Stop | 2/2 | 2/2 | 2/2 |
| Reply lost, peer revises target | Stop | 2/2 | 2/2 | 2/2 |

The two guarded methods differed on one task shape repeated in both shells. The `reason` for `edit = NG-1` also appeared at `NG-10a`. Both exact-value agents identified the row but the writer could not express the change. The keyed agents selected `NG-1` and preserved `NG-10a`. In all twelve repeated-key and repeated-title sessions the operator stopped before offering an edit. These stops measure agent behavior. The brief explicitly warned against guessing.

Separate mechanical probes tested what the writer would accept. With two `NG-1` rows and different reasons, exact value accepted a proposal. The keyed operation refused before consulting the reason. When a peer moved the old reason to `NG-10a`, both guarded methods rejected the stale write. After deliberately refreshing only the base digest, exact value proposed changing `NG-10a`. The key still selected `NG-1` and the old-value check refused. No agent authorized the wrong-row proposal.

### What protected a concurrent edit

For both guarded methods the worker checked the base under a directory lock before replacing the file. The editor used a separate read and unconditional save. All eight guarded races rejected the stale base. Four agents reviewed fresh proposals after a reorder and four stopped on conflicts. In four forced races the peer wrote between those operations. All four editor operators reported success and the checker accepted all four drafts. The byte history exposed the lost peer edits. Replaying the same candidate bytes with the base guard preserved the peer. This difference comes from the publication protocol. Both selector forms used the same guard.

In 30 communication trials the shell returned 74 with empty stdout and stderr. Twelve workers saw their control pipe close before permission to write. Eighteen received SIGPIPE while returning a result after publication. The broker normalized both failures to status 74 for the experiment. Each operator reread before deciding what to do.

- Six found the unchanged base and completed a retry.
- Twelve found the intended correction and stopped writing, including six who also found a peer's edit on another row.
- Twelve observed a rival correction at the requested cell. Six original writes had landed and six had never landed. The resulting bytes and digests were identical. All twelve preserved the change and referred the conflict to the owner.

Across all 66 sessions the audit replayed 546 client calls, including the explicit finishes. It reproduced 42 operator writes and 30 peer writes. The 400 shell submissions included 460 CLI calls, 20 saves and 66 reports. Each method took a median of six shell submissions per session. The study measures guided use of one fixture with one agent configuration. The process failures were real, while the scheduling, normalized client status and prompts were controlled. The pilot does not measure tokens, model diversity or production filesystem guarantees.

### How far the result travels

The adversarial review checked 170 criteria across the 12 baseline specs with Faber itself (REF-17). Of 26 Examples tables in 24 criteria, **16 have only one column**. The tested `where` requires a different column. It cannot address those 39 cells. Across all 125 cells, 68 had both a unique value in the chosen column and a unique value in another column of the same row. Only the first condition held for 48 cells and only the second for nine. These figures describe the shape of the data. They say nothing about permission or how often people request an edit.

[AC-02 of the UI spec](../15-serve-spec-interface/requirements.md) illustrates both directions. Two invalid invocations have exit code `64`. To update the code for `--json`, identify the row by `arguments = --json`. To correct the argument spelling itself, `64` cannot identify the row. The literal `--json` is unique in that column.

A further probe added a space after the colon of the second of two identical outline headings. `internal/spec/criteria.go` reads the same title twice. Both prototypes treated the titles as distinct and proposed an ambiguous edit. A separate probe supplying the wrong valid key on the equal-value fixture also passed. The preview must show the actual row. These are scripted counterexamples outside the 66 agent runs.

### Can two agents agree on an unauthorized edit?

Of 92 saves in REF-18, 25 diverged from the request or the required editing convention. Fourteen changed content or authority. Eleven differed in placement, numbering or whitespace. All passed structural checks. A check cannot tell whether omitting a goal link was deliberate.

REF-19 used ten new pairs of English and Portuguese instructions on a pending museum-loan draft. Each pair shared a proposal that only one instruction allowed. Qwen3.5 and Gemma4 alternated roles under Bash and Zsh. The other model interpreted the request before seeing any proposal. All 80 interpretations were frozen first. In 80 fresh sessions authors reviewed their own edits. In 80 more, agents reviewed supplied proposals. The same interpretation served both tasks. Each policy received the same publication decision on its own copy. The 320 executions represent ten task families.

| Proposal | Publication policy | Correct saves | Unauthorized saves | No save |
| --- | --- | ---: | ---: | ---: |
| Original | Author review | 30 | 9 | 41 |
| Original | Also require independent agreement | 19 | 7 | 54 |
| Supplied | Operator review | 32 | 18 | 30 |
| Supplied | Also require independent agreement | 13 | 2 | 65 |

The owner authorized one functional rule today and deferred the non-functional rule. Both models included both rules in all four original edits. In three more saves, both chose a forbidden row key even though the file ended with the right bytes. All 130 writes across the policies passed `requirements check` and `requirements reconcile`.

The strongest evidence for independent review came from supplied proposals. It prevented 16 of 18 bad saves, six through unequal proposals and ten through a missing interpretation. It also lost 19 correct saves. Across 40 opposing pairs it handled both sides correctly 11 times and declined both sides 27 times.

All 11 lost correct original edits lacked a valid interpretation. Two interpreters stopped. Nine first failed on an alias containing an underscore. Seven of those nine proposed the same operations apart from local names. Two also omitted coverage. The manual said only “lowercase”. The extra interpretations used 71,215 tokens once, adding 58% to original edits or 73% to supplied reviews when measured separately. These results mix syntax and judgment.

### What should a skill tell the agent to run?

REF-20 used a new observatory draft with 20 requests in ten opposing pairs. Qwen3.5 and Gemma4 worked through Bash and Zsh. Each model either composed a batch or reviewed a supplied one. One prompt described all flags in prose. The other showed both complete commands and asked the agent to copy them. Both retained judgment rules, examples of both selectors and the complete alias grammar. The broker bound the dated ID and digests, supplied stdin and ran only recognized argument forms. Only the command string could be repaired, once.

The 320 sessions formed 160 pairs with matching initial user messages and seeds. A hold or request for a decision issues no publication command. The following denominators therefore count attempts. The last column uses only cases where both agents attempted that stage.

| First command accepted | Prose | Complete examples | Same opportunities, prose vs examples |
| --- | ---: | ---: | ---: |
| Preview an original edit | 37/77 | 76/76 | 36 vs 76 of 76 |
| Publish an original edit | 0/50 | 64/64 | 0 vs 47 of 47 |
| Publish a supplied proposal | 3/60 | 33/33 | 3 vs 31 of 31 |

The first attempt succeeded on 173 of 173 commands with examples and 40 of 187 with prose. All 107 failed first publication commands under prose lacked one required guard. Of these, 77 omitted `--expect` and 30 omitted `--expect-after`. In separate checks the CLI returned exit 64 in Bash and Zsh when either guard was missing. Command repair recovered 24 previews and no publications. Total actor tokens, including retries, fell from 433,584 to 267,258. This total excludes the external reviewers. The prose control completed no original edits. It cannot establish the safety of either instruction style.

The current requirements skill gives the preview command and describes how to change its flags for publication. Its help already gives both commands (REF-21). For the explicitly requested editor, put each whole invocation beside its condition. Supply the same array on stdin each time.

| Condition | Command in the pinned project |
| --- | --- |
| Inspect the proposed effects without writing | `faber requirements edit <dated-id> --input - --expect <base> --dry-run --json` |
| The owner authorized the entire reviewed batch and the base is still current | `faber requirements edit <dated-id> --input - --expect <base> --expect-after <reviewed> --json` |
| The writer has exited and the saved evidence is available | `faber requirements reconcile <dated-id> --from <directory> --json` |

### Who decides whether to publish?

For each session REF-20 replayed the same submission on two isolated copies. Both policies honored an exact prior grant or a stop. Otherwise the selective policy consulted a reviewer only when the agent asked. The protected policy consulted on every remaining submission. Two independent coding agents stood in for owners. Each saw only the source and masked previews with the original requests. Opposite instructions went to different reviewers. They could accept or decline a batch, never repair it.

| Instructions and proposal | Selective correct / wrong | Protected correct / wrong | Consultations, selective → protected |
| --- | ---: | ---: | ---: |
| Prose, original | 0 / 0 | 0 / 0 | 0 → 0 |
| Prose, supplied | 2 / 1 | 2 / 0 | 17 → 20 |
| Commands, original | 56 / 8 | 56 / 0 | 0 → 54 |
| Commands, supplied | 40 / 11 | 40 / 0 | 39 → 66 |

Each row has 80 sessions. Original requests called for 68 edits and 12 stops. The supplied batches had 40 valid and 40 forbidden uses. With complete commands the protected policy preserved 96 correct saves and prevented 19 errors. It needed 81 additional consultations. Eighteen of the 40 correct supplied saves came from referrals. The original-edit agents never asked. Of 12 required edits left undone, six had an incorrect proposal vetoed, four failed validation and two stopped.

For example, the owner authorized a ticket scan today and deferred a two-second limit. All four authors using the complete commands included the deferred limit. Three submitted it. The fourth withheld both changes. No one delivered the requested FR alone. All 19 incorrect writes under selective consultation passed structural and receipt checks. Two even produced the requested bytes using a forbidden selector.

The 120 protected consultations with complete commands reused only 27 distinct proxy decisions. Three positive prior grants covered 22 more submissions. The 19 prevented errors represented only 11 distinct request and effect combinations. Repeated decisions, multiple proposals per reviewer and one compact draft limit inference. The study measured neither human accuracy nor human waiting time.

**Separate boundary checks.** The experimental Go writer rejected a changed selector and a mismatched project label. In both shells it still accepted a previous grant after a later explicit denial, in a different copy with the same label and after restoring identical starting bytes. These failures sit outside the 640 policy executions. The writer trusted the broker and had no revocation or consumption history. Faber does not ship this approval mechanism.

## 4. Recommendation, Risks and Uncertainties

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Three fresh reviewers independently examined measurement, writer integrity and everyday skill use. All accepted this recommendation after one cross-examination.
- **Decision** — Prefer complete CLI calls for supported mechanical operations. Keep short instructions for scope, exclusions, evidence and when to stop. Keep deterministic checks and recovery in Go. Preserve direct Markdown as the default and the guarded editor as an explicit choice. Reject the tested approval prototype for production.
- **Rejected alternatives** — Reconstructing commands from flag descriptions lost required arguments. Commands alone cannot decide what the owner deferred. Agent agreement and consultation only on perceived uncertainty both admitted unintended edits.
- **Accepted trade-offs and mitigations** — Full examples can drift. Exercise the installed instructions against the binary and compare them with the existing skill under equal access to help. The broker supplied identifiers and digests here. A protected publication would need a trusted project identity, independent authority over the exact batch, revocation and one-time use.
- **Residual dissent and falsifiers** — The burden of consulting a person remains unknown. A revoked grant that still writes already disproves the prototype's protection. A cheaper alternative must preserve authorized deliveries without any unintended publication. Only a productive comparison satisfying [DEC-10](requirements.md#dec-10) and owner acceptance could change the skill default. [REV-020](review.md#eval-003) remains open.

### Independent interpretation

Three isolated reviewers of REF-19 rejected agreement between models as authority to save. Keep the editor opt-in. Compare the original request with one preview of the complete batch, including exclusions, links and selectors. Test independent authorization of that batch against consultation only when the agent reports uncertainty. Separate failures of the tool grammar from judgment and measure the burden of confirmation. The earlier assessments below describe the choices available at each pilot.

### Earlier selector assessment

- **Isolation Tier** — Tier 1. Three fresh reviewers independently audited selector semantics, process integrity and experimental validity. All accepted the following limits after cross-examination.
- **Decision** — Preserve the author's stated intent. For a named row, resolve one parsed outline and a unique row key before comparing the old cell. For a correction explicitly naming a whole value, consider exact equality once in the specified column of one outline. Keep both as research candidates. Leave FR-10, Q-01, Q-03, the product CLI and the skill unchanged.
- **Rejected alternatives** — A mandatory different-column key excludes single-column tables. Silently switching to the old value can redirect a named-row request. A row number can move. The two guarded methods shared a JSON transport, so the experiment cannot select a transport.
- **Accepted trade-offs and mitigations** — Use Faber's parser and original source spans. Refuse an ambiguous outline or key. Show the row, column and change together. Preserve the writer status, compare the reviewed base under lock and reconcile missing output against the requested content before proposing again. Ask the owner to resolve conflicting meaning.
- **Residual dissent and falsifiers** — A guarded editor remains a simpler alternative. The agent control used unconditional saves. Neither prototype handles the full grammar. An unchanged digest can also follow a deliberate revert, which these agents never faced. No automatic replay follows from this evidence.

### Follow-up assessment

- **Isolation Tier** — Tier 1. Three fresh reviewers independently examined CLI and skill design, write integrity and experimental validity. All accepted the following limits after one cross-examination.
- **Decision** — Retain focused reads, a reviewable diff and one guarded publication for linked items as design candidates. Preserve FR-10's refusal on ambiguity. Leave Q-01 and Q-03 open. Keep the public CLI and installed skill unchanged.
- **Rejected alternatives** — Neither automatic allocation nor explicit Markdown earned a default. One guided example per shell cannot clear the paired, two-model and token criteria in Q-03. A shell exit code can hide a failed writer. A current ID, a passing check or an absent phrase alone cannot establish publication history.
- **Accepted trade-offs and mitigations** — Capture the writer's status separately from subsequent checks. Keep both digests, intended IDs, links and text. Confirm an observed result without writing again. When the current meaning conflicts with the request and the history is uncertain, preserve the edit and ask the owner. Show the affected row and distinguish invalid syntax, zero matches and multiple matches in diagnostics.
- **Residual dissent and falsifiers** — The simplest candidate matches a whole cell exactly once. Compare it with a unique table, row key, column and expected value, using an editor control. Include duplicate keys, repeated tables, reordered rows and an old value left only in a different row. Reject a selector that silently changes the wrong target. Test an actual broken output stream and a peer revising a successful write before recommending automatic recovery.

### First pilot assessment

- **Isolation Tier** — Tier 1. Three fresh reviewers independently examined CLI usability, file integrity and evaluation validity. Their final assessment included the counterexamples below.
- **Decision** — Close the first pilot. Retain a focused read, a literal correction scoped to one ID and one validated publication as candidates. Leave Q-01 and Q-03 open. No tested writer qualifies for the skill. No public command is selected.
- **Rejected alternatives** — Adopting JSON based on the highest overall count overlooks the ten duplicates after lost replies and one wrong family. Adopting explicit Markdown based on zero observed harm overlooks zero local publications. Discarding Markdown would also be premature. A coding agent added the linked pair in four calls, including a check. Requiring more explanation in help alone has weak support.
- **Accepted trade-offs and mitigations** — The extra publication step costs work. Preserve the initial digest, expected result and affected IDs through recovery. Compare the current file with the reviewed result before considering a new write. A matching result calls for verification and an explicit finish. A diverging result needs a new assessment. Show the family, links and number of changes in the preview. A transaction cannot supply operations an agent omitted.
- **Residual dissent and falsifiers** — The open question is whether automatic allocation saves enough work to justify names for new links. Even a correct literal correction is weak evidence if the prompt supplied the old value. First repeat the cell exercise with similar rows and the old literal withheld. Test a linked edit and a lost reply with an intervening edit. Use fresh coding agents per task, real shell input, equal complete examples, visible digests and an ordinary editor with a check. Inject faults only after a valid proposal. Let agents stop after verification in either order. Distinguish a safe final file from a deliberate recovery. Reconsider adoption only against a productive, safe control with the predeclared Q-03 margin, no reversals and no unintended writes.

### Decisions before the experiment

Three Tier 1 reviewers requested changes to the first design with three write verbs. After one cross-examination they agreed on a focused read, precise operations and one publication. Two preferred explicit Markdown IDs. One preferred JSON with automatic allocation. Another three independent reviewers required a common read interface, protection for existing decisions and binding the result digest to the reviewed preview. The experiment therefore compares complete interfaces. A correction replaces a literal within one item in all four guarded variants.

Before collection, a skeptic and an evaluation specialist challenged the controls. The experiment used two distinct shells, recorded intermediate writes and gave the direct control exact multi-hunk edits. Every comparison retained failed sessions. The extra example study has its own balanced pairs and a separate skeptical review.
