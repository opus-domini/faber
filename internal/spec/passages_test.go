package spec_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

func TestPreviewFacts(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	execution := p.draft(spec.Execution)
	req, plan := p.read(spec.Requirements), p.read(spec.Plan)
	log := "### Evidence\n\n" +
		"#### EV-001\n\n**Completed** `M01.TASK01`, `M01.VAL01`\n\n_2026-12-14 · local · diff_\n\nRead &lt;b&gt; · mentions M01.CLOSE01\n\n" +
		"#### EV-002\n\n**Reopened** `M01.VAL01`\n\n_2026-12-14 · local · diff_\n\ntry again\n\n" +
		"#### EV-003\n\n**Completed** `M01.VAL01`\n\n_2026-12-15 · local · diff_\n\nlast\n\n"
	execution = strings.NewReplacer(
		"- [ ] [M01.TASK01", "- [x] [M01.TASK01",
		"- [ ] [M01.VAL01", "- [x] [M01.VAL01",
		"## FINAL:", log+"## FINAL:",
	).Replace(execution)
	p.write(spec.Execution, execution)
	review := strings.NewReplacer("**Revision** Confirm timeouts", "**Revision** first", "**Verdict** PENDING", "**Verdict** APPROVED", "PENDING — Confirm timeouts", "PASS — native tests").Replace(p.draft(spec.Review))
	review += `
## EVAL-002

- **Verdict** CHANGES_REQUESTED
- **Date** 2026-12-15
- **Phase** local
- **Revision** second

### 1. Summary

Clock changes.

### 2. Verification

Tested locally.

### 3. Criteria

- AC-01: FAIL — timeout

### 4. Findings

#### REV-001: Premature timeout [MAJOR]

The local request timed out before the deadline.

### 5. Follow-up

Recheck the open findings.

## EVAL-003

- **Verdict** PENDING
- **Date** 2026-12-15
- **Phase** local
- **Revision** third

### 1. Summary

Clock changes.

### 2. Verification

Tested locally.

### 3. Criteria

- AC-01: PENDING — ...

### 4. Findings

- REV-001: RESOLVED — The local request now respects the deadline.

### 5. Follow-up

Recheck the open findings.

`
	p.write(spec.Review, review)
	r := p.inspect()
	d := r.Records[spec.Plan]
	p.write(spec.Plan, strings.Replace(plan, "M01.VAL01 (", "M01.TASK01 (", 1))
	if d.Source() != plan || d.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(plan))) {
		t.Fatal("inspection did not retain original source")
	}
	history := r.Records[spec.Execution]
	events := history.Evidence
	if !d.Valid() || !history.Valid() || len(events) != 3 || !slices.Equal(events[0].IDs, []string{"M01.TASK01", "M01.VAL01"}) || events[1].Action != "Reopened" || events[2].Text != "last" || events[0].Text != "Read <b> · mentions M01.CLOSE01" {
		t.Fatalf("%+v %v", events, issues(history))
	}
	line := func(s string, n int) string { return strings.Split(s, "\n")[n-1] }
	if !strings.Contains(line(execution, events[1].Line), "EV-002") || !strings.HasPrefix(line(plan, d.Milestones[0].Line), "### M01:") || !strings.Contains(line(req, r.Records[spec.Requirements].Declarations[0].Line), "AC-01 (") {
		t.Fatal("wrong source lines")
	}
	if bad := p.document(spec.Execution); bad.State != markdown.Invalid || len(bad.Evidence) != 0 {
		t.Fatal("linked history to an invalid plan")
	}
	check := r.Records[spec.Review]
	ev := check.Evaluations
	if check.State != markdown.Partial || len(ev) != 3 || ev[0].Results[0].Status != "PASS" || ev[1].Results[0].Status != "FAIL" || !strings.HasSuffix(line(review, ev[1].Results[0].Line), "timeout") || len(ev[2].Results) != 0 || ev[2].Verdict != "PENDING" {
		t.Fatalf("%+v %v", ev, issues(check))
	}
	if !ev[0].Complete || !ev[1].Complete || ev[2].Complete {
		t.Fatalf("pending draft changed the scope of prior decisions: %+v", ev)
	}
	complete := strings.NewReplacer("**Verdict** PENDING", "**Verdict** APPROVED", "PENDING — ...", "PASS — fixed").Replace(review)
	for _, draft := range []string{
		strings.Replace(complete, "- **Revision** third\n", "", 1),
		strings.Replace(complete, "PASS — fixed", "PENDING — ...", 1),
		strings.Replace(complete, "PASS — fixed", "PASS — ...", 1),
	} {
		p.write(spec.Review, draft)
		doc := p.document(spec.Review)
		if doc.State != markdown.Partial || !doc.Evaluations[0].Complete || doc.Evaluations[2].Complete || doc.Evaluations[2].Verdict != "PENDING" || len(doc.Evaluations[2].Results) != 0 {
			t.Errorf("unexpected evaluation scope: %+v, %v", doc.Evaluations, issues(doc))
		}
	}
}

