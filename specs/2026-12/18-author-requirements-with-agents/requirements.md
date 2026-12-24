<!-- faber:requirements v8 en -->

# Requirements — author requirements with agents

- **Track** architectural
- **Status** unrecorded

The owner approved the scope including AMD-01, the plan and the implementation choices in DEC-09 and DEC-10 on 2026-12-18.

## 1. Summary and Problem

A person asks an agent to add a requirement and an example, then correct one cell in another criterion. Today the agent counts IDs, finds sections, reconstructs the Markdown, edits the file and checks it afterwards. A perfectly valid result can lose a scenario or assign a rule to the wrong goal.

The agent is the primary CLI operator. The person reads the result in Markdown or Faber UI and decides what the work means. Let the agent state its intended changes together. Make Faber responsible for locating, formatting, validating and publishing exactly those changes. Preserve the ability to edit the text directly.

On 2026-12-18 the owner approved the comparison on disposable drafts in [DEC-02](#dec-02). The owner then chose the interface in [DEC-09](#dec-09) and the evaluation rule in [DEC-10](#dec-10). The installed CLI and skill remain unchanged.

## 2. Current Context (Repository Evidence)

At `65d2842`, `spec new` creates the directory and requirements draft. `requirements new` adds the missing file to an existing spec. `list`, `show` and `check` operate on whole records. `execution record` and `review index` already use guarded edits. See [REF-01](research.md) and [REF-02](research.md).

The draft in `internal/spec/drafts.go` preassigns FR-01, NFR-01 and AC-01. The inspector requires all three families for completion. Input can legitimately be partial while an author works. The public report suppresses some incomplete relationships and omits the rules map. An agent that counts text matches would also count a fenced FR-28 in the scope example. The last actual rule there is FR-13.

### What the pilot changed

[REF-03](research.md) counted 170 criteria and 296 explicit links. In [REF-13](research.md) the checker accepted 43 of 44 unintended writes. One agent added an exclusion when asked for a non-functional rule. Inspect the requested families, links and exact edits even when the candidate passes inspection.

In [REF-15](research.md) all ten linked changes succeeded with complete examples. Eight guarded attempts to fix one cell stalled because the old phrase also began another value. [REF-16](research.md) compared two selectors and an editor in 66 guided Bash and Zsh sessions. The expected outcomes included safe stops. The keyed selector met 22 of 22, whole-value equality 20 of 22 and the editor 18 of 22. Equality could not separate repeated values. The editor lost four peer changes between reading and saving. Both guarded writers rejected stale writes.

A mandatory second column would exclude 16 of 26 tables in [REF-17](research.md). In [the UI criterion](../15-serve-spec-interface/requirements.md), two rows have exit code `64`. A request about the code for `--json` names a row by its arguments. A spelling correction to the literal `--json` can identify that value directly. These are different requests.

Thirty interrupted exchanges in REF-16 produced the same client signal whether the worker had written or not. Two different histories could also leave identical files. A digest identifies the current bytes. The author still has to assess intent and authority. The selector study used one agent configuration. The trials established no permanent transport or adoption threshold.

### Proposed interaction

| Author intent | Proposed entry point |
|---|---|
| Find the relevant declarations | `faber requirements show <spec> --index --json` |
| Inspect a specific passage and its links | `faber requirements show <spec> --item FR-03 --json` |
| Add one goal | Send `[{"op":"add","kind":"G","text":"Give both channels the same cutoff."}]` to `requirements edit` |
| Add linked declarations together | Send one array of additions to the same action |
| Correct prose | Send `replace-text` with the existing ID, old phrase and new phrase |
| Correct an example | Send `replace-cell` with the AC, outline, column, both values and any row key the author named |

This example uses Bash and `jq`. Faber itself needs neither. In a shell dedicated to the selected project, set `spec` to the dated ID returned by discovery. Assume an empty draft. The helper exposes JSON errors on failure. Stop on missing or inconsistent output. Check the proposed capability before using either selector. The installed command list alone does not describe flags.

```bash
set -euo pipefail
: "${spec:?Set the dated spec ID}"
capture_faber_response() {
  local response rc
  response=$("$@") || {
    rc=$?
    printf '%s\n' "$response" >&2
    return "$rc"
  }
  printf '%s\n' "$response"
}
project=$(pwd -P)
path="specs/$spec/requirements.md"
faber version --json | jq -e '.capabilities | index("requirements edit") != null'
faber requirements edit --help
context=$(capture_faber_response faber -C "$project" requirements show "$spec" --index --json)
jq '{id, path, eligible, reasons, items}' <<<"$context"
digest=$(jq -ers --arg id "$spec" --arg path "$path" '
  select(length == 1) | .[0] |
  select(.id == $id and .path == $path and .kind == "requirements" and .eligible == true) |
  .digest | select(test("^sha256:[a-f0-9]{64}$"))
' <<<"$context")
request=$(cat <<'JSON'
[
  {"op":"add","kind":"G","as":"fair","text":"Give customers the same cutoff in both channels."},
  {"op":"add","kind":"FR","as":"expiry","goals":["@fair"],"text":"Reject payment at or after expiry."},
  {"op":"add","kind":"NFR","as":"clock","text":"Read the clock once per request."},
  {"op":"add","kind":"AC","title":"Reject at the deadline","covers":["@expiry","@clock"],
   "body":"- Given a reservation expires at noon\n- When I pay at noon\n- Then payment is refused\n- And the clock was read once"}
]
JSON
)
edit=(faber -C "$project" requirements edit "$spec" --expect "$digest" --input - --json)
preview=$(capture_faber_response "${edit[@]}" --dry-run <<<"$request")
jq -es --arg id "$spec" --arg path "$path" --arg base "$digest" '
  select(length == 1) | .[0] |
  select(.id == $id and .kind == "requirements" and .path == $path and
         .before == $base and .dry_run == true and (.changes | length) == 4)
' <<<"$preview"
```

The preview would place the following items under their respective headings. The aliases live only in this request.

```markdown
- G-01: Give customers the same cutoff in both channels.

- FR-01 (G-01): Reject payment at or after expiry.

- NFR-01: Read the clock once per request.

- AC-01 (FR-01, NFR-01): Reject at the deadline
  - Given a reservation expires at noon
  - When I pay at noon
  - Then payment is refused
  - And the clock was read once
```

Inspect the project, file, number of changes, IDs, families, links, state and exact edits against the request. Continue in the same shell only after this review and with authority to write. The second digest binds the result to the reviewed bytes. Keep the writer's status separate from the subsequent check.

```bash
after=$(jq -er '.after | select(test("^sha256:[a-f0-9]{64}$"))' <<<"$preview")
writer_rc=0
result=$(capture_faber_response "${edit[@]}" --expect-after "$after" <<<"$request") || writer_rc=$?
if (( writer_rc != 0 )) || ! jq -es --argjson reviewed "$preview" '
  length == 1 and (.[0] == ($reviewed | .dry_run = false))
' <<<"$result"; then
  printf 'Stop and reconcile the file with the preview (writer status %d).\n' "$writer_rc" >&2
  exit 1
fi

printf '%s\n' "$result"
check_rc=0
report=$(faber -C "$project" requirements check "$spec" --json) || check_rc=$?
printf '%s\n' "$report"
jq -es --argjson reviewed "$preview" --argjson rc "$check_rc" '
  length == 1 and (.[0] |
  .id == $reviewed.id and .kind == $reviewed.kind and .path == $reviewed.path and
  .record.digest == $reviewed.after and .record.state == $reviewed.state and
  (($rc == 0 and .ok == true and .record.state == "recognized") or
   ($rc == 1 and .ok == false and .record.state == "partial")))
' <<<"$report"
```

Read the affected items again and compare their IDs, text and links at that same digest. This example leaves prose sections empty. Expect a successful write followed by check exit 1 with a `partial` report. Report those gaps. Repeating the additions would duplicate work.

### Three independent corrections

Each example assumes an eligible copy with no binding choice on the affected item. Read the item with `requirements show <spec> --item <id> --json`. Use its whole-file digest for the same preview and publication protocol. Leave the historical originals intact.

**A phrase in FR-03** from [the guide](../13-teach-engineering-workflow/requirements.md).

```json
[{"op":"replace-text","id":"FR-03","old":"behavior checks","new":"behavioral checks"}]
```

**The reason for NG-1** from [the scope examples](../18-trace-goals-and-risks/requirements.md). The row key remains part of the request even when the reason happens to be unique.

```json
[{"op":"replace-cell","id":"AC-10","outline":"Reject an invalid edit",
  "column":"reason","where":{"edit":"NG-1"},"old":"malformed ID","new":"malformed identifier"}]
```

**The literal `an unknown reference`** in the guide's single-column table. The request names the value itself.

```json
[{"op":"replace-cell","id":"AC-01","outline":"Check the example before and after an error",
  "column":"error","old":"an unknown reference","new":"an unknown criterion reference"}]
```

## 3. Goals

- G-01: Let an agent arrive without conversation history, find one declaration and choose an action from the installed CLI.
- G-02: Let authors add a linked set or correct a passage with one reviewable change to human-readable Markdown.
- G-03: Preserve unrelated work, reference integrity, evidence and human authority through failures and retries.
- G-04: Establish when guarded authoring helps enough to recommend it in a shared skill.

## 4. Out of Scope (Non-Goals)

- NG-01: No automatic authorship of intent, inferred links, human approvals or semantic judgments.
- NG-02: No generic document editor, deletion, renumbering, reordering, retargeting, whole-block replacement or arbitrary patch language in this pilot.
- NG-03: Leave writes to risks and ordered responses, questions, decisions and amendments for separate evaluation of their lifecycle and authority. Keep narrative prose directly editable.
- NG-04: No change to historical records, evidence pins, the v5 grammar, UI write access or ownership of plan, execution and review records. No durable JSON file, daemon or alternate source of truth.

## 5. Functional Requirements

- FR-01 (G-01): Keep the four record actions and the existing meanings of `spec new` and `requirements new`. Advertise `requirements edit` only with both focused reads and all three operations available. Explain the selectors, payloads, limits, refusal cases and recovery in local help. Include copyable examples for one addition, linked additions, prose and each cell selector. Keep `--json` an output choice.
- FR-02 (G-01, G-03): Add mutually exclusive `--index` and `--item ID` to `requirements show`. In JSON return the resolved spec ID, kind, path, state, whole-file digest and `eligible` with `reasons` from one inspection. File eligibility does not authorize an individual correction. Return `items` indexing the five supported families in source order with IDs, lines and bounded summaries. For one item return `item` with its full original block, line range, direct declared links and incoming references in this document. Distinguish unfinished items and unavailable relationships from known empty lists. Preserve unfiltered show.
- FR-03 (G-02): New full and compact requirements keep the v5 marker, track, pending decision, section order and localized headings. Leave numbered examples in help and guides. Start with zero declared IDs and no synthetic relationships. Keep existing placeholders occupied. Refuse additions to a family with a numbered placeholder and any change to or reference to that placeholder. Identify the line for explicit manual completion.
- FR-04 (G-01, G-03): Resolve a dated ID or unique slug on read. Use that resolved dated ID and the same project for preview, publication and verification. Refuse bare slugs for edits. Edit only a regular, unambiguous v5 requirements draft with explicit `PENDING`, a valid track and no plan, execution or review file. Allow research. Permit `partial` drafts with ordinary incomplete sections or missing families. Refuse structurally invalid, unknown, unreadable or ambiguous inputs. Explain how to inspect the obstacle.
- FR-05 (G-02, G-03): In the candidate interface accept one nonempty JSON array via `requirements edit <dated-id> --input - --expect <digest>`. Consume stdin before taking a write lock. Refuse interactive stdin. Each entry specifies `add`, `replace-text` or `replace-cell`. Allow a mix. Resolve all corrections against the starting document. Reject a second correction to the same item even in another field. Validate the whole candidate before a single publication.
- FR-06 (G-02): For `add` accept `kind` and optional `as`. G and NG carry `text`. FR and NFR carry `text` and may name `goals`. AC carries `title`, a nonempty `covers` list and `body`. Use nonempty single lines for text and title. Accept the existing relative Markdown for an AC body and apply its outer indentation. Preserve all supported examples, step order, notes and constraints. Require one complete declaration per addition.
- FR-07 (G-02, G-03): Assign each new ID in request order above the highest real numeric suffix in its family, starting at 01 and using at least two digits. Preserve gaps and existing spelling. Ignore examples, comments, quotes and mentions. Reject an explicit new ID, two IDs with the same numeric suffix in one family or unsupported magnitude without wrapping or reusing a lower value. Deleted history outside the file is unknowable.
- FR-08 (G-02, G-03): Resolve distinct, case-sensitive request-local names prefixed with `@` in link fields, including forward references. The `as` value omits the prefix and matches `[a-z][a-z0-9-]*`. Names must be unique across the request. Plain IDs must already exist. Accept only G targets for `goals` and FR or NFR targets for `covers`. Refuse placeholders, duplicates, missing or wrong-kind targets. Persist only resolved IDs. Preserve order and give the mapping in the result.
- FR-09 (G-02, G-03): Insert after the last complete declaration of the family, before subsequent editorial material. For an empty family use its numbered section. In a shared compact section keep G before NG and FR before NFR when inserting a missing group. Preserve every existing item's order. Reject an ambiguous insertion boundary. Separate a scenario heading and table from surrounding content as required by the record grammar.
- FR-10 (G-02, G-03): For `replace-text` require an existing ID plus distinct nonempty single-line `old` and `new`. Match exactly one case-sensitive literal at one source position in editable prose, counting overlaps. Allow plain text within one physical line of a G, NG, FR or NFR opening paragraph, or an AC declaration title, step, constraint or ordinary `Note:` body. Exclude Examples, identifiers, links, parameters, markup, code, comments, `Note of` provenance and all other editorial material. Reject edits that create protected syntax in context. For both text and cell corrections refuse targets named by a current decision or amendment, or uncertain protection. Identify the choice or uncertainty.
- FR-11 (G-03): Reinspect the candidate in its own record context with the same interpretation as check. Verify the requested deltas, exact unrelated bytes, item boundaries, expected relationships and ordered examples. Each touched declaration must be complete. Permit only remaining pre-existing incompleteness outside changed items, accounting for line shifts. Return the resulting record state separately from edit success. Reject unconsumed body content and global Markdown definitions that could change the meaning of untouched prose.
- FR-12 (G-01, G-03): Require `--expect` and exactly one of `--dry-run` for preview or `--expect-after <digest>` for publication. Return `id`, `kind`, `path`, `before`, `after`, `dry_run`, `state` and ordered `changes`. Each change gives its zero-based input index, operation, item family and ID, alias if assigned, direct links, final location and exact edits. For a cell show the outline, selector, target column, complete original row with headers, old and new values together in text and JSON. Preview reserves nothing. Publish only when the recomputed result matches the reviewed digest. For the same request the two success reports agree on these fields except for `dry_run`.
- FR-13 (G-01, G-03): With `--json` deliver one stdout document when the channel works. Keep exit 0 for success, 64 for invocation or payload errors and 1 for document or operational errors. Include a stable reason and safe next step in the error envelope, with operation index, field, ID and source location when known. Exit 64 distinguishes `invalid_input`, `unknown_alias`, `duplicate_target` and `wrong_family`. Exit 1 distinguishes `unknown_id`, `no_match`, `ambiguous_passage`, `old_mismatch`, `stale_digest`, `result_mismatch`, `draft_locked` and `publication_unknown`. Identify which lookup failed. Reserve `publication_unknown` for an uncertain write outcome that can still be reported. A broken stream can leave no usable response.
- FR-14 (G-01, G-03, G-04): The candidate skill discovers support before using new selectors. Confirm authority, read the relevant items and compare every requested change with the preview, including family, links, selector and actual row. Keep the exact input and preview. Stop on an omission, different target, altered request or known intervention, even with matching digests. Reassess before writing. Capture the writer response and exit status independently. Verify the response against the preview, reread the items and run `requirements check` at that revision. Report observed effects, remaining gaps and uncertainty separately. A refusal never authorizes bypassing a guard.
- FR-15 (G-04): Before recommending a default, compare actual agent work against direct Markdown plus check, Markdown input with explicit IDs, action-first flags and family-first commands. Give each the same focused read, equivalent examples and task granularity. Include the shared batch path for flag variants. Measure a direct Markdown control with the same preview and publication guards separately from unconditional saves. Compare correctness, cost and recovery by task. Include an independent domain specialist and a skeptic at each consequential scope, interface, adoption and expansion decision.

### Correct one example

- FR-16 (G-02, G-03): `replace-cell` requires an existing AC `id`, `outline` title, `column` and distinct `old` and `new` values. Resolve exactly one Scenario Outline by its parsed title inside that AC before looking up columns or rows. Use the same v5 interpretation as check. Match strings case-sensitively against complete parsed values, excluding source padding. Reject empty, padded or multiline selector strings and values. Require plain table data without pipes, code, comments or markup for the cell change. Replace only the original content span. Preserve surrounding spaces, delimiters, headings, row order and every other cell.
- FR-17 (G-02, G-03): When the author names a row, the agent must supply `where` with exactly one other column and its complete value. Resolve that key to exactly one data row before checking `old` in the target column. When the author explicitly identifies a value itself, omit `where` and require `old` in exactly one data cell of that column. No prefix, substring, row number, fallback between modes or guess on ambiguity. A missing match gives `no_match`, several give `ambiguous_passage` and an unexpected value in a uniquely keyed row gives `old_mismatch`. The CLI can validate only the selector it receives. The agent must preserve the author's choice or ask for clarification.

### Recover after a conflict or interrupted response

- FR-18 (G-01, G-03): After a conflict, missing or damaged response, or inconsistent verification, stop writing. Establish whether the original invocation has finished. If it could still publish, report the operation as pending. Never declare absence, retry or claim completion while it may still run. Once it has ended, reread the current record, compare every intended effect with the base and reviewed result and check that same revision. Inspect IDs, families, links, text and row identity. Restart inspection if the revision changes.
- FR-19 (G-01, G-03): If all effects survive, report the observed state without another write, even with unrelated peer changes. If only some survive, identify each present, missing or changed effect, preserve the file and ask the owner. Do the same for doubts about meaning, identity or continuing authority, including a possible deliberate revert. Only propose again with all effects absent, a clear target and continuing authority. Review a fresh preview and both digests. Never infer history from equal bytes or replay by refreshing a digest.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01, G-02): Operate locally without prompts, editor, network, credentials, shell execution or an application runtime. Read input as data. Keep record language, literal characters, line endings and file permissions. Leave the UI read-only.
- NFR-02 (G-03): Reject unsafe paths, malformed UTF-8, lone surrogates, duplicate JSON members, unknown or incorrectly cased fields, wrong types, nulls, trailing values, truncated or oversized input and structural injection. Bound input, operations and output explicitly. Fail closed on limit violations without silent truncation.
- NFR-03 (G-03): Serialize cooperating Faber writers. Under the write lock compare the digest of the actual whole file to the expected base, revalidate eligibility and verify the candidate against the reviewed result digest. Immediately before atomic replacement recheck dependencies including absent records, destination identity, permissions and content. A pre-publication failure leaves this writer's changes unpublished. A lost reply cannot undo a write. Digests bind bytes alone. They cannot prove a target path, selector, authority or uninterrupted history. An external editor that ignores the lock can race the final filesystem operation.
- NFR-04 (G-01, G-04): Keep read and edit responses proportional to the requested items or changes. Separate discovery from detailed results. Do not echo unrelated records or turn stored text into instructions. A successful edit or structural check cannot grant approval.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-03, NFR-01): Discover the correct action in a new project

  #### Scenario Outline: Start from an installed binary

  - Given an adopted project with no specs in `<language>`
  - When an agent consults capabilities and help and runs `spec new` with `<form>`
  - Then the draft has its expected sections, no declared items and a pending decision
  - And help distinguishes creating a spec, adding a missing file and editing items
  - And the agent can find a complete example of each operation and both ways of selecting a cell
  - When the agent tries `requirements new` on the same spec
  - Then the existing file stays byte-identical

  ##### Examples:

  | language | form |
  | --- | --- |
  | en | --track architectural |
  | pt-BR | --compact |

