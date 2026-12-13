package initiative_test

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/initiative"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

const (
	slug = "expire-stale-reservations"
	id   = "2026-01/05-" + slug
)

// project keeps one initiative in a temporary directory.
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

func (p project) path(kind string) string { return initiative.Record{ID: id, Kind: kind}.Path() }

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
	record := initiative.Record{ID: id, Kind: kind}
	if err := record.Create(p.root, initiative.Options{Language: "en", Track: "standard", Compact: true}, false); err != nil {
		p.t.Fatal(err)
	}
	var b strings.Builder
	for line := range strings.SplitSeq(strings.TrimSuffix(p.read(kind), "\n"), "\n") {
		b.WriteString(strings.ReplaceAll(line, "...", "Confirm timeouts") + "\n")
		if strings.HasPrefix(line, "## ") {
			b.WriteString("\nUse a fake clock.\n")
		}
	}
	p.write(kind, b.String())
	return b.String()
}

func (p project) inspect() initiative.Report {
	p.t.Helper()
	entry, err := initiative.Resolve(p.root, id, "")
	if err != nil {
		p.t.Fatal(err)
	}
	report, err := initiative.Inspect(p.root, entry)
	if err != nil {
		p.t.Fatal(err)
	}
	return report
}

func (p project) document(kind string) *initiative.Document { return p.inspect().Records[kind] }

func issues(d *initiative.Document) []string {
	var out []string
	for _, issue := range d.Issues {
		out = append(out, issue.Code+": "+issue.Message)
	}
	return out
}

func TestNestedCheckboxCannotHideOpenWork(t *testing.T) {
	p := newProject(t)
	p.draft(initiative.Spec)
	plan := p.draft(initiative.Plan)
	if d := p.document(initiative.Plan); !d.Valid() {
		t.Fatalf("fixture is not valid: %v", issues(d))
	}
	const parent = "- [ ] M01.TASK01: Confirm timeouts\n"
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
			p.write(initiative.Plan, strings.Replace(plan, parent, parent+nested, 1))
			d := p.document(initiative.Plan)
			line := strings.Count(above, "\n") + strings.Count(nested, "\n") + 1
			want := markdown.Issue{Line: line, Code: "checkbox", Message: "Expected - [ ] or - [x] at the top level"}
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
	p.write(initiative.Plan, strings.Replace(plan, parent, parent+"  - Depends on the scheduler\n  - See the timeout table\n", 1))
	if d := p.document(initiative.Plan); !d.Valid() || len(d.Items) != 3 {
		t.Fatalf("nested notes changed the plan: %s %v", d.State, issues(d))
	}
}

func TestSectionContentInRecords(t *testing.T) {
	p := newProject(t)
	scope := p.draft(initiative.Spec)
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
			p.write(initiative.Spec, strings.Replace(scope, text, strings.Replace(text, "Use a fake clock.\n", body, 1), 1))
			if d := p.document(initiative.Spec); !d.Valid() {
				t.Fatalf("expected a recognized spec, got %s %v", d.State, issues(d))
			}
		})
	}
	p.write(initiative.Spec, strings.Replace(scope, text, strings.Replace(text, "Use a fake clock.", "- ...", 1), 1))
	d := p.document(initiative.Spec)
	if d.State != markdown.Partial || !slices.Equal(issues(d), []string{"incomplete: Complete the empty section"}) {
		t.Fatalf("expected one empty section, got %s %v", d.State, issues(d))
	}
}

