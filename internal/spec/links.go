package spec

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// validFindings tells whether the review raises each finding once. A review that
// breaks its format still names them.
func validFindings(ids []string, review *Document) bool {
	for i, id := range ids {
		if review == nil || slices.Contains(ids[:i], id) {
			return false
		}
		matches := 0
		for _, raised := range review.raised {
			if raised == id {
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
var (
	proofID     = regexp.MustCompile(`^(?:EV|EVAL)-[0-9]+$`)
	findingLink = regexp.MustCompile(`^REV-[0-9]+$`)
)

// checkProofs follows every link of an evaluation to an entry of evidence or to
// an earlier evaluation, and gives each claim the ones that its line cites.
func (d *Document) checkProofs(e *Evaluation, lines []markdown.Line, execution *Document) {
	for _, l := range lines {
		var sources []string
		for i, link := range l.Links {
			id := link.Label
			if findingLink.MatchString(id) {
				d.checkFindingLink(link, l.LinkLines[i])
			}
			if !proofID.MatchString(id) {
				continue
			}
			target, valid := d.proofTarget(id, e, execution)
			if !valid && strings.HasPrefix(id, "EV-") {
				d.missingProof = append(d.missingProof, id)
			}
			if !valid || link.Target != target {
				d.Problem(l.LinkLines[i], "proof", "Expected an earlier evaluation or recorded evidence, got "+id)
			} else if !slices.Contains(sources, id) {
				sources = append(sources, id)
			}
		}
		if at := slices.IndexFunc(e.Results, func(r Result) bool { return r.Line == l.Number }); at >= 0 {
			r := &e.Results[at]
			r.Sources = slices.DeleteFunc(sources, func(id string) bool { return id == r.From })
		} else if at := slices.IndexFunc(e.Decisions, func(c Decision) bool { return c.Line == l.Number }); at >= 0 {
			e.Decisions[at].Sources = sources
		} else {
			continue
		}
		if !explains(l) {
			d.Problem(l.Number, "proof", "Say what was seen, next to the record that this line cites")
		}
	}
}

// checkFindingLink wants a link inside this review to reach a finding that is
// already there.
func (d *Document) checkFindingLink(link markdown.Link, line int) {
	known := slices.ContainsFunc(d.Findings, func(f Finding) bool { return f.ID == link.Label })
	if strings.HasPrefix(link.Target, "#") && (!known || link.Target != proofDestination(link.Label)) {
		d.Problem(line, "finding", "Expected a finding that this evaluation or an earlier one raises, got "+link.Label+" at "+link.Target)
	}
}

func proofDestination(id string) string {
	target := "#" + strings.ToLower(id)
	if strings.HasPrefix(id, "EV-") {
		return "execution.md" + target
	}
	return target
}

// proofTarget tells whether an evaluation can rest on a record: an entry that it
// had read, or one from no later than its day.
func (d *Document) proofTarget(id string, e *Evaluation, execution *Document) (string, bool) {
	var valid bool
	if strings.HasPrefix(id, "EVAL-") {
		valid = slices.ContainsFunc(d.Evaluations, func(old Evaluation) bool { return old.ID == id })
	} else if execution != nil && execution.Valid() {
		valid = slices.ContainsFunc(execution.Evidence, func(ev Event) bool {
			read := e.After != "" && !laterID(id, e.After)
			return ev.ID == id && !ev.archived() && (read || e.Date == unrecorded || ev.Date <= e.Date)
		})
	}
	return proofDestination(id), valid
}

// One link can name several recommendations or sources of the research.
var researchIDs = regexp.MustCompile(`^RE[CF]-[0-9]+(?:, *RE[CF]-[0-9]+)*$`)

// Resolve links once in their own document. A reference definition can
// follow the selected block, and code samples cannot introduce citations.
func (d *Document) researchCitations(lines []markdown.Line) []ChoiceLink {
	dir := path.Dir(d.Path)
	var links []ChoiceLink
	for _, l := range lines {
		for i, link := range l.Links {
			if !researchIDs.MatchString(link.Label) || !researchTarget(dir, link.Target) {
				continue
			}
			for id := range strings.SplitSeq(link.Label, ",") {
				links = append(links, ChoiceLink{Relation: citesReference, ID: strings.TrimSpace(id), Line: l.LinkLines[i]})
			}
		}
	}
	return links
}

func researchTarget(dir, destination string) bool {
	target, err := url.Parse(destination)
	return err == nil && !target.IsAbs() && target.Host == "" && !path.IsAbs(target.Path) &&
		strings.HasSuffix(target.Path, "research.md") && path.Join(dir, target.Path) == path.Join(dir, "research.md")
}

func (d *Document) checkSources(research *Document) {
	for _, link := range d.citations {
		switch {
		case research == nil || research != d && !research.Valid():
			d.Problem(link.Line, "reference", "Cannot resolve "+link.ID+" until research.md passes its check")
		case !research.hasSource(link.ID) && !slices.ContainsFunc(research.Recommendations, func(rec Recommendation) bool { return rec.ID == link.ID }):
			d.Problem(link.Line, "reference", "research.md has no "+link.ID)
		}
	}
}

func (d *Document) citationsBetween(first, last int) []ChoiceLink {
	start, _ := slices.BinarySearchFunc(d.citations, first, func(l ChoiceLink, line int) int { return l.Line - line })
	out := []ChoiceLink{}
	for _, link := range d.citations[start:] {
		if link.Line > last {
			break
		}
		out = append(out, link)
	}
	return out
}

func citationDelta(before, after []ChoiceLink) map[string]int {
	counts := make(map[string]int)
	for _, link := range before {
		if link.Relation == citesReference {
			counts[link.ID]--
		}
	}
	for _, link := range after {
		if link.Relation == citesReference {
			counts[link.ID]++
		}
	}
	return counts
}

// Compare occurrences, preserving the order of the removed links followed
// by the additions. A neighboring occurrence cannot authorize a new one.
func changedCitations(before, after []ChoiceLink) []ChoiceLink {
	counts := citationDelta(before, after)
	var changes []ChoiceLink
	for _, link := range before {
		if link.Relation == citesReference && counts[link.ID] < 0 {
			counts[link.ID]++
			link.Relation = uncitesReference
			changes = append(changes, link)
		}
	}
	for _, link := range after {
		if link.Relation == citesReference && counts[link.ID] > 0 {
			counts[link.ID]--
			changes = append(changes, link)
		}
	}
	return changes
}

// Removing a block can expose a later reference definition. Verify each
// remaining occurrence before inserting the reservation.
func (d *Document) withoutDeclaration(start, end int) ([]byte, error) {
	// Consume the declaration's own line ending. If it stood between
	// blank lines, keep one separator and leave any extra spacing intact.
	end = d.afterLine(end)
	if bytes.HasSuffix(d.source[:start], []byte("\n\n")) || bytes.HasSuffix(d.source[:start], []byte("\n\r\n")) {
		end = d.afterLine(end)
	}
	without := append(slices.Clone(d.source[:start]), d.source[end:]...)
	if !markdown.PreservesLinks(d.source, without, func(pos int) int {
		switch {
		case pos < start:
			return pos
		case pos < end:
			return -1
		default:
			return pos - (end - start)
		}
	}) {
		return nil, fmt.Errorf("the removal would change Markdown links outside its permitted scope")
	}
	return without, nil
}

// Reject document-wide changes beyond the citations of the selected passage.
func (d *Document) citationsMatch(next *Document, effects []ChoiceLink, retire bool) bool {
	delta := citationDelta(d.citations, next.citations)
	for _, link := range effects {
		switch link.Relation {
		case citesReference:
			if retire {
				delta[link.ID]++
			} else {
				delta[link.ID]--
			}
		case uncitesReference:
			delta[link.ID]++
		}
	}
	for _, n := range delta {
		if n != 0 {
			return false
		}
	}
	return true
}
