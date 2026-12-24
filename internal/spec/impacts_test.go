package spec_test

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

const compactImpact = "- IMP-01: Keep the existing timeout message."

func TestImpactGrammar(t *testing.T) {
	t.Run("separate label and description", func(t *testing.T) {
		p := newProject(t)
		base := p.draft(spec.Requirements)
		for _, value := range []string{"**`CLI`** — <span></span>", "**`CLI`** — []()", "**&#x3164;** — Print the name.", "**<https://example.com>** — …", "**UI — CLI** — **...**"} {
			p.write(spec.Requirements, strings.Replace(base, compactImpact, "- IMP-01: "+value, 1))
			if actual := p.document(spec.Requirements); actual.State != markdown.Partial || actual.Impacts != nil {
				t.Errorf("unexpectedly complete %q: %s %+v", value, actual.State, actual.Impacts)
			}
		}
	})
	t.Run("full and compact", impactShapes)
	t.Run("absence and visibility", impactVisibility)
	t.Run("malformed or misplaced", impactBoundaries)
	t.Run("choice links", impactChoices)
	t.Run("task links and execution", impactTasks)
	t.Run("unknown response", impactPlanStates)
	t.Run("reservations", impactReservations)
	t.Run("numeric identities", impactIdentities)
	t.Run("withdrawn findings", reservedFindings)
	t.Run("unsupported inputs", unsupportedImpacts)
}

func impactShapes(t *testing.T) {
	p := newProject(t)
	compact := p.draft(spec.Requirements)
	full := strings.NewReplacer(
		"standard (compact)", "architectural",
		"## 2. Requirements (FR / NFR)", "## 2. Context\n\nA timer.\n\n## 3. Goals\n\nOne deadline.\n\n## 4. Limits\n\nNo extensions.\n\n## 5. Rules",
		"- NFR-01:", "## 6. Quality\n\n- NFR-01:",
		"## 3. Acceptance", "## 7. Acceptance",
		"## 4. Impacts", "## 8. Impacts",
		"### Questions", "## 9. Risks\n\nClock drift.\n\n## 10. Choices\n\n### Questions",
	).Replace(compact)
	const content = "- IMP-08 (FR-01, NFR-01): **CLI** — A saída\n  continuará a mesma.\n- IMP-02: **API.** No change.\n\nPreserve this paragraph."
	for _, source := range []string{compact, full, strings.Split(compact, compactImpact)[0] + compactImpact} {
		text := strings.Replace(source, compactImpact, content, 1)
		before, _, ok := strings.Cut(text, "- IMP-08")
		if !ok {
			t.Fatal("fixture lost its impact area")
		}
		line := 1 + strings.Count(before, "\n")
		for _, ending := range []string{"\n", "\r\n"} {
			raw := strings.ReplaceAll(text, "\n", ending)
			p.write(spec.Requirements, raw)
			d := p.document(spec.Requirements)
			want := []spec.Impact{
				{ID: "IMP-08", Area: "CLI", Text: "A saída continuará a mesma.", Line: line, EndLine: line + 1, Sources: []string{"FR-01", "NFR-01"}},
				{ID: "IMP-02", Text: "**API.** No change.", Line: line + 2, EndLine: line + 2, Sources: []string{}},
			}
			if !d.Valid() || !reflect.DeepEqual(d.Impacts, want) || d.NoImpacts != nil || d.Source() != raw || p.read(spec.Requirements) != raw {
				t.Fatalf("wrong effects or changed source: %+v %v", d.Impacts, d.Issues)
			}
			for _, id := range []string{"FR-01", "NFR-01"} {
				if !slices.Equal(d.ScopeLinks[id], []spec.ChoiceLink{{Relation: "Source of", ID: "IMP-08", Line: line}}) {
					t.Fatalf("incorrect backlink for %s: %v", id, d.ScopeLinks)
				}
			}
			if !slices.Equal(d.Coverage["AC-01"], want[0].Sources) || len(d.Coverage) != 1 || d.ImpactPlan != "missing" {
				t.Fatal("impact sources changed acceptance coverage or implied an existing plan", d.Coverage, d.ImpactPlan)
			}
		}
	}
}

