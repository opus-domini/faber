# Follow a spec in the browser

**The deadline test passed. Can checkout still accept an expired reservation?** Use `faber ui` to see which callers the test covered and what the reviewer found. The browser reads the Markdown in your checkout. It never runs a test or changes a record.

## Open the project

The [release binary](../getting-started/installation.md) includes the interface. From an [adopted repository](../getting-started/adoption.md), run this command to list the project's specs.

```bash
faber ui
```

To start on one spec, supply its full ID or a unique slug, as in `faber ui expire-stale-reservations`. If the port is busy, add `--port 0`. Open the printed address and leave the server running. The UI works offline and needs no documentation portal.

Check the project in the header. In a Git checkout you can also see the branch or detached commit when Git is available. The **Theme** menu offers **System**, **Light** and **Dark**. This guide uses the English labels. The interface follows the project's [specs language](../reference/cli.md#languages).

## Find work that needs attention

**Specifications** lists the newest specs first. Select **Date** to put the oldest first. Search by title or ID and narrow the results with the month, plan and review filters. Sorting and filtering cover every page.

For the [reservation lab](record-evidence.md#read-the-handoff), try `stale reservations`, the month you started it, **In progress** and **Not reviewed**. Select its title to open it. The Faber logo returns to the filtered list.

Before a team handoff, choose **Clear filters** and check the whole project.

| Question | What to check |
|---|---|
| Which plans have every item and final check marked but lack an approving review? | Choose **Complete** and **Not approved**. This includes unreviewed specs. [Scope and design approvals](../workflow/lifecycle.md) precede execution and are independent of these filters. |
| Which changes did a reviewer hold? | Choose **All plans** and **Changes requested** or **Blocked**. Expand the row to see the revision. Open the spec to see what is open. |

## Check the reservation rule

Open the lab after [recording the local result](record-evidence.md#record-the-result). On a narrow screen, use the back arrow above a detail to return to its list and filters.

In a medium window, press **Hide the list** beside the arrows of a detail in **Trace**, **Evidence** or **Review** to give the detail the whole width. It then says its place in the list and keeps the arrows at the top while you read. Press the button again to bring the list back. The browser keeps your choice. The button is absent where there is no list to hide, as with a single evidence entry or a single evaluation.

A long list shows its first rows and a button, such as **Show 12 more**, for the others. Back and Forward find it as you left it.

1. In **Overview**, compare what each record holds. **What is left** counts the three open plan items and both final checks. **Review** is locked because the lab has no evaluation.
2. Choose **Requirements** among the records. In **Read**, use **Sections** to find the acceptance criteria. Under `AC-01`, select `12:00:00` to see the steps say `reject`, then `11:59:59` for `accept`. **Show template** restores the placeholders. Selecting a row changes only that outline, leaving the address and review result unchanged.
3. Follow **Trace** beside `AC-01`. The thread goes from what the criterion requires to what validates it and what a review found. Validation `M01.VAL01` is marked and has evidence from the isolated test. Select `AC-02`. Its check for both callers, `M01.VAL02`, is open and has no evidence. Neither criterion has a result yet, so the list counts the validations marked for each.
4. Select `M01.VAL02` to open **Plan**. The `plan.md` line link opens the declaration in **Read**, where **Source** shows the Markdown. In **Plan**, choose **Open** for `M01` to see the work left to connect and test both callers and close the milestone.
5. **Evidence** shows `EV-001`, the only entry so far. Its title states the result, and the line below it says how many of its items it still proves. **Items it marked** leads to the task and the validation that share this result. Under **How it was checked**, read the line that passed, where the script caught an inclusive comparison at noon, and the limit below it.

![Trace shows the noon example selected for AC-01. Its planned check has one local test result and no review.](../assets/ui/reservation-trace.png)

**Handoff** · The rule passed in isolation. Checkout could still bypass it. Leave the row in storage and test both callers at all three times.

## Follow an expected impact

Open section 4 of the [reservation example](first-feature.md) in **Read**. `IMP-01` asks for documentation of the cutoff. Hover over its link to `FR-01` or use Tab to focus it. **Source rule** tells you which requirement led to this impact. From `FR-01`, **Source of** takes you back.

Choose **Trace** beside `IMP-01` or select **Impacts** above the list in **Trace**, where the first line counts the impacts that the plan names. Check the source rules, related choices and tasks under **Addressed by**. A task can address multiple impacts. Follow a task's ID to the work or its line number to the exact declaration. On a narrow screen, **Back to impacts** returns you to the list.

The lab has a complete plan with no task citing `IMP-01`. Expect **No planned response** even though `FINAL02` mentions the guidance. The author can decide whether to add a task when planning a future change. The missing link leaves the evidence, criterion coverage and verdicts unchanged.

| What you see | What it means |
|---|---|
| **No source rule declared** | The author gave no FR or NFR link for this impact. |
| **No plan yet** or **Incomplete plan** | There is no complete plan to check for a response. |
| **Invalid plan** or **Unable to inspect the plan** | Inspect the diagnostics and source where available. The response is unknown. |
| **No impacts** | Read the author's reason and follow its line to the requirements. |

Without a usable plan, **Trace** remains available for recognized requirements with active impacts. If the author declared no impacts, look for the reason in **Read**. If the requirements are invalid or in an unsupported format, inspect the source and diagnostics in **Read**. No interactive impact trace can be inferred.

## Follow a risk to its check

In the [reservation example](first-feature.md), open **Read** and select section 4 in `requirements.md`. `RISK-01` describes a row that outlives its deadline. The **Mitigation** row links to the rule and invariant. Select `FR-01`, then `G-01` to see the goal they support. Follow the links back or use the browser's Back button.

Select `AC-02` beside **Check** to preview the criterion. Open it in the document and follow **Trace** to the planned validation and its evidence. A passing result describes that example at the reviewed revision. A decision to accept the remaining consequence has its own author, date and wording.

Use the ID on the left of a goal, non-goal or risk to read its source. Hover or focus a link on the right to read the relationship and destination before opening it.

## Follow a point of the research

A [research](../project/specs.md#answer-one-question-first) opens in **Read** with its question, its answer and what the author did not cover. Each point shows its word, the sources it rests on under **Rests on** and the item that took it up under **Answered by**. Follow that ID to the rule, decision or task and read what it says about the point.

A point to fix, adopt or settle that no item cites is amber, and **What is left** in **Overview** counts it. The count stops when the owner approves the record that could answer it.

## Trace a decision

Open `requirements.md` in **Read**. **Status** gives the [state of the approval](../workflow/lifecycle.md#check-the-revision-before-advancing): before execution, an edit turns **Approved** into **Reopened**. When there is outstanding work on a choice, **Needs attention** lists its ID and state and links to the passage. A proposed default may still be open. A deferral shows the condition for returning to it. Draft questions of uncertain outcome stay in the document, outside current work.

Hover or focus a linked ID for its title. Follow the effective decision, even when it lives in `plan.md`. Follow an affected requirement to its acceptance criteria and use **Trace** for the validations and evidence. Back returns to the original link. The ID on the left opens the exact declaration in **Source**. A resolved finding alone says nothing about scope approval.

The server reads the directory it started with. Check the branch in the header when working in several checkouts. `faber -C <directory> ui --port 0` opens a separate listener for that checkout.

## Follow a repair through review

The lab ends before integration. The [service example](../workflow/review.md#record-a-verdict) illustrates two later evaluations on a project with both callers.

**Review** opens on the latest evaluation. The list goes from the newest to the first, and each row says what is still open or which evaluation resolved it. Select `EVAL-001`. Under its verdict, **Limits** says what the reviewer did not check. On revision `845afea`, `AC-01` passed and `AC-02` failed. Each evaluation keeps the verdict for its own revision. Find the latest in **Overview** or in the desktop header.

![Review shows EVAL-001, which blocked the change. AC-02 failed there and passed in EVAL-002, which also resolved the finding.](../assets/ui/reservation-review.png)

Select `REV-001` to see how checkout accepted a stale row. The line under its title goes from the evaluation that raised it to the repair and the decision that resolved it. **Findings** at the top of the list holds every finding of the spec, the open ones first.

In **Plan**, choose **Reopened** to find items reopened at least once, even those marked again. The choice appears when some items of the milestone were reopened and others were not. An item's **History** lists every entry that names it, from the newest, with its result and title. The entry that says where the item stands is open. Select an earlier one to read it in place. In **Evidence**, the newest entry comes first. One that a later entry answered says how many of its items it still proves, or which entry repaired it or took its place. Choose **Reopened** at the top of the list, a milestone in the menu below or **With findings** to narrow it. A reopening says under **Why it was reopened** which findings caused it and leads to their evaluation. **Repaired by** leads to the entry that answered it.

Recording a fix leaves the finding open. The [second evaluation](../workflow/review.md#close-the-loop) lists `REV-001` under **Earlier findings** as resolved. Under **Criteria**, `AC-02` was checked on `37a1ee3`, and `AC-01` was carried from the evaluation that checked it. The reason stands under each of them. In a longer review, select a criterion to read it. CI still needs its own evidence.

## Return to the same place

Select an item or event before copying the address. A teammate can reuse the path and query on their own server to open the same selection and filters. Include the revision in the handoff because each server reads its own checkout.

**Auto** checks for changes every 30 seconds by default while the tab is visible. Returning to the window or choosing **Read again** also refreshes it. If a refresh fails, the previous data and time stay visible. If a view locks, check the record states in **Sources**. Each diagnostic links to its line in **Read**.

The [local server](../reference/cli.md#faber-ui) listens on `127.0.0.1`. Choosing a spec only sets the opening page. Other local processes can read all the project's specs while the server runs. Stop it with Ctrl+C when you finish.
