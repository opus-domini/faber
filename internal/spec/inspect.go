package spec

import (
	"bytes"
	"os"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
)

// Report contains observed facts. It carries neither a workflow state nor authorization.
type Report struct {
	adoption *Document
	ID       string               `json:"id"`
	Records  map[string]*Document `json:"records"`
}

// Document is a read-only interpretation of one revision.
type Document struct {
	original                     os.FileInfo
	unscoredItems, unscoredFinal []Item
	missingProof                 []string
	markdown.Report
	Scope              []ScopeItem             `json:"scope,omitempty"`
	ScopeLinks         map[string][]ChoiceLink `json:"scope_links,omitempty"`
	Choices            []Choice                `json:"choices,omitempty"`
	Criteria           []string                `json:"criteria,omitempty"`
	Items              []Item                  `json:"items,omitempty"`
	Final              []Item                  `json:"final_checks,omitempty"`
	Evaluations        []Evaluation            `json:"evaluations,omitempty"`
	Declarations       []Criterion             `json:"declarations,omitempty"`
	Rules              map[string]Rule         `json:"-"` // FR and NFR declarations by ID.
	Milestones         []Passage               `json:"-"`
	Evidence           []Event                 `json:"events,omitempty"`
	marks              map[string]mark
	insert             map[string]insertion
	Findings           []Finding           `json:"findings,omitempty"`
	Decision           string              `json:"decision,omitempty"`
	UncoveredRules     []RuleLocation      `json:"uncovered_rules,omitempty"`
	Coverage           map[string][]string `json:"coverage,omitempty"`
	References         []string            `json:"references,omitempty"`
	indexFrom, indexTo int
	index              string
	// Purpose is the first paragraph of the summary of the requirements.
	Purpose Section `json:"-"`
	source  []byte
	draft   *draftFacts
}

// Inspect uses the same interpretation for checks, session recovery and guarded edits.
func Inspect(root *os.Root, e Entry) (Report, error) {
	r := Report{ID: e.ID, Records: map[string]*Document{}}
	for _, kind := range kinds {
		path := (Record{e.ID, kind}).Path()
		d := &Document{Report: markdown.Report{Path: path, State: markdown.Absent}}
		r.Records[kind] = d
		if !e.has(kind) {
			continue
		}
		data, err := safefs.ReadRegularNoSymlink(root, path)
		if err != nil {
			return Report{}, err
		}
		d.Digest = manifest.HashContent(data)
		d.source = data
		r.analyze(kind, d)
	}
	plan, execution := r.Records[Plan], r.Records[Execution]
	for _, ev := range execution.Evidence {
		if !validFindings(ev.Findings, r.Records[Review]) {
			execution.Problem(ev.Line, "finding", "Expected distinct, declared review findings")
		}
	}
	if len(execution.Evidence) > 0 && !execution.Valid() {
		// Finding IDs are known only after reading the review. If they break
		// the history, its events can no longer support a review decision.
		review := r.Records[Review]
		if len(review.Evaluations) > 0 {
			*review = Document{Report: markdown.Report{Path: review.Path, Digest: review.Digest}, source: review.source}
			r.analyze(Review, review)
		}
	}
	if execution.Valid() {
		for _, items := range [][]Item{plan.Items, plan.Final} {
			for i := range items {
				items[i].Checked = execution.marks[items[i].ID].checked
			}
		}
	} else if execution.State != markdown.Absent {
		// A broken history is not evidence that every item is open.
		plan.unscoredItems, plan.unscoredFinal = plan.Items, plan.Final
		plan.Items, plan.Final, execution.Evidence = nil, nil, nil
	}
	return r, nil
}

// PlanDeclarations retains each planned item and its source location even
// when an invalid execution prevents us from reporting progress.
func (d *Document) PlanDeclarations() (work, final []Item, progress bool) {
	if d.unscoredItems != nil || d.unscoredFinal != nil {
		return d.unscoredItems, d.unscoredFinal, false
	}
	return d.Items, d.Final, true
}

func (r Report) analyze(kind string, d *Document) {
	scope := r.Records[Requirements]
	first, _, _ := bytes.Cut(d.source, []byte("\n"))
	if strings.TrimSuffix(string(first), "\r") != marker(kind) {
		d.State = markdown.Unrecognized
		d.Problem(1, "format", "Unknown format. Read the original Markdown before proceeding.")
		return
	}
	d.State = markdown.Recognized
	lines := markdown.Parse(d.source)
	defer d.Sort()
	switch kind {
	case Requirements:
		d.inspectRequirements(lines)
		d.checkSources(lines, r.Records[Research])
		d.draft.scope, d.draft.choices, d.draft.links = d.Scope, d.Choices, d.ScopeLinks
		d.resolveChoices(scope)
		if !d.Valid() {
			d.Scope, d.ScopeLinks = nil, nil
		} else {
			d.findUncoveredRules()
		}
	case Research:
		d.CheckSections(lines, len(form(kind, false, false).sections))
		d.declarations(lines, map[string]int{"REF": 2})
	case Execution:
		d.inspectExecution(lines, r.Records[Plan], scope)
		if !d.Valid() {
			d.Evidence = nil
		}
	case Review:
		d.inspectReview(lines, scope, r.Records[Execution])
	case Plan:
		d.CheckSections(lines, len(form(kind, false, false).sections))
		d.inspectPlan(lines, scope)
		d.readChoices(lines, 2, true)
		d.checkSources(lines, r.Records[Research])
		d.resolveChoices(scope)
	}
}
