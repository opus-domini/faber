package spec

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Judgement is where a criterion stands: the word, and the evaluation that
// checked it. Carrying a result does not move it.
type Judgement struct {
	ID         string   `json:"id"`
	Word       string   `json:"word"`
	Evaluation string   `json:"evaluation"`
	Findings   []string `json:"findings,omitempty"`
	Text       string   `json:"text,omitempty"`
}

// Judgements lists where each criterion stands after the latest evaluation.
func (d *Document) Judgements() []Judgement {
	if d.judged == nil || !d.Replays() {
		return nil
	}
	return d.judged.judgements()
}

// verdicts replays the evaluations over the criteria, in their order.
type verdicts struct {
	criteria []string
	rounds   []Evaluation
	findings []Finding
	standing map[string]Judgement
}

func newVerdicts(criteria []string) *verdicts {
	return &verdicts{criteria: criteria, standing: map[string]Judgement{}}
}

func (v *verdicts) clone() *verdicts {
	c := *v
	c.rounds, c.findings, c.standing = slices.Clone(v.rounds), slices.Clone(v.findings), maps.Clone(v.standing)
	return &c
}

// stand gives each finding the place where the evaluations left it.
func (v *verdicts) stand(findings []Finding) []Finding {
	for i, f := range findings {
		if at := v.find(f.ID); at >= 0 {
			findings[i].Word, findings[i].Evaluation = v.findings[at].Word, v.findings[at].Evaluation
		}
	}
	return findings
}

func (v *verdicts) find(id string) int {
	return slices.IndexFunc(v.findings, func(f Finding) bool { return f.ID == id })
}

// open lists the findings that still ask for something.
func (v *verdicts) open() []Finding {
	return slices.DeleteFunc(slices.Clone(v.findings), func(f Finding) bool { return f.Word == resolvedWord })
}

// judgements lists where each criterion stands, in the order of the requirements.
func (v *verdicts) judgements() []Judgement {
	out := []Judgement{}
	for _, id := range v.criteria {
		if j, ok := v.standing[id]; ok {
			out = append(out, j)
		}
	}
	return out
}

// apply checks an evaluation against everything before it and then takes it in.
// An error comes with its line.
func (v *verdicts) apply(e *Evaluation) (int, error) {
	next := v.clone()
	if line, err := next.decide(e); err != nil {
		return line, err
	}
	for _, f := range e.Raised {
		next.findings = append(next.findings, Finding{ID: f.ID, Title: f.Title, Severity: f.Severity, Raised: e.ID, Word: openWord, Evaluation: e.ID, Line: f.Line})
	}
	if line, err := next.judge(e); err != nil {
		return line, err
	}
	for _, f := range next.open() {
		e.Open = append(e.Open, f.ID)
	}
	slices.Sort(e.Open)
	if e.Verdict != unrecorded {
		if reason := next.conflict(e); reason != "" {
			return e.Line, fmt.Errorf("%s: %s", e.ID, reason)
		}
	}
	next.rounds = append(next.rounds, *e)
	*v = *next
	return 0, nil
}

func (v *verdicts) decide(e *Evaluation) (int, error) {
	var seen []string
	for _, d := range e.Decisions {
		for _, id := range d.IDs {
			at := v.find(id)
			switch {
			case at < 0:
				return d.Line, fmt.Errorf("%s in %s: no earlier evaluation raised %s", d.Word, e.ID, id)
			case slices.Contains(seen, id):
				return d.Line, fmt.Errorf("%s in %s: say one thing about %s", d.Word, e.ID, id)
			case v.findings[at].Word == resolvedWord:
				return d.Line, fmt.Errorf("%s in %s: %s was resolved in %s and takes no other word. If the problem is back, raise a new finding", d.Word, e.ID, id, v.findings[at].Evaluation)
			}
			v.findings[at].Word, v.findings[at].Evaluation = d.Word, e.ID
			seen = append(seen, id)
		}
	}
	return 0, nil
}

