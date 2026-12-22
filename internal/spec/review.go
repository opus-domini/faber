package spec

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
)

// Evaluation records the reviewer's claims in file order. They never grant permission.
type Evaluation struct {
	Sources  map[string][]string `json:"sources,omitempty"`
	ID       string              `json:"id"`
	Date     string              `json:"date"`
	Line     int                 `json:"line"`
	Phase    string              `json:"phase"`
	Revision string              `json:"revision"`
	Verdict  string              `json:"verdict"`
	Open     []string            `json:"open_findings"`
	Results  []Result            `json:"results,omitempty"`
	// Decisions holds, in file order, each decision the inspection accepted.
	Decisions []Decision `json:"decisions,omitempty"`
	Complete  bool       `json:"complete"`
	// Summary and Next hold the prose of the first and the last section of a
	// complete evaluation. An evaluation in progress concludes nothing yet.
	Summary Section `json:"-"`
	Next    Section `json:"-"`
	trace   map[string]string
	// declared holds the line of each metadata field the evaluation states.
	declared map[string]int
}

var (
	resultStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+AC-`)

	findingStart  = regexp.MustCompile(`^\s*#{1,6}\s+REV-`)
	decisionStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+REV-`)
	reviewField   = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+\*\*(Verdict|Date|Phase|Revision)\b`)

	finding  = regexp.MustCompile(`^#### (REV-[0-9]{3,}): (.+) \[(BLOCKER|MAJOR|MINOR|SUGGESTION)\]$`)
	decision = regexp.MustCompile(`^- (REV-[0-9]{3,}): (RESOLVED|PARTIAL|OPEN) — (.+)$`)
	result   = regexp.MustCompile(`^- (AC-[0-9]{2,}): (PASS|FAIL|MISSING|DEFERRED) — (.+)$`)
	resultID = regexp.MustCompile(`^- (AC-[0-9]{2,}):`)
)

// pending marks a criterion whose result line exists and still lacks a result.
const pending = "PENDING"

func writeTrace(b *strings.Builder, criteria []string) {
	for _, ac := range criteria {
		fmt.Fprintf(b, "\n- %s: PENDING — ...\n", ac)
	}
}

func (d *Document) inspectReview(lines []markdown.Line, scope, execution *Document) {
	if !scope.Valid() {
		d.Problem(1, "requirements", "Check the requirements before reviewing")
		return
	}
	groups := d.evaluationGroups(lines)
	if len(groups) == 0 {
		d.Problem(1, "evaluation", "Expected ## EVAL-001")
		return
	}
	findings := map[string]string{}
	for i, group := range groups {
		id := evaluationID(i + 1)
		if h := group[0]; h.Raw != "## "+id || h.WithLabels != id {
			d.Problem(h.Number, "evaluation", "Expected ## "+id)
		}
		d.checkRoundOutline(group, i == len(groups)-1)
		e := Evaluation{ID: id, Line: group[0].Number, trace: map[string]string{}, declared: map[string]int{}, Open: []string{}}
		resolved := map[string]bool{}
		d.reviewClaims(group, &e, scope, execution, findings, resolved)
		if len(d.Evaluations) > 0 {
			for _, id := range d.Evaluations[len(d.Evaluations)-1].Open {
				if !resolved[id] {
					d.Incomplete(e.Line, "the status and evidence for "+id)
				}
			}
		}
		d.finishEvaluation(&e, findings, scope.Criteria)
		// A verdict applies only to a valid sequence of rounds. Check
		// the generated index separately after inspecting their contents.
		e.Complete = d.Valid()
		if e.Complete {
			end := 0
			if i+1 < len(groups) {
				end = groups[i+1][0].Number
			}
			e.Summary, e.Next = conclusions(group, end)
		} else {
			e.pending()
			if i < len(groups)-1 {
				d.Problem(e.Line, "evaluation", "Complete each evaluation before starting the next")
			}
		}
		d.Evaluations = append(d.Evaluations, e)
	}
	d.inspectIndex(d.source[:groups[0][0].Offset])
}