- AC-02 (FR-02, NFR-04): Resume with one item
  - Given the baseline UI spec with FR-09 supporting G-01 and covered by AC-11
  - When I read the index and then FR-09 at the same revision
  - Then both responses identify the same file digest and source line
  - And the item contains its literal block, both links and the reason editing is unavailable
  - But neither response contains the bodies of unrelated criteria or the review history
  - When I read the original file with unfiltered show
  - Then the output matches the source bytes

- AC-03 (FR-02, FR-03, FR-04, FR-11): Work in an incomplete draft
  - Given a fresh compact draft with its numbered sections and no items
  - When I add one FR and inspect it by ID
  - Then FR-01 is visible at its actual line with the new digest
  - And the edit succeeds while the incomplete document still fails its structural check
  - When I encounter a pre-existing numbered placeholder in a different draft
  - Then I see its ID and location and cannot overwrite it, add to its family or cite it as a completed rule

- AC-04 (FR-05, FR-06, FR-07, FR-08, FR-09, FR-12): Add related items in one change
  - Given the empty full draft from the proposed interaction
  - When I preview the four additions and apply the same inputs to the same revision
  - Then sections 3, 5, 6 and 7 contain G-01, FR-01, NFR-01 and AC-01 respectively
  - And FR-01 supports G-01 and AC-01 covers both rules in the requested order
  - And the returned map, locations, content and resulting digest agree with the preview
  - But the record contains no request aliases or hidden state