func TestDiagnosticsFollowTheDocument(t *testing.T) {
	p := newProject(t)
	p.draft(initiative.Spec)
	review := initiative.Record{ID: id, Kind: initiative.Review}
	if err := review.Create(p.root, initiative.Options{Language: "en"}, false); err != nil {
		t.Fatal(err)
	}
	d := p.document(initiative.Review)
	want := []markdown.Issue{
		{Line: 6, Code: "incomplete", Message: "Complete Phase"},
		{Line: 7, Code: "incomplete", Message: "Complete Revision"},
		{Line: 8, Code: "incomplete", Message: "Complete a reviewer verdict"},
		{Line: 10, Code: "incomplete", Message: "Complete the empty section"},
		{Line: 12, Code: "incomplete", Message: "Complete the empty section"},
		{Line: 16, Code: "incomplete", Message: "Complete the AC result and evidence"},
		{Line: 18, Code: "incomplete", Message: "Complete the empty section"},
		{Line: 20, Code: "incomplete", Message: "Complete the final section"},
	}
	if d.State != markdown.Partial || !slices.Equal(d.Issues, want) {
		t.Fatalf("fresh review draft: %s\n%+v", d.State, d.Issues)
	}

	// A field or a result that is missing entirely is still reported, once.
	body := p.read(initiative.Review)
	p.write(initiative.Review, strings.NewReplacer("> Phase: ...\n", "", "> Verdict: PENDING\n", "", "- AC-01: PENDING — ...\n", "").Replace(body))
	got := issues(p.document(initiative.Review))
	for _, message := range []string{"incomplete: Complete Phase", "incomplete: Complete Verdict", "incomplete: Complete AC-01"} {
		if n := strings.Count(strings.Join(got, "\n"), message); n != 1 {
			t.Errorf("%q reported %d times in %v", message, n, got)
		}
	}

	// A plan with problems on several lines lists them in file order.
	plan := p.draft(initiative.Plan)
	plan = strings.Replace(plan, "### M01: Confirm timeouts", "### M01: ...", 1)
	plan = strings.Replace(plan, "- [ ] M01.CLOSE01: Confirm timeouts", "- [ ] M01.CLOSE01: ...\n- [ ] M02.TASK01: Misplaced", 1)
	p.write(initiative.Plan, strings.Replace(plan, "(AC-01)", "(AC-09)", 1))
	planned := p.document(initiative.Plan)
	if len(planned.Issues) < 4 || !slices.IsSortedFunc(planned.Issues, func(a, b markdown.Issue) int { return a.Line - b.Line }) {
		t.Fatalf("diagnostics out of order: %+v", planned.Issues)
	}
}

func TestMissingInitiativeWording(t *testing.T) {
	p := newProject(t)
	p.draft(initiative.Spec)
	const missing = "no initiative matches \"retire-legacy-queue\". Run `faber status` to list IDs"
	if _, err := initiative.Resolve(p.root, "retire-legacy-queue", ""); err == nil || err.Error() != missing {
		t.Fatalf("Resolve: %v", err)
	}
	if _, _, err := initiative.Show(p.root, initiative.Spec, "retire-legacy-queue"); err == nil || err.Error() != missing {
		t.Fatalf("Show: %v", err)
	}
	if _, err := initiative.ResolveDraft(p.root, initiative.Plan, "retire-legacy-queue", "", initiative.Options{}); err == nil || err.Error() != missing {
		t.Fatalf("ResolveDraft: %v", err)
	}
	// An initiative that exists without the requested record is a different answer.
	_, _, err := initiative.Show(p.root, initiative.Plan, slug)
	if err == nil || err.Error() != id+" has no plan record. Run `faber status "+id+"` to see its records" {
		t.Fatalf("missing record: %v", err)
	}
	if record, err := initiative.ResolveDraft(p.root, initiative.Plan, slug, "", initiative.Options{}); err != nil || record.ID != id {
		t.Fatalf("existing initiative: %+v %v", record, err)
	}
	_, err = initiative.NewDraft(initiative.Spec, "2026-01-05", "Expire")
	if !errors.Is(err, faber.ErrUsage) || !strings.HasSuffix(err.Error(), "use 3 to 6 lowercase kebab-case words, for example expire-stale-reservations") {
		t.Fatalf("slug guidance: %v", err)
	}
	if _, err := initiative.NewDraft(initiative.Spec, "2026-01-05", slug); err != nil {
		t.Fatalf("the suggested slug is rejected: %v", err)
	}
}

