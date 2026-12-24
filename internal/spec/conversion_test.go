package spec_test

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// Keep the original Markdown and its evidence independent of Faber's current
// templates. A requirements-only mapping must leave the plan pin and every
// event byte intact. No historical reader or conversion runs on inspection.
func TestConversionBaseline(t *testing.T) {
	const mapped = `<!-- faber:requirements v8 en -->

# Requirements — expiry

- **Track** standard (compact)
- **Status** pending

## 1. Problem and Scope (Including Out of Scope)

Avoid a double booking.

## 2. Requirements (FR / NFR)

- FR-01: Refuse late checkout.
- NFR-01: Read the stored deadline.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Check expiry
  - When I pay after the deadline
  - Then checkout refuses the payment

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01: The API message stays the same.
`
	const plan = `<!-- faber:plan v8 en -->

# Plan — expiry

- **Requirements** [requirements.md](requirements.md)
- **Status** pending

## 1. Summary and Goal

Check the deadline.

## 2. Decisions and Parts

Keep the stored value.

### Parts

- **Checkout** — Reads the deadline.

## 3. Strategy and Order

Start with a test.

### Open risks

None known.

## 4. Milestones

### M01: Expiry

#### M01 Tasks

- M01.TASK01: Check the stored deadline

#### M01 Validations

- M01.VAL01 (AC-01): Exercise late checkout

#### M01 Closure criteria

- M01.CLOSE01: Verify both callers

## 5. Final Validation

### Local

- FINAL01: Inspect the result
`
	digest := func(data string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data))) }
	original := strings.Replace(mapped, "requirements v8", "requirements v6", 1)
	oldPin, planPin := digest(original), digest(plan)
	const evidence = `## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Expiry | 3 of 3 | — |
| FINAL: Final Validation | 0 of 1 | FINAL01 |

### M01: Expiry

- [x] M01.TASK01: Check the stored deadline · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Exercise late checkout · [EV-001](#ev-001)
- [x] M01.CLOSE01: Verify both callers · [EV-001](#ev-001)

### FINAL: Final Validation

- [ ] FINAL01: Inspect the result

## 2. Evidence

### EV-001

**Late checkout is refused**

- **Recorded** 2026-12-18 on 123abc
- **Done** M01.TASK01
- **Passed** M01.VAL01, M01.CLOSE01: Both callers refused late checkout.
`
	history := "<!-- faber:execution v8 en -->\n\n# Execution — expiry\n\n- **Requirements** [requirements.md](requirements.md)\n- **Plan** [plan.md](plan.md)\n\n<!-- faber:baseline\n     requirements.md " + oldPin + "\n     plan.md " + planPin + " -->\n\n" + evidence
	p := newProject(t)
	if err := p.root.MkdirAll("specs/"+id, 0700); err != nil {
		t.Fatal(err)
	}
	p.write(spec.Requirements, original)
	p.write(spec.Plan, plan)
	p.write(spec.Execution, history)
	report := p.inspect()
	if d := report.Records[spec.Requirements]; d.State != markdown.Unrecognized || d.Digest != oldPin || d.Source() != original || report.Records[spec.Plan].Digest != planPin || report.Records[spec.Execution].Valid() || p.read(spec.Execution) != history {
		t.Fatal("a read must preserve unsupported originals and both pins")
	}
	p.write(spec.Requirements, mapped)
	if d := p.document(spec.Execution); d.Valid() || len(d.Issues) != 1 || d.Issues[0].Code != "stale" || len(d.Evidence) != 0 || p.read(spec.Execution) != history {
		t.Fatal("missing pin update was accepted or the old execution changed", d.Issues)
	}
	newPin := digest(mapped)
	updated := strings.Replace(history, oldPin, newPin, 1)
	p.write(spec.Execution, updated)
	r := p.inspect()
	d := r.Records[spec.Execution]
	if !d.Valid() || len(d.Evidence) != 1 || d.Evidence[0].Outcomes[1].Text != "Both callers refused late checkout." || d.Evidence[0].Revision != "123abc" || spec.Summarize(r).Items.Marked != 3 || r.Records[spec.Requirements].Digest != newPin || r.Records[spec.Plan].Digest != planPin || strings.Replace(d.Source(), newPin, oldPin, 1) != history {
		t.Fatal("converted baseline changed prior meaning, marks or a pin", d.Issues, d.Evidence)
	}
	for name, change := range map[string]struct{ kind, value string }{
		"mismatched requirements pin": {spec.Execution, history},
		"mismatched plan pin":         {spec.Execution, strings.Replace(updated, planPin, oldPin, 1)},
		"changed requirements":        {spec.Requirements, mapped + "\nNew text.\n"},
		"changed plan":                {spec.Plan, plan + "\nNew text.\n"},
		"missing source":              {spec.Requirements, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if change.value == "" {
				if err := p.root.Remove(p.path(change.kind)); err != nil {
					t.Fatal(err)
				}
			} else {
				p.write(change.kind, change.value)
			}
			defer p.write(change.kind, r.Records[change.kind].Source())
			before := p.read(spec.Execution)
			fresh := p.inspect()
			if x := fresh.Records[spec.Execution]; x.Valid() || len(x.Evidence) != 0 || spec.Summarize(fresh).Plan {
				t.Fatal("unverified inputs allowed execution progress", x.Issues)
			}
			// Exercise an actual publication from a valid, now-stale read.
			c := spec.Change{Expected: d.Digest, Revision: "diff C"}
			if _, err := r.Record(p.root, c, entry("Nothing changed", "observe", "No change.", "M01")); err == nil || p.read(spec.Execution) != before {
				t.Fatal("stale publication changed evidence", err)
			}
		})
	}
}