func TestEvidenceFieldBoundaries(t *testing.T) {
	for _, tc := range []struct{ phase, revision, text string }{
		{"local · integration", "abc1234", "repeat only"},
		{"local", "base · head", "rerun"},
		{"local", "diff", "one · two · three"},
		{"local", "diff", "Observed shell prompt:\n#\nExit status 0."},
		{"local", "diff", "Diff output:\n\n-\n+\n1.\n2)\n###\n====\nNext line."},
		{"ci", "diff", "Line marker\n=\n\nShell\n##\n\nEnd."},
		{"ci", "diff", "## FINAL: This is evidence, never a heading"},
		{"ci", "diff", "1. Repeated the test on CI"},
		{"ci", "diff", "- [x] M01.CLOSE01"},
		{"· · tests", "A · · B", "<b> · &#183; · end"},
	} {
		p := newProject(t)
		p.draft(spec.Requirements)
		p.draft(spec.Plan)
		p.draft(spec.Execution)
		report := p.inspect()
		c := spec.Change{Expected: report.Records[spec.Execution].Digest, Phase: tc.phase, Revision: tc.revision}
		b := spec.Batch{Done: []string{"M01.VAL01"}, Evidence: tc.text}
		if _, err := report.Record(p.root, c, b); err != nil {
			t.Fatal(err)
		}
		events := p.document(spec.Execution).Evidence
		if len(events) != 1 || events[0].Phase != tc.phase || events[0].Revision != tc.revision || events[0].Text != tc.text {
			t.Errorf("recorded %+v, read %+v", tc, events)
		}
	}
}

func TestExecutionReadableSource(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	r := p.inspect()
	c := spec.Change{Expected: r.Records[spec.Execution].Digest, Phase: "local", Revision: "test_run_2"}
	const output = `The team's "make fuzz FUZZ_TIME=2s" passed.`
	text := output + " _emphasis_ [link](url) <tag>"
	if _, err := r.Record(p.root, c, spec.Batch{Observe: "M01", Evidence: text}); err != nil {
		t.Fatal(err)
	}
	d := p.document(spec.Execution)
	if !strings.Contains(d.Source(), output+" &#95;emphasis&#95; &#91;link&#93;(url) &lt;tag&gt;") ||
		!strings.Contains(d.Source(), " · local · test_run_2_") {
		t.Errorf("expected readable prose and literal markup in the Markdown source:\n%s", d.Source())
	}
	if len(d.Evidence) != 1 || d.Evidence[0].Text != text {
		t.Errorf("evidence changed on read: %+v", d.Evidence)
	}
}

