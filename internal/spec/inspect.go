package spec

import (
	"os"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
)

// Report contains observed facts. It carries neither a workflow state nor authorization.
type Report struct {
	ID      string               `json:"id"`
	Records map[string]*Document `json:"records"`
}

// Document is a read-only interpretation of one revision.
type Document struct {
	unscoredItems, unscoredFinal []Item
	missingProof                 []string
	citations                    []ChoiceLink
	findingLinks                 map[string][]ChoiceLink
	markdown.Report
	Impacts            []Impact       `json:"impacts,omitempty"`
	NoImpacts          *Rule          `json:"no_impacts,omitempty"`
	ImpactPlan         string         `json:"impact_plan,omitempty"`
	Retired            []RuleLocation `json:"retired,omitempty"`
	identities         map[string]string
	ambiguous          map[string]bool
	Scope              []ScopeItem             `json:"scope,omitempty"`
	ScopeLinks         map[string][]ChoiceLink `json:"scope_links,omitempty"`
	Choices            []Choice                `json:"choices,omitempty"`
	Criteria           []string                `json:"criteria,omitempty"`
	Items              []Item                  `json:"items,omitempty"`
	Final              []Item                  `json:"final_checks,omitempty"`
	Evaluations        []Evaluation            `json:"evaluations,omitempty"`
	Declarations       []Criterion             `json:"declarations,omitempty"`
	Rules              map[string]Rule         `json:"-"` // FR and NFR declarations by ID.
	Milestones         []Milestone             `json:"-"`
	Boundaries         []Boundary              `json:"boundaries,omitempty"`
	Branch             *Rule                   `json:"branch,omitempty"`
	OpenRisks          []Rule                  `json:"open_risks,omitempty"`
	Evidence           []Event                 `json:"events,omitempty"`
	Limits             []Standing              `json:"limits,omitempty"`
	past               *history
	progressAt         int
	evidenceAt         int
	Findings           []Finding           `json:"findings,omitempty"`
	UncoveredRules     []RuleLocation      `json:"uncovered_rules,omitempty"`
	Coverage           map[string][]string `json:"coverage,omitempty"`
	References         []string            `json:"references,omitempty"`
	indexFrom, indexTo int
	index              string
	// Purpose is the first paragraph of the summary of the requirements.
	Purpose Section `json:"-"`
	source  []byte
	// language is the one that the first line names.
	language string
	head     *header
	draft    *draftFacts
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
			// A failed read is neither proof of absence nor permission to
			// edit. Unsafe paths and inventory changes remain fatal.
			if kind != Plan && kind != Research {
				return Report{}, err
			}
			if _, statErr := safefs.StatRegularNoSymlink(root, path); statErr != nil {
				return Report{}, err
			}
			d.State = Unreadable
			d.Problem(1, Unreadable, "Unable to inspect "+kind+".md. Check read access before relying on its links.")
			continue
		}
		d.Digest = manifest.HashContent(data)
		d.source = data
		r.analyze(kind, d)
	}
	r.finish()
	return r, nil
}

// RecordPaths includes absent records. A new dependent file can invalidate
// an otherwise unchanged proposal.
func RecordPaths(id string) []string {
	var paths []string
	for _, kind := range kinds {
		paths = append(paths, Record{id, kind}.Path())
	}
	return paths
}

// InspectSnapshot applies the normal checks to a single set of captured
// inputs. Only a known absence may be represented by an omitted path.
func InspectSnapshot(id string, files map[string]string) Report {
	r := Report{ID: id, Records: map[string]*Document{}}
	for _, kind := range kinds {
		path := Record{id, kind}.Path()
		d := &Document{Report: markdown.Report{Path: path, State: markdown.Absent}}
		r.Records[kind] = d
		if text, ok := files[path]; ok {
			d.source = []byte(text)
			d.Digest = manifest.HashContent(d.source)
			r.analyze(kind, d)
		}
	}
	r.finish()
	return r
}

func (r Report) finish() {
	plan, execution := r.Records[Plan], r.Records[Execution]
	r.Records[Requirements].traceImpacts(plan)
	for _, ev := range execution.Evidence {
		for _, o := range ev.Outcomes {
			if !validFindings(o.Findings, r.Records[Review]) {
				execution.Problem(o.Line, "finding", "Expected distinct, declared review findings")
			}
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
		execution.Limits = execution.past.limits
		for _, items := range [][]Item{plan.Items, plan.Final} {
			for i := range items {
				m := execution.past.marks[items[i].ID]
				items[i].Checked, items[i].Outcome, items[i].Entry = m.checked, m.word, m.entry
				items[i].Mark = execution.past.lines[items[i].ID]
			}
		}
	} else if execution.State != markdown.Absent {
		// A broken history is not evidence that every item is open.
		plan.unscoredItems, plan.unscoredFinal = plan.Items, plan.Final
		plan.Items, plan.Final, execution.Evidence = nil, nil, nil
	}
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
	// Local Markdown links survive even in a record with an unknown form.
	var literalTags map[int]bool
	if kind == Requirements {
		literalTags = outlineParameters(d.source)
	}
	lines := markdown.ParseWithLiteralTags(d.source, literalTags)
	d.findingLinks = findingReferences(kind, d.Path, lines)
	var known bool
	if d.language, known = recordLanguage(kind, d.source); !known {
		d.State = markdown.Unrecognized
		message := "Unknown format. Read the original Markdown before proceeding."
		if kind == Requirements || kind == Plan {
			message = "Unsupported format. Expected " + marker(kind, lang.Default) + ". Impact and traceability projections are unavailable. Read the original Markdown before any explicit conversion."
		}
		d.Problem(1, "format", message)
		return
	}
	d.State = markdown.Recognized
	defer d.Sort()
	d.inspectHeader(kind, lines)
	d.readReservations(lines, kind, scope)
	if kind == Research || kind == Requirements || kind == Plan {
		d.citations = d.researchCitations(lines)
	}
	switch kind {
	case Requirements:
		d.inspectRequirements(lines)
		d.checkSources(r.Records[Research])
		d.draft.scope, d.draft.choices, d.draft.links = d.Scope, d.Choices, d.ScopeLinks
		d.draft.impacts, d.draft.noImpacts = d.Impacts, d.NoImpacts
		d.resolveChoices(d)
		if !d.Valid() {
			d.Scope, d.ScopeLinks, d.Impacts, d.NoImpacts = nil, nil, nil, nil
		} else {
			d.findUncoveredRules()
		}
	case Research:
		d.CheckSections(lines, len(form(kind, false, false).sections))
		d.declarations(lines, map[string]int{"REF": 2})
		d.checkSources(d)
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
		d.readDesign(lines)
		d.readChoices(lines, planDecisions, true)
		d.checkSources(r.Records[Research])
		d.resolveChoices(scope)
	}
}
