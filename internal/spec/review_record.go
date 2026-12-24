package spec

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
)

// ReviewEdit is one operation of a new evaluation.
type ReviewEdit struct {
	Op       string   `json:"op"`
	IDs      []string `json:"ids"`
	Findings []string `json:"findings"`
	Severity string   `json:"severity"`
	Title    string   `json:"title"`
	Where    string   `json:"where"`
	Text     string   `json:"text"`
	Fix      string   `json:"fix"`
}

// ReviewOp describes one operation: the word that it writes, if it writes a
// line, and the fields that it needs. An operation takes no other field.
type ReviewOp struct {
	Name   string
	Fields []string
	word   string
}

const (
	idsField      = "ids"
	findingsField = "findings"
	verdictOp     = "verdict"
	findingOp     = "finding"
	checksOp      = "checks"
)

// ReviewOps lists the operations in the order in which Faber writes them.
var ReviewOps = []ReviewOp{
	{Name: entryTitle, Fields: []string{entryText}},
	{Name: verdictOp, Fields: []string{entryText}},
	{Name: "limit", Fields: []string{entryText}},
	{Name: entryText, Fields: []string{entryText}},
	{Name: findingOp, Fields: []string{idsField, "severity", "title", "where", entryText, "fix"}},
	{Name: "resolve", Fields: []string{idsField, entryText}, word: resolvedWord},
	{Name: "partial", Fields: []string{idsField, entryText}, word: partialWord},
	{Name: "open", Fields: []string{idsField, entryText}, word: openWord},
	{Name: "pass", Fields: []string{idsField, entryText}, word: passedWord},
	{Name: "carry", Fields: []string{idsField, entryText}, word: carriedWord},
	{Name: "fail", Fields: []string{idsField, findingsField, entryText}, word: failedWord},
	{Name: "missing", Fields: []string{idsField, findingsField, entryText}, word: missingWord},
	{Name: "defer", Fields: []string{idsField, entryText}, word: deferredWord},
	{Name: checksOp, Fields: []string{entryText}},
}

// given lists the fields that an operation came with.
func (op ReviewEdit) given() []string {
	var out []string
	for _, f := range []struct {
		name string
		has  bool
	}{
		{idsField, len(op.IDs) > 0}, {findingsField, len(op.Findings) > 0}, {"severity", op.Severity != ""}, {"title", op.Title != ""},
		{"where", op.Where != ""}, {entryText, op.Text != ""}, {"fix", op.Fix != ""},
	} {
		if f.has {
			out = append(out, f.name)
		}
	}
	return out
}

func (op ReviewEdit) describe() (ReviewOp, error) {
	at := slices.IndexFunc(ReviewOps, func(o ReviewOp) bool { return o.Name == op.Op })
	if at < 0 {
		names := make([]string, len(ReviewOps))
		for i, o := range ReviewOps {
			names[i] = o.Name
		}
		return ReviewOp{}, fmt.Errorf("choose %s", strings.Join(names, ", "))
	}
	spec, given := ReviewOps[at], op.given()
	for _, name := range spec.Fields {
		if !slices.Contains(given, name) {
			return spec, fmt.Errorf("%s needs %s", op.Op, strings.Join(spec.Fields, ", "))
		}
	}
	for _, name := range given {
		if !slices.Contains(spec.Fields, name) {
			return spec, fmt.Errorf("%s takes only %s, not %s", op.Op, strings.Join(spec.Fields, ", "), name)
		}
	}
	return spec, nil
}

// Snapshot says what someone read: the revision, the digest of the project
// outside specs/ and the last entry of evidence. Each part can be missing.
type Snapshot struct{ Revision, Content, After string }

const noCommit = "no commit"

var snapshotText = regexp.MustCompile(`^(` + noCommit + `|[0-9a-f]{4,64}(?:, uncommitted)?)(?: (sha256:[0-9a-f]{64}))?(?: after (EV-[0-9]{3,}))?$`)

// String writes a snapshot on one line, for a reader to hand back later.
func (s Snapshot) String() string {
	text := s.commit()
	if s.Content != "" {
		text += " " + s.Content
	}
	if s.After != "" {
		text += " after " + s.After
	}
	return text
}

func (s Snapshot) commit() string {
	if s.Revision == "" {
		return noCommit
	}
	return s.Revision
}

