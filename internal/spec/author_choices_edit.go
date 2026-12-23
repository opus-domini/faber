package spec

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

// PrepareChoice proposes one transition against the inspected revision.
// All dependencies are reinterpreted on private documents before the caller
// can review the result. Approval of either file is a separate operation.
func (r Report) PrepareChoice(kind string, op ChoiceEdit) (ChoiceChange, error) {
	if kind == Requirements {
		index, err := r.draftIndex()
		if err != nil {
			return ChoiceChange{}, err
		}
		if len(index.reasons) > 0 {
			return ChoiceChange{}, &RequirementError{Reason: lockedDraft, Detail: strings.Join(index.reasons, " ")}
		}
	}
	return r.prepareChoice(kind, op)
}

func (r Report) prepareChoice(kind string, op ChoiceEdit) (ChoiceChange, error) {
	if err := op.validate(kind); err != nil {
		return ChoiceChange{}, err
	}
	if kind == Plan {
		if err := r.DraftEligibility(Plan); err != nil {
			return ChoiceChange{}, err
		}
	}
	if err := r.checkChoiceInputs(kind); err != nil {
		return ChoiceChange{}, err
	}
	if err := r.checkChoiceTargets(kind, op); err != nil {
		return ChoiceChange{}, err
	}
	d := r.Records[kind]
	old := d.authorChoices()
	id, err := r.choiceID(op)
	if err != nil {
		return ChoiceChange{}, err
	}
	edit, err := d.choiceSplice(kind, id, op)
	if err != nil {
		return ChoiceChange{}, err
	}
	if _, closed := markdown.ParseFragment(edit.text); !closed {
		return ChoiceChange{}, fmt.Errorf("the entry would hide the following record content")
	}
	source := string(d.source[:edit.start]) + edit.text + string(d.source[edit.end:])
	result, err := r.recheckChoices(kind, source, edit)
	if err != nil {
		return ChoiceChange{}, err
	}
	change, err := edit.change(result, len(old), source, id, op)
	if err != nil {
		return ChoiceChange{}, err
	}
	if !d.citationsMatch(result, change.Links, false) {
		return ChoiceChange{}, fmt.Errorf("the choice would change research citations outside its permitted scope")
	}
	return change, nil
}

func (r Report) checkChoiceInputs(kind string) error {
	for _, name := range []string{Execution, Review} {
		d := r.Records[name]
		if d == nil || d.State != markdown.Absent {
			return fmt.Errorf("cannot change choices without confirming the absence of %s.md", name)
		}
	}
	for _, name := range []string{Research, Requirements, Plan} {
		d := r.Records[name]
		if d == nil {
			return fmt.Errorf("unknown %s dependency", name)
		}
		if d.State == markdown.Absent && name != kind && name != Requirements {
			continue
		}
		if err := d.checkChoiceSource(name, kind); err != nil {
			return err
		}
	}
	return nil
}

func (d *Document) checkChoiceSource(name, kind string) error {
	// Unrelated questions and decisions may coexist with an unfinished
	// research register. Reanalysis still requires a complete register for
	// every actual citation, and the read set still pins the whole file.
	if !draftReadable(d) || len(d.source) == 0 || name == Requirements && name != kind && !d.Valid() {
		return fmt.Errorf("inspect the %s %s record before changing choices", d.State, name)
	}
	if name != Research && d.State == markdown.Partial {
		return d.checkDraftChoices()
	}
	return nil
}

// The ordinary report withholds outcomes for a partial plan. Read its own
// declarations without offering those outcomes to the requirements.
func (d *Document) authorChoices() []Choice {
	if d.State != markdown.Partial {
		return d.Choices
	}
	if d.draft != nil {
		return d.draft.choices
	}
	raw := Document{identities: map[string]string{}}
	raw.readChoices(markdown.Parse(d.source), planDecisions, true)
	return raw.Choices
}

func (d *Document) checkDraftChoices() error {
	for _, c := range d.authorChoices() {
		for _, issue := range d.Issues {
			if issue.Line >= c.Line && (c.End == 0 || issue.Line < c.End) {
				return fmt.Errorf("complete %s at L%d before changing the history", c.ID, c.Line)
			}
		}
	}
	return nil
}

func (r Report) choiceID(op ChoiceEdit) (string, error) {
	if op.Op == confirmChoice {
		return op.ID, nil
	}
	prefix := op.family() + "-"
	var high uint64
	for _, kind := range []string{Requirements, Plan} {
		for key := range r.Records[kind].identities {
			if part, ok := strings.CutPrefix(key, prefix); ok {
				n, err := strconv.ParseUint(part, 10, 64)
				if err != nil || n == math.MaxUint64 {
					return "", fmt.Errorf("no larger %s ID available", op.family())
				}
				high = max(high, n)
			}
		}
	}
	return fmt.Sprintf("%s%02d", prefix, high+1), nil
}