// conclusions locates the summary that opens an evaluation and the next steps
// that close it, each below its heading. end is the first line after the
// evaluation, or zero at the end of the file.
func conclusions(group []markdown.Line, end int) (summary, next Section) {
	for _, l := range group {
		if l.Level != 3 {
			continue
		}
		if summary.Start == 0 {
			summary.Start = l.Number + 1
		} else if summary.End == 0 {
			summary.End = l.Number
		}
		next = Section{Start: l.Number + 1, End: end}
	}
	return summary, next
}

// A draft can describe a proposed resolution, but only a complete round
// can change what readers see as resolved. Its text stays available in Read.
func (e *Evaluation) pending() {
	for _, decision := range e.Decisions {
		if decision.Status == "RESOLVED" {
			e.Open = append(e.Open, decision.ID)
		}
	}
	slices.Sort(e.Open)
	e.Verdict = "PENDING"
	e.Decisions, e.Results, e.Sources = nil, nil, nil
}

func (d *Document) evaluationGroups(lines []markdown.Line) [][]markdown.Line {
	var groups [][]markdown.Line
	start := -1
	for i, l := range lines {
		if l.Level != 2 {
			if start < 0 && (findingStart.MatchString(l.Raw) || decisionStart.MatchString(l.Raw) || resultStart.MatchString(l.Raw) || reviewField.MatchString(l.Raw)) {
				d.Problem(l.Number, "evaluation", "Place review metadata and decisions inside an evaluation")
			}
			continue
		}
		if start >= 0 {
			groups = append(groups, lines[start:i])
		}
		start = i
	}
	if start >= 0 {
		groups = append(groups, lines[start:])
	}
	return groups
}

// evaluationFields opens every evaluation, in this order.
var evaluationFields = []string{"Verdict", choiceDateField, "Phase", "Revision"}

func (d *Document) metadata(e *Evaluation, lines []markdown.Line) {
	fields, issues := readFields(lines, evaluationFields)
	for _, issue := range issues {
		d.Problem(issue.Line, "metadata", issue.Message)
	}
	for _, f := range fields {
		p := map[string]*string{choiceDateField: &e.Date, "Phase": &e.Phase, "Revision": &e.Revision, "Verdict": &e.Verdict}[f.label]
		*p = html.UnescapeString(f.value)
		e.declared[f.label] = f.line
		if markdown.EmptyInline(f.value) {
			d.Incomplete(f.line, f.label)
		} else if !singleLine(*p) {
			d.Problem(f.line, "metadata", "Use a single line for "+f.label)
		}
	}
}

func (d *Document) trace(e *Evaluation, l markdown.Line, criteria []string) {
	parts := result.FindStringSubmatch(l.Raw)
	if parts == nil || markdown.Empty(parts[3]) {
		d.Incomplete(l.Number, "the AC result and evidence")
		if named := resultID.FindStringSubmatch(l.Raw); named != nil && e.trace[named[1]] == "" {
			e.trace[named[1]] = pending
		}
		return
	}
	id := parts[1]
	if !slices.Contains(criteria, id) || e.trace[id] != "" {
		d.Problem(l.Number, "trace", "Unknown or repeated "+id)
	}
	e.trace[id] = parts[2]
	e.Results = append(e.Results, Result{Passage{id, parts[3], l.Number}, parts[2]})
}

// A finding starts at its title and ends before any neighboring claim.
// Introductory prose or an earlier decision cannot stand in for its evidence.
func findingBoundary(l markdown.Line) bool {
	return l.Level > 0 && l.Level <= 4 || l.List && (resultStart.MatchString(l.Raw) || decisionStart.MatchString(l.Raw))
}