// ParseSnapshot reads what String wrote.
func ParseSnapshot(text string) (Snapshot, error) {
	m := snapshotText.FindStringSubmatch(text)
	if m == nil {
		return Snapshot{}, entryError("supply --read with the value of project from faber status <id> --summary --json, taken before you started to read")
	}
	if m[1] == noCommit {
		m[1] = ""
	}
	return Snapshot{Revision: m[1], Content: m[2], After: m[3]}, nil
}

// LastEntry names the last entry of evidence, or nothing.
func (r Report) LastEntry() string {
	if entries := r.Records[Execution].Evidence; len(entries) > 0 {
		return entries[len(entries)-1].ID
	}
	return ""
}

// NextFinding is the ID that the next finding gets. No number comes back.
func (d *Document) NextFinding() string {
	last := 0
	for _, f := range d.Findings {
		_, n := splitID(f.ID)
		last = max(last, n)
	}
	return fmt.Sprintf("REV-%03d", last+1)
}

// newEvaluation turns the operations into an evaluation. The order of the
// operations does not matter, except for the findings, which get the next IDs.
func (r Report) newEvaluation(edits []ReviewEdit, read Snapshot) (Evaluation, error) {
	d := r.Records[Review]
	e := Evaluation{ID: evaluationID(len(d.Evaluations)), Date: time.Now().Format(time.DateOnly), Revision: read.Revision, Content: read.Content, After: read.After, Open: []string{}}
	next := *d
	next.Findings = slices.Clone(d.Findings)
	for i, op := range edits {
		if again := repeated(slices.Concat(op.IDs, op.Findings)); again != "" {
			return e, entryError("operation %d: name %s once", i+1, again)
		}
		for _, text := range []*string{&op.Severity, &op.Title, &op.Where, &op.Text, &op.Fix} {
			*text = strings.TrimSpace(strings.ReplaceAll(*text, "\r\n", "\n"))
		}
		spec, err := op.describe()
		if err == nil {
			err = e.take(&next, spec, op)
		}
		if err != nil {
			return e, entryError("operation %d: %v", i+1, err)
		}
	}
	var missing []string
	for name, value := range map[string]string{entryTitle: e.Title, verdictOp: e.Verdict, checksOp: e.Checks} {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return e, entryError("an evaluation needs %s", strings.Join(missing, ", "))
	}
	slices.SortStableFunc(e.Results, func(a, b Result) int {
		return slices.Index(resultWords, a.Word) - slices.Index(resultWords, b.Word)
	})
	slices.SortStableFunc(e.Decisions, func(a, b Decision) int {
		return slices.Index(decisionWords, a.Word) - slices.Index(decisionWords, b.Word)
	})
	return e, nil
}

func repeated(ids []string) string {
	for i, id := range ids {
		if slices.Contains(ids[:i], id) {
			return id
		}
	}
	return ""
}

// take adds one operation. next holds the findings, with those of this evaluation.
func (e *Evaluation) take(next *Document, spec ReviewOp, op ReviewEdit) error {
	single := map[string]*string{entryTitle: &e.Title, verdictOp: &e.Verdict, entryText: &e.Text, checksOp: &e.Checks}[op.Op]
	if single != nil {
		if *single != "" {
			return fmt.Errorf("supply one %s", op.Op)
		}
		*single = op.Text
	}
	switch op.Op {
	case entryTitle:
		return checkTitle(op.Text)
	case verdictOp:
		if !slices.Contains(verdictWords[:3], op.Text) {
			return fmt.Errorf("the verdict is %s", strings.Join(verdictWords[:3], ", "))
		}
		return nil
	case entryText, checksOp:
		return checkPassage(op.Op, op.Text)
	case findingOp:
		return e.raise(next, op)
	}
	if err := checkLine(entryText, op.Text); err != nil {
		return err
	}
	switch {
	case op.Op == "limit":
		e.Limits = append(e.Limits, op.Text)
	case slices.Contains(decisionWords, spec.word):
		e.Decisions = append(e.Decisions, Decision{Word: spec.word, IDs: op.IDs, Text: op.Text})
	case spec.word == carriedWord:
		return e.carry(next.judged, op)
	default:
		ids := slices.Clone(op.IDs)
		slices.SortStableFunc(ids, func(a, b string) int { return criterionPlace(next.judged, a) - criterionPlace(next.judged, b) })
		e.Results = append(e.Results, Result{Word: spec.word, IDs: ids, Findings: op.Findings, Text: op.Text})
	}
	return nil
}

