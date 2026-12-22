# ADR 0019 — A person approves with one command

- **Status:** Accepted
- **Date:** 2026-12-22

## 1. Context

An approval is the one step of the workflow that belongs to a person. ADR 0018 recorded it like any other edit: a scope and an operation in JSON, a preview, a publication and a reconciliation, each with digests to copy. Few people would type that, so the agent recorded the decision of its owner and the owner saw neither the exact text nor what had changed since the last time.

The protocol exists to compare a change with an instruction. An approval changes nothing that an instruction describes. What a person needs before deciding is different: which text it is, what is still open and what changed.

## 2. Decision

Add `faber approve <id>`. It takes the next decision that waits in a spec, first the requirements and then the plan. It shows the record, its open points and the lines that changed since the last approved text, and asks one question. It is the only way to record an approval. The `approve` operation leaves both editors.

Faber asks only when its input and output are both a terminal and `--json` is absent. Otherwise it never asks. It prints the complete call, which names the digests, the person and the place where they decided, so that an agent can record a decision that a person took somewhere else.

An approval covers the text that was shown. The command compares the digests again under the project lock and writes nothing if they differ. The date is the day of the run, and dates never decide whether an approval is accepted. Earlier approvals stay in the file.

**Amended by [ADR 0020](0020-one-list-of-fields.md).** The header shows only the latest approval. A comment keeps one line for each earlier one, so a damaged latest approval never gives way to an earlier one.

The approved text for the comparison comes from the Git history. The seal of the last approval identifies it exactly. Faber keeps no copy of its own. When Git does not have that text, or when an edit damaged the last approval or left none in the header, the command says so and never shows an empty list as no change. If someone removed only the latest of several approvals, the comparison starts from the last one that is left and names it.

An approved rule can change by hand before execution. The approval then no longer holds, and the next one shows the change. An amendment stays available when the record itself should keep the reason.

The command acts on a spec and not on one record, because the person asks what waits for them and not which file it is in. This is an exception to the grammar of [ADR 0006](0006-consistent-artifact-commands.md). It replaces the rule of [ADR 0018](0018-guard-record-authoring.md) that an approval goes through the edit protocol.

## 3. Alternatives considered

`faber requirements approve` and `faber plan approve` would follow the grammar and make the person work out which one comes next. Keeping the JSON operation beside the command would leave two ways to do the same thing and a second set of rules to test. Asking for a typed name or for the digest would add effort without proving anything. A signature or an account would prove identity, and Faber has neither keys nor a server.

## 4. Consequences

A person approves with one command and one answer. Approving by accident is easier, so the open points and the changes come before the question.

Faber records the decision and does not verify the person. An agent with a simulated terminal can answer, and `--by` accepts any name. The permission prompt of the agent's client remains the barrier. The approval commands are easy to recognise there.

A client that still sends the `approve` operation gets a refusal that names the command. `faber update` installs the matching skills.

The comparison depends on commits. A record approved and edited again before anyone commits it shows no comparison.

[ADR Index](./)