func reviewContent(l markdown.Line) bool {
	return l.Level == 0 && !l.NestedHeading && !markdown.Empty(l.WithLabels)
}

func (d *Document) readFinding(l markdown.Line, rest []markdown.Line, findings map[string]string, resolved map[string]bool) {
	if l.Level > 0 && findingStart.MatchString(l.Raw) {
		parts := finding.FindStringSubmatch(l.Raw)
		if parts == nil || markdown.Empty(l.WithLabels) || markdown.EmptyInline(parts[2]) {
			d.Problem(l.Number, "finding", "Use #### REV-001: title [MAJOR]")
			return
		}
		id := parts[1]
		d.claimID(id, l.Number)
		findings[id] = parts[3]
		resolved[id] = true
		f := Finding{Passage: Passage{id, parts[2], l.Number}, Severity: parts[3]}
		hasEvidence := false
		for _, line := range rest {
			if findingBoundary(line) {
				f.End = line.Number
				break
			}
			hasEvidence = hasEvidence || reviewContent(line)
		}
		if !hasEvidence {
			d.Incomplete(l.Number, "the evidence for "+id)
		}
		d.Findings = append(d.Findings, f)
	}
}

func (d *Document) readFindingDecision(e *Evaluation, l markdown.Line, findings map[string]string, resolved map[string]bool) {
	if !l.List || !decisionStart.MatchString(l.Raw) {
		return
	}
	parts := decision.FindStringSubmatch(l.Raw)
	if parts == nil || markdown.Empty(parts[3]) {
		d.Incomplete(l.Number, "the finding status and evidence")
		return
	}
	id := parts[1]
	if findings[id] == "" || resolved[id] {
		d.Problem(l.Number, "resolution", "Expected one status per previous open finding: "+id)
		return
	}
	resolved[id] = true
	e.Decisions = append(e.Decisions, Decision{Passage{id, parts[3], l.Number}, parts[2]})
	if parts[2] == "RESOLVED" {
		findings[id] = ""
	}
}

func (d *Document) finishEvaluation(e *Evaluation, findings map[string]string, criteria []string) {
	d.checkIdentity(e)
	for _, ac := range criteria {
		status := e.trace[ac]
		if status == "" {
			d.Incomplete(e.Line, ac)
		}
		if e.Verdict == "APPROVED" && (status == "FAIL" || status == "MISSING") {
			d.Problem(e.Line, "verdict", "Approval conflicts with "+ac)
		}
	}
	open := make(map[string]int)
	for id, severity := range findings {
		if severity == "" {
			continue
		}
		e.Open = append(e.Open, id)
		open[severity]++
	}
	slices.Sort(e.Open)
	d.verdict(e, open)
}

func (d *Document) verdict(e *Evaluation, open map[string]int) {
	at := e.declared["Verdict"]
	switch {
	case at == 0:
		d.Incomplete(e.Line, "Verdict")
	case markdown.Empty(e.Verdict):
		// The placeholder is already reported on its own line.
	case e.Verdict == pending:
		d.Incomplete(at, "a reviewer verdict")
	case e.Verdict == "APPROVED" || e.Verdict == "CHANGES_REQUESTED" || e.Verdict == "BLOCKED":
		if (open["BLOCKER"] > 0) != (e.Verdict == "BLOCKED") || open["MAJOR"] > 0 && e.Verdict == "APPROVED" {
			d.Problem(at, "verdict", "Verdict conflicts with open findings")
		} else if e.Verdict == "CHANGES_REQUESTED" && open["MAJOR"] == 0 && open["MINOR"] < 2 {
			d.Problem(at, "verdict", "CHANGES_REQUESTED requires at least one open MAJOR or two open MINOR findings")
		}
	default:
		d.Problem(at, "verdict", "Unknown verdict")
	}
}

