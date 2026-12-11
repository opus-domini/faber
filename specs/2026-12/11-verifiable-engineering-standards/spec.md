# Verifiable engineering standards for Go repositories

> Track — architectural
> Scope — owner-approved product direction and implementation request, 2026-12-11

## 1. Summary and problem

Teams need to carry engineering practices across existing Go projects. A passing structural audit alone cannot establish whether a named test ran. A safe upgrade must explain consequences beyond the files it writes. Public readers should be able to see, reproduce and challenge those claims.

## 2. Current context

At e599c4d the audit looks for Make target labels and matches capability strings literally. An unknown token can remove a check. The updater compares three digests but has no release ordering. A future field can hide a schema incompatibility. A skipped test emits a run event. A project called `domain` can shadow an import. Existing docs describe these mechanisms across several long pages.

## 3. Goals

Protect existing repositories, make the limits of evidence explicit, test the generated development loop and teach a new maintainer how to evaluate a change.

## 4. Out of scope

Publishing a release, changing consumers, automated bulk writes, application merges, a new agent runtime and claiming external adoption. The multi-repository experiment composes existing JSON reports.

## 5. Functional requirements

- FR-01. Refuse unsafe manifest transitions, including forced writes. Validate capability identity.
- FR-02. Report local follow-up, retired entries, inference differences and the structural rules associated with each capability.
- FR-03. Make named-test checks enforce success. Generate compilable, usable projects for supported names and profiles.
- FR-04. Honor local permissions and separate code review from deployment and observation.
- FR-05. Teach adoption, failure diagnosis, upgrades, release pinning and evidence through reproducible public examples.

## 6. Non-functional requirements and invariants

Preserve read-only audit, deterministic output, confined file access, standalone operation, explicit ownership of thirteen files plus the manifest, and the single Make interface. No execution of consumer code in audit or preview. Document CLI changes in English.

## 7. Acceptance criteria

- AC-01. Given future schema fields, an older release or an invalid capability list, when a tool tries to rewrite the repository, then it reports the cause before changing files.
- AC-02. Given a customized repository, when audit and upgrade preview run, then readers can distinguish declared and inferred capabilities, advisory work and file actions. Orphans remain untouched.
- AC-03. Given a missing, skipped or failing named test, when the documentation gate runs, then it fails. A genuine pass succeeds.
- AC-04. Given representative generated applications and collision-prone names, when users follow the build instructions, then supported profiles pass and invalid package names fail at input.
- AC-05. Given different local permissions and operational phases, when a skill plans, implements or reviews work, then it respects those permissions and leaves unobserved results open.
- AC-06. Given a public reader, when following either entry path, then the reader can reproduce a failure and recovery, interpret JSON and decide what to change. Portal links and mobile navigation work.
- AC-07. Given previous release content and multiple explicit project paths, when previewing, then operators can evaluate upgrade work without modifying the originals.

## 8. Impact

CLI report fields, manifest validation, starter templates, managed content, Make targets, CI, contributor guidance, documentation architecture and an ADR. Schema 1 remains sufficient because the new information is derived.

## 9. Risks and mitigations

Use real older release content for upgrades. Prefer a concrete Make recipe signal over general Make interpretation. Keep deployment claims tied to independent evidence. Use synthetic examples in public docs.

## 10. Open questions and defaults

The product direction was approved after independent review. Keep CI integration with a pinned CLI optional. Measure the cost of portfolio reporting before adding a permanent command. External trials and future release decisions remain separate.