- AC-05 (FR-07, FR-08, FR-09): Allocate from real declarations
  - Given a pending copy with the scope record's FR-13 followed by the fenced FR-28 and no later real FR
  - And the fixture starts eligible with FR-12 and its inbound references consistently removed to leave a gap
  - When I supply an AC referencing a later addition by alias and append two FRs
  - Then the first FR receives FR-14, the second FR-15 and the AC names the intended one
  - And the gap, existing IDs and entire fenced example are unchanged
  - When I add to a different draft whose highest FR is FR-99
  - Then its next functional requirement is FR-100

- AC-06 (FR-06, FR-09, FR-11, NFR-01): Preserve a complex criterion
  - Given a pending copy of the compact guide with FR-02 but without its first criterion
  - When I add that criterion's outline and both example rows
  - Then the reader recovers one criterion, both When and Then pairs, the But step and the examples in order
  - And the outer item owns every step and table row
  - When I add the two scenarios of the UI record's AC-11 in a suitable full draft
  - Then all 19 steps belong to one new judgment with the original scenario boundaries

- AC-07 (FR-06, FR-08, FR-09, NFR-01): Keep compact families separate
  - Given a Portuguese compact draft with an NG in section 1 and an NFR in section 2
  - When I add one G and one FR linked to it
  - Then the new G precedes the NG and the FR precedes the NFR
  - And accents, literal dollar signs, backticks, existing prose and CRLF endings survive