func (r Report) checkChoiceTargets(kind string, op ChoiceEdit) error {
	if op.ID != "" {
		if err := op.checkPredecessor(r.Records[kind].authorChoices()); err != nil {
			return err
		}
	}
	scope := r.Records[Requirements]
	for _, prior := range scope.authorChoices() {
		if (slices.Contains(op.Answers, prior.ID) || slices.Contains(op.Defers, prior.ID)) && prior.Fields[choiceDateField] > op.Date {
			return fmt.Errorf("decision predates %s", prior.ID)
		}
		if slices.Contains(op.Changes, prior.ID) && !prior.amendableDecision(op.Date) {
			return fmt.Errorf("cannot amend a historical, superseded or later decision: %s", prior.ID)
		}
	}
	for _, id := range slices.Concat(op.Affects, op.Changes) {
		if scope.incompleteSubject(id) {
			return fmt.Errorf("complete %s before citing it", id)
		}
	}
	return nil
}

func (c Choice) amendableDecision(date string) bool {
	return c.kind() == decisionKind && c.State == "recorded" && c.Fields["Origin"] == "" && c.Fields[choiceDateField] <= date
}

func (op ChoiceEdit) checkPredecessor(history []Choice) error {
	for _, prior := range history {
		if prior.ID != op.ID {
			continue
		}
		if prior.Fields["Origin"] != "" || prior.Fields["Changed"] > op.Date || prior.Fields[choiceDateField] > op.Date {
			return fmt.Errorf("cannot revise a historical entry or predate %s", op.ID)
		}
		if op.Op == confirmChoice && prior.State != "pending" || op.Op == supersedeChoice && prior.State != "recorded" {
			return fmt.Errorf("%s already has an outcome", op.ID)
		}
		return nil
	}
	return fmt.Errorf("no local predecessor %s", op.ID)
}

func (d *Document) incompleteSubject(id string) bool {
	if d.State != markdown.Partial {
		return false
	}
	for _, l := range d.draft.lines {
		if !l.List || !strings.HasPrefix(l.Raw, "- "+id+":") && !strings.HasPrefix(l.Raw, "- "+id+" (") {
			continue
		}
		end := l.Number + bytes.Count(d.source[l.Offset:l.ItemEnd], []byte("\n"))
		return slices.ContainsFunc(d.Issues, func(issue markdown.Issue) bool {
			return issue.Line >= l.Number && issue.Line <= end
		})
	}
	return false
}

// A new entry only inserts bytes. The sole in-place transition replaces
// the exact confirmation field on the selected pending amendment.
type choiceSplice struct {
	start, end, line int
	text             string
}

func (d *Document) choiceSplice(kind, id string, op ChoiceEdit) (choiceSplice, error) {
	if op.Op == confirmChoice {
		return d.confirmChoice(op)
	}
	at, err := d.choiceOffset(kind, op.family())
	if err != nil {
		return choiceSplice{}, err
	}
	text := gap(d.source[:at]) + op.declaration(kind, id)
	if at < len(d.source) {
		text += "\n\n"
	} else if bytes.HasSuffix(d.source, []byte("\n")) {
		text += "\n"
	}
	return choiceSplice{start: at, end: at, line: bytes.Count(d.source[:at], []byte("\n")) + 1, text: ending(d.source, text)}, nil
}

func (d *Document) confirmChoice(op ChoiceEdit) (choiceSplice, error) {
	for _, c := range d.authorChoices() {
		if c.ID != op.ID {
			continue
		}
		for _, l := range d.draft.lines {
			if l.Number <= c.Line || l.Number >= c.Body || !l.List || l.ItemLines != 1 || l.Raw != "- **Confirmation** Pending" {
				continue
			}
			text := fmt.Sprintf("- **Confirmed by** %s\n- **Confirmed** %s\n- **Source** %s", op.Actor, op.Date, op.Source)
			return choiceSplice{start: l.Offset, end: l.Offset + len(l.Raw), line: l.Number, text: ending(d.source, text)}, nil
		}
	}
	return choiceSplice{}, fmt.Errorf("expected one pending confirmation field on %s", op.ID)
}

func groupFamily(l markdown.Line) string {
	if l.Level == 4 && choiceHeading.MatchString(l.Raw) {
		family, _, _ := strings.Cut(l.Prose, "-")
		return family
	}
	if l.Level == 3 {
		switch strings.ToLower(strings.TrimSpace(l.WithLabels)) {
		case "questions", "questões":
			return "Q"
		case "decisions", "decisões", "design decisions":
			return decisionKind
		case "amendments", "emendas":
			return amendmentKind
		}
	}
	return ""
}