// criterionPlace orders the criteria as the requirements do. Unknown ones stay
// last, for the check to name them.
func criterionPlace(v *verdicts, id string) int {
	if i := slices.Index(v.criteria, id); i >= 0 {
		return i
	}
	return len(v.criteria)
}

func (e *Evaluation) raise(next *Document, op ReviewEdit) error {
	if want := next.NextFinding(); len(op.IDs) != 1 || op.IDs[0] != want {
		return fmt.Errorf("the next finding is %s. Findings get consecutive numbers, in the order of the operations", want)
	}
	if !slices.Contains(severities, op.Severity) {
		return fmt.Errorf("the severity is %s", strings.Join(severities, ", "))
	}
	if err := errors.Join(checkTitle(op.Title), checkLine("where", op.Where), checkPassage(entryText, op.Text), checkLine("fix", op.Fix)); err != nil {
		return err
	}
	f := Finding{ID: op.IDs[0], Title: op.Title, Severity: op.Severity, Where: op.Where, Text: op.Text, Fix: op.Fix, Raised: e.ID, Word: openWord, Evaluation: e.ID}
	e.Raised = append(e.Raised, f)
	next.Findings = append(next.Findings, f)
	return nil
}

// carry splits the criteria by the evaluation that checked each one directly.
func (e *Evaluation) carry(v *verdicts, op ReviewEdit) error {
	groups := map[string][]string{}
	for _, id := range op.IDs {
		j := v.standing[id]
		if !slices.Contains(v.criteria, id) {
			return fmt.Errorf("the requirements have no %s", id)
		}
		if j.Word != passedWord {
			return fmt.Errorf("%s %s. Check it in this evaluation", id, notCarried(j, ""))
		}
		groups[j.Evaluation] = append(groups[j.Evaluation], id)
	}
	for _, old := range v.rounds {
		ids := groups[old.ID]
		if len(ids) == 0 {
			continue
		}
		slices.SortFunc(ids, func(a, b string) int { return criterionPlace(v, a) - criterionPlace(v, b) })
		e.Results = append(e.Results, Result{Word: carriedWord, IDs: ids, From: old.ID, Text: op.Text})
	}
	return nil
}

func checkTitle(text string) error {
	switch {
	case !markdown.OneParagraph(text) || strings.Contains(text, "**"):
		return fmt.Errorf("write the title on one line of visible text without bold%s", because(markdown.LineFault(text)))
	case utf8.RuneCountInString(text) > titleLimit:
		return fmt.Errorf("the title has %d characters. Use up to %d and put the rest in the text", utf8.RuneCountInString(text), titleLimit)
	}
	return nil
}

func checkLine(name, text string) error {
	if fault := markdown.LineFault(text); fault != "" {
		return fmt.Errorf("write %s on one line of visible text%s", name, because(fault))
	}
	return nil
}

func checkPassage(name, text string) error {
	if fault := markdown.PassageFault(text); fault != "" {
		return fmt.Errorf("open %s with a sentence, and then use paragraphs, lists, tables and code only%s", name, because(fault))
	}
	return nil
}

// because closes a refusal with what is wrong in the text, if that is known.
func because(fault string) string {
	if fault == "" {
		return ""
	}
	return ": " + fault
}

// linkRecords turns each plain mention of a record with a heading into a link. It
// returns the ones that this spec does not have.
func (r Report) linkRecords(e *Evaluation) (unknown []string) {
	d := r.Records[Review]
	target := func(id string) string {
		var to string
		known := false
		switch family, _, _ := strings.Cut(id, "-"); family {
		case "REV":
			to, known = destination(id, Review), slices.ContainsFunc(slices.Concat(d.Findings, e.Raised), func(f Finding) bool { return f.ID == id })
		case "EV", "EVAL":
			to, known = d.proofTarget(id, e, r.Records[Execution])
		default:
			to = r.choiceTarget(id)
			known = to != ""
		}
		if known {
			return to
		}
		if id != e.ID && !slices.Contains(unknown, id) {
			unknown = append(unknown, id)
		}
		return ""
	}
	link := func(text *string) { *text = linkMentions(*text, mentioned, target) }
	link(&e.Text)
	link(&e.Checks)
	for i := range e.Limits {
		link(&e.Limits[i])
	}
	for i := range e.Raised {
		f := &e.Raised[i]
		link(&f.Where)
		link(&f.Text)
		link(&f.Fix)
	}
	for i := range e.Decisions {
		link(&e.Decisions[i].Text)
	}
	for i := range e.Results {
		link(&e.Results[i].Text)
	}
	return unknown
}