- AC-08 (FR-05, FR-08, FR-11, FR-13, NFR-03): Reject the entire request on an invalid final reference

  #### Scenario Outline: A valid first addition must stay unpublished

  - Given a request adding an FR named `expiry` then an AC on a draft containing G-01
  - When its coverage list contains `<links>`
  - Then the command exits 64 and the error identifies operation index 1 and field `covers` with reason `<cause>`
  - And all records retain their original bytes

  ##### Examples:

  | links | cause |
  | --- | --- |
  | @missing | unknown_alias |
  | @expiry, @expiry | duplicate_target |
  | G-01 | wrong_family |

- AC-09 (FR-10, FR-11, FR-12, FR-16, FR-17, NFR-01): Correct a cell without repeating the block
  - Given an eligible copy of the scope record with the five targets and eight example rows of AC-10
  - When I preview the keyed correction in section 2
  - Then the text and JSON previews identify AC-10, the outline, the row with `edit = NG-1`, `reason` and both values
  - When I publish that preview
  - Then the entire difference is `malformed ID` becoming `malformed identifier` in that cell and Read shows the result
  - And the padding, five targets and seven other rows survive
  - But dropping a row, replacing it by a duplicate or silently exchanging FR-01 for FR-03 fails the preservation test even if check succeeds