func impactVisibility(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements) + question
	const opaque = "### IMP-07: Example\n\n> - IMP-03: Quoted.\n\n~~~markdown\n- No impacts: A sample.\n- IMP-04: Code.\n~~~\n\n    - IMP-05: Indented.\n\n<!--\n- IMP-06: Hidden.\n-->\n\nSee IMP-07 here.\n- IMP-08 is a reference.\n"
	for _, declaration := range []string{"", "- IMP-01:", "- IMP-01: ...", "- IMP-01: **CLI** — …", "- IMP-01: **CLI** —", "- IMP-01: **…** — Text", "- IMP-01: <!-- hidden\n  still hidden -->", "- IMP-01: **API** — <!-- invisible -->", "- IMP-01: **`api`** — <!-- invisible -->", "- IMP-01: <span></span>", "- No impacts:", "- No impacts: **...**", "- No impacts: &#8203;", "- No impacts: <!-- reason -->"} {
		raw := strings.Replace(base, compactImpact, opaque+"\n"+declaration, 1)
		p.write(spec.Requirements, raw)
		d := p.document(spec.Requirements)
		if d.State != markdown.Partial || d.NoImpacts != nil || d.Impacts != nil || len(d.Issues) == 0 || d.Source() != raw {
			t.Errorf("empty or hidden %q completed the area: %s %+v %v", declaration, d.State, d.Impacts, d.Issues)
		}
	}
	raw := strings.Replace(base, compactImpact, opaque+"\n- No impacts: Only tests\n  use this clock.", 1)
	p.write(spec.Requirements, raw)
	d := p.document(spec.Requirements)
	if !d.Valid() || len(d.Impacts) != 0 || d.NoImpacts == nil || d.NoImpacts.Text != "Only tests use this clock." || !strings.HasPrefix(strings.Split(raw, "\n")[d.NoImpacts.Line-1], "- No impacts:") || len(d.Choices) != 1 {
		t.Fatal(d.NoImpacts, d.Impacts, d.Issues)
	}
	for _, visible := range []string{"[Public API](api.md)", "<https://example.com>", "`<!-- literal -->`", "**API** — <!-- note --> [API](api.md)"} {
		p.write(spec.Requirements, strings.Replace(base, compactImpact, "- IMP-12: "+visible, 1))
		if d := p.document(spec.Requirements); !d.Valid() || len(d.Impacts) != 1 {
			t.Error(visible, d.Issues)
		}
	}
}

func impactBoundaries(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	for _, wrong := range []string{
		"- IMP-02 (FR-01, FR-01): Twice.", "- IMP-02 (FR-10): Unknown.",
		"- IMP-02 (AC-01): A criterion.", "- IMP-02 (IMP-01): An impact.",
		"- IMP-2: Too short.", "* IMP-09: Wrong marker.", "- imp-09: Wrong case.",
		"- IMP-02: Hidden heading\n  ====", "- Prose.\n  - IMP-05: Nested.",
		"- IMP-01: Duplicate.", "- IMP-001: Same decimal value.",
		"- RISK-01: Drift.\n- IMP-09: Too late.",
		"### Questions\n\n- IMP-03: Too late.", "### Decisões\n\n- IMP-03: Too late.",
		"- No impacts: No change.", "- Retired: IMP-02",
	} {
		raw := strings.Replace(base, compactImpact, compactImpact+"\n\n"+wrong, 1)
		p.write(spec.Requirements, raw)
		if d := p.document(spec.Requirements); d.State != markdown.Invalid || d.Impacts != nil || d.ScopeLinks != nil {
			t.Errorf("accepted %q or exposed invalid trace: %s %v", wrong, d.State, d.Issues)
		}
	}
	for _, raw := range []string{
		strings.Replace(base, "## 2.", "- IMP-08: Wrong section.\n\n## 2.", 1),
		strings.Replace(base, compactImpact, "- No impacts: Not here.\n- No impacts: Twice.", 1),
		strings.Replace(base, compactImpact, "- No impacts: Not here.\n"+compactImpact, 1),
		base + question + "\n### Notes\n\n- IMP-02: After a choice.\n",
	} {
		p.write(spec.Requirements, raw)
		if d := p.document(spec.Requirements); d.State != markdown.Invalid {
			t.Fatal("accepted misplaced or mixed declaration", d.Issues)
		}
	}
}

