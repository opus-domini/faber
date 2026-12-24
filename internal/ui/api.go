package ui

import (
	"bytes"
	"maps"

	"path/filepath"
	"slices"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// The answers of the API are these structs and nothing else. Each field is
// written in every answer, and no list is ever null, so the interface reads one
// shape. TestAPIContract writes web/src/api.gen.ts from them.

// Project answers /api/project.
type Project struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	// At most one is set. Both are empty when Git is unavailable.
	Branch   string `json:"branch"`
	Detached string `json:"detached"`
}

// SpecList answers /api/specs, newest first.
type SpecList struct {
	Specs []SpecRow `json:"specs"`
}

// SpecRow is what the list shows of one spec.
type SpecRow struct {
	ID      string        `json:"id"`
	Title   string        `json:"title"`
	Records []RecordState `json:"records"`
	Summary Summary       `json:"summary"`
}

// RecordState is the state of one record of a spec.
type RecordState struct {
	Kind  string `json:"kind"`
	State string `json:"state"`
}

// Summary holds the counts of a whole spec, computed once by the inspection.
type Summary struct {
	// Plan requires a recognized design and, when present, a valid execution history.
	Plan       bool       `json:"plan"`
	Items      Progress   `json:"items"`
	Milestones []Progress `json:"milestones"`
	Final      Progress   `json:"final"`
	// Reopenings counts, per item, the entries that reopened it.
	Reopenings map[string]int `json:"reopenings"`
	// Latest is the index of the latest evaluation, or -1.
	Latest int `json:"latest"`
	// Verdict and Revision are those of the latest evaluation, or empty.
	Verdict  string `json:"verdict"`
	Revision string `json:"revision"`
}

// Progress counts the marked items of a milestone, of the final checks or of a plan.
type Progress struct {
	ID         string `json:"id"`
	Marked     int    `json:"marked"`
	Total      int    `json:"total"`
	Reopenings int    `json:"reopenings"`
}

// Spec answers /api/specs/{month}/{day}.
type Spec struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Summary Summary `json:"summary"`
	// Purpose is the first paragraph of the summary of the requirements, rendered.
	// Its line is zero when the requirements have none.
	Purpose Fragment `json:"purpose"`
	Records Records  `json:"records"`
}

// Fragment is a part of a record, rendered as inert HTML, and the line it starts at.
type Fragment struct {
	Line int    `json:"line"`
	HTML string `json:"html"`
}

// Records holds the five records of a spec, present or not.
type Records struct {
	Requirements Document `json:"requirements"`
	Research     Document `json:"research"`
	Plan         Document `json:"plan"`
	Execution    Document `json:"execution"`
	Review       Document `json:"review"`
}