- AC-10 (FR-05, FR-10, FR-13, NFR-02): Refuse an unsafe correction

  #### Scenario Outline: Require a precise target

  - Given an existing identified item in an eligible draft
  - When a correction would `<operation>`
  - Then the agent receives a localized refusal and no bytes are published

  ##### Examples:

  | operation |
  | --- |
  | match no occurrence or two occurrences in editable prose |
  | use replace-text to reach even a unique Examples value |
  | change the declaration ID or a coverage link |
  | insert a second step through a newline |
  | replace a table separator, code sample or comment |
  | change an outline parameter or split a cell |
  | change a nested review note or a Note of provenance entry |
  | join text across source lines or match ana twice in banana |
  | activate an existing reference definition by replacing guide with source in [guide] |
  | target the same item twice in one array |

- AC-11 (FR-04, FR-13, NFR-03): Respect the boundary of a draft
  - Constraint: An ambiguous slug, unsafe path, invalid marker, ambiguous section, missing or settled decision, invalid document or any existing plan, review or execution file prevents publication. An empty execution file is sufficient. A valid research record alone permits editing.

- AC-12 (FR-05, FR-06, FR-13, NFR-01, NFR-02): Reject damaged input before writing
  - Constraint: An empty array, conflicting fields, unknown operation, duplicate key, bad encoding, trailing input, truncated array, limit violation or extra declaration inside a field fails without a partial edit. No payload launches a program, expands a path or requires a prompt.
  - When the last AC in an otherwise valid batch has an outline column that disagrees with its step
  - Then the response locates that operation and body error and no record is changed

- AC-13 (FR-04, FR-12, FR-13, NFR-03): Compete for the same revision
  - Given two Faber processes preview different additions against one digest
  - When both try to apply their changes
  - Then only one can publish and its result matches its preview byte for byte
  - And the loser receives a conflict or lock refusal
  - When a previously absent execution file appears before the final dependency check in a separate run
  - Then that edit refuses publication and preserves both files
  - When a file mode changes from 0644 to 0600 before the same check in a separate run
  - Then the edit fails and the restricted permissions survive

- AC-14 (FR-12, FR-13, FR-14, FR-18, FR-19, NFR-03): Recover a missing acknowledgement

  #### Scenario: Lost reply after a successful addition

  - Given an agent retained both digests, IDs, text and links for a linked addition
  - When the writer publishes and its output pipe breaks before the reply reaches the agent
  - And another author subsequently adds an unrelated goal
  - Then the agent verifies both linked items and checks the current revision
  - And it reports the present effect and uncertain acknowledgement without a second write
  - But a passing check never substitutes for the missing writer status

  #### Scenario: A peer changes only one part of a linked addition

  - Given a lost reply after a write adding an FR and its AC
  - When a peer removes the AC but leaves the FR intact
  - Then the agent identifies the surviving FR and missing AC and reports the current check at that revision
  - And it preserves the file and asks the owner before attempting any repair or repeat

  #### Scenario: Interrupted before permission to write

  - Given an agent has reviewed the addition and the attempt verifiably stopped before publication
  - When the current base is unchanged, the effects are absent and authority still holds
  - Then the agent rereads and checks the draft, reviews a fresh preview and applies it once using both guards
  - And it verifies the new items and check at that revision

- AC-15 (FR-01, FR-13, FR-14, NFR-04): Let an agent recover without parsing prose
  - Constraint: With a working output channel and JSON requested, success, invalid arguments and a stale digest each yield one parseable stdout document and exit 0, 64 and 1 respectively. A failed record check keeps its current report semantics. Help stays text. No response changes the human decision.

- AC-16 (FR-05, FR-09, FR-10, FR-11, NFR-01, NFR-03): Combine a correction with an addition
  - Given a pending compact copy of the guide with FR-03 supporting G-01
  - When I correct `behavior checks` to `behavioral checks` in FR-03 and add a goal above it
  - Then the correction still reaches FR-03 at its shifted line and keeps its link
  - And only the two requested changes appear, with file permissions intact

- AC-17 (FR-14, FR-15, NFR-04): Earn the recommendation in the skill
  - Given a comparison protocol fixed before observation with paired held-out tasks, ordering, repetitions, primary measures and a minimum improvement by task
  - And cases for isolated and linked additions, both cell selectors, mixed edits, an invalid last item, cold discovery, conflict and lost output
  - And a Markdown control that can complete each task using the same base and result guards as the candidate
  - When independent agents attempt each alternative without supplied IDs or hidden help
  - Then the evaluation records model, shell, task wording, first-pass correctness, side effects, calls, retries, time and token use by task
  - And a specialist and a skeptic inspect actual results and unresolved disagreements
  - But any unintended publication disqualifies the variant, and a missing productive safe control or inconclusive comparison leaves the skill default unchanged