func (d *Document) checkRoundOutline(group []markdown.Line, last bool) {
	// Require the same visible prose as a focused read. A heading,
	// code sample or raw HTML block alone cannot complete a review.
	outline := make([]markdown.Line, 0, len(group)-1)
	var finalHeading markdown.Line
	for _, l := range group[1:] {
		if l.Level == 3 {
			finalHeading = l
			if markdown.Empty(l.WithLabels) {
				d.Problem(l.Number, "section", "Expected a visible review section heading")
			}
			l.Level--
			l.Raw = strings.TrimPrefix(l.Raw, "#")
		} else if !reviewContent(l) {
			continue
		}
		outline = append(outline, l)
	}
	d.CheckSections(outline, len(form(Review, false, false).sections))
	if last && finalHeading.Number != 0 {
		if _, closed := markdown.ParseFragment(string(d.source[finalHeading.Offset:])); !closed {
			d.Incomplete(finalHeading.Number, "the closing markup before the next evaluation")
		}
	}
}

func (d *Document) checkIdentity(e *Evaluation) {
	for _, name := range []string{"Date", "Phase", "Revision"} {
		if e.declared[name] == 0 {
			d.Incomplete(e.Line, name)
		}
	}
	if _, err := time.Parse(time.DateOnly, e.Date); err != nil && e.Date != "" && (e.ID != "EVAL-001" || e.Date != "Unrecorded") {
		d.Problem(e.Line, "date", "Use YYYY-MM-DD for the evaluation date")
	}
	for _, old := range d.Evaluations {
		if old.Phase == e.Phase && old.Revision == e.Revision {
			d.Problem(e.Line, "duplicate", "Identify a distinct phase and revision")
		}
	}
}

func claimLine(group []markdown.Line, i int) (markdown.Line, int) {
	l := group[i]
	if l.List && i+1 < len(group) && group[i+1].Continued {
		var paragraph strings.Builder
		paragraph.WriteString(l.Raw)
		for i+1 < len(group) && group[i+1].Continued {
			i++
			paragraph.WriteByte(' ')
			paragraph.WriteString(strings.TrimSpace(group[i].Raw))
		}
		l.Raw = paragraph.String()
	}
	return l, i
}

func (d *Document) reviewClaims(group []markdown.Line, e *Evaluation, scope, execution *Document, findings map[string]string, resolved map[string]bool) {
	d.metadata(e, group[1:])
	section := 0
	for i := 0; i < len(group); i++ {
		l, end := claimLine(group, i)
		i = end
		if l.Level == 3 {
			section++
		}
		if !d.claimInSection(l, section) {
			continue
		}
		if l.List && resultStart.MatchString(l.Raw) {
			d.trace(e, l, scope.Criteria)
			if parts := result.FindStringSubmatch(l.Raw); parts != nil && !markdown.Empty(parts[3]) {
				d.proof(e, l, parts[1], execution)
			}
			continue
		}
		d.readFinding(l, group[i+1:], findings, resolved)
		d.readFindingDecision(e, l, findings, resolved)
		if parts := decision.FindStringSubmatch(l.Raw); l.List && parts != nil && !markdown.Empty(parts[3]) {
			d.proof(e, l, parts[1], execution)
		} else if section > 0 {
			// Shared verification can cite evidence outside an individual result.
			d.proof(e, l, "", execution)
		}
	}
}

func (d *Document) claimInSection(l markdown.Line, section int) bool {
	switch {
	case l.List && reviewField.MatchString(l.Raw) && section != 0:
		d.Problem(l.Number, "location", "Place evaluation metadata before the numbered sections")
	case l.List && resultStart.MatchString(l.Raw) && section != 3:
		d.Problem(l.Number, "location", "Place criterion results in section 3")
	case section != 4 && (l.List && decisionStart.MatchString(l.Raw) || l.Level > 0 && findingStart.MatchString(l.Raw)):
		d.Problem(l.Number, "location", "Place findings and their decisions in section 4")
	default:
		return true
	}
	return false
}