// checkClaims covers what only a new evaluation has to respect: a gap names the
// finding to repair, and a carried result has no check that broke since.
func (r Report) checkClaims(e Evaluation, after *verdicts) error {
	execution := r.Records[Execution]
	for _, result := range e.Results {
		switch result.Word {
		case failedWord, missingWord:
			if reasons := after.noRepair(result.Findings); reasons != "" {
				return fmt.Errorf("%s %s: name an open "+blocker+" or "+major+" finding that says what to repair. %s", result.Word, compactIDs(result.IDs), reasons)
			}
		case carriedWord:
			if execution.broken() {
				return fmt.Errorf("%s %s: execution.md is %s, so nothing shows whether a check of it failed since. Check it in this evaluation, or correct execution.md first", result.Word, compactIDs(result.IDs), execution.State)
			}
			for _, id := range result.IDs {
				if entry, item := r.brokenSince(id, result.From); entry != "" {
					seen := "nothing shows that " + result.From + " had read that entry"
					if last := r.evaluation(result.From).After; last != "" {
						seen = result.From + " had read no further than " + last
					}
					return fmt.Errorf("%s %s: %s is a check of it. %s says that it failed or was reopened, and %s. Check it in this evaluation", result.Word, id, item, entry, seen)
				}
			}
		}
	}
	return nil
}

// noRepair says why none of the findings can hold a verdict back, or nothing.
func (v *verdicts) noRepair(ids []string) string {
	reasons := make([]string, len(ids))
	for i, id := range ids {
		f := v.findings[v.find(id)]
		switch {
		case f.Word == resolvedWord:
			reasons[i] = id + " is resolved"
		case !slices.Contains(severities[:2], f.Severity):
			reasons[i] = id + " is a " + f.Severity
		default:
			return ""
		}
	}
	return strings.Join(reasons, ", ")
}

// brokenSince finds the entry that failed or reopened a check of a criterion
// after what an evaluation had read.
func (r Report) brokenSince(criterion, evaluation string) (entry, item string) {
	for _, ev := range r.evidenceSince(evaluation) {
		for _, o := range ev.Outcomes {
			if !o.reopens() && o.Word != failedWord {
				continue
			}
			for _, check := range r.Records[Plan].Items {
				if slices.Contains(check.Criteria, criterion) && slices.Contains(o.IDs, check.ID) {
					return ev.ID, check.ID
				}
			}
		}
	}
	return "", ""
}

// evaluation finds one that the review is known to have.
func (r Report) evaluation(id string) Evaluation {
	rounds := r.Records[Review].Evaluations
	return rounds[slices.IndexFunc(rounds, func(e Evaluation) bool { return e.ID == id })]
}

// evidenceSince lists the entries that nothing shows an evaluation had read. One
// that knows the project it read and names no entry came before all of them. A
// date alone leaves the entries of the same day open, and no date leaves them all.
func (r Report) evidenceSince(evaluation string) (entries []Event) {
	from := r.evaluation(evaluation)
	for _, ev := range r.Records[Execution].Evidence {
		read := from.Content == "" && from.Date != unrecorded && ev.Date < from.Date
		if from.After != "" {
			read = !laterID(ev.ID, from.After)
		}
		if !read {
			entries = append(entries, ev)
		}
	}
	return entries
}

func laterID(a, b string) bool {
	_, x := splitID(a)
	_, y := splitID(b)
	return x > y
}