func impactChoices(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	history := strings.NewReplacer("Affects FR-01", "Affects IMP-01", "Changes AC-01", "Changes IMP-01").Replace(question + answer + amendment)
	p.write(spec.Requirements, base+history)
	plan := p.draft(spec.Plan)
	decision := strings.NewReplacer("DEC-01", "DEC-02", "Affects FR-01", "Affects IMP-01", "- Answers [Q-01](#q-01)\n", "").Replace(answer)
	p.write(spec.Plan, strings.Replace(plan, "## 3.", decision+"\n## 3.", 1))
	r := p.inspect()
	d := r.Records[spec.Requirements]
	if !d.Valid() || !r.Records[spec.Plan].Valid() {
		t.Fatal(d.Issues, r.Records[spec.Plan].Issues)
	}
	var got []string
	for _, l := range d.ScopeLinks["IMP-01"] {
		got = append(got, l.Relation+" "+l.ID)
		source := d.Source()
		if l.ID == "DEC-02" {
			source = r.Records[spec.Plan].Source()
		}
		if !strings.Contains(strings.Split(source, "\n")[l.Line-1], "IMP-01") {
			t.Fatal("wrong choice line", l)
		}
	}
	if !slices.Equal(got, []string{"Affected by Q-01", "Affected by DEC-01", "Changed by AMD-01", "Affected by DEC-02"}) {
		t.Fatal(got)
	}
	for _, rel := range []string{"Affects", "Changes"} {
		raw := strings.Replace(base+history, rel+" IMP-01", rel+" IMP-98", 1)
		p.write(spec.Requirements, reserveIn(raw, "IMP-98"))
		if d := p.document(spec.Requirements); d.State != markdown.Invalid || len(d.Choices) != 0 {
			t.Fatal("choice linked a retired impact", d.Issues)
		}
	}
}

func impactTasks(t *testing.T) {
	p := newProject(t)
	req := strings.Replace(p.draft(spec.Requirements), compactImpact, compactImpact+"\n- IMP-02: Keep the API.\n- IMP-03: A separate change.", 1)
	p.write(spec.Requirements, req)
	plan := strings.Replace(p.draft(spec.Plan), "M01.TASK01: Confirm timeouts", "M01.TASK01 (IMP-01, IMP-02): Confirm timeouts\n- M01.TASK02 (IMP-01): Document APIs", 1)
	p.write(spec.Plan, plan)
	p.approve(spec.Plan)
	req, plan = p.read(spec.Requirements), p.read(spec.Plan)
	check := func(scored, marked bool) {
		t.Helper()
		r := p.inspect()
		scope, design := r.Records[spec.Requirements], r.Records[spec.Plan]
		work, _, known := design.PlanDeclarations()
		if !design.Valid() || !scope.Valid() || known != scored || len(work) != 4 || scope.ImpactPlan != "complete" {
			t.Fatal(scope.Issues, design.Issues, known, work)
		}
		if work[0].Text != "Confirm timeouts" || !slices.Equal(work[0].Impacts, []string{"IMP-01", "IMP-02"}) || len(work[0].Criteria) != 0 || work[0].Checked != marked || len(work[2].Impacts) != 0 || !slices.Equal(work[2].Criteria, []string{"AC-01"}) {
			t.Fatal("the task and validation lost their distinct meanings", work)
		}
		want := []spec.ChoiceLink{{Relation: "Addressed by", ID: "M01.TASK01", Line: work[0].Line}, {Relation: "Addressed by", ID: "M01.TASK02", Line: work[1].Line}}
		if !slices.Equal(scope.ScopeLinks["IMP-01"], want) || !slices.Equal(scope.ScopeLinks["IMP-02"], want[:1]) || len(scope.ScopeLinks["IMP-03"]) != 0 || len(scope.Coverage) != 1 {
			t.Fatal(scope.ScopeLinks, scope.Coverage)
		}
		s := spec.Summarize(r)
		if s.Plan != scored || scored && (s.Items.Total != 4 || (s.Items.Marked == 1) != marked) || p.read(spec.Requirements) != req || p.read(spec.Plan) != plan {
			t.Fatal("trace manufactured evidence or changed a baseline", s)
		}
	}
	check(true, false)
	initial := p.draft(spec.Execution)
	if !strings.Contains(initial, "- [ ] M01.TASK01 (IMP-01, IMP-02): Confirm timeouts\n") {
		t.Fatal("the checklist lost what a task answers for", initial)
	}
	p.record(entry("The message stays", "done", "The existing timeout message was printed.", "M01.TASK01")...)
	check(true, true)
	p.write(spec.Execution, strings.Replace(p.read(spec.Execution), "- [x]", "- [ ]", 1))
	if d := p.document(spec.Execution); d.Valid() {
		t.Fatal("mismatched mark was accepted")
	}
	check(false, false)
}

