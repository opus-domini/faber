# Application architecture and engineering harness

> Architectural track · 2026-12-11 · Baseline v0.3.0
> The maintainer approved the five-part proposal in the initiating conversation, including implementation, adversarial review, publication and a new release. This record captures that scope.

## 1. Summary and problem

Repeated Go projects taught their author which practices should travel. The CLI ships those practices, yet a reader has to assemble the architecture and the working method from scattered instructions. Both deserve a worked example.

## 2. Current context

The starter calls operational health a domain. The evolution guide suggests growing `storage.Store`, so changes to a business query can break unrelated health doubles. The degraded test checks only the HTTP status. Review describes a web build as read-only even though it replaces embedded assets. Adopted repositories can share the harness while choosing different package layouts and Make recipes.

## 3. Goals

Teach how a project and a human-led development session evolve together. Give each decision a counterexample and a check. Keep the small starter useful on its own.

## 4. Non-goals

No migration of consumer applications, business features in every starter, framework, new CLI mode, universal folder hierarchy, session database or automatic permission to publish.

## 5. Functional requirements

- FR-01. Explain the origin and present two connected learning paths while preserving create, adopt and upgrade entry points.
- FR-02. Explain domain ownership, infrastructure, composition, explicit import rules and progressive extraction. Record the decision in an ADR.
- FR-03. Distinguish the managed harness, local integration, human gates and machine checks. Demonstrate an interrupted session and independent review.
- FR-04. Exercise a real flag lookup through HTTP and CLI with SQLite in CI, building on a fresh starter.
- FR-05. Separate diagnostics from business packages, narrow dependencies, verify failure payloads and align generated guidance and skills with the workflow.

## 6. Non-functional requirements and invariants

- NFR-01. Keep managed scope and manifest schema stable. No product dependency on historical records. Preserve both generated languages.
- NFR-02. Changes to tracked web output during verification must not contaminate the reviewed tree. Scope and design approvals must be recoverable, distinct from Git permissions.
- NFR-03. Preserve unassisted installation and minimal base dependencies. Exercises must run locally with temporary output confined to `.work/tmp`.

## 7. Acceptance criteria

- AC-01. Given a first visit, when readers choose either path, they can reach the working example and all three task shortcuts. Body links, anchors and sidebar checks pass.
- AC-02. Given two domains, when a reader adds a rule, the guide explains where dependencies point, how to protect the new package and when to extract coordination. The ADR states the cost.
- AC-03. Given two sessions, when the second resumes, it can identify the approved revision, next action and unverified work. Missing or materially changed decisions stop dependent work.
- AC-04. Given a generated service, when the exercise runs, it proves active, disabled, missing and expired behavior, including equality at expiration, real SQLite lookups and equivalent HTTP and CLI decisions.
- AC-05. Given a failing storage ping, when either health route is read, it returns 503, degraded status and the storage error state without disclosing the underlying message. Wrong response bodies and forbidden imports must fail targeted checks.
- AC-06. Given a web build and a review, when reproduction is required, instructions preserve the exact original diff. New and upgraded harness copies agree with their sources and releases leave application files under team control.
- AC-07. Given approved integration, when publishing, verify exact main CI, tag, signed assets, public site, installation in isolation and a consumer upgrade.

## 8. Expected impact

The new starter changes private paths and contracts. Existing projects own their applications. Canonical skill edits travel through the same 13 managed paths. CLI commands and wire formats remain stable.

## 9. Risks and mitigations

Explicit package rules can be forgotten. Prove a real import fails in the example. A tutorial can drift from the generator. Apply the lesson to generated output in CI. Human instructions can be ignored. State where the executable guarantees end.

## 10. Open questions and defaults

The approved choice is `internal/flags` with an explicit lint boundary. Reconsider grouping if adding a second domain repeatedly creates gaps that a common glob would prevent. No unresolved decision blocks implementation.
