<!-- faber:plan v6 -->
# Implementation plan — trace goals and risks

> Record · en · `specs/2026-12/18-trace-goals-and-risks/plan.md`
> Requirements: `specs/2026-12/18-trace-goals-and-risks/requirements.md`

## 1. Executive Summary and Target State

Give goals, exclusions and risks a stable local identity in the approved Markdown and Read layout. Preserve the existing unit of work, evidence and judgment. Convert all records in this checkout without a second reader.

## 2. Architectural Decisions and Boundaries

Keep the existing Markdown block reader. Inspect top-level items and typed risk responses in `internal/spec`. Resolve only explicit targets. Keep optional families outside the required family set and restrict criterion coverage to FRs and NFRs. Derive reverse links in inspection. Share the inspection with the CLI and UI. A partial or invalid declaration set cannot provide reliable links.

Requirements and plan advance together to v5 because both can name the new targets. Execution and review retain their formats. Preserve original input bytes and inspection before touching a pin. Conversion is a one-time editorial operation on verified originals. No compatibility or migration code ships.

Reuse the existing Read grid, link popovers, source navigation and criterion dialog. Preserve the rendered Markdown and the original text. Do not infer a verdict from a link. The Graph and review records retain their own checks and judgments.

## 3. Impact on docs and ADRs

Record the contract alongside ADR 0015. Update the managed guide and authoring skill, copies, digests, portal guides, CLI reference, examples, tests and generated API types. Keep product fixtures independent of this repository's historical records.

## 4. Execution Strategy and Ordering

Use the current `codex/ui-refinements` branch. First verify the eleven original execution pins and preserve the original reports. Establish the grammar and API before annotating records. Check every converted record with the new binary. Review the local interface on real records. Keep the current draft's own history under the same conversion rules. Local verification only. No commit or publication in this change.

## 5. Implementation Milestones

### M01: Inspect scope and risk references

#### M01 Tasks

- M01.TASK01: Validate optional items, nested responses, typed links and choice targets.
- M01.TASK02: Expose the inspection in status and the read-only UI contract.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02, AC-03, AC-04, AC-06, AC-07, AC-08, AC-09): Exercise both forms, identity and direction.
  Run `scripts/go-test-nonempty.sh TestScope -count=1 -run '^TestScope' ./internal/spec`. Check order, optional families, shared responses, ownership and plan isolation.
- M01.VAL02 (AC-10, AC-11, AC-12, AC-19): Exercise invalid links, inert examples and pins.
  Run the same focused tests and `make test-short`. Reject malformed rows, wrong endpoints, stale pins and false declarations.
- M01.VAL03 (AC-13, AC-17): Compare status and API on controlled records.
  Run `make test-short` and verify that the sources, locations and issues agree without changing work totals.

#### M01 Closure criteria

- M01.CLOSE01: Check the Go tests and generated contract before using the new inspection.

### M02: Render the approved reading layout

#### M02 Tasks

- M02.TASK01: Present the declarations, responses and links in Read in both languages.
- M02.TASK02: Verify source, reverse navigation, keyboard focus and long text in both themes.

#### M02 Validations

- M02.VAL01 (AC-14, AC-15): Test Read interaction and layout.
  Run `make web-check` and `make test-ui`. Inspect 360 and 1280 CSS pixels. Reject missing destinations, obscured focus, overflow and active record content.
- M02.VAL02 (AC-16): Follow the outage check to its validation and two evaluations.
  Use `bin/faber ui` on the converted outage record. Confirm AC-33, M04.VAL10, the original finding and its later resolution stay distinct.

#### M02 Closure criteria

- M02.CLOSE01: Verify the rendered and source views on the converted records.

### M03: Convert history and document the contract

#### M03 Tasks

- M03.TASK01: Compare preserved reports, original pins and unchanged work against every converted record.
- M03.TASK02: Synchronize portable guidance, examples, documentation and ADR.

#### M03 Validations

- M03.VAL01 (AC-20): Confirm historical equivalence.
  Compare `bin/faber status <id> --json` with each original, excluding new scope links and source locations. Check original and updated pins, unchanged evidence, judgments, unknowns and prose. Exercise a mismatched original.
- M03.VAL02 (AC-05, AC-18): Verify the examples and installation.
  Run `make docs-check`, `bin/faber docs check` and `make self-check`. Check compact prose, shared safeguards, the palette boundary and preservation of the guarantee.

#### M03 Closure criteria

- M03.CLOSE01: Account for every historical record and verify guidance against the shipped files.

## 6. Final Integrated Validation

### Local

- FINAL01: Run `make ci-fast` and `make test-ui` on the integrated change.
- FINAL02: Check each record and the final diff, including managed copies and the ADR.