func impactPlanStates(t *testing.T) {
	p := newProject(t)
	req := reserveIn(p.draft(spec.Requirements), "IMP-05")
	p.write(spec.Requirements, req)
	p.approve(spec.Requirements)
	req = p.read(spec.Requirements)
	check := func(state, projection string) {
		t.Helper()
		r := p.inspect()
		d, plan := r.Records[spec.Requirements], r.Records[spec.Plan]
		if !d.Valid() || d.ImpactPlan != projection || plan.State != state || len(d.ScopeLinks["IMP-01"]) != 0 || len(d.Impacts) != 1 || p.read(spec.Requirements) != req {
			t.Fatalf("want %s and %s: got %s and %s, %v %v", state, projection, plan.State, d.ImpactPlan, plan.Issues, d.ScopeLinks)
		}
		if state != markdown.Absent && state != markdown.Recognized && len(plan.Issues) == 0 {
			t.Fatal("the projection lacks a diagnostic")
		}
	}
	check(markdown.Absent, "missing")
	plan := p.draft(spec.Plan)
	check(markdown.Recognized, "complete")
	partial := strings.NewReplacer("M01.TASK01:", "M01.TASK01 (IMP-01):", "M01.CLOSE01: Confirm timeouts", "M01.CLOSE01: ...").Replace(plan)
	p.write(spec.Plan, partial)
	check(markdown.Partial, "partial")
	for _, pair := range [][2]string{
		{"TASK01:", "TASK01 (IMP-05):"}, {"TASK01:", "TASK01 (IMP-09):"},
		{"TASK01:", "TASK01 (IMP-01, IMP-01):"}, {"TASK01:", "TASK01 (AC-01):"},
		{"(AC-01)", "(IMP-01)"}, {"(AC-01)", "(AC-01, IMP-01)"},
		{"CLOSE01:", "CLOSE01 (IMP-01):"}, {"FINAL01:", "FINAL01 (IMP-01):"},
		{"## 3.", compactImpact + "\n\n## 3."},
	} {
		p.write(spec.Plan, strings.Replace(plan, pair[0], pair[1], 1))
		check(markdown.Invalid, "invalid")
	}
	p.write(spec.Plan, strings.Replace(plan, "plan v8", "plan v7", 1))
	check(markdown.Unrecognized, "invalid")
	p.write(spec.Plan, plan)
	if err := p.root.Chmod(p.path(spec.Plan), 0); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		check(spec.Unreadable, "unreadable")
		if f, err := p.inspect().FocusRequirements(""); err != nil || f.Eligible {
			t.Fatal("unreadable plan allowed an edit", f, err)
		}
	}
	if err := p.root.Chmod(p.path(spec.Plan), 0600); err != nil {
		t.Fatal(err)
	}
	// Research that nobody can read stops only what depends on it.
	p.write(spec.Research, "Notes.\n")
	if err := p.root.Chmod(p.path(spec.Research), 0); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		if r := p.inspect(); r.Records[spec.Research].State != spec.Unreadable || !r.Records[spec.Requirements].Valid() {
			t.Fatal(r.Records[spec.Research], r.Records[spec.Requirements])
		}
	}
	if err := p.root.Remove(p.path(spec.Research)); err != nil {
		t.Fatal(err)
	}
	entry, err := spec.Resolve(p.root, id, "")
	if err != nil {
		t.Fatal(err)
	}
	if err = p.root.Remove(p.path(spec.Plan)); err != nil {
		t.Fatal(err)
	}
	if err = p.root.Symlink("requirements.md", p.path(spec.Plan)); err != nil {
		t.Fatal(err)
	}
	if _, err = spec.Inspect(p.root, entry); err == nil {
		t.Fatal("a raced symlink must fail inspection")
	}
}

