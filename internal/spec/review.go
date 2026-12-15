package spec

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
)

// Evaluation records the reviewer's claims in file order. They never grant permission.
type Evaluation struct {
	Line     int      `json:"line"`
	Phase    string   `json:"phase"`
	Revision string   `json:"revision"`
	Verdict  string   `json:"verdict"`
	Open     []string `json:"open_findings"`
	Results  []Result `json:"-"`
	// Decisions holds, in file order, each decision the inspection accepted.
	Decisions []Decision `json:"-"`
	Complete  bool       `json:"-"`
	trace     map[string]string
	// declared holds the line of each metadata field the evaluation states.
	declared map[string]int
}

var (
	resultStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+AC-`)

	findingStart  = regexp.MustCompile(`^\s*#{1,6}\s+REV-`)
	decisionStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+REV-`)
	reviewField   = regexp.MustCompile(`^\s*>\s*(Phase|Revision|Verdict)\s*:\s*(.*)$`)

	finding  = regexp.MustCompile(`^### (REV-[0-9]{3,}): (.+) \[(BLOCKER|MAJOR|MINOR|SUGGESTION)\]$`)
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

func (d *Document) inspectReview(lines []markdown.Line, scope *Document) {
	if !scope.Valid() {
		d.Problem(1, "requirements", "Check the requirements before reviewing")
		return
	}
	groups := d.evaluationGroups(lines)
	findings := map[string]string{}
	for i, group := range groups {
		before := len(d.Issues)
		if i == 0 {
			d.CheckSections(group, len(form(Review, false, false).sections))
		}
		e := Evaluation{Line: 1, trace: map[string]string{}, declared: map[string]int{}, Open: []string{}}
		if len(group) > 0 {
			e.Line = group[0].Number
		}
		resolved := map[string]bool{}
		for _, l := range group {
			if l.Quote {
				d.metadata(&e, l)
				continue
			}
			if l.List && resultStart.MatchString(l.Raw) {
				d.trace(&e, l, scope.Criteria)
				continue
			}
			d.readFinding(&e, l, findings, resolved)
		}
		if len(d.Evaluations) > 0 {
			for _, id := range d.Evaluations[len(d.Evaluations)-1].Open {
				if !resolved[id] {
					d.Incomplete(e.Line, "the status and evidence for "+id)
				}
			}
		}
		d.finishEvaluation(&e, findings, scope.Criteria)
		e.Complete = len(d.Issues) == before
		d.Evaluations = append(d.Evaluations, e)
	}
	d.endFindings(lines)
}

func (d *Document) evaluationGroups(lines []markdown.Line) [][]markdown.Line {
	var groups [][]markdown.Line
	start := 0
	for i, l := range lines {
		if l.Level != 2 || !strings.HasPrefix(l.Raw, "## Re-evaluation") {
			continue
		}
		date := strings.TrimSuffix(strings.TrimPrefix(l.Raw, "## Re-evaluation ("), ")")
		if _, err := time.Parse(time.DateOnly, date); err != nil || l.Raw != "## Re-evaluation ("+date+")" {
			d.Problem(l.Number, "date", "Use ## Re-evaluation (YYYY-MM-DD)")
		}
		groups = append(groups, lines[start:i])
		start = i
	}
	groups = append(groups, lines[start:])
	return groups
}

func (d *Document) metadata(e *Evaluation, l markdown.Line) {
	parts := reviewField.FindStringSubmatch(l.Raw)
	if parts == nil {
		return
	}
	name, value := parts[1], strings.TrimSpace(parts[2])
	p := map[string]*string{"Phase": &e.Phase, "Revision": &e.Revision, "Verdict": &e.Verdict}[name]
	if e.declared[name] != 0 {
		d.Problem(l.Number, "duplicate", "Duplicate "+name)
	}
	*p = value
	e.declared[name] = l.Number
	if markdown.Empty(value) {
		d.Incomplete(l.Number, name)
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

func (d *Document) readFinding(e *Evaluation, l markdown.Line, findings map[string]string, resolved map[string]bool) {
	if l.Level > 0 && findingStart.MatchString(l.Raw) {
		parts := finding.FindStringSubmatch(l.Raw)
		if parts == nil || markdown.Empty(parts[2]) {
			d.Problem(l.Number, "finding", "Use ### REV-001: title [MAJOR]")
			return
		}
		id := parts[1]
		if _, exists := findings[id]; exists {
			d.Problem(l.Number, "duplicate", "Duplicate "+id)
		}
		findings[id] = parts[3]
		resolved[id] = true
		d.Findings = append(d.Findings, Finding{Passage: Passage{id, parts[2], l.Number}, Severity: parts[3]})
	}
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
	for _, name := range []string{"Phase", "Revision"} {
		if e.declared[name] == 0 {
			d.Incomplete(e.Line, name)
		}
	}
	for _, old := range d.Evaluations {
		if old.Phase == e.Phase && old.Revision == e.Revision {
			d.Problem(e.Line, "duplicate", "Identify a distinct phase and revision")
		}
	}
	for _, ac := range criteria {
		status := e.trace[ac]
		if status == "" {
			d.Incomplete(e.Line, ac)
		}
		if e.Verdict == "APPROVED" && (status == "FAIL" || status == "MISSING") {
			d.Problem(e.Line, "verdict", "Approval conflicts with "+ac)
		}
	}
	blocker, major := false, false
	for id, severity := range findings {
		if severity == "" {
			continue
		}
		e.Open = append(e.Open, id)
		blocker = blocker || severity == "BLOCKER"
		major = major || severity == "MAJOR"
	}
	slices.Sort(e.Open)
	d.verdict(e, blocker, major)
}

func (d *Document) verdict(e *Evaluation, blocker, major bool) {
	at := e.declared["Verdict"]
	switch {
	case at == 0:
		d.Incomplete(e.Line, "Verdict")
	case markdown.Empty(e.Verdict):
		// The placeholder is already reported on its own line.
	case e.Verdict == pending:
		d.Incomplete(at, "a reviewer verdict")
	case e.Verdict == "APPROVED" || e.Verdict == "CHANGES_REQUESTED" || e.Verdict == "BLOCKED":
		if blocker != (e.Verdict == "BLOCKED") || major && e.Verdict == "APPROVED" {
			d.Problem(at, "verdict", "Verdict conflicts with open findings")
		}
	default:
		d.Problem(at, "verdict", "Unknown verdict")
	}
}