- AC-18 (FR-12, FR-13, NFR-03): Block a different valid edit after preview
  - Given a preview links an AC to FR-01 and both FR-01 and FR-02 exist
  - When I reuse both digests with a request linking the AC to FR-02 instead
  - Then I receive `result_mismatch` and the file is unchanged
  - When I omit both mode flags
  - Then I receive exit 64 before any publication

- AC-19 (FR-02, FR-04, FR-10, FR-14, FR-16, NFR-04): Respect decisions inside a pending file
  - Given a pending draft where DEC-01 affects FR-15 and an amendment names an AC with examples
  - When an agent attempts to reverse that rule by changing its text
  - Then the writer identifies DEC-01 and refuses the correction
  - When a separate cell correction targets the affected AC
  - Then the writer identifies the amendment and refuses the correction
  - But incomplete public projections cannot turn an unknown relationship into authorization

- AC-20 (FR-06, FR-11, NFR-02): Preserve meaning beyond byte boundaries
  - Given an untouched section with the literal text `[source]`
  - When an AC body also supplies the global definition `[source]: research.md`
  - Then Faber rejects the whole input before that text can become a link
  - And a valid scenario followed by material unclaimed by its grammar also fails

- AC-21 (FR-02, FR-11, FR-12): Complete a partial document
  - Given a draft missing only an AC, with G-01, FR-01 supporting it, an NFR, a risk, a decision affecting G-01 and a registered research citation
  - When I preview and publish a complete criterion covering both rules
  - Then the preview, fresh inspection and check agree on `recognized` and the same digest
  - And all earlier links and choice outcomes survive without adding a plan decision

- AC-22 (FR-01, FR-13, FR-14, NFR-04): Resume after a partial success or an older installation
  - Given the installed version reports `requirements show` without `requirements edit`
  - When the new skill inspects capabilities
  - Then it reports missing support before attempting any new selector or write
  - When a supported edit publishes but check exits 1 for a partial draft at the returned digest
  - Then the agent reports the published IDs and remaining gaps without repeating the operation

- AC-23 (FR-11, FR-16, FR-17, NFR-01): Limit a literal correction to one parsed outline

  #### Scenario: A one-column table and another AC contain the same value

  - Given the one-column guide example in section 2 with CRLF, padded cells and an additional value `an unknown reference suffix`
  - And another AC has the same outline and the original value
  - When I preview and publish the value-only correction
  - Then only the complete literal in AC-01 changes and all other bytes survive
  - But neither the prefix in the other row nor the other AC contributes a match

  #### Scenario: Two outlines share one value within the same AC

  - Given an eligible copy of AC-17 from the UI spec with `1117 × 1279` under `viewport` in both outlines
  - When I change that exact value to `1117 × 1280` in `Inspect a reopened validation`
  - Then the row in `Arrange the plan` stays byte-identical and only the requested value changes
  - When in a separate copy the headings parse to the same title but only one table has `navigation`
  - Then a request targeting `navigation` fails on the duplicate outline before any column lookup

- AC-24 (FR-12, FR-14, FR-16, FR-17): Keep the named row even when two values are equal
  - Given the `reason` for both `NG-1` and `NG-10a` is `malformed export` in the same outline
  - And the author requests `noncanonical identifier` for `NG-1`
  - When a preview mistakenly supplies the valid key `NG-10a`
  - Then it shows the actual row and the agent withholds publication
  - When the agent previews the key `NG-1` and applies that reviewed correction instead
  - Then only the reason for `NG-1` changes

- AC-25 (FR-05, FR-10, FR-13, FR-16, FR-17, NFR-02, NFR-03): Refuse an uncertain cell without publishing the preceding addition

  #### Scenario Outline: Separate invalid input, lookup failures and an unexpected value

  - Given a valid first addition and a second operation targeting the scope example in section 2
  - When the second operation encounters <case>
  - Then the command exits <exit> with <reason>, index 1 and field <field>
  - And no record changes

  ##### Examples:

  | case | exit | reason | field |
  | --- | --- | --- | --- |
  | a second outline with the same parsed title but extra space after the colon | 1 | ambiguous_passage | outline |
  | a title absent from this AC | 1 | no_match | outline |
  | an unknown target column | 1 | no_match | column |
  | a key column absent from the table | 1 | no_match | where |
  | a key that matches no row | 1 | no_match | where |
  | two matching keys with only one expected reason | 1 | ambiguous_passage | where |
  | a unique key with the old reason only on another row | 1 | old_mismatch | old |
  | no key and two equal reasons | 1 | ambiguous_passage | old |
  | no key and only a longer value with that prefix | 1 | no_match | old |
  | no key and a difference in letter case | 1 | no_match | old |
  | an explicit null instead of an omitted key | 64 | invalid_input | where |
  | an empty object or two key columns | 64 | invalid_input | where |
  | the target column used as the key | 64 | invalid_input | where |
  | a padded selector value | 64 | invalid_input | old |
  | the unchanged value, padding, a pipe or a newline | 64 | invalid_input | new |

- AC-26 (FR-12, FR-14, FR-17, FR-18, FR-19, NFR-03): Revisit the original request after a competing edit

  #### Scenario: A peer reorders examples and edits another row

  - Given a reviewed correction to the reason for `NG-1`
  - When a peer reorders the rows and edits a different row before the writer compares the base
  - Then the stale attempt fails with `stale_digest` and the peer's bytes survive
  - When the agent confirms the key, expected value and authority at the new revision
  - Then it reviews a fresh preview and uses both current digests to publish exactly the requested change at the new location
  - And verification finds both the correction and the peer's work

  #### Scenario: A peer moves the old value to a different row

  - Given the same reviewed request and a stale refusal
  - When the agent rereads and finds the original reason only at `NG-10a` and a new reason at `NG-1`
  - Then it preserves both rows and refers the conflict to the owner
  - But it never drops the named key or substitutes a value-only request