func reserveIn(source, id string) string {
	return strings.Replace(source, "\n## 1.", "\n- Retired: "+id+"\n\n## 1.", 1)
}

func impactReservations(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	source := reserveIn(base, "IMP-07")
	p.write(spec.Requirements, source)
	d := p.document(spec.Requirements)
	if !d.Valid() || len(d.Retired) != 1 || d.Retired[0].ID != "IMP-07" || len(d.Impacts) != 1 || strings.Split(source, "\n")[d.Retired[0].Line-1] != "- Retired: IMP-07" {
		t.Fatal(d.Issues, d.Retired, d.Impacts)
	}
	p.write(spec.Requirements, strings.Replace(source, compactImpact, "", 1))
	if d := p.document(spec.Requirements); d.State != markdown.Partial || len(d.Retired) != 1 || d.NoImpacts != nil {
		t.Fatal("retiring the final impact supplied an answer", d.Issues)
	}
	for _, raw := range []string{
		strings.Replace(source, "IMP-01:", "IMP-007:", 1), reserveIn(source, "IMP-007"), reserveIn(source, "IMP-07"),
		reserveIn(base, "REF-01"), reserveIn(base, "M01.TASK02"), reserveIn(base, "G-1"), reserveIn(base, "FR-02, FR-03"),
		reserveIn(base, "IMP-03\n  A more detailed note."), reserveIn(base, "IMP-03\n  - IMP-04: Nested."),
		strings.Replace(reserveIn(base, "FR-07"), "IMP-01:", "IMP-01 (FR-07):", 1),
	} {
		p.write(spec.Requirements, raw)
		if d := p.document(spec.Requirements); d.State != markdown.Invalid {
			t.Fatalf("invalid reservation accepted: %s", raw)
		}
	}
	raw := strings.Replace(base, "\n## 1.", "\n> - Retired: IMP-01\n\n~~~\n- Retired: FR-01\n~~~\n\n## 1.", 1)
	p.write(spec.Requirements, raw)
	if d := p.document(spec.Requirements); !d.Valid() || len(d.Retired) != 0 {
		t.Fatal("opaque reservation became active", d.Issues, d.Retired)
	}
	p.write(spec.Requirements, reserveIn(base, "FR-099"))
	r := p.inspect()
	edited, err := r.PrepareRequirements([]spec.RequirementOperation{{Op: "add", Kind: "FR", Text: "Keep the clock."}})
	if err != nil || len(edited.Changes) != 1 || edited.Changes[0].ID != "FR-100" {
		t.Fatal("an existing editor reused a retired suffix", err, edited.Changes)
	}
}

func impactIdentities(t *testing.T) {
	p := newProject(t)
	req := p.draft(spec.Requirements)
	research := p.draft(spec.Research)
	for _, bad := range []string{reserveIn(research, "REF-001"), reserveIn(research, "IMP-01"), research + "\n- Retired: REF-02\n", strings.Replace(research, "- REF-01:", "- REF-001: Other.\n- REF-01:", 1)} {
		p.write(spec.Research, bad)
		if d := p.document(spec.Research); d.State != markdown.Invalid {
			t.Fatal(d.Issues, bad)
		}
	}
	p.write(spec.Research, reserveIn(research, "REF-03"))
	if d := p.document(spec.Research); !d.Valid() || len(d.References) != 1 || len(d.Retired) != 1 {
		t.Fatal(d.Issues, d.References, d.Retired)
	}
	p.write(spec.Requirements, reserveIn(req+question+answer, "DEC-03"))
	plan := p.draft(spec.Plan)
	dec := strings.Replace(answer, "- Answers [Q-01](#q-01)\n", "", 1)
	for _, bad := range []string{
		reserveIn(plan, "DEC-003"), reserveIn(plan, "DEC-001"), reserveIn(plan, "M001.TASK001"),
		reserveIn(plan, "M001"), reserveIn(plan, "FINAL001"), reserveIn(plan, "M01.VAL001"),
		strings.Replace(plan, "## 3.", strings.Replace(dec, "DEC-01", "DEC-001", 1)+"\n## 3.", 1),
		strings.Replace(plan, "## 3.", strings.Replace(dec, "DEC-01", "DEC-003", 1)+"\n## 3.", 1),
		strings.Replace(plan, "M01.TASK01:", "M01.TASK001: Other.\n- M01.TASK01:", 1),
		strings.Replace(plan, "FINAL01:", "FINAL001: Other.\n- FINAL01:", 1),
	} {
		p.write(spec.Plan, bad)
		if d := p.document(spec.Plan); d.State != markdown.Invalid || !slices.ContainsFunc(d.Issues, func(issue markdown.Issue) bool { return issue.Code == "duplicate" }) {
			t.Fatalf("wrong namespace: %v\n%s", d.Issues, bad)
		}
	}
	p.write(spec.Plan, reserveIn(reserveIn(plan, "M02.TASK01"), "M01.TASK02"))
	if d := p.document(spec.Plan); !d.Valid() || len(d.Retired) != 2 || len(d.Items) != 3 {
		t.Fatal(d.Issues, d.Retired, d.Items)
	}
	for _, bad := range []string{
		reserveIn(req, "AC-001"), reserveIn(req, "FR-001"), reserveIn(req+question, "Q-001"),
		reserveIn(req+amendment, "AMD-001"), reserveIn(req+"\n- RISK-01: Drift.\n", "RISK-001"),
		reserveIn(reserveIn(req, "G-18446744073709551616"), "G-018446744073709551616"),
	} {
		p.write(spec.Requirements, bad)
		if d := p.document(spec.Requirements); d.State != markdown.Invalid {
			t.Fatal(d.Issues, bad)
		}
	}
}