// Use the group's own boundary when present. Ungrouped records may end
// directly after prose or a choice, including at a compact EOF.
func (d *Document) choiceOffset(kind, family string) (int, error) {
	section := planDecisions
	if kind == Requirements {
		section = len(form(kind, d.draft.compact, false).sections)
	}
	headings, end, err := d.choiceHeadings(section)
	if err != nil {
		return 0, err
	}
	group := -1
	for i, l := range headings {
		if l.Level == 3 && groupFamily(l) == family {
			if group >= 0 {
				return 0, fmt.Errorf("ambiguous choice group for %s", family)
			}
			group = i
		}
	}
	for _, l := range headings[group+1:] {
		if group >= 0 {
			if l.Level == 3 {
				return l.Offset, nil
			}
			continue
		}
		next := groupFamily(l)
		if next == amendmentKind && family != amendmentKind || next == decisionKind && family == "Q" {
			return l.Offset, nil
		}
	}
	return end, nil
}

func (d *Document) choiceHeadings(section int) ([]markdown.Line, int, error) {
	var headings []markdown.Line
	for _, l := range markdown.Parse(d.source) {
		if l.Level == 2 {
			section--
			if section < 0 {
				return headings, l.Offset, nil
			}
		}
		if section == 0 && (l.Level == 3 || l.Level == 4) {
			headings = append(headings, l)
		}
	}
	if section != 0 {
		return nil, 0, fmt.Errorf("missing numbered choice section")
	}
	return headings, len(d.source), nil
}

func (r Report) recheckChoices(kind, source string, edit choiceSplice) (*Document, error) {
	// Plan resolution mutates the local view of delegated questions. Rebuild
	// both records even when only one changes, preserving the input report.
	next := Report{ID: r.ID, Records: map[string]*Document{Research: r.Records[Research]}}
	for _, name := range []string{Requirements, Plan} {
		old := r.Records[name]
		if old.State == markdown.Absent {
			continue
		}
		data := old.source
		if name == kind {
			data = []byte(source)
		}
		d := &Document{Report: markdown.Report{Path: old.Path, Digest: manifest.HashContent(data)}, source: data}
		next.Records[name] = d
		next.analyze(name, d)
		if !d.Valid() {
			// A sourced rule amendment may precede completion of the plan.
			// The exact same gaps must remain in that untouched document.
			if name == Plan && kind == Requirements && samePlanState(old, d) {
				continue
			}
			if name != kind || d.State != markdown.Partial {
				return nil, fmt.Errorf("invalid %s after choice edit: %s", name, d.Issues[0].Message)
			}
			if err := edit.checkIssues(old, d); err != nil {
				return nil, err
			}
		}
	}
	return next.Records[kind], nil
}

func (edit choiceSplice) checkIssues(old, d *Document) error {
	offset := strings.Count(edit.text, "\n")
	expected := make(map[markdown.Issue]bool)
	for _, issue := range old.Issues {
		if issue.Line > edit.line || issue.Line == edit.line && edit.start < len(old.source) {
			issue.Line += offset
		}
		expected[issue] = true
	}
	for _, issue := range d.Issues {
		if !expected[issue] {
			return fmt.Errorf("incomplete choice at L%d: %s", issue.Line, issue.Message)
		}
	}
	return d.checkDraftChoices()
}

func (edit choiceSplice) change(result *Document, oldCount int, source, id string, op ChoiceEdit) (ChoiceChange, error) {
	history := result.authorChoices()
	target := op.ID
	if target == "" {
		target = op.family()
	}
	if op.Op != confirmChoice {
		oldCount++
	}
	at := slices.IndexFunc(history, func(c Choice) bool { return c.ID == id })
	if at < 0 || len(history) != oldCount {
		return ChoiceChange{}, fmt.Errorf("cannot verify a single transition for %s", id)
	}
	current := history[at]
	links := []ChoiceLink{}
	if op.Op == confirmChoice {
		if current.State != amendmentConfirmed || current.Fields[confirmedBy] != op.Actor || current.Fields[confirmedDate] != op.Date || current.Fields[sourceField] != op.Source {
			return ChoiceChange{}, fmt.Errorf("cannot verify confirmation of %s", id)
		}
	} else {
		if current.Title != op.Title {
			return ChoiceChange{}, fmt.Errorf("unexpected title for %s", id)
		}
		links = append(links, current.Links...)
	}
	links = append(links, result.citationsBetween(max(current.Line, edit.line), edit.line+strings.Count(strings.TrimRight(edit.text, "\r\n"), "\n"))...)
	return ChoiceChange{Source: source, ID: id, Target: target, Links: links}, nil
}