func TestEvidenceSection(t *testing.T) {
	p := newProject(t)
	p.draft(initiative.Spec)
	plan := p.draft(initiative.Plan)
	today := time.Now().Format(time.DateOnly)
	record := func(done, reopen []string, evidence string) (initiative.Edit, error) {
		report := p.inspect()
		change := initiative.Change{Expected: report.Records[initiative.Plan].Digest, Phase: "local", Revision: "diff 1"}
		return report.Record(p.root, change, initiative.Batch{Done: done, Reopen: reopen, Evidence: evidence})
	}

	first, err := record([]string{"M01.TASK01"}, nil, "make test passed")
	firstLine := "- " + today + " · Completed M01.TASK01 · local · diff 1 · make test passed\n"
	if err != nil || first.Appended != "\n## Evidence\n\n"+firstLine {
		t.Fatalf("first entry: %q %v", first.Appended, err)
	}
	second, err := record(nil, []string{"M01.TASK01"}, "flaky on CI")
	secondLine := "- " + today + " · Reopened M01.TASK01 · local · diff 1 · flaky on CI\n"
	if err != nil || second.Appended != "\n"+secondLine {
		t.Fatalf("second entry: %q %v", second.Appended, err)
	}
	if got := p.read(initiative.Plan); got != plan+"\n## Evidence\n\n"+firstLine+"\n"+secondLine {
		t.Fatalf("entries do not form one list under one heading:\n%s", got)
	}
	if d := p.document(initiative.Plan); !d.Valid() {
		t.Fatalf("plan with evidence: %v", issues(d))
	}

	// A heading after the evidence starts a new evidence section instead of
	// filing the entry under unrelated text.
	p.write(initiative.Plan, p.read(initiative.Plan)+"\n## Notes\n\nFollow up next week.\n")
	third, err := record([]string{"M01.TASK01"}, nil, "rerun passed")
	if err != nil || !strings.HasPrefix(third.Appended, "\n## Evidence\n\n- ") {
		t.Fatalf("entry after another section: %q %v", third.Appended, err)
	}

	// One blank line separates the heading from the plan however the file ends.
	for _, tail := range []string{"", "\n", "\n\n\n"} {
		p.write(initiative.Plan, strings.TrimRight(plan, "\n")+tail)
		if _, err := record([]string{"M01.TASK01"}, nil, "make test passed"); err != nil {
			t.Fatalf("plan ending in %q: %v", tail, err)
		}
		above, _, found := strings.Cut(p.read(initiative.Plan), "## Evidence\n\n- ")
		if breaks := len(above) - len(strings.TrimRight(above, "\n")); !found || breaks != max(2, len(tail)) {
			t.Fatalf("plan ending in %q has %d line breaks before the heading", tail, breaks)
		}
	}

	// Evidence that would not render as a list item is refused and nothing is written.
	hidden := plan + "\n## Evidence\n\n~~~\nunclosed example\n"
	p.write(initiative.Plan, hidden)
	if _, err := record([]string{"M01.TASK01"}, nil, "make test passed"); err == nil || !strings.Contains(err.Error(), "cannot append visible evidence") {
		t.Fatalf("expected a refusal, got %v", err)
	}
	if got := p.read(initiative.Plan); got != hidden {
		t.Fatalf("refused record changed the plan:\n%s", got)
	}
}

func TestReassessEscapesMetadata(t *testing.T) {
	p := newProject(t)
	p.draft(initiative.Spec)
	review := p.draft(initiative.Review)
	review = strings.NewReplacer("Phase: Confirm timeouts", "Phase: local", "Revision: Confirm timeouts", "Revision: diff A", "Verdict: PENDING", "Verdict: APPROVED", "PENDING — Confirm timeouts", "PASS — native tests").Replace(review)
	p.write(initiative.Review, review)
	report := p.inspect()
	if d := report.Records[initiative.Review]; !d.Valid() {
		t.Fatalf("fixture is not valid: %v", issues(d))
	}
	digest := report.Records[initiative.Review].Digest
	// Plain values are written unchanged.
	edit, err := report.Reassess(p.root, initiative.Change{Expected: digest, Phase: "local", Revision: "diff B", Preview: true})
	if err != nil || !strings.Contains(edit.Appended, "> Phase: local\n> Revision: diff B\n") {
		t.Fatalf("plain values: %q %v", edit.Appended, err)
	}
	// One blank line separates the new evaluation from the review above it.
	if breaks := len(review) - len(strings.TrimRight(review, "\n")); !strings.HasPrefix(edit.Appended, strings.Repeat("\n", 2-breaks)+"## Re-evaluation (") || breaks > 2 {
		t.Fatalf("review ends in %d line breaks and gets %q", breaks, edit.Appended)
	}
	edit, err = report.Reassess(p.root, initiative.Change{Expected: digest, Phase: "M01 <b>bold</b>", Revision: "fix_[x]*`a`"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"> Phase: M01 &lt;b&gt;bold&lt;/b&gt;\n", "> Revision: fix&#95;&#91;x&#93;&#42;&#96;a&#96;\n"} {
		if !strings.Contains(edit.Appended, want) {
			t.Errorf("missing %q in %q", want, edit.Appended)
		}
	}
	if strings.ContainsAny(strings.SplitN(edit.Appended, "> Phase: ", 2)[1], "<*`[") {
		t.Fatalf("active markup reached the review: %q", edit.Appended)
	}
	if got := p.read(initiative.Review); got != review+edit.Appended {
		t.Fatalf("review does not end with the appended evaluation:\n%s", got)
	}
}