func reservedFindings(t *testing.T) {
	p := reviewing(t, 1)
	empty := reserveIn(p.read(spec.Review), "REV-007")
	p.write(spec.Review, empty)
	if d := p.document(spec.Review); d.State != markdown.Partial || len(d.Retired) != 1 || d.NextFinding() != "REV-008" {
		t.Fatal("lost a reservation", d.Issues, d.Retired)
	}
	small := raise("REV-008", "MINOR", "Rename the flag")
	if _, err := p.tryEvaluate("APPROVED", raise("REV-007", "MINOR", "Rename the flag"), judge("pass", "AC-01")); err == nil || !strings.Contains(err.Error(), "the next finding is REV-008") {
		t.Fatal("reused a retired number", err)
	}
	p.evaluate("APPROVED", small, judge("pass", "AC-01"))
	body := p.read(spec.Review)
	if !strings.Contains(body, "- Retired: REV-007\n") {
		t.Fatal("the evaluation dropped a reservation", body)
	}
	for _, bad := range []string{
		strings.ReplaceAll(strings.ReplaceAll(body, "REV-008", "REV-0007"), "rev-008", "rev-0007"),
		strings.Replace(body, "Retired: REV-007", "Retired: EVAL-002", 1),
		strings.Replace(body, "## 2. Evaluations\n", "## 2. Evaluations\n\n- Retired: REV-009\n", 1),
	} {
		p.write(spec.Review, bad)
		if d := p.document(spec.Review); d.State != markdown.Invalid {
			t.Fatal(d.Issues, bad)
		}
		if _, err := p.tryEvaluate("APPROVED", judge("pass", "AC-01")); err == nil || p.read(spec.Review) != bad {
			t.Fatal("recorded over a malformed reservation", err)
		}
	}
}

func unsupportedImpacts(t *testing.T) {
	p := newProject(t)
	req := p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	exec := p.draft(spec.Execution)
	for kind, raw := range map[string]string{spec.Requirements: req, spec.Plan: plan} {
		current := map[string]string{spec.Requirements: "v7", spec.Plan: "v8"}[kind]
		old := strings.Replace(raw, current+" en -->", "v6 -->", 1)
		p.write(kind, old)
		r := p.inspect()
		d := r.Records[kind]
		if d.State != markdown.Unrecognized || len(d.Issues) != 1 || !strings.Contains(d.Issues[0].Message, current) || d.Impacts != nil || d.Items != nil || d.ScopeLinks != nil || d.Digest == "" || d.Source() != old {
			t.Fatal(d.Issues, d.State, d.Impacts, d.Items)
		}
		if _, src, err := spec.Show(p.root, kind, id); err != nil || string(src) != old || p.read(spec.Execution) != exec || r.Records[spec.Execution].Valid() {
			t.Fatal("unsupported files or their pins were rewritten", err)
		}
		p.write(kind, raw)
	}
}
