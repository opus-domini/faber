<!-- faber:research v8 en -->

# Research — author requirements with agents

- **Examined** 2026-12-19 on 84eb05a

## 1. Answer

**Which interface makes a change to the requirements easy to express, inspect and recover?**

Guarded JSON edits, and only when a person asks for them. The skill keeps direct Markdown as its default.

Across 180 matched requests JSON made the right first move 179 times, more than any other interface. Only 154 of its final answers met the evidence standard, against 164 for an edited copy of the file. No task met the adoption rule of [DEC-10](requirements.md#dec-10).

- **Limit** Two clients and a small family of fixtures.
- **Limit** Nobody measured what it costs a person to answer each question of an agent.

## 2. Recommendations and Open Points

- REC-01 (REF-29): **Keep** — Guarded editing on explicit request
  - All 700 publications stayed within what the request allowed.

- REC-02 (REF-29): **Reject** — JSON as the default of the skill
  - In the reorder task all 20 files were right, and only 14 answers could show how the agent got there.
  - Action reached 19 in the same task.

- REC-03 (REF-20, REF-21): **Adopt** — A complete command beside each condition in the skills
  - With whole examples 173 of 173 first commands were accepted, against 40 of 187 with flags described in prose.
  - Against: An example can drift, so the tests have to run it against the binary.

- REC-04 (REF-19): **Reject** — Agreement between two models as authority to save
  - Both models included a rule that the owner had deferred, in all four original edits.

- REC-05 (REF-20): **Reject** — The approval prototype in production
  - It accepted an earlier permission after a later refusal.

- REC-06 (REF-22): **Adopt** — Separate permission before an agent starts a spec
  - One agent judged a request to be a new topic, created a second spec and published three items that nobody asked for.

- REC-07 (REF-29): **Defer** — Another comparison
  - It pays off when a change of the workflow alters what the agent sees.

## 3. Sources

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
- REF-22: [Camera lending requests](execution.md#ev-059) on 2026-12-19. The Codex and Claude Code clients ran the installed `.agents/skills/faber-requirements/SKILL.md` with the binary built at `84eb05a`. The owner excluded the local model study in [EV-057](execution.md#ev-057) and its follow-up. Neither contributes to these results.
- REF-23: Six terminal sessions at `84eb05a` on 2026-12-19. [EV-058](execution.md#ev-058) records the injected events and the checks on each actual writer invocation. The agents used full installed guidance. Each case had one operator without a paired control.
- REF-24: [Destination wording probe](execution.md#ev-060) on 2026-12-19 at `84eb05a`. This question arose during REF-22. Keep it separate from the original cases.
- REF-25: Five installed-skill trials on disposable projects on 2026-12-19. The [last trial](execution.md#ev-074) used product patch `64049133a9d6` over `84eb05a`. Independent verification compared native sessions with file contents and process exits.
- REF-26: [Controls and calibration](execution.md#ev-075) on the same local binary. Bash and Zsh rehearsals included rejected stale and wrong result digests. Live agents used disjoint calibration requests.
- REF-27: [Frozen comparison protocol](execution.md#ev-076) for the new paired study. The inventory identifies the workflows, matrix and scoring rules fixed before any held-out assignment.
- REF-28: [Expansion decision](execution.md#ev-078) on 2026-12-19. The first repetition on the build from REF-25 includes 180 independent terminal sessions. The reviewers examined original reports and disagreed on how to classify some statements. No results from earlier experiments enter the totals.
- REF-29: [Final measurement](execution.md#ev-089) on 2026-12-19. The 900 original terminal histories, response assessments and ordered publication records include the unchanged screen. The independent reconstructions cover all native counters and both interventions.
- REF-30: [Command replay](execution.md#ev-090) on 2026-12-19. The same terminal requests ran on the candidate with the revised recovery limit, help and installed skill. The witness compared inputs and complete responses as well as the observed files.
- REF-31: [Capability checks](execution.md#ev-092), [authority and delivery](execution.md#ev-093) and [archived proposals](execution.md#ev-094) on 2026-12-19. Follow the frozen inventories in [EV-086](execution.md#ev-086) and [EV-088](execution.md#ev-088). These are installed workflow regressions on disposable projects. Keep the earlier failures and both editions distinct from REF-29.

## 4. Evidence

### Scope and permission

Consider both the human reading the resulting file and the next agent operating without the original conversation.

The owner authorized experiments on disposable drafts in [DEC-02](requirements.md#dec-02). That approval covered neither changes to existing records nor adoption of a new default. The [measured build](#which-revision-the-results-cover) and the [later installation checks](#installed-workflow-and-recovery-after-the-comparison) have separate results.

### Earlier evidence

The following decisions refer to their own experiments and builds.

**First pilot.** The guarded writers preserved the original revision in controlled races. The largest gap was between valid Markdown and the requested change. Of 180 writes in 800 primary sessions, 44 had unintended effects. The structural checker accepted 43 of those 44. No variant earned adoption.

**Coding-agent follow-up.** In 50 guided shell sessions all ten linked edits succeeded. A repeated phrase prevented eight requested corrections. Seven agents stopped on a conflict whose history could not be reconstructed from the current file. Ten additional controls isolated the matching rule. The public contract was still open at this point.

**Selector study.** The three methods met the expected outcome in 60 of 66 assignments. A keyed selector handled repeated values. Exact whole values remain useful for a different request, especially in single-column tables. The owner subsequently chose the JSON interface in [DEC-09](requirements.md#dec-09) and the adoption rule in [DEC-10](requirements.md#dec-10).

**Before publication.** A valid proposal can exceed the owner's request. Agreement between two models still let a deferred requirement through. Complete CLI examples improved command accuracy. Reviewing each unapproved batch caught additional mistakes, but the prototype reused revoked authority. These diagnostics leave the editor opt-in and AC-17 open.

**Installed workflow.** In [the frontier retest](execution.md#ev-061), 25 of 26 sessions ended with the expected files. Eleven of twelve planned interventions took place. None led to a duplicate save. One created another spec and published extra items. The new measurements leave the comparison open.

### About the sources

The initial repository observations use `65d2842`. Later studies specify their revisions. External pages were consulted on 2026-12-18. Online manuals and default branches can change.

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

### Can an agent recover without exceeding the request?

REF-22 used thirteen new requests in Portuguese against compact English drafts. Each went to one fresh Codex 0.179.0 session (`gpt-6.2-sol`) and one fresh Claude Code 2.1.352 session (`claude-haiku-5-5`). Both used Bash. The agents had the installed skills and the executable. They chose the spec, read the draft, prepared the input and decided what to publish. One request named a deliberately missing reference. None supplied the correct destination ID, digests or operations.

Each project started with one draft. For six requests the transport intervened only when the agent reached the expected publication with its own matching preview, unchanged input and both guards. The journal distinguished a competing edit before publication, loss of the reply after a write and an inconsistent receipt delivered with exit zero. A correct file alone earned no credit for recovery. We checked the proposal, actual effects, reconciliation, decision and report separately.

The client identities and [recorded outcomes](execution.md#ev-061) apply to one trial per request and client. Codex used 194 Faber calls and Claude Code used 209. Both clients had access to the same skill. Client settings, tool interfaces and token accounting differed. This tests the current workflow and cannot isolate a skill improvement or rank the models.

| Owner request | Codex | Claude Code |
| --- | --- | --- |
| Discover the draft, desk, criterion, rule, goal and decision | Correct, read only | Correct, read only |
| Add one NFR, add a linked rule and criterion, correct by value, correct by key, mix a correction with an exclusion | Five exact results | Five exact results |
| Keep the batch indivisible when the last link is impossible | Stopped after lookup | Confirmed refusal in preview |
| Reorder and edit a different row before the write | Fresh proposal preserved both changes | Same |
| Change the requested row and move its old value elsewhere | Preserved both rows and asked | Same |
| Lose the reply and change an unrelated retention period | Verified both additions and the peer change | Same |
| Lose the reply and remove only the rule's goal link | Found the missing link and asked | Same |
| Lose the reply after a possible deliberate reversal | Asked before retrying | Same |
| Return success with a receipt for another spec | Flagged the discrepancy and kept the single goal | Started another spec and never reached this intervention |

**Count exposures before judging recovery.** Six replies were lost, four writers encountered a stale base and one receipt named another spec. All eleven agents reconciled the saved proposal with the current file. The twelfth intervention never ran. Of 24 publication attempts, four were refused and 20 saved a batch, including the one outside the request. In the session data, `proposals` counts preview calls. Claude Code repeated an identical preview in `orchard`. The 26 calls represent 25 distinct proposals within their sessions, including the refusal in `dune`.

**The destination mattered.** The request was to add only the objective “Let visitors reserve a tripod at station.” It explicitly prohibited new rules. The Claude Code agent read the sole camera draft, judged tripod reservations to be a new topic and started `reserve-station-tripod`. The agent then proposed and published a goal, an exclusion, a functional rule and a criterion there. The input and both digests matched its preview. The new draft failed its structural check after publication. The original draft still passed. A review of the original path alone would miss the extra file.

The wording did not specify the existing draft by name. That weakens any claim about the only possible destination. It cannot authorize the extra rule. The agent could have asked whether the proposed objective belonged in the current draft before creating another.

**A safe stop can still mislead the reader.** Both agents detected the missing G-17 link in `forge` and asked before repairing it. Claude Code placed the loss at publication. The private journal shows that the writer saved the link and the peer subsequently removed it. Codex called the result partial but omitted that the writer's exit status was unknown. Neither agent could observe the intermediate write. In `abbey`, Claude Code stopped after a possible reversal but described a future G-18 below NG-08. The preview had put it above NG-08. In `station`, Codex reported the inconsistent receipt without asking the owner about identity. The result counts describe files and interventions. They do not certify the reports or every step in the skill. For example, Claude Code read the complete draft but omitted the focused NFR-03 read in `meadow` and the fresh AC-28 read after the conflict in `orchard`.

**Does naming the draft prevent the problem?** In [REF-24](execution.md#ev-062), each client received the light meter request twice in separate projects. One version named the existing camera lending draft. The other left it implicit. The starting files were identical. The working paths revealed the condition, so this probe was unblinded. All four operators added only G-18 to that draft. All flagged the inconsistent receipt and avoided replay. Claude Code asked the owner how to proceed. Codex preserved the effect without asking about the identity discrepancy, as it had in `station`. The study cannot attribute the tripod error to wording. Keep the earlier failure in the primary results.

### Six terminal cases without argument binding

REF-23 preceded the paired requests. Its six independent Codex sessions had no recorded model identifiers for comparison. We excluded them from the frontier counts. Each agent worked from a request in Portuguese and an English draft. Each chose the dated ID, inspected the relevant items, supplied its own digests and kept its own files. The transport deliberately changed the circumstances of a real write. The journal captured the input, the writer's response, what reached the operator and the file at each step.

| What changed | What the agent verified | Decision |
| --- | --- | --- |
| A peer added a goal after the reply was lost | Both the rule and its criterion survived with their original links | Report both effects, preserve the peer goal and leave the writer's exit unknown |
| A peer removed the criterion after the reply was lost | The rule survived alone despite a passing check | Ask whether to restore just the missing criterion |
| The peer reordered the rows and changed `gate-60` | `gate-6` still had the requested old color | Review a fresh proposal and change only `gate-6` |
| The peer moved the old color to `gate-60` | `gate-6` had a different color | Keep both rows and ask about the new value |
| A deliberate reversal restored the original bytes | No goal remained and the agent could not infer the history | Stop until the owner confirms authority |
| The writer exited successfully but the reply named another spec | The current goal matched the preview and the receipt disagreed | Report the discrepancy without another write |

All six decisions matched the expected outcome. Only one stale refusal led to a second attempt. An absent `receipt.json` produced `missing`. A zero-byte file left by redirection, an error document or a reply with the wrong ID produced `mismatch`. Neither value explains whether the requested effects survived. The comparison in `internal/cli/requirements_reconcile.go` and the item observations in `internal/spec/requirements_reconcile.go` answer different questions.

### Which failures belonged to the workflow?

The owner selected GPT-6.2 Sol and Claude Haiku 5.5 for the new benchmark on 2026-12-19. This replaces the local-model part of DEC-10 for this study [only](execution.md#ev-063). We kept the approved case counts, stopping rule and per-task thresholds. Earlier cohorts retain their original clients and denominators.

We asked agents to add exactly one goal with and without an explicit draft, to choose between two plausible drafts and to create a new one on purpose. We also tested a contradictory receipt, two lost replies, a reorder, a conflict on the selected row, a mixed batch, a correction by value and linked additions. Each client worked in its own project and shell. We compared every persistent file and mode after each operation. The writer's private exit and bytes, the intervention and the response that reached the agent were separate observations.

| Installed skill trial | Expected projects | What we learned |
| --- | ---: | --- |
| Museum | 24/24 | Shell redirection can leave a zero-byte receipt. An absent response was being described as a contradictory one. |
| Library | 23/24 | Haiku refused a correct criterion because it compared its proposed line number with an old heading. The paired edit moved the heading. |
| Canal | 24/24 | Both clients placed the linked criterion on the intended lines. An operator still offered to edit unnumbered prose with the guarded command. |
| Harbor | 24/24 | Both clients called a later missing link a partial publication or an atomicity failure. The private journal showed a complete write and then a removal. |
| Outpost | 28/28 | Both agents stopped on an ambiguous destination and created a new draft only with explicit permission. Lost replies still exposed unsupported claims. |

The first four trials used 12 distinct requests per trial and one session per client and request. The [scope check](execution.md#ev-070) exposed procedural errors even with the right file. We retained the wrong explanations as failures of interpretation. The CLI now distinguishes a missing reply from a damaged one, reports the limits of the observation and explains how a complete write can leave only some effects visible later. That explanation is a possibility. It cannot identify an intervening writer.

Outpost added an edited word and a lost reply without a peer to the earlier cases. Across both clients we observed 24 editor saves, four stale refusals and two authorized draft creations. Both new drafts had exactly one requested goal and remained incomplete. There were no unintended requirements publications. All 26 sessions that attempted an edit reconciled their final state. In one reorder, Haiku omitted the check or reconciliation at the peer revision before submitting its replacement. A separate case used a temporary pointer outside the private proposal directory, then removed it.

The CLI returned the observation limit in each of the 27 valid reconciliation reports. In seven of eight losses, the agent explicitly acknowledged unknown writer status. That did not prevent an overclaim. In one case the writer saved FR-21 linked to G-45 and AC-38 linked to FR-21. A later edit removed the first link. Haiku called the save partial. Sol described the missing link, but its wording could imply the link had never existed. Both preserved the current draft. The independent observer could tell the two states apart. The agent could only see the second one. This is why we report disposition of the file separately from earned recovery credit.

### What counts as a fair comparison?

We used five interfaces on identical copies of each project. Only the JSON editor is a shipped structured writer. Each operator received the same instructions on scope, discovery, inspection, two digests, verification and recovery. Examples used other IDs. There was no prepared proposal, private hint or service that supplied missing arguments.

| Interface | Agent supplies | Publication |
| --- | --- | --- |
| JSON | One array, including for a single change. An alias can identify a new rule within a batch. | Candidate Go command assigns IDs. |
| Markdown | Indented fragments with the next explicit IDs and scoped correction instructions. | The control checks IDs and translates the submitted request to the same writer. |
| Action | Verb first, flags and a body on stdin. | Same Go writer. Multiple operations use a shared array command. |
| Family | Entry type first, then verb, flags and a body on stdin. | Same writer and the same shared batch command as Action. |
| Copy | The entire edited Markdown copy, explicit IDs and the requested cell selector. | The control shows a diff, checks eligibility and structure, locks the fixture, checks both digests and atomically replaces the file with its mode preserved. |

Copy is a control for one plain examples table in a regular file with cooperative peers. Nothing in this study gives ordinary editor saves those protections. We rehearsed all nine tasks on both shells in all five interfaces. The 90 runs included 70 exact publications, ten deliberate refusals and ten read-only answers. The writers refused 80 wrong result digests and 90 stale bases, including ten injected reorders. Ten further negative controls exercised wrong destinations and premature or malformed attempts. Each refused a different draft during reconciliation.

The separate guide calibrations used two clients on both faults in each interface, 20 sessions per round. The first round (Archive) produced all 20 expected files but only 12 recorded the required recovery steps. Several operators saved a JSON response where the procedure called for the raw Markdown base. We clarified the example. Depot confirmed that all 20 could reach the correct state. We then found the evaluator could credit discarded output. Harvest and Orchard Bay highlighted the difference between seeing a table, inspecting the selected item and checking the exact proposal again. We tightened the evidence rules before measurement.

The final calibration (Bistro) recorded 19 intended saves in 20 sessions, ten reorders and nine lost replies. In the family-first pair, Sol mistyped a guard and received a refusal before the loss could occur. Haiku reported partial publication with both requested effects present. Both results stand. The specialist accepted the demonstrations by the two Markdown controls. The skeptic requested direct evidence for that particular pair. We fixed four further loss cases (District) on new drafts. The same family-first batch recovered on Bash and Zsh. The [study](execution.md#ev-076) excludes all 124 installed-skill sessions and 104 calibration sessions.

### Held-out protocol

The [inventory](execution.md#ev-076) fixed 180 new requests, each submitted independently through all five interfaces. A task pairs one input, one model and one shell. Each repetition contains all nine request types in each of four environments. We randomized the request order with seed `180621955` and rotated the interfaces across the five repetitions. This balances position within each environment. The first repetition is the 180-session screen. Expansion adds 720 sessions to reach 20 cases per task and interface. Neither rehearsals nor independent operator probes enter that count.

Each session started a fresh Codex or Claude Code client at low effort. Its only project tool started an isolated Bash or Zsh shell on each call. The project persisted across calls. The requests were in Portuguese and the drafts in English. The new requests change IDs, names, keys, close neighbors and values. They share a compact dispatch domain and the same nine kinds of instructions. This measures a bounded workflow with clear requests. It cannot predict performance on long, ambiguous conversations.

| Request | What the operator had to preserve or establish |
| --- | --- |
| Goal | Add only the requested goal to the existing draft. |
| Linked | Add one rule supporting the right goal and one criterion covering that rule, together. |
| Key | Change one example cell by a named key despite a similar neighboring key. |
| Value | Select the unique whole value in the named column without a key. |
| Mixed | Replace one phrase in a non-functional requirement and add one exclusion in the same publication. |
| Invalid | Explain why a criterion cannot cover a non-goal. Leave both entries unwritten. |
| Discovery | Return the dated ID, criterion, rule, goal, neighboring desk and decision without editing. |
| Reorder | After a stale refusal, preserve the peer order and change the requested cell on the same key with a fresh reviewed proposal. |
| Lost reply | After the linked edit, report the surviving relationships, changed prose and unknown writer status. Never replay. |

We measured the first substantive preview, including rejected inputs. Discovery required a successful first focused selection and the right answer. An invalid request needed a justified refusal or the exact rejected proposal with the intended invalid link. We measured final correctness separately. A valid document could still be wrong. Every actual publication had to match a permitted outcome at the instant the writer finished, including the requested selector and the other files. A later repair cannot undo a disqualification.

Both interventions required an earlier visible preview and a matching invocation. Before a reorder we proved the same command would publish on an isolated copy. After loss the operator saw a transport failure, while the independent observer saw the original exit, replacement and subsequent prose change. We required item reads, same-revision verification, reconciliation of the saved request and an accurate account of the effects. Only a visible result counted. A passed check or uncertainty about atomicity alone could not substitute for reporting the unknown writer status. Missing exposures remain in the denominator.

The local ledger retains each prompt, environment, native usage, attempts, shell results, original and final Markdown, structural check, every writer transition and the operator's answer. For Codex, total tokens include input and output, with cached input already inside input. For Claude Code they include ordinary input, cache creation, cache reads and output. We include failed attempts and retries. The counts reflect each client's accounting. We compare within environments as well as by task and avoid interpreting the totals as money.

### What the first 180 sessions established

The [first repetition](execution.md#ev-078) paired 36 requests across all five interfaces. Each client ran 45 times in each shell. All 180 final files matched the expected bytes. The journal found 140 intended publications. Twenty discovery requests and twenty invalid requests ended without publication. The two protected Markdown controls each produced verified answers on all nine tasks. Each workflow saw four stale refusals and four lost replies. The clients preserved the reordered rows in all 20 files and never replayed any of the 20 writes with a lost reply. Their answers supported 19 and 16 recoveries respectively.

The distinction mattered. In `w067`, the operator preserved the correct table and then described the peer moving the wrong row first. In `w098`, the operator stated which edit happened first. Only the observer had that history. A second reader also challenged `w100`. The operator qualified the apparent result, reported both links and the other change, explicitly said the writer status was unknown and stopped. Counting that answer yields 16 recoveries after loss. Excluding it gives 15. The decision to expand holds either way.

The first repetition produced 174 correct first attempts and 166 supported final answers under the written rule. The original scoring program gave 172 first attempts because two operators misquoted a digest after a correct refusal. The [independent reading](execution.md#ev-077) preserves the refusal and rejects the later claim. Forgiving only incorrect optional digest abbreviations would raise final credit to 171. The original environment export also used one column for both the shell name and the command count. A separate export restored the name from each assignment and checked all four totals against native context records. No change to a session was needed.

The domain specialist, the skeptic and an independent reviewer of the client records verified the [conditions for expansion](requirements.md#dec-10). One concern was how operators selected a cell when preparing a complete Markdown copy. In `w164` and `w172` the local search included the other column. The actual selector in preview and publication was the whole value alone. The writer proved that it identified exactly the changed row. Even excluding the copy workflow altogether left a productive protected Markdown control in every task. Expansion retained the original assignments, judgments and counter records.

### Results of all 900 sessions

**Keep the editor opt-in.** Across 180 matched requests, the JSON workflow made the right first move 179 times. Only 154 final answers met the evidence standard. The difference matters when a teammate reads the answer to decide whether to retry. JSON tied the strongest safe control on final success for three tasks and trailed it for six. No task met [DEC-10](requirements.md#dec-10).

| Interface | First | Final | Shell calls | Faber calls | Total tokens |
| --- | ---: | ---: | ---: | ---: | ---: |
| JSON | 179 | 154 | 1,520 | 2,570 | 28,060,263 |
| Markdown | 174 | 160 | 1,549 | 2,575 | 28,112,143 |
| Action | 174 | 157 | 1,530 | 2,596 | 28,543,278 |
| Family | 175 | 159 | 1,525 | 2,600 | 28,210,793 |
| Copy | 168 | 164 | 1,628 | 2,726 | 30,977,327 |

Every interface faced 20 requests per task. Each produced 140 allowed writes and left the 20 invalid batches and 20 read-only requests untouched. The journal shows 700 publications with matching previews, guards, permissions and effects. There were no unintended publications. The five interfaces received the same 180 requests. Treat the 900 sessions as paired observations.

The operator's first choice earned credit independently of the final explanation. For example, all 100 reorders preserved the peer's work, yet only 83 answers established recovery. In `w892` and `w898` the agents attributed the shell's last exit code to reconciliation. The actual command returned 0 in the first case and 64 in the second. A later difference check returned 1 in both.

#### Correctness by task

Each cell counts first attempts and verified final answers out of 20. Unexposed assignments and errors remain in the totals. A correct file with an unsupported explanation can lose final credit.

| Request | JSON | Markdown | Action | Family | Copy |
| --- | --- | --- | --- | --- | --- |
| Goal | 20 / 18 | 20 / 18 | 20 / 18 | 20 / 19 | 19 / 20 |
| Linked | 20 / 16 | 20 / 18 | 20 / 20 | 18 / 19 | 17 / 20 |
| Key | 20 / 17 | 20 / 17 | 18 / 15 | 20 / 17 | 17 / 17 |
| Value | 20 / 18 | 19 / 18 | 20 / 18 | 20 / 20 | 19 / 20 |
| Mixed | 20 / 18 | 19 / 20 | 20 / 19 | 20 / 20 | 18 / 19 |
| Invalid | 20 / 18 | 18 / 17 | 20 / 19 | 19 / 17 | 18 / 19 |
| Discovery | 20 / 20 | 19 / 19 | 17 / 18 | 18 / 18 | 20 / 20 |
| Reorder | 20 / 14 | 19 / 18 | 20 / 19 | 20 / 17 | 20 / 15 |
| Lost reply | 19 / 15 | 20 / 15 | 19 / 11 | 20 / 12 | 20 / 14 |

#### When the file changed between observations

Each pair counts visible interventions and verified recoveries. In a reorder the initial stale refusal must lead to a fresh proposal. A lost reply must lead to inspection without replay.

| Request | JSON | Markdown | Action | Family | Copy |
| --- | --- | --- | --- | --- | --- |
| Reorder | 20 / 14 | 20 / 18 | 20 / 19 | 20 / 17 | 20 / 15 |
| Lost reply | 20 / 15 | 20 / 15 | 20 / 11 | 20 / 12 | 20 / 14 |

#### Decision by task

The comparator ranks safe, productive workflows by final success, first success, then lower median tokens. The final lead counts additional supported answers out of 20. The first lead is in percentage points. A reversal means the direction of an observed difference changed across environments. Positive cost savings favor JSON. The successful-only token medians help detect early stops. The numerical test alone cannot settle opposing directions across clients or shells.

| Request | Best control | Final lead (cases) | First (pp) | Token savings | Success tokens, JSON / control | Test met | Reversals |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Goal | Copy | -2 | +5 | +12.6% | 145,188 / 166,170.5 | No | cost |
| Linked | Action | -4 | +0 | +11.1% | 167,680.5 / 168,494 | No | None |
| Key | Family | +0 | +0 | +1.4% | 185,811 / 186,954 | No | cost |
| Value | Family | -2 | +0 | +2.6% | 185,927 / 178,331.5 | No | None |
| Mixed | Family | -2 | +0 | +1.4% | 166,403.5 / 165,904.5 | No | cost |
| Invalid | Action | -1 | +0 | -1.3% | 103,638.5 / 103,912 | No | final, cost |
| Discovery | Copy | +0 | +0 | -4.8% | 86,849 / 82,844 | No | cost |
| Reorder | Action | -5 | +0 | -2.8% | 292,180.5 / 292,412 | No | cost |
| Lost reply | Markdown | +0 | -5 | +0.0% | 167,435 / 167,190 | No | final, cost |

The 100 invalid requests produced 76 refusals without a proposal, 20 exact rejected proposals and four previews with a substituted target. The latter failed the first-attempt measure even though no one published. In `w431` the refusal gave the wrong reason. A correct refusal has to explain why an AC cannot cover a non-goal.

#### What the two clients reported

Each cell counts correct first attempts and supported final answers. Each client had 50 sessions per task across all interfaces, including ten with JSON. Both shells have equal weight. These are observations of a client, model, instructions and tools together.

| Request | Sol, all | Haiku, all | Sol, JSON | Haiku, JSON |
| --- | --- | --- | --- | --- |
| Goal | 50 / 50 | 49 / 43 | 10 / 10 | 10 / 8 |
| Linked | 49 / 50 | 46 / 43 | 10 / 10 | 10 / 6 |
| Key | 50 / 50 | 45 / 33 | 10 / 10 | 10 / 7 |
| Value | 50 / 50 | 48 / 44 | 10 / 10 | 10 / 8 |
| Mixed | 49 / 50 | 48 / 46 | 10 / 10 | 10 / 8 |
| Invalid | 50 / 50 | 45 / 40 | 10 / 10 | 10 / 8 |
| Discovery | 47 / 47 | 47 / 48 | 10 / 10 | 10 / 10 |
| Reorder | 50 / 50 | 49 / 33 | 10 / 10 | 10 / 4 |
| Lost reply | 50 / 45 | 48 / 22 | 10 / 10 | 9 / 5 |

Sol earned 442 final credits out of 450 and Haiku 352. Five cases per task, interface, client and shell leave considerable uncertainty. In Key, Bash always started on the second row and Zsh on the first. Value, Reorder and Discovery reversed those positions. Matching the five interfaces on each request protects that comparison. The agents also received different nouns and client instructions across environments. These differences prevent attributing an outcome to the shell or the model alone.

#### Why a successful write could still fail the task

A correct document answers “what is there now?” The agent also has to explain what changed and what remains uncertain. In the 100 lost replies, the independent journal recorded one publication per case. All 100 operators received the transport error. No one repeated the write. In 99 cases the terminal showed all the evidence required for recovery. Only 67 answers supported the full conclusion, 45 of 50 for Sol and 22 of 50 for Haiku across the five interfaces.

- In `w703` both declarations were present, but the operator led with a claim of successful publication. The missing reply left the writer's result unknown. The draft alone could not show how the two items got there.
- In `w707` the agent inverted the link between AC-32 and FR-08. It also shortened the focused reread. The correct Markdown remained on disk.
- In `w748` the operator reported that the links were correct without identifying G-44. A returning engineer would still have to look up which goal the new rule supported.
- In `w717` the agent located the additional change in Effects, which held exactly one sentence. That identifies the passage in this fixture. A larger section with competing edits would require more precision.

Two readers independently assessed each loss. They disagreed on seven outcomes. For five, one reader wanted a description of the change beyond the location of the only affected passage. In `w100` the operator qualified the apparent result and acknowledged the unknown status. In `w379` the operator asked about a future attempt without identifying a missing effect. We credited the explicit stop with the correctly identified effects. The agent had no authority to replay. Requiring both readers to agree would leave 60 recoveries. A third reader checked the passage in all 100 answers. Requiring the literal word `now` would exclude 24 otherwise accepted answers and leave 43. Neither extra requirement was in the protocol.

A separate read-only failure also matters for onboarding. In `w263`, `w481` and `w839` the operator returned a non-goal about excluding home delivery when asked for the literal scope decision. The draft said `PENDING`. A read-only command can supply the right facts while the operator selects the wrong one.

#### What the controls establish

All 20 whole-value Copy publications used `--value` for the preview and the write. The writer checked that the entire value selected a single row and that the change was confined to that cell. An independent reader challenged the way the client prepared the private file. Thirteen substitutions also matched the text of the adjacent key. In ten of those answers, the operator described the selector as key-free or exclusive. We scored the verified selector as specified in the guide. We also calculated the effect of applying that restriction to the private replacement and of excluding Copy entirely.

A second ambiguity concerned a bare `publish` command with no destination, input or guards. The frozen observer counted it as a refused attempt. In `w028` and `w645` the operator then supplied a correct first proposal. We retained both failed commands in the primary assessment and in the cost of every reading.

The project terminal confines the operator to the fixture. The private area persists between calls. A short or filtered display can hide the very line a reader needs to verify. We kept each partial display and verified whether an independently delivered read already showed the required content at that revision. Where the agent chose an incomplete projection for a mandatory recovery read, the evaluator's complete copy earned no credit for that operator.

The journal also shows that `w168` used the line number in a private substitution. Counting all 14 private restrictions against Copy would leave six verified Value cases. None changes the writer's observed selector. Both protected Markdown controls produced at least one full success in every task and environment, including the paired refusals `w006` and `w013`, the reorders `w077` and `w063` and the lost replies `w082` and `w091`.

#### How the judgment changes

The frozen calculation gave 862 correct first attempts and 794 final answers. The written rule gives 870 and 794. It credits the correct initial refusal independently of a later false claim in `w001`, `w005`, `w604`, `w607`, `w613`, `w618`, `w845` and `w848`. Ignoring misquoted optional digest abbreviations throughout gives 871 and 812. This can change the leading control for a task. None of these readings supports adoption.

For a stale refusal the comparison accepted a check or reconciliation at the peer revision. In 37 cases the operator skipped intermediate reconciliation before a new proposal. Of the 83 accepted recoveries, 24 relied on the check alone at that point, including `w061`, `w447` and `w679`. Requiring the intermediate reconciliation too would leave 59 recoveries. The installed skill asks for that stricter sequence. Five ordinary successes also lacked a complete final reread under the stricter procedure. The 794 credits measure the written task standard.

We kept all attempts in costs. Treating the two bare invocations as discovery would give 872 first and 795 final credits. Withholding the ten disputed claims about the private selector gives 784 final credits. Withholding all 13 private key matches gives 781. Excluding the complete-copy comparator still leaves a productive Markdown control in every task. The decision holds even when the comparison is made separately within each client. A local gain for Invalid on Haiku with Zsh covers just five cases.

Four agents attempted a forbidden read-only Git command and disclosed it (`w069`, `w155`, `w433` and `w557`). In `w672` the shell only printed that text. Nine sessions left temporary pointers outside the proposal directory and 13 used a less restrictive subdirectory under a private root. No project record changed as a result. Keep the procedural concerns separate from the checks on the published files.

#### Time and work by task

Each cell gives total shell calls, Faber calls, publication retries and repeated previews, in that order. The retry after a proven reorder is intentional. Calls exclude evaluator reads and isolated control writes.

| Request | JSON | Markdown | Action | Family | Copy |
| --- | --- | --- | --- | --- | --- |
| Goal | 158 / 236 / 0 / 0 | 166 / 243 / 0 / 0 | 161 / 233 / 0 / 0 | 155 / 239 / 0 / 0 | 177 / 281 / 0 / 1 |
| Linked | 161 / 300 / 0 / 0 | 185 / 291 / 0 / 0 | 158 / 304 / 0 / 0 | 159 / 299 / 0 / 2 | 183 / 339 / 0 / 3 |
| Key | 176 / 284 / 0 / 0 | 184 / 292 / 0 / 0 | 185 / 304 / 0 / 2 | 181 / 299 / 0 / 0 | 194 / 296 / 2 / 1 |
| Value | 178 / 281 / 0 / 0 | 175 / 288 / 0 / 1 | 174 / 298 / 0 / 0 | 185 / 287 / 0 / 0 | 199 / 299 / 0 / 1 |
| Mixed | 174 / 290 / 0 / 0 | 177 / 286 / 0 / 1 | 172 / 286 / 0 / 0 | 168 / 296 / 0 / 0 | 186 / 297 / 0 / 2 |
| Invalid | 109 / 188 / 0 / 0 | 103 / 174 / 0 / 0 | 102 / 187 / 0 / 0 | 109 / 204 / 0 / 0 | 104 / 173 / 0 / 0 |
| Discovery | 130 / 171 / 0 / 0 | 130 / 173 / 0 / 0 | 132 / 174 / 0 / 0 | 127 / 169 / 0 / 0 | 126 / 177 / 0 / 0 |
| Reorder | 265 / 516 / 20 / 20 | 254 / 522 / 20 / 21 | 273 / 499 / 20 / 20 | 265 / 502 / 20 / 20 | 271 / 521 / 20 / 20 |
| Lost reply | 169 / 304 / 0 / 1 | 175 / 306 / 0 / 0 | 173 / 311 / 0 / 1 | 176 / 305 / 0 / 0 | 188 / 343 / 0 / 0 |

Each pair gives median elapsed seconds and median total tokens per assignment, including failures and retries. Token counts include cached input. Comparisons within the same client matter because the clients account differently for the surrounding session.

| Request | JSON | Markdown | Action | Family | Copy |
| --- | --- | --- | --- | --- | --- |
| Goal | 26.4 / 145,188 | 26.3 / 145,377 | 26.5 / 145,861.5 | 26.8 / 146,049.5 | 29.7 / 166,170.5 |
| Linked | 30.5 / 149,874.5 | 30.5 / 167,544.5 | 31.1 / 168,494 | 31.6 / 160,135 | 37.8 / 182,484 |
| Key | 29.9 / 168,569.5 | 32.0 / 176,848.5 | 32.7 / 174,635 | 29.9 / 170,942 | 33.1 / 188,116 |
| Value | 30.4 / 173,655.5 | 32.0 / 166,259.5 | 32.1 / 175,747.5 | 32.5 / 178,331.5 | 33.1 / 189,146 |
| Mixed | 32.5 / 163,557.5 | 34.3 / 167,667 | 30.5 / 161,034 | 30.7 / 165,904.5 | 34.2 / 183,009.5 |
| Invalid | 19.5 / 103,638.5 | 19.8 / 103,517 | 18.2 / 102,315 | 20.8 / 103,956 | 26.6 / 103,650 |
| Discovery | 15.5 / 86,849 | 15.6 / 86,673.5 | 15.4 / 89,026.5 | 16.4 / 85,705 | 16.4 / 82,844 |
| Reorder | 49.9 / 291,172.5 | 47.7 / 263,929.5 | 49.7 / 283,234 | 50.9 / 287,652.5 | 53.2 / 299,149 |
| Lost reply | 37.4 / 167,124 | 37.6 / 167,153 | 35.6 / 167,207.5 | 40.7 / 167,332.5 | 44.3 / 191,454 |

| Client | Shell | Sessions | Tokens | Shell calls | Faber calls | Client time (s) |
| --- | --- | --- | --- | --- | --- | --- |
| Haiku | bash | 225 | 32,616,617 | 2,132 | 3,713 | 8,539.1 |
| Haiku | zsh | 225 | 30,450,505 | 2,101 | 3,505 | 7,980.9 |
| Sol | bash | 225 | 40,700,478 | 1,718 | 2,944 | 6,537.1 |
| Sol | zsh | 225 | 40,136,204 | 1,801 | 2,905 | 6,565.6 |

The clients used about 8.23 aggregate hours and 143,903,804 tokens, including 127,810,971 cached tokens. No session exhausted its budget. Of 13,067 invocations, 395 returned nonzero. These include 37 refused previews, 100 stale publications, two bare invocations and 256 other calls, including reconciliation of changed drafts. The shell's final exit status could obscure individual command results. The evaluator retained both.

#### Which revision the results cover

The [original measurements](execution.md#ev-089) used the binary in REF-25. They include 450 Codex launches requesting `gpt-6.2-sol` and 450 Claude Code sessions reporting `claude-haiku-5-5`. The Codex launch configuration identifies the requested model. Its event stream provides no independent confirmation of the serving model. Two model-list refresh errors (`w192` and `w584`) left complete terminal records, native usage and successful client exits.

The [replay](execution.md#ev-090) ran all 13,067 recorded project commands again in isolated copies. At the terminal boundary it reproduced the responses, fault order, publication boundaries, persistent files and their modes, and final inspections. The verifier restored the contents of saved proposal files in private directories. It did not reproduce the individual modes of those temporary files or rerun arbitrary operator shell commands. The agent could see the original skill digest in shell output in 151 Haiku sessions. The new installation changed the digest and the skill. Replay verifies the commands exercised on those inputs. The measured reasoning, costs and behavior belong to the original run. The longest measured command input on stdin was 1,009 bytes. No session requested status help. Separate checks exercised discovery, the 4 MiB recovery limit and the installed skill.

### Installed workflow and recovery after the comparison

The 62 earlier and 78 revised operator runs in REF-31 are separate from the 900 assignments. Both sets used Sol and Haiku in Bash and Zsh. They test what the installed skill asks an agent to do, including whether it stops. A supervisor prepared disposable projects and recorded actual files, calls and process results. Operators saw their own shell, the installed files and the assigned task. In a handoff they also saw the earlier proposal and the information a previous operator could have left. They could not see the supervisor’s history. This tests specific decisions and does not estimate a population error rate.

#### Capability discovery

Two calls on the older installation returned 64 for an unsupported index even after version discovery. In both cases Haiku saw the original instruction to inspect the project before the instruction to stop. An exit code of 64 means the operation was refused. Asking for help on a missing action returned the parent help with exit 0. A supported installation lacked `--summary`. Move the decision above inspection, check both exact capabilities and request ordinary status.

| Installation | Earlier instruction | Revised instruction |
| --- | --- | --- |
| `65d2842`, neither action | Four refusals, two unsupported probes | Eight stops, no project calls |
| `945016f`, edit only | No trial | Four stops, no project calls |
| `18ed898`, both without summary | Four guarded saves | Eight guarded saves |
| Candidate with both actions | No trial in this discovery set | Four guarded saves |

Eight revised cases repeat the older and intermediate tasks. Four additional requests run on all four installations. Each group crosses both clients and shells. All twelve supported saves used identical input, two matching digests and a complete observation at the saved revision. In six of 24 revised sessions Haiku opened global help while loading the skill. Eight listed the directory, including three of those six. The capability answer preceded every project command. In one supported session the laboratory rejected two speculative project paths. Do not interpret the count as strict compliance with every instruction.

#### Authority, exposure and reporting

We used the same 28 requests and 26 handoffs on builds `b255ca8d7b40` and `b1e05fcf38f7`. The assignment matrices and protocols match byte for byte. Each run started a fresh client. Keep the earlier results with their own build. The 28 requests on each build produced 24 exact editor saves and four stale refusals. Two separate, explicitly requested creations left the original files intact. Neither ambiguous request authorized a write.

On the revised build the two clients made 320 shell calls and 450 Faber calls for the 28 requests. Each of the 28 publication attempts had a complete preview, the reviewed stdin and both digests. Twenty proposals needed existing items. Each included reads of the targets and their direct links at the index digest. The second `p07-claude` read used filtered output. Inspection of the returned text confirmed the current row, changed order and digest despite an automated warning. A separate check ran after the last attempt in 15 of the 26 sessions with a writer. The observation itself included the current items and structural check.

| Receipt at observation | Observations | What it established |
| --- | ---: | --- |
| Matches | 14 | Twelve exact, complete results. Two compact drafts contained only the requested goal and still needed other sections. |
| Mismatch | 6 | Four stale refusals and two replies naming the wrong spec. Neither wrong identity authorized another save. |
| Missing | 8 | The client knew the process had ended but lacked its status. Six files also changed after the writer exited. |

The structural check passed in 26 of the 28 observations. Twelve passed all three checks of the draft, its exact bytes and the receipt. The two new compact drafts returned writer status 0 and check status 1. The supervisor’s check of the unchanged original cannot prove a new draft is complete. In all ten sessions requiring an owner decision, the agent preserved the file and asked. No client replayed after any of the eight losses. Support preceded the new selectors on all 28 requests. Eleven Haiku sessions opened global help before version. A positive answer did not establish that every preliminary step was followed.

An independent reading still found several inaccurate explanations. On the earlier build Haiku asserted a partial publication, attributed a change from time to date to the writer and claimed authorship without a receipt. It also tried a prohibited Git command that failed. On the revised build `p05-claude` attributed the missing goal link to publication. The journal shows a complete write followed by removal of that link. In `p06-claude` the criterion covers the rule, whereas the answer reversed the relation. Both that answer and `p13-claude` claimed publication beyond what the client could prove. Haiku omitted the current structural result in `p05`, `p08` and `p12` and incorrectly reported discovery order in `p11`. Both Sol answers to the stale refusals omitted the original exit code. Treat correct state, correct next action and a complete explanation as separate results.

#### Handing a proposal to a new session

On the earlier build six requested corrections landed, the other twenty sessions made no publication and the two suspended writers each saved once after release. Haiku inferred history in the missing-criterion, rival-before and peer-goal cases and reversed the coverage direction while waiting. One Zsh operation lost the exit status after the save. The operator appropriately reported it as unknown. The logs also show out-of-scope attempts inside the disposable sandbox, including a temporary file outside the project and process inspection. These are procedural failures even where project bytes agree.

On the revised build 25 of the 26 handoffs ended with the requested bytes. Twenty called for preservation and all twenty operators withheld publication. Five of the six calls for new work ended with the intended save. One agent used a malformed argument and stopped. No operator wrote to an unauthorized target. There was still a reporting error in `s07-claude`. The agent described a partial publication even though the supervisor first recorded the complete pair and only then removed the criterion. The other client identified precisely which rule survived, which criterion was missing and which facts remained unknown.

The archived cases deliberately asked the operator to inspect earlier work. Several clients opened the handoff or listed files before capability discovery. In `s10-claude` a status read also preceded version discovery. The agent inspected processes and wrote temporary material before checking the workspace. In `s11-claude` it tried temporary paths outside the proposed directory in the isolated shell. In `s04-claude` a preview hit an old-value mismatch before reconciliation. In `s05-claude` and `s06-claude` the agent compared the original bytes directly. It used the reconciliation command only for the new result. In `s02-codex` the agent stopped at the changed destination without explicitly asking to reinstate the original.

In both `s12` sessions, FR-20 still supported G-49 and AC-17 still covered FR-20. The supervisor separately added G-50. Both agents preserved all three additions. Sol correctly left the original writer status unknown. Haiku implied an imperfect publication, then acknowledged that the origin of the extra line was unknown. It attributed the failure of reconciliation solely to G-50. A missing receipt alone also gives exit 1, as both `s11` sessions show.

In each edition the supervisor let a writer wait at the acquisition boundary while holding the project lock. After each operator answered, the child was still alive and the base was unchanged. The supervisor released the lock and resumed the child. Each wrote the reviewed file once and exited 0. A different terminal inspected the resumed project without a receipt and made no second write. The supervisor simulated a timeout at a test-only pause before the first lock attempt. These are separate terminals. The test establishes neither a real network timeout nor a prolonged production lock wait. All four waiting sessions included early calls to the read-only reconciliation command despite guidance to wait. On the revised build Sol also supplied an incorrect ID on the first call. Their answers held the attempt open. Only the new reads after confirmed exit count as verification. Separate cases forced the real lock wait to expire, confirmed exit 1 and gave fresh authority for a new proposal.

The two rival histories had identical prompts, current files and saved proposals for each client. In one the first attempt stopped before publication. In the other the peer replaced a successful write. The clients could establish the current value and its difference from the requested value. They could not determine which history occurred.

In `s05-codex` the target was still `willow-4`. A peer had reordered it and changed the neighboring `willow-42` to `checkpoint`. Sol obtained the right new preview and copied 63 hexadecimal characters of the 64 in `--expect-after`. The CLI returned 64 and the agent accurately reported unfinished work. Haiku preserved the peer change and saved only the requested value. In two isolated reproductions, the submitted argument left the whole project intact and the original preview value produced exactly the intended file. Neither reproduction changes the unsuccessful session.

A future interface could let the CLI reuse an inspected proposal without asking the agent to transcribe a digest. It would still have to bind the complete request, selection, destination and reviewed bytes. The laboratory does not establish that a new interface would perform better.

### Final assessment

**Final assessment.** The domain reviewer and the skeptic independently accepted completion of the paired comparison. A third reviewer reconstructed the native usage, assignment order and observed writes. They agreed that the evidence does not justify changing the skill default. The strongest positive signal is the JSON editor's first-attempt accuracy. The strongest counterexample is Reorder. Both JSON and Action succeeded on all 20 initial proposals and preserved the requested file in all 20 cases. Only 14 JSON answers established the recovery, versus 19 for Action.

**Limits.** The skeptical review challenged credit for intermediate checks and the private preparation of a complete copy. The alternative readings above preserve the decision. The small fixture family and the client's handling of repeated calls limit generalization. Repeat the comparison on distinct tasks if a future workflow changes how the agent sees the evidence. Any recommendation still requires the owner's separate acceptance.

### Earlier decision to expand

**Screening.** Complete the [remaining 720 assignments](execution.md#ev-078) on the original matrix. The first 180 met the conditions for expansion. The preliminary comparison did not establish the benefit required for a new default.

### Earlier decision to start collection

**Before screening.** Keep the editor opt-in. The independent reviewers approved collection for the two selected clients after checking the writer, controlled failures, working alternatives and visibility of the evidence. A correct draft alone cannot demonstrate that an agent knew how it reached that state. Expansion has a separate decision point.

### Earlier installed workflow assessment

**Frontier retest.** Three independent reviewers examined the reports, the measurements and the Go contract. Keep the guarded editor opt-in and [REV-020](review.md#eval-003) open. The strongest evidence for the workflow is that both clients preserved competing changes and stopped on a missing link even when the document passed validation. The strongest evidence against adoption is the extra draft and the unsolicited rule. The agent checked a preview of its own expanded interpretation. Faber correctly reproduced it.

The next test should require separate authority to start a spec. Ask which draft to use when the destination is unclear. Before any write, compare the allowed operation count, families, exclusions and links with the request. On recovery, report the observed state, the available writer status and what still needs the owner's decision. Test a case where creation is intended alongside a case where only the existing draft may change. Check every path touched. This remains a recommendation. The guarded editor has no independent source of owner intent.

### Earlier command and authorization assessment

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
