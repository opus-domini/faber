package spec

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/opus-domini/faber/internal/markdown"
)

func validFindings(ids []string, review *Document) bool {
	for i, id := range ids {
		if review == nil || slices.Contains(ids[:i], id) {
			return false
		}
		matches := 0
		for _, f := range review.Findings {
			if f.ID == id {
				matches++
			}
		}
		if matches != 1 {
			return false
		}
	}
	return true
}

// Cross-record links are retrospective. Recording an event never changes an
// independent decision, and a later evaluation may cite any earlier proof.
var brokenCitation = regexp.MustCompile(`\[(?:EV|EVAL)-[0-9]+\]`)

var proofID = regexp.MustCompile(`^(?:EV|EVAL)-[0-9]+$`)

func (d *Document) proof(e *Evaluation, l markdown.Line, claim string, execution *Document) {
	for _, link := range l.Links {
		id := link.Label
		if !proofID.MatchString(id) {
			continue
		}
		target, valid := d.proofTarget(id, e.Date, execution)
		if !valid && strings.HasPrefix(id, "EV-") {
			d.missingProof = append(d.missingProof, id)
		}
		if !valid || link.Target != target || slices.Contains(e.Sources[claim], id) {
			d.Problem(l.Number, "proof", "Expected an earlier evaluation or recorded evidence, got "+id)
			continue
		}
		if claim == "" {
			continue
		}
		if e.Sources == nil {
			e.Sources = map[string][]string{}
		}
		e.Sources[claim] = append(e.Sources[claim], id)
	}
	if claim == "" {
		return
	}
	_, reason, _ := strings.Cut(l.Prose, "—")
	if brokenCitation.MatchString(reason) {
		d.Problem(l.Number, "proof", "Use a complete Markdown link to cite evidence or an earlier evaluation")
	}
	if strings.IndexFunc(reason, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) < 0 {
		d.Incomplete(l.Number, "the reason this proof applies to "+claim)
	}
}

func (d *Document) proofTarget(id, date string, execution *Document) (string, bool) {
	target := "#" + strings.ToLower(id)
	var valid bool
	if strings.HasPrefix(id, "EVAL-") {
		valid = slices.ContainsFunc(d.Evaluations, func(old Evaluation) bool { return old.Complete && old.ID == id })
	} else if execution != nil && execution.Valid() {
		target = "execution.md" + target
		valid = slices.ContainsFunc(execution.Evidence, func(ev Event) bool {
			return ev.ID == id && ev.Action != archived && (date == "Unrecorded" || ev.Date <= date)
		})
	}
	return target, valid
}

var researchLink = regexp.MustCompile(`\[(REF-[0-9]+)\]\(research\.md(?:#[^)]*)?\)`)

func (d *Document) checkSources(lines []markdown.Line, research *Document) {
	for _, l := range lines {
		for _, m := range researchLink.FindAllStringSubmatch(l.Raw, -1) {
			if research == nil || !research.Valid() || !slices.Contains(research.References, m[1]) {
				d.Problem(l.Number, "reference", "Unknown research source "+m[1])
			}
		}
	}
}