func TestReviewFindingsKeepTheirPassage(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	review := strings.NewReplacer("**Revision** Confirm timeouts", "**Revision** first", "**Verdict** PENDING", "**Verdict** CHANGES_REQUESTED", "PENDING — Confirm timeouts", "PASS — native tests",
		"### 5.", "#### REV-001: Mutex released early [MAJOR]\n\nEvidence here.\n\n~~~\n#### REV-009: Only an example [BLOCKER]\n~~~\n\n#### REV-002: Rename `held` & its test [MINOR]\n\nSmall.\n\n### 5.").Replace(p.draft(spec.Review))
	review += `
## EVAL-002

- **Verdict** APPROVED
- **Date** 2026-12-15
- **Phase** local
- **Revision** second

### 1. Summary

Clock changes.

### 2. Verification

Tested locally.

### 3. Criteria

- AC-01: PASS — repeated

### 4. Findings

- REV-001: RESOLVED — released after the write
- REV-002: OPEN — rename deferred

#### REV-003: Late note [SUGGESTION]

Later.

### 5. Follow-up

Recheck the open findings.

`
	p.write(spec.Review, review)
	review = p.indexReview()
	d := p.document(spec.Review)
	if !d.Valid() {
		t.Fatal(issues(d))
	}
	want := []struct{ id, title, severity string }{
		{"REV-001", "Mutex released early", "MAJOR"},
		{"REV-002", "Rename `held` & its test", "MINOR"},
		{"REV-003", "Late note", "SUGGESTION"},
	}
	if len(d.Findings) != len(want) {
		t.Fatalf("findings: %+v", d.Findings)
	}
	lines := strings.Split(review, "\n")
	for i, w := range want {
		f := d.Findings[i]
		if f.ID != w.id || f.Text != w.title || f.Severity != w.severity || lines[f.Line-1] != "#### "+w.id+": "+w.title+" ["+w.severity+"]" {
			t.Errorf("finding %d: %+v at %q", i, f, lines[f.Line-1])
		}
	}
	// Each evaluation names what it left open. The passage explains each name.
	if ev := d.Evaluations; !slices.Equal(ev[0].Open, []string{"REV-001", "REV-002"}) || !slices.Equal(ev[1].Open, []string{"REV-002", "REV-003"}) {
		t.Fatalf("open findings: %+v", ev)
	}
	// The CLI exposes finding titles and decisions for readers without the UI.
	public, err := json.Marshal(d)
	if err != nil || !strings.Contains(string(public), "Mutex released early") || !strings.Contains(strings.ToLower(string(public)), `"findings"`) {
		t.Fatalf("status JSON changed: %s %v", public, err)
	}
	p.write(spec.Review, strings.Replace(review, "#### REV-003: Late note [SUGGESTION]", "#### REV-003: Late note [LATER]", 1))
	if bad := p.document(spec.Review); bad.Valid() || len(bad.Findings) != 2 {
		t.Fatalf("a malformed heading became a finding: %+v", bad.Findings)
	}
}

// The page shows what each evaluation decided for a finding. The inspection
// reads every decision already, and keeps the ones it accepts.
func TestReviewKeepsEachDecision(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	first := strings.NewReplacer("**Revision** Confirm timeouts", "**Revision** first", "**Verdict** PENDING", "**Verdict** CHANGES_REQUESTED", "PENDING — Confirm timeouts", "PASS — native tests",
		"### 5.", "#### REV-001: Mutex released early [MAJOR]\n\nEvidence here.\n\n#### REV-002: Rename `held` [MINOR]\n\nSmall.\n\n### 5.").Replace(p.draft(spec.Review))
	second := `
## EVAL-002

- **Verdict** APPROVED
- **Date** 2026-12-15
- **Phase** local
- **Revision** second

### 1. Summary

Clock changes.

### 2. Verification

Tested locally.

### 3. Criteria

- AC-01: PASS — repeated

### 4. Findings

- REV-001: RESOLVED — released after the write
- REV-002: PARTIAL — renamed in ` + "`a.go`" + ` &amp; nowhere else

### 5. Follow-up

Recheck the open findings.

`
	third := `
## EVAL-003

- **Verdict** APPROVED
- **Date** 2026-12-16
- **Phase** local
- **Revision** third

### 1. Summary

Clock changes.

### 2. Verification

Tested locally.

### 3. Criteria

- AC-01: PASS — once more

### 4. Findings

- REV-002: OPEN — rename deferred

### 5. Follow-up

Recheck the open findings.

`
	review := first + second + third
	p.write(spec.Review, review)
	review = p.indexReview()
	d := p.document(spec.Review)
	if !d.Valid() {
		t.Fatal(issues(d))
	}
	lines := strings.Split(review, "\n")
	want := [][]struct{ id, status, text string }{
		nil,
		{{"REV-001", "RESOLVED", "released after the write"}, {"REV-002", "PARTIAL", "renamed in `a.go` &amp; nowhere else"}},
		{{"REV-002", "OPEN", "rename deferred"}},
	}
	for i, ev := range d.Evaluations {
		if len(ev.Decisions) != len(want[i]) {
			t.Fatalf("evaluation %d: decisions %+v", i+1, ev.Decisions)
		}
		for j, w := range want[i] {
			got := ev.Decisions[j]
			if got.ID != w.id || got.Status != w.status || got.Text != w.text || lines[got.Line-1] != "- "+w.id+": "+w.status+" — "+w.text {
				t.Errorf("evaluation %d, decision %d: %+v at %q", i+1, j+1, got, lines[got.Line-1])
			}
		}
	}
	// The CLI keeps the individual decisions and their reasons.
	public, err := json.Marshal(d)
	if err != nil || !strings.Contains(strings.ToLower(string(public)), "decision") || !strings.Contains(string(public), "rename deferred") {
		t.Fatalf("status JSON changed: %s %v", public, err)
	}
	// A decision the inspection refuses is no decision of the evaluation, and keeps its diagnostic.
	for name, c := range map[string]struct{ line, code string }{
		"an unknown finding":          {"- REV-009: RESOLVED — never raised", "resolution"},
		"a second decision":           {"- REV-002: RESOLVED — renamed everywhere", "resolution"},
		"a decision without its text": {"- REV-001: OPEN — ...", "incomplete"},
	} {
		changed := first + strings.Replace(second, "### 5. Follow-up", c.line+"\n\n### 5. Follow-up", 1)
		if name == "a decision without its text" {
			changed = first + strings.Replace(second, "- REV-001: RESOLVED — released after the write", c.line, 1)
		}
		p.write(spec.Review, changed)
		bad := p.document(spec.Review)
		refused := false
		for _, issue := range bad.Issues {
			refused = refused || issue.Code == c.code
		}
		kept := bad.Evaluations[1].Decisions
		if !refused || slices.ContainsFunc(kept, func(k spec.Decision) bool { return strings.HasPrefix(c.line, "- "+k.ID+": "+k.Status+" ") }) {
			t.Errorf("%s: decisions %+v, diagnostics %v", name, kept, issues(bad))
		}
	}
}

