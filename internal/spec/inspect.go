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
	markdown.Report
	Impacts      []Impact `json:"impacts,omitempty"`
	NoImpacts    *Rule    `json:"no_impacts,omitempty"`
	ImpactPlan   string   `json:"impact_plan,omitempty"`
	identities   map[string]string
	Scope        []ScopeItem             `json:"scope,omitempty"`
	ScopeLinks   map[string][]ChoiceLink `json:"scope_links,omitempty"`
	Choices      []Choice                `json:"choices,omitempty"`
	Criteria     []string                `json:"criteria,omitempty"`
	Items        []Item                  `json:"items,omitempty"`
	Final        []Item                  `json:"final_checks,omitempty"`
	Evaluations  []Evaluation            `json:"evaluations,omitempty"`
	Declarations []Criterion             `json:"declarations,omitempty"`
	Rules        map[string]Rule         `json:"-"` // FR and NFR declarations by ID.
	Milestones   []Milestone             `json:"-"`
	Parts        []PlanPart              `json:"parts,omitempty"`
	Branch       *Rule                   `json:"branch,omitempty"`
	OpenRisks    []Rule                  `json:"open_risks,omitempty"`
	Evidence     []Event                 `json:"events,omitempty"`
	Limits       []Standing              `json:"limits,omitempty"`
	past         *history
	judged       *verdicts
	// raised names each finding of a review, even of one that breaks its format.
	raised []string
	// claimed holds the lines that declare an ID.
	claimed map[int]bool
	// riskFree marks a plan that says that it leaves no known risk open.
	riskFree bool
	// computedAt is where the section starts that Faber computes, and entriesAt
	// the one after it, which only grows.
	computedAt, entriesAt int
	// outdated marks a section 1 that is not what the log says.
	outdated       bool
	Findings       []Finding           `json:"findings,omitempty"`
	UncoveredRules []RuleLocation      `json:"uncovered_rules,omitempty"`
	Coverage       map[string][]string `json:"coverage,omitempty"`
	// Answer, Recommendations and References are what a research holds.
	Answer          *Answer          `json:"answer,omitempty"`
	Recommendations []Recommendation `json:"recommendations,omitempty"`
	References      []Source         `json:"references,omitempty"`
	// Unanswered lists the recommendations that no item answers yet, while the
	// requirements or the plan wait for a decision.
	Unanswered []Recommendation `json:"unanswered,omitempty"`
	// Unaddressed lists the impacts that no task answers, while the plan waits
	// for a decision.
	Unaddressed []Impact `json:"unaddressed,omitempty"`
	// UnreadResearch is the state of a research that fails its check. Nobody
	// knows then what it leaves unanswered.
	UnreadResearch string `json:"unread_research,omitempty"`
	// Purpose is the first paragraph of the summary of the requirements.
	Purpose Section `json:"-"`
	source  []byte
	// language is the one that the first line names.
	language string
	head     *header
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
	r.findUnaddressed()
	review := r.Records[Review]
	for _, ev := range execution.Evidence {
		for _, o := range ev.Outcomes {
			// A review in an unknown format says so itself.
			if review.State != markdown.Unrecognized && !validFindings(o.Findings, review) {
				execution.Problem(o.Line, "finding", "Expected distinct, declared review findings")
			}
		}
	}
	if len(execution.Evidence) > 0 && execution.broken() {
		// Finding IDs are known only after reading the review. If they break
		// the history, its events can no longer support a review decision.
		if len(review.Evaluations) > 0 {
			*review = Document{Report: markdown.Report{Path: review.Path, Digest: review.Digest}, source: review.source}
			r.analyze(Review, review)
		}
	}
	if execution.Replays() {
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
	r.answerRecommendations()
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
	var known bool
	if d.language, known = recordLanguage(kind, d.source); !known {
		d.State = markdown.Unrecognized
		d.Problem(1, "format", "This is not the current format, which opens with "+marker(kind, lang.Default)+". Read the Markdown directly. The upgrade guide shows how to convert it")
		return
	}
	d.State = markdown.Recognized
	if at := markdown.Unclosed(d.source); at > 0 {
		d.Problem(at, "fence", "Close what opens on this line. Until then nothing below it can be read")
		return
	}
	defer d.Sort()
	d.checkLayout(kind, lines)
	d.inspectHeader(kind, lines)
	d.reserveDecisions(kind, scope)
	if kind != Requirements {
		d.refuseImpacts(lines)
	}
	if kind == Research || kind == Requirements || kind == Plan {
		d.citations = d.researchCitations(lines)
	}
	r.read(kind, d, lines)
	if kind == Research || kind == Requirements || kind == Plan {
		d.findLeftovers(lines)
	}
}

func (d *Document) refuseImpacts(lines []markdown.Line) {
	for _, l := range lines {
		if isImpact(l) {
			d.Problem(l.Number, "location", "Declare impacts in requirements.md")
		}
	}
}

// read takes the declarations of one record and checks them against the ones
// that it follows.
func (r Report) read(kind string, d *Document, lines []markdown.Line) {
	scope := r.Records[Requirements]
	switch kind {
	case Requirements:
		d.inspectRequirements(lines)
		d.checkSources(r.Records[Research])
		d.resolveChoices(d)
		if !d.Valid() {
			d.Scope, d.ScopeLinks, d.Impacts, d.NoImpacts = nil, nil, nil, nil
		} else {
			d.findUncoveredRules()
		}
	case Research:
		d.inspectResearch(lines)
		d.checkSources(d)
	case Execution:
		d.inspectExecution(lines, r.Records[Plan], scope)
		if !d.Replays() {
			d.Evidence = nil
		}
	case Review:
		d.inspectReview(lines, scope, r.Records[Execution])
	case Plan:
		d.CheckSections(lines, form(kind, false, d.portuguese()).sections)
		d.inspectPlan(lines, scope)
		d.readDesign(lines)
		d.readChoices(lines, planDecisions, true)
		d.checkOpenings(kind, lines, false)
		d.checkSources(r.Records[Research])
		d.resolveChoices(scope)
	}
}
