package spec

import (
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

func validFindings(ids []string, review *Document) bool {
	for i, id := range ids {
		if review == nil || slices.Contains(ids[:i], id) || !slices.ContainsFunc(review.Findings, func(f Finding) bool { return f.ID == id }) {
			return false
		}
	}
	return true
}

// Cross-record links are retrospective. Recording an event never changes an
// independent decision, and a later evaluation may cite any earlier proof.
var proofLink = regexp.MustCompile(`\[((?:EV|EVAL)-[0-9]+)\]\(([^)]*)\)`)

func (d *Document) proof(e *Evaluation, l markdown.Line, claim, reason string, execution *Document) {
	links := proofLink.FindAllStringSubmatch(reason, -1)
	if len(links) == 0 {
		return
	}
	if markdown.Empty(proofLink.ReplaceAllString(reason, "")) {
		d.Incomplete(l.Number, "the reason this proof applies to "+claim)
	}
	if e.Sources == nil {
		e.Sources = map[string][]string{}
	}
	for _, m := range links {
		id := m[1]
		target := "#" + strings.ToLower(id)
		valid := false
		if strings.HasPrefix(id, "EVAL-") {
			valid = slices.ContainsFunc(d.Evaluations, func(old Evaluation) bool { return old.Complete && old.ID == id })
		} else if execution != nil && execution.Valid() {
			target = "execution.md" + target
			valid = slices.ContainsFunc(execution.Evidence, func(ev Event) bool { return ev.ID == id && ev.Action != archived })
		}
		if !valid || m[2] != target || slices.Contains(e.Sources[claim], id) {
			d.Problem(l.Number, "proof", "Expected an earlier evaluation or recorded evidence for "+claim+", got "+id)
			continue
		}
		e.Sources[claim] = append(e.Sources[claim], id)
	}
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