func TestRecordTitle(t *testing.T) {
	for _, tc := range []struct{ kind, body, want string }{
		{spec.Requirements, "<!-- faber:requirements v7 en -->\n# Requirements — latest stable versions\n", "latest stable versions"},
		{spec.Requirements, "# Requisitos — CI da main sob carga\n", "CI da main sob carga"},
		{spec.Research, "# Pesquisa — fila de builds\n", "fila de builds"},
		{spec.Plan, "# Implementation plan — Teach a portable workflow\n", "Teach a portable workflow"},
		{spec.Plan, "# Plano de implementação — fila\n", "fila"},
		{spec.Execution, "# Execution — expire stale reservations\n", "expire stale reservations"},
		{spec.Execution, "# Execução — fila\n", "fila"},
		{spec.Review, "# Independent review — one word per record\n", "one word per record"},
		{spec.Review, "# Revisão técnica — fila\n", "fila"},
		// A heading the team wrote is the title as it stands.
		{spec.Requirements, "# CI da main sob carga\n\n## Contexto\n", "CI da main sob carga"},
		{spec.Requirements, "# Notes — not a form name\n", "Notes — not a form name"},
		{spec.Requirements, "# Requirements: no separator\n", "Requirements: no separator"},
		// The marks of a heading are no part of its text, and its letters stay as written.
		{spec.Requirements, "# Requirements — macOS runners ##\n", "macOS runners"},
		{spec.Requirements, "# Requisitos — eBPF nos nós #\n", "eBPF nos nós"},
		{spec.Requirements, "   # npm cache for CI\n", "npm cache for CI"},
		{spec.Requirements, "# Notes on F# ##\n", "Notes on F#"},
		{spec.Requirements, "# Notes on C#\n", "Notes on C#"},
		{spec.Requirements, "#\tTabbed title\n", "Tabbed title"},
		{spec.Requirements, "# Closed after a tab\t##\n", "Closed after a tab"},
		{spec.Requirements, "# #\n\nText.\n", ""},
		{spec.Requirements, "Fila de pedidos\n===\n", "Fila de pedidos"},
		{spec.Requirements, "#1 priority\n===\n", "#1 priority"},
		// Only a first-level heading of the record itself counts.
		{spec.Requirements, "~~~\n# In an example\n~~~\n\n## Second level\n\n# Real title\n", "Real title"},
		{spec.Requirements, "Text without a heading.\n\n## Second level only\n", ""},
	} {
		p := newProject(t)
		if err := p.root.MkdirAll("specs/"+id, 0o700); err != nil {
			t.Fatal(err)
		}
		p.write(tc.kind, tc.body)
		if got := p.document(tc.kind).Title(); got != tc.want {
			t.Errorf("%q: title %q, want %q", tc.body, got, tc.want)
		}
	}
}