// RecordEvaluation adds one evaluation and computes section 1 again. The earlier
// evaluations stay as they are. It never refuses because the project moved while
// the reviewer read: the evaluation says what it covers, and the reply says so.
func (r Report) RecordEvaluation(root *os.Root, c Change, read, now Snapshot, edits []ReviewEdit) (Edit, error) {
	d, execution := r.Records[Review], r.Records[Execution]
	if err := c.expects(d); err != nil {
		return Edit{}, err
	}
	if !d.Replays() && d.State != markdown.Partial {
		return Edit{}, d.unusable()
	}
	if read.After != "" && !execution.broken() && !slices.ContainsFunc(execution.Evidence, func(ev Event) bool { return ev.ID == read.After }) {
		return Edit{}, entryError("execution.md has no %s. Take --read from faber status", read.After)
	}
	e, err := r.newEvaluation(edits, read)
	if err != nil {
		return Edit{}, err
	}
	unknown := r.linkRecords(&e)
	after := d.judged.clone()
	if _, err := after.apply(&e); err != nil {
		return Edit{}, err
	}
	if err := r.checkClaims(e, after); err != nil {
		return Edit{}, err
	}
	data, appended := d.withEntry(after.section(d.portuguese()), e.markdown(d.portuguese()))
	candidate := Document{source: data}
	r.analyze(Review, &candidate)
	if !candidate.Valid() {
		return Edit{}, fmt.Errorf("refusing invalid result: %s", candidate.Issues[0].Message)
	}
	if len(candidate.Evaluations) != len(d.Evaluations)+1 || !candidate.Evaluations[len(d.Evaluations)].same(e) {
		return Edit{}, errors.New("cannot preserve the supplied evaluation in review.md. Check the end of the Markdown file")
	}
	edit, err := r.publish(root, d, data, appended, c.Preview)
	edit.Dropped = d.dropped(d.judged.section(d.portuguese()))
	edit.Warnings = append(r.unsaid(appended, after), moved(read, now)...)
	if execution.broken() {
		edit.Warnings = append(edit.Warnings, "execution.md is "+execution.State+", so Faber cannot tell what was recorded since you read it")
	}
	for _, id := range unknown {
		edit.Warnings = append(edit.Warnings, id+" is not in this spec, or cannot prove anything here, so it stays plain text")
	}
	return edit, err
}

// moved says what the project did while the reviewer read.
func moved(read, now Snapshot) (warnings []string) {
	known := read.Content != "" && now.Content != "" || read.Revision == "" || now.Revision == ""
	switch {
	case !known:
		warnings = append(warnings, "Faber cannot tell whether the project changed after you started to read. This evaluation covers "+read.commit())
	case read.Content != now.Content:
		warnings = append(warnings, "The project changed after you started to read, and is now at "+now.commit()+". This evaluation covers "+read.commit()+" and not what changed since")
	}
	if now.After != "" && read.After != now.After {
		warnings = append(warnings, now.After+" is newer than what you read. This evaluation does not cover it")
	}
	return warnings
}

// unsaid names every finding that stays open and that the evaluation, as written,
// does not mention. A repair counts if it came after the last word about it.
func (r Report) unsaid(written string, after *verdicts) (warnings []string) {
	for _, f := range after.open() {
		if slices.Contains(mentioned.FindAllString(written, -1), f.ID) {
			continue
		}
		text := f.ID + " stays open, and this evaluation does not mention it"
		var entries []string
		for _, ev := range r.evidenceSince(f.Evaluation) {
			if slices.ContainsFunc(ev.Outcomes, func(o Outcome) bool {
				return slices.Contains(o.Findings, f.ID) && (o.Word == doneWord || o.Word == passedWord)
			}) {
				entries = append(entries, ev.ID)
			}
		}
		if len(entries) > 0 {
			text += ". A repair is recorded in " + strings.Join(entries, ", ")
		}
		warnings = append(warnings, text)
	}
	return warnings
}

// same compares two evaluations without the lines where they are.
func (e Evaluation) same(other Evaluation) bool {
	plain := func(e Evaluation) Evaluation {
		e.Line, e.Opening, e.Procedure = 0, Section{}, Section{}
		e.Raised, e.Decisions, e.Results = slices.Clone(e.Raised), slices.Clone(e.Decisions), slices.Clone(e.Results)
		for i := range e.Raised {
			f := &e.Raised[i]
			f.Line, f.End, f.Body = 0, 0, Section{}
		}
		for i := range e.Decisions {
			e.Decisions[i].Line, e.Decisions[i].Sources = 0, nil
		}
		for i := range e.Results {
			e.Results[i].Line, e.Results[i].Sources = 0, nil
		}
		return e
	}
	return reflect.DeepEqual(plain(e), plain(other))
}