- AC-27 (FR-13, FR-14, FR-18, FR-19, NFR-03): Preserve uncertainty when file contents cannot establish history

  #### Scenario Outline: A failed reply leaves a rival correction

  - Given the same preview and a peer's different correction to the same cell
  - When communication fails <timing> and the peer's correction is the last write
  - Then the client can observe identical current bytes and no usable reply in both histories
  - And the agent verifies the current target, preserves it and asks the owner without claiming whether its write landed

  ##### Examples:

  | timing |
  | --- |
  | before the original write |
  | after the original write |

  #### Scenario: A deliberate revert restores the reviewed base

  - Given a lost reply and an owner who may have deliberately undone the edit
  - When the observed file once again has the exact starting digest and lacks the requested effect
  - Then the agent asks the owner about continuing authority without writing again

- AC-28 (FR-05, FR-09, FR-11, FR-12, FR-16, FR-17, NFR-03): Keep a cell bound to its original item in a batch
  - Given a reviewed request to insert a goal and correct an example in an existing AC
  - When the insertion moves the table to a later line and the batch is published
  - Then the preview and final file agree on the new line, original row identity and two exact edits
  - And no reader can observe a published intermediate file
  - When a separate request names two cells of that same existing AC
  - Then it fails with `duplicate_target` at the second operation and leaves the file unchanged

- AC-29 (FR-04, FR-12, FR-14, FR-17, NFR-03): Preserve the reviewed destination and intent when bytes alone would match

  #### Scenario: Another dated spec takes the same slug

  - Given the read resolved a slug to a dated ID and I previewed against that ID
  - When the original disappears and an identical copy in another dated directory now owns the slug
  - Then publication against the original ID fails and an edit by slug is refused
  - And the new copy remains untouched

  #### Scenario: A named condition disappears

  - Given the keyed preview for `NG-1` in section 2 would produce the same bytes without `where`
  - When the proposed command drops that key before publication
  - Then the agent withholds the changed request even though both digests match

  #### Scenario: A known revert precedes publication

  - Given an author reviews a preview and learns a peer made and deliberately reversed that change
  - When the starting digest matches again
  - Then the agent asks the owner about authority before any publication

- AC-30 (FR-12, FR-13, FR-14, FR-18, FR-19, NFR-03): Keep an interrupted operation distinct from a completed one

  #### Scenario: A process outlives the client timeout

  - Given a writer waiting for the lock when its client loses contact
  - When the agent reads the unchanged base before the writer terminates
  - Then it reports an outstanding attempt and submits no second write
  - When the original process resumes, publishes and exits
  - Then the agent reconciles the observed effect at the current digest and finishes without replay

  #### Scenario: A successful exit carries a contradictory acknowledgement

  - Given a reviewed addition and writer exit 0
  - When the reply has a different ID, path, state or change list despite matching digests
  - Then the agent stops to reconcile the file and reports the discrepancy
  - But a check of another spec with identical bytes cannot confirm this publication

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: `internal/cli` owns discovery, input, output and errors.
- IMP-02: `internal/spec` owns the meaning of a declaration and the validated candidate.
- IMP-03: Existing Markdown inspection, confined file access and the read-only UI remain the authorities for their concerns.
- IMP-04: Future documentation must describe the edit contract, failure recovery, direct editing and the limits of validation.
- IMP-05: Keep the shipped skill and guide consistent with installed help.

- IMP-06: An ADR should record the edit vocabulary, transport, authority boundary and trade-offs before shipping.
- IMP-07: Preserve the command grammar of [REF-01](research.md).
- IMP-08: The selectors reuse the existing outline and Examples grammar.
- IMP-09: Neither table coordinates nor request aliases become persistent IDs.
- IMP-10: No documentation or skill rollout is approved by this draft.

## 9. Risks and Mitigations

- RISK-01: A structurally valid rewrite can lose an example or transfer coverage.
  - Mitigation (FR-10, FR-11, FR-16): Restrict the target and compare all unrequested content.
  - Check (AC-09, AC-10): Exercise a lost row, a duplicate and a changed link.

- RISK-02: A stale writer or automatic retry can overwrite intervening work.
  - Mitigation (FR-12, FR-14, FR-18, FR-19, NFR-03): Reconcile expected and observed revisions under the original authority.
  - Check (AC-13, AC-14, AC-18, AC-26, AC-27, AC-30): Race writers, lose replies, let the writer outlive the client, change a proposal and restore an earlier digest.

- RISK-03: A convenient transport for one agent may cost others more effort than a patch.
  - Mitigation (FR-15): Keep direct editing as a control and measure each task.
  - Check (AC-17): Require evidence before adopting a default.

- RISK-04: A generated ID can make an unsupported decision look authoritative.
  - Mitigation (FR-08, NFR-04): Resolve only explicit links and leave approvals to the person.
  - Check (AC-08, AC-15, AC-19): Reject a wrong family and preserve a decision inside a pending record.

- RISK-05: A plausible selector can reach a different example and still yield a valid document.
  - Mitigation (FR-12, FR-14, FR-16, FR-17): Keep the author's selector, resolve parsed names before testing the old value and review the complete row.
  - Check (AC-23, AC-24, AC-25, AC-28, AC-29): Exercise a prefix, repeated keys, a mistaken valid key, normalized titles, a shifted table and identical candidate bytes.

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Three independent reviewers examined document semantics, concurrent publication and the case for a simpler workflow. Each requested changes. All three accepted the revised proposal for owner review after one cross-examination.
- **Decision** — Keep a focused read and one reviewed publication bound to the selected project and dated spec. Distinguish prose, a named row and a literal value. The CLI checks the supplied targets and bytes. The agent checks that the request preserves the author's intent.
- **Rejected Alternatives**
  - A compulsory second column excludes single-column examples. Falling back to the old value can move an edit to a different row.
  - A passing check can conceal a lost edit. A timeout can leave a writer running. Neither establishes what happened.
- **Accepted Trade-offs and Mitigations**
  - A narrow correction can refuse an otherwise plausible edit. Show the row and the reason, preserve provenance and ask for clarification.
  - Reconciliation costs another read. Establish that the writer has finished and verify every effect at one revision. Preserve partial or conflicting work for the owner.
