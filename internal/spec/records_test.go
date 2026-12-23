package spec_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

const (
	slug = "expire-stale-reservations"
	id   = "2026-01/05-" + slug
)

// project keeps one spec in a temporary directory.
type project struct {
	t    *testing.T
	root *os.Root
}

func newProject(t *testing.T) project {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return project{t, root}
}

func (p project) path(kind string) string { return spec.Record{ID: id, Kind: kind}.Path() }

func (p project) read(kind string) string {
	p.t.Helper()
	data, err := p.root.ReadFile(p.path(kind))
	if err != nil {
		p.t.Fatal(err)
	}
	return string(data)
}

func (p project) write(kind, body string) {
	p.t.Helper()
	if err := p.root.WriteFile(p.path(kind), []byte(body), 0o600); err != nil {
		p.t.Fatal(err)
	}
}

// draft creates the record and fills every placeholder with real text.
func (p project) draft(kind string) string {
	p.t.Helper()
	if kind == spec.Plan {
		p.approve(spec.Requirements)
	}
	if kind == spec.Execution {
		p.approve(spec.Plan)
	}
	record := spec.Record{ID: id, Kind: kind}
	if err := record.Create(p.root, spec.Options{Language: "en", Track: "standard", Compact: true}, false); err != nil {
		p.t.Fatal(err)
	}
	if kind == spec.Execution {
		return p.read(kind)
	}
	var b strings.Builder
	for line := range strings.SplitSeq(strings.TrimSuffix(p.read(kind), "\n"), "\n") {
		b.WriteString(strings.ReplaceAll(line, "...", "Confirm timeouts") + "\n")
		if takesProse(line) {
			b.WriteString("\nUse a fake clock.\n")
		}
		if kind == spec.Requirements {
			switch {
			case strings.HasPrefix(line, "## 2."):
				b.WriteString("\n- FR-01: Confirm timeouts\n\n- NFR-01: Confirm timeouts\n")
			case strings.HasPrefix(line, "## 4."):
				b.WriteString("\n- IMP-01: Keep the existing timeout message.\n")
			case strings.HasPrefix(line, "## 3."):
				b.WriteString("\n- AC-01 (FR-01, NFR-01): Confirm timeouts\n" + draftSteps + "\n")
			}
		}
	}
	p.write(kind, b.String())
	return b.String()
}