func (v *verdicts) judge(e *Evaluation) (int, error) {
	before, seen := maps.Clone(v.standing), []string{}
	for _, r := range e.Results {
		for _, id := range r.IDs {
			switch {
			case !slices.Contains(v.criteria, id):
				return r.Line, fmt.Errorf("%s in %s: the requirements have no %s", r.Word, e.ID, id)
			case slices.Contains(seen, id):
				return r.Line, fmt.Errorf("%s in %s: %s has two results", r.Word, e.ID, id)
			case r.Word == carriedWord && (before[id].Word != passedWord || before[id].Evaluation != r.From):
				return r.Line, fmt.Errorf("%s in %s: %s %s", r.Word, e.ID, id, notCarried(before[id], r.From))
			}
			for _, finding := range r.Findings {
				if v.find(finding) < 0 {
					return r.Line, fmt.Errorf("%s in %s: there is no %s", r.Word, e.ID, finding)
				}
			}
			seen = append(seen, id)
			if r.Word != carriedWord {
				v.standing[id] = Judgement{ID: id, Word: r.Word, Evaluation: e.ID, Findings: r.Findings, Text: r.Text}
			}
		}
	}
	var missing []string
	for _, id := range v.criteria {
		if !slices.Contains(seen, id) {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 && e.Verdict != unrecorded {
		return e.Line, fmt.Errorf("%s has no result for %s. Each criterion needs one: %s", e.ID, compactIDs(missing), strings.Join(resultWords, ", "))
	}
	return 0, nil
}

// notCarried says why the result of a criterion cannot come from an evaluation.
func notCarried(j Judgement, from string) string {
	switch {
	case j.Word == "":
		return "has no earlier result to carry"
	case j.Word != passedWord:
		return "did not pass in " + j.Evaluation + ", so there is no result to carry"
	default:
		return "was checked in " + j.Evaluation + ", not in " + from
	}
}

// conflict says why the open findings and the results do not allow the verdict.
func (v *verdicts) conflict(e *Evaluation) string {
	open := map[string][]string{}
	for _, f := range v.open() {
		open[f.Severity] = append(open[f.Severity], f.ID)
	}
	switch {
	case len(open[blocker]) > 0 && e.Verdict != blocked:
		return "with " + compactIDs(open[blocker]) + " open as " + blocker + ", the verdict is " + blocked
	case len(open[blocker]) == 0 && e.Verdict == blocked:
		return "the verdict " + blocked + " needs an open " + blocker
	case len(open[major]) > 0 && e.Verdict == approved:
		return "with " + compactIDs(open[major]) + " open as " + major + ", the verdict cannot be " + approved
	case e.Verdict == changesRequested && len(open[major]) == 0 && len(open[minor]) < 2:
		return "the verdict " + changesRequested + " needs an open " + major + " or two open " + minor + " findings"
	}
	for _, r := range e.Results {
		if e.Verdict == approved && (r.Word == failedWord || r.Word == missingWord) {
			return compactIDs(r.IDs) + " " + map[string]string{failedWord: "failed", missingWord: "has no proof"}[r.Word] + ", so the verdict cannot be " + approved
		}
	}
	return ""
}

// limit is what an evaluation does not cover, with the evaluation that says so.
type limit struct{ text, evaluation string }

// limits lists what the latest evaluation does not cover, and then what the ones
// do not cover that its carried results rest on. The same words come once.
func (v *verdicts) limits() []limit {
	if len(v.rounds) == 0 {
		return nil
	}
	latest := v.rounds[len(v.rounds)-1]
	var out []limit
	add := func(e Evaluation) {
		for _, text := range e.Limits {
			// An older evaluation often says the same.
			if !slices.ContainsFunc(out, func(l limit) bool { return l.text == text }) {
				out = append(out, limit{text, e.ID})
			}
		}
	}
	add(latest)
	for _, e := range slices.Backward(v.rounds[:len(v.rounds)-1]) {
		if slices.ContainsFunc(latest.Results, func(r Result) bool { return r.From == e.ID }) {
			add(e)
		}
	}
	return out
}

// section writes section 1: the latest verdict with what it does not cover, and
// every finding and criterion. A line names its evaluation when it is not the
// latest one.
func (v *verdicts) section(pt bool) string {
	f := reviewForm(pt)
	var b strings.Builder
	b.WriteString(f.verdict + "\n\n" + f.computed + "\n\n")
	if len(v.rounds) == 0 {
		b.WriteString(f.none + "\n")
		return b.String()
	}
	latest := v.rounds[len(v.rounds)-1]
	fmt.Fprintf(&b, "**%s**\n\n- **%s** %s · %s\n- **%s** %s\n", latest.Title, verdictWord, latest.Verdict, idLink(latest.ID, Review), reviewedWord, latest.reviewed())
	limits := v.limits()
	for _, l := range limits {
		fmt.Fprintf(&b, "- **%s** %s%s\n", limitWord, l.text, v.earlier(l.evaluation))
	}
	if len(limits) == 0 {
		fmt.Fprintf(&b, "- **%s** %s\n", limitWord, f.noLimit)
	}
	v.writeFindings(&b, f)
	v.writeCriteria(&b, f)
	if len(v.rounds) > 1 {
		v.writeHistory(&b, f)
	}
	return b.String()
}

// earlier names an evaluation, unless it is the latest one.
func (v *verdicts) earlier(id string) string {
	if id == v.rounds[len(v.rounds)-1].ID {
		return ""
	}
	return " · " + idLink(id, Review)
}

func (v *verdicts) writeHistory(b *strings.Builder, f reviewLayout) {
	cell := func(s string) string { return strings.ReplaceAll(s, "|", `\|`) }
	b.WriteString("\n### " + f.history + "\n\n" + f.table + "\n| --- | --- | --- | ---: |\n")
	for _, e := range slices.Backward(v.rounds) {
		open := "—"
		if len(e.Open) > 0 {
			open = fmt.Sprint(len(e.Open))
		}
		fmt.Fprintf(b, "| %s %s | %s | %s | %s |\n", idLink(e.ID, Review), cell(e.Title), cell(e.reviewed()), e.Verdict, open)
	}
}

func (v *verdicts) writeFindings(b *strings.Builder, f reviewLayout) {
	b.WriteString("\n### " + f.findings + "\n\n")
	if len(v.findings) == 0 {
		b.WriteString(f.noFindings + "\n")
	}
	for _, resolved := range []bool{false, true} {
		for _, item := range v.findings {
			if (item.Word == resolvedWord) != resolved {
				continue
			}
			box, how := "- [ ] ", ""
			switch item.Word {
			case resolvedWord:
				box, how = "- [x] ", " · "+f.resolved+idLink(item.Evaluation, Review)
			case partialWord:
				how = " · " + f.partial + idLink(item.Evaluation, Review)
			}
			fmt.Fprintf(b, "%s%s (%s): %s%s\n", box, idLink(item.ID, Review), item.Severity, item.Title, how)
		}
	}
}

// writeCriteria joins the criteria that stand on the same result. One that did not
// pass says why, because that is what a reader looks for here.
func (v *verdicts) writeCriteria(b *strings.Builder, f reviewLayout) {
	b.WriteString("\n### " + f.criteria + "\n\n")
	var groups [][]Judgement
	for _, j := range v.judgements() {
		at := slices.IndexFunc(groups, func(g []Judgement) bool {
			return g[0].Word == j.Word && g[0].Evaluation == j.Evaluation && (j.Word == passedWord || slices.Equal(g[0].Findings, j.Findings) && g[0].Text == j.Text)
		})
		if at < 0 {
			groups = append(groups, nil)
			at = len(groups) - 1
		}
		groups[at] = append(groups[at], j)
	}
	slices.SortStableFunc(groups, func(a, b []Judgement) int {
		return slices.Index(resultWords, a[0].Word) - slices.Index(resultWords, b[0].Word)
	})
	if len(groups) == 0 {
		b.WriteString(f.noCriteria + "\n")
	}
	for _, g := range groups {
		ids := make([]string, len(g))
		for i, j := range g {
			ids[i] = j.ID
		}
		line := "- **" + g[0].Word + "** " + compactIDs(ids)
		if len(g[0].Findings) > 0 {
			line += " (" + idLinks(g[0].Findings, Review) + ")"
		}
		if g[0].Word != passedWord {
			line += ": " + g[0].Text
		}
		b.WriteString(line + v.earlier(g[0].Evaluation) + "\n")
	}
}