// Document is one record as the inspection reads it. What the inspection could not
// read with confidence is left empty, so the interface never draws a guess.
type Document struct {
	Kind        string       `json:"kind"`
	Path        string       `json:"path"`
	State       string       `json:"state"`
	Digest      string       `json:"digest"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	Title       string       `json:"title"`
	Lines       int          `json:"lines"`
	// Approval is the state of the approval of the requirements or the plan, which
	// can differ from the status that the file still says. Empty for other records.
	Approval string `json:"approval"`
	// Source is the text of the file. Bytes that are not UTF-8 read as U+FFFD,
	// and InvalidUTF8 says so; the digest is always that of the bytes.
	Source      string                       `json:"source"`
	InvalidUTF8 bool                         `json:"invalid_utf8"`
	HTML        string                       `json:"html"`
	Rules       map[string]spec.Rule         `json:"rules"`
	Scope       []spec.ScopeItem             `json:"scope"`
	Impacts     []Impact                     `json:"impacts"`
	NoImpacts   *spec.Rule                   `json:"no_impacts"`
	ImpactPlan  string                       `json:"impact_plan"`
	Retired     []spec.RuleLocation          `json:"retired"`
	ScopeLinks  map[string][]spec.ChoiceLink `json:"scope_links"`
	Choices     []spec.Choice                `json:"choices"`
	Criteria    []spec.Criterion             `json:"criteria"`
	Boundaries  []spec.Boundary              `json:"boundaries"`
	Branch      *spec.Rule                   `json:"branch"`
	Milestones  []Milestone                  `json:"milestones"`
	Items       []Item                       `json:"items"`
	Final       []Item                       `json:"final"`

	// Recommendations and References are what a research holds.
	Recommendations []Recommendation `json:"recommendations"`
	References      []spec.Source    `json:"references"`

	Events []Event `json:"events"`
	// Limits are those that no later entry lifted.
	Limits      []spec.Standing `json:"limits"`
	Evaluations []Evaluation    `json:"evaluations"`
	Findings    []Finding       `json:"findings"`
	// Judgements say where each criterion stands after the latest evaluation.
	Judgements []Judgement `json:"judgements"`
}

// Recommendation is a point of a research. Waits says that a decision is due and
// that no item of the requirements or the plan answers the point yet.
type Recommendation struct {
	ID         string   `json:"id"`
	Word       string   `json:"word"`
	Title      string   `json:"title"`
	Line       int      `json:"line"`
	Sources    []string `json:"sources"`
	AnsweredBy []string `json:"answered_by"`
	Waits      bool     `json:"waits"`
}

// Impact includes the entire source span and always supplies an area,
// even when the author left the optional label out.
type Impact struct {
	ID      string   `json:"id"`
	Area    string   `json:"area"`
	Text    string   `json:"text"`
	Line    int      `json:"line"`
	EndLine int      `json:"end_line"`
	Sources []string `json:"sources"`
}

// Diagnostic is one problem the inspection found, at its line.
type Diagnostic struct {
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Milestone is a milestone of the plan, at its line, with what it delivers if
// the plan says it.
type Milestone struct {
	ID       string     `json:"id"`
	Text     string     `json:"text"`
	Line     int        `json:"line"`
	Delivers *spec.Rule `json:"delivers"`
}

// Item is one item of a milestone, or a final check declared by ID.
type Item struct {
	Phase    string   `json:"phase"`
	ID       string   `json:"id"`
	Text     string   `json:"text"`
	Line     int      `json:"line"`
	Checked  *bool    `json:"checked"`
	Mark     int      `json:"mark"`    // The line of its checkbox in execution.md, or zero.
	Outcome  string   `json:"outcome"` // The last word of the evidence about it, or empty.
	Entry    string   `json:"entry"`   // The entry with that word, or empty.
	Criteria []string `json:"criteria"`
	Impacts  []string `json:"impacts"`
}

// Event is one entry of the evidence, at its line of execution.md.
type Event struct {
	ID       string    `json:"id"`
	Line     int       `json:"line"`
	Title    string    `json:"title"`
	Date     string    `json:"date"`
	Revision string    `json:"revision"`
	Repairs  []string  `json:"repairs"`
	Outcomes []Outcome `json:"outcomes"`
	Text     string    `json:"text"`
}

// Outcome is one line of an entry: a word and the items it is about.
type Outcome struct {
	Word     string   `json:"word"`
	IDs      []string `json:"ids"`
	Findings []string `json:"findings"`
	Entries  []string `json:"entries"`
	Text     string   `json:"text"`
	Line     int      `json:"line"`
}

// Evaluation is one evaluation of the review, in record order.
type Evaluation struct {
	ID       string `json:"id"`
	Line     int    `json:"line"`
	Title    string `json:"title"`
	Verdict  string `json:"verdict"`
	Date     string `json:"date"`
	Revision string `json:"revision"`
	// After is the last entry of the evidence that the reviewer read, or empty.
	After  string   `json:"after"`
	Held   Held     `json:"held"`
	Limits []string `json:"limits"`
	// Text opens the evaluation, and Checks says how it was checked.
	Text   Fragment `json:"text"`
	Checks Fragment `json:"checks"`
	// Raised are the findings that it raised, and Open those that stay open after it.
	Raised    []string   `json:"raised"`
	Open      []string   `json:"open"`
	Results   []Result   `json:"results"`
	Decisions []Decision `json:"decisions"`
}

// Held says whether the project holds what the reviewer read. Known is false
// when the evaluation does not say what that was, or Git gives no answer.
type Held struct {
	Known bool `json:"known"`
	// Now is true while the project outside specs/ is still the same.
	Now bool `json:"now"`
	// Commit is the oldest commit of this branch that holds it, or empty.
	Commit string `json:"commit"`
}

// Result is what an evaluation concluded about some criteria. From names the
// evaluation that checked them, when this one carried its result.
type Result struct {
	Word     string   `json:"word"`
	IDs      []string `json:"ids"`
	Findings []string `json:"findings"`
	From     string   `json:"from"`
	Text     string   `json:"text"`
	Line     int      `json:"line"`
	Sources  []string `json:"sources"`
}

// Decision is what an evaluation decided about findings raised earlier.
type Decision struct {
	Word    string   `json:"word"`
	IDs     []string `json:"ids"`
	Text    string   `json:"text"`
	Line    int      `json:"line"`
	Sources []string `json:"sources"`
}

// Judgement is where a criterion stands, and the evaluation that checked it.
type Judgement struct {
	ID         string   `json:"id"`
	Word       string   `json:"word"`
	Evaluation string   `json:"evaluation"`
	Findings   []string `json:"findings"`
	Text       string   `json:"text"`
}

// Finding is what a reviewer raised, with its text rendered. Word says where it
// stands now, and Evaluation which one said so.
type Finding struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Severity   string   `json:"severity"`
	Line       int      `json:"line"`
	End        int      `json:"end"`
	Where      string   `json:"where"`
	Text       Fragment `json:"text"`
	Fix        string   `json:"fix"`
	Raised     string   `json:"raised"`
	Word       string   `json:"word"`
	Evaluation string   `json:"evaluation"`
}

// row describes one spec for the list.
func row(r spec.Report) SpecRow {
	out := SpecRow{ID: r.ID, Title: title(r), Records: []RecordState{}, Summary: summary(r)}
	for _, kind := range []string{spec.Research, spec.Requirements, spec.Plan, spec.Execution, spec.Review} {
		out.Records = append(out.Records, RecordState{Kind: kind, State: r.Records[kind].State})
	}
	return out
}

// describe gives the whole answer for one spec.
func describe(r spec.Report) (Spec, error) {
	out := Spec{ID: r.ID, Title: title(r), Summary: summary(r)}
	req := r.Records[spec.Requirements]
	var err error
	if out.Purpose, err = section([]byte(req.Source()), req.Purpose); err != nil {
		return Spec{}, err
	}
	for kind, target := range map[string]*Document{
		spec.Requirements: &out.Records.Requirements, spec.Research: &out.Records.Research,
		spec.Plan: &out.Records.Plan, spec.Execution: &out.Records.Execution, spec.Review: &out.Records.Review,
	} {
		record, err := describeRecord(kind, r.Records[kind])
		if err != nil {
			return Spec{}, err
		}
		if kind == spec.Requirements || kind == spec.Plan {
			switch record.State {
			case markdown.Recognized, markdown.Partial, markdown.Invalid:
				record.Approval = r.Approval(kind).State
			}
		}
		*target = record
	}
	for _, d := range []*spec.Document{req, r.Records[spec.Plan]} {
		for _, rec := range d.Unanswered {
			for i := range out.Records.Research.Recommendations {
				if point := &out.Records.Research.Recommendations[i]; point.ID == rec.ID {
					point.Waits = true
				}
			}
		}
	}
	return out, nil
}

// title is that of the requirements, or of the first other record that has one,
// or the slug of the ID.
func title(r spec.Report) string {
	for _, kind := range []string{spec.Requirements, spec.Research, spec.Plan, spec.Execution, spec.Review} {
		if t := r.Records[kind].Title(); t != "" {
			return t
		}
	}
	return filepath.Base(r.ID)[3:]
}

func summary(r spec.Report) Summary {
	s := spec.Summarize(r)
	out := Summary{
		Plan: s.Plan, Items: progress(s.Items), Final: progress(s.Final), Milestones: []Progress{},
		Reopenings: s.Reopenings, Latest: s.Latest,
	}
	for _, m := range s.Milestones {
		out.Milestones = append(out.Milestones, progress(m))
	}
	if s.Latest >= 0 {
		e := r.Records[spec.Review].Evaluations[s.Latest]
		out.Verdict, out.Revision = e.Verdict, e.Revision
	}
	return out
}

func progress(p spec.Progress) Progress {
	return Progress{ID: p.ID, Marked: p.Marked, Total: p.Total, Reopenings: p.Reopenings}
}

func describeRecord(kind string, d *spec.Document) (Document, error) {
	source := []byte(d.Source())
	r := Document{
		Kind: kind, Path: d.Path, State: d.State, Digest: d.Digest, Diagnostics: []Diagnostic{},
		Title: d.Title(), Lines: lineCount(source), Source: string(source), InvalidUTF8: !utf8.Valid(source),
		Impacts: []Impact{}, Retired: append([]spec.RuleLocation{}, d.Retired...),
		Scope: []spec.ScopeItem{}, ScopeLinks: map[string][]spec.ChoiceLink{},
		Rules: map[string]spec.Rule{}, Choices: []spec.Choice{}, Criteria: []spec.Criterion{}, Boundaries: []spec.Boundary{}, Milestones: []Milestone{}, Items: []Item{}, Final: []Item{},
		Recommendations: []Recommendation{}, References: append([]spec.Source{}, d.References...),
		Events: []Event{}, Limits: []spec.Standing{}, Evaluations: []Evaluation{}, Findings: []Finding{}, Judgements: []Judgement{},
	}
	for _, issue := range d.Issues {
		r.Diagnostics = append(r.Diagnostics, Diagnostic{Line: issue.Line, Code: issue.Code, Message: issue.Message})
	}
	if d.State == markdown.Absent || d.State == spec.Unreadable {
		return r, nil
	}
	declarations := make(map[int]string)
	if d.Valid() {
		if kind == spec.Requirements {
			r.describeRequirements(d, declarations)
		}
		r.Choices = append(r.Choices, d.Choices...)
		r.Boundaries = append(r.Boundaries, d.Boundaries...)
		r.Branch = d.Branch
		for _, m := range d.Milestones {
			r.Milestones = append(r.Milestones, Milestone{ID: m.ID, Text: m.Text, Line: m.Line, Delivers: m.Delivers})
		}
		work, final, known := d.PlanDeclarations()
		r.Items = items(work, known)
		r.Final = items(final, known)
		for _, item := range slices.Concat(r.Items, r.Final) {
			declarations[item.Line] = item.ID
		}
		for _, rec := range d.Recommendations {
			r.Recommendations = append(r.Recommendations, Recommendation{
				ID: rec.ID, Word: rec.Word, Title: rec.Title, Line: rec.Line, Sources: rec.Sources, AnsweredBy: rec.AnsweredBy,
			})
			declarations[rec.Line] = rec.ID
		}
		for _, source := range d.References {
			declarations[source.Line] = source.ID
		}
		r.Limits = append(r.Limits, d.Limits...)
		for _, e := range d.Evidence {
			r.Events = append(r.Events, event(e))
		}
	}
	if d.Valid() {
		if err := r.describeReview(d, source); err != nil {
			return Document{}, err
		}
	}
	body, err := formatRecord(source, 1, declarations)
	if err != nil {
		return Document{}, err
	}
	r.HTML = body
	return r, nil
}

func (r *Document) describeReview(d *spec.Document, source []byte) error {
	for _, e := range d.Evaluations {
		round, err := evaluation(e, source)
		if err != nil {
			return err
		}
		r.Evaluations = append(r.Evaluations, round)
	}
	for _, f := range d.Findings {
		text, err := section(source, f.Body)
		if err != nil {
			return err
		}
		r.Findings = append(r.Findings, Finding{
			ID: f.ID, Title: f.Title, Severity: f.Severity, Line: f.Line, End: f.End,
			Where: f.Where, Text: text, Fix: f.Fix, Raised: f.Raised, Word: f.Word, Evaluation: f.Evaluation,
		})
	}
	for _, j := range d.Judgements() {
		r.Judgements = append(r.Judgements, Judgement{ID: j.ID, Word: j.Word, Evaluation: j.Evaluation, Findings: append([]string{}, j.Findings...), Text: j.Text})
	}
	return nil
}

// hold says of each evaluation whether the project still holds what it read. A
// project without Git, or a slow one, leaves the question without an answer.
func (r *Document) hold(o Options, evaluations []spec.Evaluation) {
	contents := map[string]bool{}
	for i := range r.Evaluations {
		if content := evaluations[i].Content; content != "" {
			contents[content] = true
		}
	}
	if len(contents) == 0 || o.Content == nil || o.FindContent == nil {
		return
	}
	now, err := o.Content(o.Root)
	if err != nil || now == "" {
		return
	}
	commits, err := o.FindContent(o.Root, slices.Sorted(maps.Keys(contents)))
	if err != nil {
		return
	}
	for i := range r.Evaluations {
		if content := evaluations[i].Content; content != "" {
			r.Evaluations[i].Held = Held{Known: true, Now: content == now, Commit: commits[content]}
		}
	}
}

func (r *Document) describeRequirements(d *spec.Document, declarations map[int]string) {
	r.Rules = d.Rules
	r.Scope = append(r.Scope, d.Scope...)
	maps.Copy(r.ScopeLinks, d.ScopeLinks)
	r.Criteria = append(r.Criteria, d.Declarations...)
	r.NoImpacts, r.ImpactPlan = d.NoImpacts, d.ImpactPlan
	for _, impact := range d.Impacts {
		r.Impacts = append(r.Impacts, Impact(impact))
		declarations[impact.Line] = impact.ID
	}
	for id, rule := range r.Rules {
		declarations[rule.Line] = id
	}
	for _, item := range r.Scope {
		declarations[item.Line] = item.ID
	}
	for _, criterion := range r.Criteria {
		declarations[criterion.Line] = criterion.ID
	}
}

func lineCount(source []byte) int {
	if len(source) == 0 {
		return 0
	}
	n := bytes.Count(source, []byte("\n"))
	if source[len(source)-1] != '\n' {
		n++
	}
	return n
}

// section renders the lines of a passage and names the first one that holds
// text. A record without the passage, or with an empty one, gives none.
func section(source []byte, at spec.Section) (Fragment, error) {
	if at.Start == 0 {
		return Fragment{}, nil
	}
	body, err := fragment(source, at.Start, at.End)
	if err != nil || body == "" {
		return Fragment{}, err
	}
	line := at.Start
	for _, text := range bytes.Split(source, []byte("\n"))[line-1:] {
		if len(bytes.TrimSpace(text)) > 0 {
			break
		}
		line++
	}
	return Fragment{Line: line, HTML: body}, nil
}

func items(in []spec.Item, known bool) []Item {
	out := []Item{}
	for _, i := range in {
		var checked *bool
		if known {
			checked = &i.Checked
		}
		out = append(out, Item{Phase: i.Phase, ID: i.ID, Text: i.Text, Line: i.Line, Checked: checked, Mark: i.Mark, Outcome: i.Outcome, Entry: i.Entry, Criteria: append([]string{}, i.Criteria...), Impacts: append([]string{}, i.Impacts...)})
	}
	return out
}

func event(e spec.Event) Event {
	out := Event{ID: e.ID, Line: e.Line, Title: e.Title, Date: e.Date, Revision: e.Revision, Repairs: append([]string{}, e.Repairs...), Outcomes: []Outcome{}, Text: e.Text}
	for _, o := range e.Outcomes {
		out.Outcomes = append(out.Outcomes, Outcome{Word: o.Word, IDs: append([]string{}, o.IDs...), Findings: append([]string{}, o.Findings...), Entries: append([]string{}, o.Entries...), Text: o.Text, Line: o.Line})
	}
	return out
}

func evaluation(e spec.Evaluation, source []byte) (Evaluation, error) {
	out := Evaluation{
		ID: e.ID, Line: e.Line, Title: e.Title, Verdict: e.Verdict, Date: e.Date, Revision: e.Revision, After: e.After,
		Limits: append([]string{}, e.Limits...), Raised: []string{}, Open: append([]string{}, e.Open...), Results: []Result{}, Decisions: []Decision{},
	}
	for _, f := range e.Raised {
		out.Raised = append(out.Raised, f.ID)
	}
	for _, r := range e.Results {
		out.Results = append(out.Results, Result{Word: r.Word, IDs: r.IDs, Findings: append([]string{}, r.Findings...), From: r.From, Text: r.Text, Line: r.Line, Sources: append([]string{}, r.Sources...)})
	}
	for _, d := range e.Decisions {
		out.Decisions = append(out.Decisions, Decision{Word: d.Word, IDs: d.IDs, Text: d.Text, Line: d.Line, Sources: append([]string{}, d.Sources...)})
	}
	var err error
	if out.Text, err = section(source, e.Opening); err != nil {
		return out, err
	}
	out.Checks, err = section(source, e.Procedure)
	return out, err
}