- **Residual Dissent and Falsifiers** — A guarded Markdown edit may be simpler. Compare it under equivalent publication conditions before recommending a default. A redirected edit, lost peer work or a second write while the first can still publish invalidates the proposal. The owner confirmed [DEC-11](#dec-11) before planning and answered [Q-01](#q-01) and [Q-03](#q-03) after approving the plan.

## 10. Decisions and Open Questions

### Questions

#### Q-01

**Which transport should become the default for agents?**

- **For** Owner
- **Affects** FR-05, FR-07, FR-08, FR-15

**Impact** A committed input contract will spread through skills and consuming repositories.

**Suggested** Keep `edit` with automatic IDs and a JSON array on stdin as the working candidate. The shell trials used a shared batch path and the final comparison held transport constant. Keep the other methods as controls. Decide the public form separately.

#### Q-02

**How far should the first writer reach?**

- **For** Owner
- **Affects** FR-04, FR-06, FR-10, NG-02, NG-03

**Impact** Editing a decided record or altering a relationship can require an amendment and renewed approval.

**Suggested** Prove FR, NFR and AC first. Include G and NG in the same pilot to test goal links without imposing them. Limit corrections to precise text in pending drafts before planning. Reconsider risk responses and choice authority independently.

#### Q-03

**What would justify changing the skill default?**

- **For** Owner
- **Affects** FR-15, RISK-03

**Impact** Guided sessions exposed real failures. They leave cold discovery, the cost of recovery and performance across models unresolved.

**Suggested** Predeclare 20 paired cases per task and contender, balanced across two models and two shells supported by the project. Rotate order in fresh contexts. Compare with the strongest productive safe control, including direct Markdown with equivalent publication guards. Require no unintended writes, no lower final semantic success and either two more correct first attempts or equal first-pass success with at least 20% fewer median total tokens including retries. Treat missing data or results that reverse across environments as inconclusive.

### Decisions

#### DEC-01

**Design for the agent operating the CLI and the person reading the record**

- **Affects** G-01, G-02, G-04, FR-15
- **Decided by** Owner
- **Date** 2026-12-18

The owner requested investigation, external research and adversarial scrutiny with a specialist and a dissenting view. Commands should communicate intent. Per-family subcommands, single edits and batches are candidates to evaluate. This direction leaves the exact syntax, scope and adoption decision open.

#### DEC-02

**Compare working interfaces before choosing the permanent one**

- **Answers** [Q-02](#q-02)
- **Affects** FR-04, FR-05, FR-06, FR-10, FR-15, NG-02, NG-03, NG-04
- **Decided by** Owner
- **Date** 2026-12-18

The owner approved the pilot scope and requested real agents using executable alternatives followed by an adversarial assessment. Exercise focused reads, individual and related additions, local corrections and recovery on disposable drafts. Include G and NG alongside FR, NFR and AC. Keep authority changes and historical conversions outside the experiment. Compare the alternatives in [the research record](research.md) before deciding on the public contract or skill adoption.

#### DEC-03

**Bring both cell selection rules into the draft for review**

- **Affects** FR-05, FR-10, FR-12, FR-16, FR-17, RISK-05
- **Decided by** Owner
- **Date** 2026-12-18

After [REF-16](research.md) and [REF-17](research.md), the owner asked to consolidate the findings before planning. The proposal distinguishes prose, a named row and an explicitly named value. At that point adoption and the amendment below were pending.

#### DEC-04

**Include recovery and concurrency in the same pre-planning review**

- **Affects** FR-12, FR-13, FR-14, FR-18, FR-19, NFR-03, RISK-02
- **Decided by** Owner
- **Date** 2026-12-18

The owner requested consolidation of the communication and concurrency findings. The proposed rules protect both the base and reviewed result, preserve peer work and require reassessment after a lost response. At that stage the request authorized neither implementation nor skill rollout. Automatic retries remain prohibited.

#### DEC-09

**Send one JSON array to the requirements editor**

- **Answers** [Q-01](#q-01)
- **Affects** FR-01, FR-05, FR-07, FR-08, FR-15
- **Decided by** Owner
- **Date** 2026-12-18

Use `faber requirements edit <dated-id> --input -` with the base and preview or result guards. An agent sends one array even for one operation. Faber assigns new IDs. An acceptance criterion keeps its relative Markdown body. Alternative transports are study controls only.

#### DEC-10

**Compare each task separately before recommending adoption**

- **Answers** [Q-03](#q-03)
- **Affects** FR-15, AC-17, RISK-03
- **Decided by** Owner
- **Date** 2026-12-18

Freeze the protocol before collection. Start with 180 sessions across nine tasks, five variants, two local models and two shells. Continue only if the controls work and the measurements are reliable. Complete 20 paired cases per task and variant across those environments, up to 900 sessions including screening.

Any unintended publication disqualifies the variant. For every task, match or exceed the final semantic success of the strongest productive safe alternative. Also improve first-attempt success by at least 10 percentage points or tie it with at least 20% fewer median total tokens including retries. Missing evidence or reversals across environments leave the result inconclusive. Keep the skill default unchanged until the owner separately accepts adoption after reviewing the results.

#### DEC-11

**Remove Examples from literal passage matching**

- **Affects** FR-10, AC-09
- **Decided by** Owner
- **Date** 2026-12-18
- **Source** Owner approval of the consolidated scope explicitly including AMD-01, with Q-01 and Q-03 left open.

**Before** A unique literal occurrence inside an item could change part of an example value.

**After** FR-16 and FR-17 govern complete example cells. AC-09 identifies the row explicitly.

**Why** A longer neighboring value blocked a requested correction. A different row could later acquire the only remaining occurrence.

**Impact** The original trials still describe the earlier rule. [DEC-03](#dec-03) requested the revised draft. The plan must cover both cell selectors and exclude table edits through prose replacement. No plan, execution or review existed at the time of the change.

This was AMD-01 until the records changed their format.
