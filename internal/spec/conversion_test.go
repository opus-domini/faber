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
	const original = `<!-- faber:requirements v6 en -->
# Expiry

- **Track** standard (compact)
- **Status** pending

## 1. Problem

Avoid a double booking.

## 2. Rules

- FR-01: Refuse late checkout.
- NFR-01: Read the stored deadline.

## 3. Criteria

- AC-01 (FR-01, NFR-01): Check expiry
  - When I pay after the deadline
  - Then checkout refuses the payment

## 4. Impacts

The API message stays the same.
`
	const plan = `<!-- faber:plan v7 en -->
# Expiry

- **Requirements** [requirements.md](requirements.md)
- **Status** pending

## 1. Summary

Check the deadline.

## 2. Decisions

Keep the stored value.

## 3. Documentation

Describe the cutoff.

## 4. Strategy

Start with a test.

## 5. Work

### M01: Expiry

#### M01 Tasks

- M01.TASK01: Check the stored deadline

#### M01 Validations

- M01.VAL01 (AC-01): Exercise late checkout

#### M01 Closure criteria

- M01.CLOSE01: Verify both callers

## 6. Final

### Local

- FINAL01: Inspect the result
`
	digest := func(data string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data))) }
	oldPin, planPin := digest(original), digest(plan)
	const evidence = `## M01: Expiry

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Check the stored deadline

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Exercise late checkout (AC-01)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Verify both callers

### Evidence

#### EV-001

**Completed** ` + "`M01.TASK01`, `M01.VAL01`, `M01.CLOSE01`" + `

_2026-12-18 · local · 123abc_

Both callers refused late checkout.

## FINAL: Final Integrated Validation

### Local

- [ ] [FINAL01](plan.md#local) Inspect the result
`
	history := "<!-- faber:execution v7 en -->\n# Execution — expiry\n\n- **Plan** [plan.md](plan.md)\n- **Requirements** [requirements.md](requirements.md)\n\n<!-- faber:baseline\n     plan.md " + planPin + "\n     requirements.md " + oldPin + " -->\n\n" + evidence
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
	mapped := strings.NewReplacer("requirements v6", "requirements v7", "The API message", "- IMP-01: The API message").Replace(original)
	p.write(spec.Requirements, mapped)
	if d := p.document(spec.Execution); d.Valid() || len(d.Issues) != 1 || d.Issues[0].Code != "stale" || len(d.Evidence) != 0 || p.read(spec.Execution) != history {
		t.Fatal("missing pin update was accepted or the old execution changed", d.Issues)
	}
	newPin := digest(mapped)
	updated := strings.Replace(history, oldPin, newPin, 1)
	p.write(spec.Execution, updated)
	r := p.inspect()
	d := r.Records[spec.Execution]
	if !d.Valid() || len(d.Evidence) != 1 || d.Evidence[0].Text != "Both callers refused late checkout." || d.Evidence[0].Revision != "123abc" || spec.Summarize(r).Items.Marked != 3 || r.Records[spec.Requirements].Digest != newPin || r.Records[spec.Plan].Digest != planPin || strings.Replace(d.Source(), newPin, oldPin, 1) != history {
		t.Fatal("converted baseline changed prior meaning, marks or a pin", d.Issues, d.Evidence)
	}
	req := []spec.RequirementOperation{{Op: "add", Kind: "G", Text: "Extend the deadline."}}
	if _, err := r.PrepareRequirements(req); err == nil || p.read(spec.Requirements) != mapped {
		t.Fatal("an ordinary edit bypassed the execution pin")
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
			c := spec.Change{Expected: d.Digest, Phase: "local", Revision: "diff C"}
			if _, err := r.Record(p.root, c, spec.Batch{Observe: "M01", Evidence: "No change."}); err == nil || p.read(spec.Execution) != before {
				t.Fatal("stale publication changed evidence", err)
			}
		})
	}
}
