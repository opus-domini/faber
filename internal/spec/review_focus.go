package spec

import (
	"bytes"
	"html"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// ReviewField is an address inside one evaluation. Source is the literal
// passage. Value is the exact old value for an edit, empty for template slots.
type ReviewField struct {
	ID         string       `json:"id"`
	Kind       string       `json:"kind"`
	Line       int          `json:"line"`
	EndLine    int          `json:"end_line"`
	Source     string       `json:"source"`
	Value      string       `json:"value"`
	Status     string       `json:"status,omitempty"`
	Title      string       `json:"title,omitempty"`
	Severity   string       `json:"severity,omitempty"`
	Complete   bool         `json:"complete"`
	Hidden     bool         `json:"-"` // Visibility is independent of whether a cited event still exists.
	Links      []ChoiceLink `json:"links,omitempty"`
	Incoming   []ChoiceLink `json:"incoming,omitempty"`
	resolved   []markdown.Link
	start, end int
}

// ReviewRound distinguishes a selected evaluation from the latest verdict.
type ReviewRound struct {
	ID     string        `json:"id"`
	Line   int           `json:"line"`
	Fields []ReviewField `json:"fields"`
}

// ReviewFocus exposes proposed fields separately from the authoritative
// evaluations reported by status, check and the UI.
type ReviewFocus struct {
	markdown.Report
	ID       string         `json:"id"`
	Eligible bool           `json:"eligible"`
	Reasons  []string       `json:"reasons"`
	Rounds   []Passage      `json:"rounds"`
	Latest   *Evaluation    `json:"latest_complete"`
	Pending  *ReviewRound   `json:"pending,omitempty"`
	Recorded *ReviewRound   `json:"recorded,omitempty"`
	Retired  []RuleLocation `json:"retired,omitempty"`
}

// FocusReview lists the evaluations or selects one field by round and subject.
func (r Report) FocusReview(round, item string) (ReviewFocus, error) {
	d := r.Records[Review]
	if d == nil || d.State == markdown.Absent {
		return ReviewFocus{}, &RequirementError{Reason: "record_absent", Detail: "review.md is absent. Check the spec and its records."}
	}
	// The parser numbers groups by position even when the heading is broken.
	// Expose round identities only after validating the record.
	if !draftReadable(d) {
		return ReviewFocus{}, invalidReview(d)
	}
	f := ReviewFocus{ID: r.ID, Report: d.Report, Retired: d.Retired, Reasons: []string{}, Rounds: []Passage{}}
	selected := f.indexRounds(d.Evaluations, round)
	if selected < 0 {
		if round != "" {
			return f, &RequirementError{Reason: unknownID, ID: round, Detail: "Select an evaluation from review show --index."}
		}
		f.Reasons = append(f.Reasons, "No pending evaluation. Start a distinct evaluation with review reassess.")
		return f, nil
	}
	page, err := d.reviewPage(selected)
	if err != nil {
		return f, err
	}
	if item != "" {
		field, ok := page.field(item)
		if !ok {
			return f, &RequirementError{Reason: unknownID, ID: item, Detail: "Select an existing subject in " + round + "."}
		}
		page.Fields = []ReviewField{field}
	}
	for i := range page.Fields {
		r.reviewIncoming(&page.Fields[i])
	}
	if d.Evaluations[selected].Complete {
		f.Recorded = &page.ReviewRound
		f.Reasons = append(f.Reasons, "Completed evaluations are immutable. Start a distinct evaluation with review reassess.")
	} else {
		f.Pending = &page.ReviewRound
		f.Eligible = true
	}
	return f, nil
}

func (f *ReviewFocus) indexRounds(evaluations []Evaluation, round string) int {
	selected := -1
	for i, e := range evaluations {
		f.Rounds = append(f.Rounds, Passage{e.ID, e.Verdict, e.Line})
		if e.Complete {
			f.Latest = &evaluations[i]
		}
		if round == e.ID || round == "" && !e.Complete {
			selected = i
		}
	}
	return selected
}

func (r Report) reviewIncoming(f *ReviewField) {
	if f.Kind != reviewFinding {
		return
	}
	for _, kind := range kinds {
		f.Incoming = append(f.Incoming, r.Records[kind].findingLinks[f.ID]...)
	}
	for _, event := range r.Records[Execution].Evidence {
		if slices.Contains(event.Findings(), f.ID) {
			f.Incoming = append(f.Incoming, ChoiceLink{"Referenced by", event.ID, event.Line})
		}
	}
	for _, round := range r.Records[Review].Evaluations {
		for _, decision := range round.Decisions {
			if decision.ID == f.ID {
				f.Incoming = append(f.Incoming, ChoiceLink{"Reassessed by", round.ID, decision.Line})
			}
		}
	}
}

type reviewPage struct {
	ReviewRound
	byID  map[string]int
	addAt int
	prior []markdown.Line
}

func (p reviewPage) field(id string) (ReviewField, bool) {
	i, ok := p.byID[id]
	if !ok {
		return ReviewField{}, false
	}
	return p.Fields[i], true
}

var reviewSubject = regexp.MustCompile(`^- (AC-[0-9]{2,}|REV-[0-9]{3,}): *(.*)$`)

// Read the fields from the lines recognized by the Markdown reader. Text in
// examples and quotes cannot stand in for a claim or delimit a finding.
func (d *Document) reviewPage(n int) (reviewPage, error) {
	e := d.Evaluations[n]
	p := reviewPage{ReviewRound: ReviewRound{ID: e.ID, Line: e.Line}, byID: make(map[string]int)}
	lines := markdown.Parse(d.source)
	history, first, limit := 0, 0, len(lines)
	for i, l := range lines {
		if l.Number == d.Evaluations[0].Line {
			history = i
		}
		if l.Number == e.Line {
			first = i
		}
		if l.Number > e.Line && l.Level == 2 {
			limit = i
			break
		}
	}
	end := len(d.source)
	if limit < len(lines) {
		end = lines[limit].Offset
	}
	p.prior = lines[history:first]
	group := lines[first:limit]
	section := 0
	for i, l := range group {
		if l.Level == 3 {
			section++
			if section == 5 {
				p.addAt = l.Offset
			}
		}
		f, ok := d.readReviewField(group, i, section, end)
		if !ok {
			continue
		}
		if _, exists := p.byID[f.ID]; exists {
			return p, &RequirementError{Reason: "ambiguous_target", ID: f.ID, Line: f.Line, Detail: "Select one unambiguous subject per evaluation."}
		}
		f.readContent(group[i:], d.Issues)
		p.byID[f.ID] = len(p.Fields)
		p.Fields = append(p.Fields, f)
	}
	return p, nil
}

func (d *Document) readReviewField(lines []markdown.Line, i, section, end int) (ReviewField, bool) {
	l := lines[i]
	switch {
	case l.List && section == 0:
		return d.reviewMetadata(l)
	case l.Level == 3:
		name := map[int]string{1: "summary", 2: "verification", 4: "findings", 5: "next"}[section]
		if name == "" {
			break
		}
		stop := reviewBoundary(lines[i+1:], end, section == 4)
		return d.reviewProse(name, l, stop), true
	case l.Level == 4 && section == 4:
		m := finding.FindStringSubmatch(l.Raw)
		if m == nil {
			break
		}
		stop := reviewBoundary(lines[i+1:], end, true)
		f := d.reviewSlice(m[1], reviewFinding, l, stop)
		f.Title, f.Severity = m[2], m[3]
		return f, true
	case l.List && (section == 3 || section == 4):
		return d.reviewClaim(lines, i, section)
	}
	return ReviewField{}, false
}

func (d *Document) reviewMetadata(l markdown.Line) (ReviewField, bool) {
	m := fieldLine.FindStringSubmatch(l.Raw)
	if m == nil || !slices.Contains(evaluationFields, m[1]) {
		return ReviewField{}, false
	}
	f := d.reviewSlice(strings.ToLower(m[1]), "metadata", l, l.Offset+len(l.Raw))
	f.Value = html.UnescapeString(strings.TrimSpace(m[2]))
	if markdown.Empty(f.Value) || f.ID == reviewVerdict && f.Value == pending {
		f.Value = ""
	}
	f.Hidden = !strings.HasPrefix(l.WithLabels, m[1])
	f.Complete = f.Value != "" && !f.Hidden && !markdown.EmptyInline(m[2])
	return f, true
}

func (d *Document) reviewClaim(lines []markdown.Line, i, section int) (ReviewField, bool) {
	l := lines[i]
	m := reviewSubject.FindStringSubmatch(l.Raw)
	if m == nil {
		return ReviewField{}, false
	}
	kind, relation := "result", "Assesses"
	if section == 4 {
		kind, relation = reviewDecision, "Decides"
	}
	claim, last := claimLine(lines, i)
	f := d.reviewSlice(m[1], kind, l, lines[last].Offset+len(lines[last].Raw))
	_, visible := claimReason(claim)
	f.Hidden = !visible
	f.Links = append([]ChoiceLink{{relation, f.ID, l.Number}}, f.Links...)
	f.Value = strings.TrimSpace(strings.TrimPrefix(f.Source, "- "+f.ID+":"))
	if section == 3 && f.Value == "PENDING — ..." || section == 4 && f.Value == "OPEN — ..." {
		f.Value = ""
	}
	re := result
	if section == 4 {
		re = decision
	}
	if parts := re.FindStringSubmatch(claim.Raw); parts != nil && !markdown.Empty(parts[3]) {
		f.Status, f.Complete = parts[2], !slices.ContainsFunc(d.Issues, func(issue markdown.Issue) bool {
			return issue.Line >= f.Line && issue.Line <= f.EndLine
		})
	}
	return f, true
}

func reviewBoundary(lines []markdown.Line, end int, findings bool) int {
	for _, l := range lines {
		if l.Level == 3 || findings && findingBoundary(l) {
			return l.Offset
		}
	}
	return end
}

func (d *Document) reviewSlice(id, kind string, l markdown.Line, end int) ReviewField {
	body := bytes.TrimRight(d.source[l.Offset:end], "\r\n")
	return ReviewField{ID: id, Kind: kind, Line: l.Number, EndLine: l.Number + bytes.Count(body, []byte("\n")), Source: string(body), Value: string(body), start: l.Offset, end: l.Offset + len(body)}
}

// Inspect the whole document's resolved prose and links. A finding heading
// is not its evidence, and an invisible body cannot complete a draft.
func (f *ReviewField) readContent(lines []markdown.Line, issues []markdown.Issue) {
	for _, line := range lines {
		if line.Offset >= f.end {
			break
		}
		if line.Offset < f.start {
			continue
		}
		if (f.Kind == sectionField || f.Kind == reviewFinding) && reviewContent(line) {
			f.Complete = true
		}
		f.resolved = append(f.resolved, line.Links...)
		for i, link := range line.Links {
			if f.Kind != "metadata" && proofID.MatchString(link.Label) {
				f.Links = append(f.Links, ChoiceLink{citesReference, link.Label, line.LinkLines[i]})
			}
		}
	}
	// A reference definition in another field can turn the entire
	// passage into an image while the selected source stays identical.
	if f.Kind == sectionField || f.Kind == reviewFinding {
		f.Hidden = f.Source != "" && !f.Complete
	}
	if f.Kind == sectionField && slices.ContainsFunc(issues, func(issue markdown.Issue) bool {
		return issue.Line == lines[0].Number
	}) {
		f.Complete = false
	}
}

func (d *Document) reviewProse(name string, l markdown.Line, end int) ReviewField {
	start := l.Offset + len(l.Raw)
	gap := d.source[start:end]
	body := bytes.TrimLeft(gap, "\r\n")
	first := end - len(body)
	line := l.Number + bytes.Count(gap[:first-start], []byte("\n"))
	if first == end {
		line = l.Number
	}
	f := d.reviewSlice(name, sectionField, markdown.Line{Offset: first, Number: line}, end)
	if markdown.Empty(f.Value) {
		f.Value = ""
	}
	return f
}

// Citation distinguishes an absent citation from a surviving label whose
// destination changed. The record check separately verifies the proof.
func (f ReviewField) Citation(id string) (present, exact bool) {
	for _, link := range f.resolved {
		if link.Label == id {
			present = true
			if link.Target != proofDestination(id) {
				return true, false
			}
		}
	}
	return present, present
}

// ReviewValues reads the exact addressed subjects for recovery. It does
// not require a pending round or reapply an operation to current history.
func (d *Document) ReviewValues(round string) (map[string]ReviewField, error) {
	values := make(map[string]ReviewField)
	if d.State == markdown.Absent {
		return values, nil
	}
	// A broken proof or conflicting verdict prevents completion without
	// making the other fields ambiguous. Preserve those observations.
	if d.index == "" || slices.ContainsFunc(d.Issues, func(issue markdown.Issue) bool {
		return issue.Code != incompleteReview && issue.Code != "proof" && issue.Code != reviewVerdict
	}) {
		return nil, &RequirementError{Reason: "invalid_review", Detail: "The current review fields cannot be inspected."}
	}
	values[reviewIndexField] = ReviewField{Kind: reviewIndexField, ID: reviewIndexField, Source: string(d.source[d.indexFrom:d.indexTo]), Complete: true}
	for _, r := range d.Retired {
		values[r.ID] = ReviewField{Kind: "reservation", ID: r.ID, Line: r.Line, Source: "- Retired: " + r.ID, Complete: true}
	}
	for i, e := range d.Evaluations {
		if e.ID != round {
			continue
		}
		page, err := d.reviewPage(i)
		if err != nil {
			return nil, err
		}
		for _, f := range page.Fields {
			if f.ID == reviewVerdict {
				f.Complete = e.Complete
			}
			values[f.ID] = f
		}
	}
	return values, nil
}