// takesProse finds the lines that a paragraph can follow in a draft. The branch
// opens its section, and the open risks are a list.
func takesProse(line string) bool {
	return strings.HasPrefix(line, "- **Branch** ") ||
		(strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ")) &&
			!strings.HasPrefix(line, "## EVAL-") && line != "## 3. Strategy and Order" && line != "### Open risks"
}

func (p project) approve(kind string) {
	p.t.Helper()
	r := p.inspect()
	if r.Approval(kind).State == "approved" {
		return
	}
	g := spec.Approval{Actor: "Owner", Source: "Recorded decision", Date: "2026-12-19", Digest: r.Records[kind].Digest}
	if kind == spec.Plan {
		g.Requirements = r.Records[spec.Requirements].Digest
	}
	body, err := r.PrepareApproval(kind, g)
	if err != nil {
		p.t.Fatal(err)
	}
	p.write(kind, body)
}

func (p project) indexReview() string {
	p.t.Helper()
	r := p.inspect()
	if _, err := r.IndexReview(p.root, r.Records[spec.Review].Digest, false); err != nil {
		p.t.Fatal(err, issues(r.Records[spec.Review]))
	}
	return p.read(spec.Review)
}

func (p project) inspect() spec.Report {
	p.t.Helper()
	entry, err := spec.Resolve(p.root, id, "")
	if err != nil {
		p.t.Fatal(err)
	}
	report, err := spec.Inspect(p.root, entry)
	if err != nil {
		p.t.Fatal(err)
	}
	return report
}

func (p project) document(kind string) *spec.Document { return p.inspect().Records[kind] }

func issues(d *spec.Document) []string {
	var out []string
	for _, issue := range d.Issues {
		out = append(out, issue.Code+": "+issue.Message)
	}
	return out
}

func TestNestedCheckboxCannotHideOpenWork(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	if d := p.document(spec.Plan); !d.Valid() {
		t.Fatalf("fixture is not valid: %v", issues(d))
	}
	const parent = "- M01.TASK01: Confirm timeouts\n"
	above, _, found := strings.Cut(plan, parent)
	if !found {
		t.Fatalf("fixture has no %q", parent)
	}
	for name, nested := range map[string]string{
		"task":             "  - [ ] M01.TASK02: Hidden follow-up\n",
		"checked task":     "  - [x] M01.TASK02: Hidden follow-up\n",
		"bare checkbox":    "  - [ ] Hidden follow-up\n",
		"deeper":           "  - Notes\n    - [ ] M01.TASK02: Hidden follow-up\n",
		"after a blank":    "\n  - [ ] M01.TASK02: Hidden follow-up\n",
		"ordered":          "  1. [ ] M01.TASK02: Hidden follow-up\n",
		"tab indented":     "\t- [ ] M01.TASK02: Hidden follow-up\n",
		"final check":      "  - [ ] Recheck the rollout\n",
		"unchecked marker": "  * [ ] M01.TASK02: Hidden follow-up\n",
	} {
		t.Run(name, func(t *testing.T) {
			p.write(spec.Plan, strings.Replace(plan, parent, parent+nested, 1))
			d := p.document(spec.Plan)
			line := strings.Count(above, "\n") + strings.Count(nested, "\n") + 1
			want := markdown.Issue{Line: line, Code: "checkbox", Message: "Declare a top-level item by ID without a checkbox"}
			if d.State != markdown.Invalid || !slices.Contains(d.Issues, want) {
				t.Fatalf("expected %+v, got %s %+v", want, d.State, d.Issues)
			}
			for _, item := range d.Items {
				if item.ID == "M01.TASK02" {
					t.Fatalf("nested checkbox became an editable item: %+v", item)
				}
			}
		})
	}
	// Nested notes without a checkbox stay ordinary content.
	p.write(spec.Plan, strings.Replace(plan, parent, parent+"  - Depends on the scheduler\n  - See the timeout table\n", 1))
	if d := p.document(spec.Plan); !d.Valid() || len(d.Items) != 3 {
		t.Fatalf("nested notes changed the plan: %s %v", d.State, issues(d))
	}
}

func TestSectionContentInRecords(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	const text = "## 1. Problem and Scope (Including Out of Scope)\n\nUse a fake clock.\n"
	if !strings.Contains(scope, text) {
		t.Fatal(scope)
	}
	for name, body := range map[string]string{
		"mermaid":   "```mermaid\nflowchart LR\n  Reserve --> Expire\n```\n",
		"quotation": "> Reservations never expire today.\n",
		"markup":    "<details>\n<summary>Trace</summary>\n</details>\n",
	} {
		t.Run(name, func(t *testing.T) {
			p.write(spec.Requirements, strings.Replace(scope, text, strings.Replace(text, "Use a fake clock.\n", body, 1), 1))
			if d := p.document(spec.Requirements); !d.Valid() {
				t.Fatalf("expected recognized requirements, got %s %v", d.State, issues(d))
			}
		})
	}
	p.write(spec.Requirements, strings.Replace(scope, text, strings.Replace(text, "Use a fake clock.", "- ...", 1), 1))
	d := p.document(spec.Requirements)
	if d.State != markdown.Partial || !slices.Equal(issues(d), []string{"incomplete: Complete the empty section"}) {
		t.Fatalf("expected one empty section, got %s %v", d.State, issues(d))
	}
}

func TestDiagnosticsFollowTheDocument(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	review := spec.Record{ID: id, Kind: spec.Review}
	if err := review.Create(p.root, spec.Options{Language: "en"}, false); err != nil {
		t.Fatal(err)
	}
	d := p.document(spec.Review)
	want := []markdown.Issue{
		{Line: 16, Code: "incomplete", Message: "Complete a reviewer verdict"},
		{Line: 18, Code: "incomplete", Message: "Complete Phase"},
		{Line: 19, Code: "incomplete", Message: "Complete Revision"},
		{Line: 21, Code: "incomplete", Message: "Complete the empty section"},
		{Line: 23, Code: "incomplete", Message: "Complete the empty section"},
		{Line: 27, Code: "incomplete", Message: "Complete the AC result and evidence"},
		{Line: 29, Code: "incomplete", Message: "Complete the empty section"},
		{Line: 31, Code: "incomplete", Message: "Complete the final section"},
	}
	if d.State != markdown.Partial || !slices.Equal(d.Issues, want) {
		t.Fatalf("fresh review draft: %s\n%+v", d.State, d.Issues)
	}

	// A field or a result that is missing entirely is still reported, once.
	body := p.read(spec.Review)
	p.write(spec.Review, strings.NewReplacer("- **Phase** ...\n", "", "- **Verdict** PENDING\n", "", "- AC-01: PENDING — ...\n", "").Replace(body))
	got := issues(p.document(spec.Review))
	for _, message := range []string{"incomplete: Complete Phase", "incomplete: Complete Verdict", "incomplete: Complete AC-01"} {
		if n := strings.Count(strings.Join(got, "\n"), message); n != 1 {
			t.Errorf("%q reported %d times in %v", message, n, got)
		}
	}

	// A plan with problems on several lines lists them in file order.
	p = newProject(t)
	p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	plan = strings.Replace(plan, "### M01: Confirm timeouts", "### M01: ...", 1)
	plan = strings.Replace(plan, "- M01.CLOSE01: Confirm timeouts", "- M01.CLOSE01: ...\n- M02.TASK01: Misplaced", 1)
	p.write(spec.Plan, strings.Replace(plan, "(AC-01)", "(AC-09)", 1))
	planned := p.document(spec.Plan)
	if len(planned.Issues) < 4 || !slices.IsSortedFunc(planned.Issues, func(a, b markdown.Issue) int { return a.Line - b.Line }) {
		t.Fatalf("diagnostics out of order: %+v", planned.Issues)
	}
}

func TestMissingSpecWording(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	const missing = "no spec matches \"retire-legacy-queue\". Run `faber status` to list IDs"
	if _, err := spec.Resolve(p.root, "retire-legacy-queue", ""); err == nil || err.Error() != missing || !errors.Is(err, spec.ErrNoSpec) {
		t.Fatalf("Resolve: %v", err)
	}
	if _, _, err := spec.Show(p.root, spec.Requirements, "retire-legacy-queue"); err == nil || err.Error() != missing || !errors.Is(err, spec.ErrNoSpec) {
		t.Fatalf("Show: %v", err)
	}
	// A record never starts a spec: a mistyped slug is an error for every kind, and the
	// answer names the command that does start one.
	for _, kind := range []string{spec.Requirements, spec.Research, spec.Plan, spec.Review} {
		if _, err := spec.ResolveDraft(p.root, kind, "retire-legacy-queue"); err == nil || err.Error() != missing+", or start one with `faber spec new`" || !errors.Is(err, spec.ErrNoSpec) {
			t.Fatalf("ResolveDraft %s: %v", kind, err)
		}
	}
	// A spec that exists without the requested record is a different answer.
	_, _, err := spec.Show(p.root, spec.Plan, slug)
	if err == nil || err.Error() != id+" has no plan record. Run `faber status "+id+"` to see its records" {
		t.Fatalf("missing record: %v", err)
	}
	if record, err := spec.ResolveDraft(p.root, spec.Plan, slug); err != nil || record.ID != id {
		t.Fatalf("existing spec: %+v %v", record, err)
	}
}

// A reader tells a name that matches nothing from a project it cannot read.
// Only the first is ErrNoSpec: the others keep their own error.
func TestNoSpecIsNotABrokenProject(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	if _, err := spec.Resolve(p.root, "2026-01/05-other/x", ""); !errors.Is(err, faber.ErrUsage) || errors.Is(err, spec.ErrNoSpec) {
		t.Fatalf("malformed ID: %v", err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(p.root.Name(), "specs/2026-01/06-linked-spec-directory")); err != nil {
		t.Fatal(err)
	}
	_, err := spec.Resolve(p.root, "retire-legacy-queue", "")
	if err == nil || errors.Is(err, spec.ErrNoSpec) || !strings.Contains(err.Error(), "specs/2026-01/06-linked-spec-directory") {
		t.Fatalf("a linked directory is a broken project, not a missing spec: %v", err)
	}
}

func TestSpecIsCreatedOnce(t *testing.T) {
	p := newProject(t)
	opts := spec.Options{Track: "standard"}
	_, err := spec.New(p.root, "Expire", "2026-01-05", opts)
	if !errors.Is(err, faber.ErrUsage) || !strings.HasSuffix(err.Error(), "use 3 to 6 lowercase kebab-case words, for example expire-stale-reservations") {
		t.Fatalf("slug guidance: %v", err)
	}
	if _, err := spec.New(p.root, "2026-01/05-"+slug, "", opts); !errors.Is(err, faber.ErrUsage) {
		t.Fatalf("a dated ID names an existing spec, never a new one: %v", err)
	}
	for _, bad := range []spec.Options{{Track: "fast"}, {Track: "architectural", Compact: true}, {}} {
		if _, err := spec.New(p.root, slug, "2026-01-05", bad); !errors.Is(err, faber.ErrUsage) {
			t.Fatalf("track %+v: %v", bad, err)
		}
	}
	first, err := spec.New(p.root, slug, "2026-01-05", opts)
	if err != nil || first != (spec.Record{ID: id, Kind: spec.Requirements}) {
		t.Fatalf("the suggested slug is rejected: %+v %v", first, err)
	}
	// Naming a spec writes nothing: it exists once its requirements do.
	if entries, err := spec.Discover(p.root); err != nil || len(entries) != 0 {
		t.Fatalf("New wrote a spec: %v %v", entries, err)
	}
	p.draft(spec.Requirements)

	// The same slug, today or on its own day, is the same spec asked for twice.
	for _, date := range []string{"", "2026-01-05"} {
		found, err := spec.New(p.root, slug, date, opts)
		if !errors.Is(err, spec.ErrExists) || found.ID != id {
			t.Fatalf("date %q: %+v %v", date, found, err)
		}
	}
	// A name from before the slug rule is still the name of a spec that exists.
	if err := os.MkdirAll(filepath.Join(p.root.Name(), "specs", "2024-01", "01-short"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.root.Name(), "specs", "2024-01", "01-short", "research.md"), []byte("research\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, date := range []string{"", "2024-01-01"} {
		if found, err := spec.New(p.root, "short", date, opts); !errors.Is(err, spec.ErrExists) || found.ID != "2024-01/01-short" {
			t.Fatalf("legacy name, date %q: %+v %v", date, found, err)
		}
	}
	if _, err := spec.New(p.root, "short", "2024-01-02", opts); !errors.Is(err, faber.ErrUsage) {
		t.Fatalf("a new spec follows the slug rule: %v", err)
	}
	if _, err := spec.New(p.root, slug, "2026-13-01", opts); !errors.Is(err, faber.ErrUsage) {
		t.Fatalf("an impossible date: %v", err)
	}
	// Another day under the same slug is a second spec, started on purpose.
	second, err := spec.New(p.root, slug, "2026-02-01", opts)
	if err != nil || second.ID != "2026-02/01-"+slug {
		t.Fatalf("second spec: %+v %v", second, err)
	}
	if err := second.Create(p.root, spec.Options{Language: "en", Track: "standard"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.ResolveDraft(p.root, spec.Plan, slug); err == nil || !strings.Contains(err.Error(), "ambiguous slug") {
		t.Fatalf("two specs share the slug: %v", err)
	}
	if record, err := spec.ResolveDraft(p.root, spec.Plan, id); err != nil || record.ID != id {
		t.Fatalf("the full ID picks one: %+v %v", record, err)
	}
}

func TestPlanDeclaresGroupedWorkWithoutProgress(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	report := p.inspect()
	if !report.Records[spec.Plan].Valid() || report.Records[spec.Execution].State != markdown.Absent ||
		spec.Summarize(report).Items != (spec.Progress{Total: 3}) || strings.Contains(plan, "[ ]") {
		t.Fatal("expected a complete design with no recorded progress", plan)
	}
	for _, pair := range [][2]string{
		{"faber:plan v8", "faber:plan v7"},
		{"#### M01 Tasks", "#### M01 Closure criteria"},
		{"#### M01 Validations", ""},
		{"#### M01 Closure criteria", "#### M01 Tasks"},
		{"- M01.TASK01:", "- [x] M01.TASK01:"},
		{"- FINAL01:", "- [ ]"},
		{"- FINAL02:", "- FINAL01:"},
		{"## 5.", "## Evidence\n\n## 5."},
	} {
		p.write(spec.Plan, strings.Replace(plan, pair[0], pair[1], 1))
		if d := p.document(spec.Plan); d.Valid() {
			t.Errorf("accepted %q as a plan declaration", pair)
		}
		record := spec.Record{ID: id, Kind: spec.Execution}
		if err := record.Create(p.root, spec.Options{Language: "en"}, false); err == nil {
			t.Fatal("started execution against an invalid plan", pair)
		}
	}
}

func TestExecutionHistory(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	initial := p.draft(spec.Execution)
	req, plan := p.read(spec.Requirements), p.read(spec.Plan)
	if !strings.Contains(initial, "### Tasks\n\n- [ ] [M01.TASK01](plan.md#m01-tasks) Confirm timeouts") || !strings.Contains(initial, "Confirm timeouts (AC-01)") {
		t.Fatal("missing context in execution", initial)
	}
	record := func(batch spec.Batch) spec.Edit {
		t.Helper()
		r := p.inspect()
		c := spec.Change{Expected: r.Records[spec.Execution].Digest, Phase: "local", Revision: "diff 1"}
		edit, err := r.Record(p.root, c, batch)
		if err != nil {
			t.Fatal(err)
		}
		return edit
	}
	all := []string{"M01.TASK01", "M01.VAL01", "M01.CLOSE01"}
	first := record(spec.Batch{Done: all, Evidence: "make test passed"})
	if !strings.Contains(first.Appended, "_"+time.Now().Format(time.DateOnly)+" · local · diff 1_") {
		t.Fatal(first.Appended)
	}
	record(spec.Batch{Done: []string{"FINAL01"}, Evidence: "all integration checks passed"})
	record(spec.Batch{Reopen: all, Evidence: "flaky on CI"})
	record(spec.Batch{Observe: "FINAL", Evidence: "CI repeated"})
	record(spec.Batch{Correct: "EV-001", Evidence: "The focused run used -short"})
	body := p.read(spec.Execution)
	if p.read(spec.Requirements) != req || p.read(spec.Plan) != plan || !strings.Contains(body, first.Appended) || strings.Index(body, "EV-003") > strings.Index(body, "## FINAL:") {
		t.Fatalf("a batch changed the plan or misplaced history: %s", body)
	}
	r := p.inspect()
	events := r.Records[spec.Execution].Evidence
	if len(events) != 5 || events[1].Group != "FINAL" || events[2].Action != "Reopened" || events[2].Line >= events[1].Line || events[4].Corrects != "EV-001" || events[4].Group != "M01" || r.Records[spec.Plan].Items[0].Checked || !r.Records[spec.Plan].Final[0].Checked {
		t.Fatalf("wrong history or progress: %+v", events)
	}
	for _, pair := range [][2]string{
		{"- [ ] [M01.TASK01](plan.md#m01-tasks)", "- [x] [M01.TASK01](plan.md#m01-tasks)"},
		{"M01.VAL01](plan.md#m01-validations) Confirm", "M01.VAL01](plan.md#m01-validations) Ignore"},
		{"EV-002", "EV-009"}, {"EV-004", "EV-003"},
		{"Corrected** `EV-001", "Corrected** `EV-004"},
		{"Reopened** `M01.TASK01", "Reopened** `M02.TASK01"},
		{"make test passed", "~~~\nmake test passed"},
		{"**Observed**", "**Completed**"},
	} {
		p.write(spec.Execution, strings.Replace(body, pair[0], pair[1], 1))
		bad := p.inspect()
		if d := bad.Records[spec.Execution]; d.State != markdown.Invalid || len(d.Evidence) != 0 || spec.Summarize(bad).Plan {
			t.Errorf("trusted corrupted history %v: %v", pair, issues(d))
		}
	}
	p.write(spec.Execution, body)
	for kind, src := range map[string]string{spec.Plan: plan, spec.Requirements: req, spec.Execution: body} {
		p.write(kind, src+"\n")
		_, err := r.Record(p.root, spec.Change{Expected: r.Records[spec.Execution].Digest, Phase: "ci", Revision: "diff 2"}, spec.Batch{Observe: "M01", Evidence: "ran"})
		if err == nil || p.read(kind) != src+"\n" {
			t.Errorf("overwrote concurrent edit to %s", kind)
		}
		if kind != spec.Execution && p.document(spec.Execution).Valid() {
			t.Error("accepted stale", kind)
		}
		p.write(kind, src)
	}
}

func TestExecutionRejectsInvalidTransitions(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	body := p.draft(spec.Execution)
	r := p.inspect()
	change := spec.Change{Expected: r.Records[spec.Execution].Digest, Phase: "ci", Revision: "abc"}
	for _, b := range []spec.Batch{
		{Done: []string{"M01.CLOSE01"}},
		{Done: []string{"M01.TASK01", "FINAL01"}},
		{Done: []string{"M01.TASK01", "M01.TASK01"}},
		{Reopen: []string{"M01.VAL01"}},
		{Observe: "M02"}, {Correct: "EV-001"},
		{Observe: "M01", Done: []string{"M01.TASK01"}},
	} {
		b.Evidence = "checked"
		if _, err := r.Record(p.root, change, b); err == nil || p.read(spec.Execution) != body {
			t.Errorf("accepted %+v", b)
		}
	}
}

func TestReassessEscapesMetadata(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	review := p.draft(spec.Review)
	review = strings.NewReplacer("**Phase** Confirm timeouts", "**Phase** local", "**Revision** Confirm timeouts", "**Revision** diff A", "**Verdict** PENDING", "**Verdict** APPROVED", "PENDING — Confirm timeouts", "PASS — native tests").Replace(review)
	p.write(spec.Review, review)
	review = p.indexReview()
	report := p.inspect()
	if d := report.Records[spec.Review]; !d.Valid() {
		t.Fatalf("fixture is not valid: %v", issues(d))
	}
	digest := report.Records[spec.Review].Digest
	// Plain values are written unchanged.
	edit, err := report.Reassess(p.root, spec.Change{Expected: digest, Phase: "local", Revision: "diff B", Preview: true})
	if err != nil || !strings.Contains(edit.Appended, "- **Phase** local\n- **Revision** diff B\n") {
		t.Fatalf("plain values: %q %v", edit.Appended, err)
	}
	// One blank line separates the new evaluation from the review above it.
	if breaks := len(review) - len(strings.TrimRight(review, "\n")); !strings.HasPrefix(edit.Appended, strings.Repeat("\n", 2-breaks)+"## EVAL-002") || breaks > 2 {
		t.Fatalf("review ends in %d line breaks and gets %q", breaks, edit.Appended)
	}
	edit, err = report.Reassess(p.root, spec.Change{Expected: digest, Phase: "M01 <b>bold</b>", Revision: "fix_[x]*`a`"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"- **Phase** M01 &lt;b&gt;bold&lt;/b&gt;\n", "- **Revision** fix&#95;&#91;x&#93;&#42;&#96;a&#96;\n"} {
		if !strings.Contains(edit.Appended, want) {
			t.Errorf("missing %q in %q", want, edit.Appended)
		}
	}
	if strings.ContainsAny(strings.ReplaceAll(strings.SplitN(edit.Appended, "- **Phase** ", 2)[1], "**Revision**", ""), "<*`[") {
		t.Fatalf("active markup reached the review: %q", edit.Appended)
	}
	_, body, ok := strings.Cut(review, "## EVAL-001")
	if got := p.read(spec.Review); !ok || !strings.HasSuffix(got, "## EVAL-001"+body+edit.Appended) {
		t.Fatalf("review does not end with the appended evaluation:\n%s", got)
	}
}
