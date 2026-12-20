package spec

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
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
	for i, link := range l.Links {
		id := link.Label
		if !proofID.MatchString(id) {
			continue
		}
		target, valid := d.proofTarget(id, e.Date, execution)
		if !valid && strings.HasPrefix(id, "EV-") {
			d.missingProof = append(d.missingProof, id)
		}
		if !valid || link.Target != target || slices.Contains(e.Sources[claim], id) {
			d.Problem(l.LinkLines[i], "proof", "Expected an earlier evaluation or recorded evidence, got "+id)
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

func proofDestination(id string) string {
	target := "#" + strings.ToLower(id)
	if strings.HasPrefix(id, "EV-") {
		return "execution.md" + target
	}
	return target
}

func (d *Document) proofTarget(id, date string, execution *Document) (string, bool) {
	var valid bool
	if strings.HasPrefix(id, "EVAL-") {
		valid = slices.ContainsFunc(d.Evaluations, func(old Evaluation) bool {
			return old.Complete && old.ID == id && (old.Date == unrecorded || old.Date <= date)
		})
	} else if execution != nil && execution.Valid() {
		valid = slices.ContainsFunc(execution.Evidence, func(ev Event) bool {
			return ev.ID == id && ev.Action != archived && (date == unrecorded || ev.Date <= date)
		})
	}
	return proofDestination(id), valid
}

const headingReference = "Heading linked from"

var findingAnchor = regexp.MustCompile(`(?i)^(rev-[0-9]{3,})(?:-|$)`)

// A finding heading can be linked by its full Markdown slug or by ID.
// Resolve the destination, independent of the words shown to the reader.
func findingReferences(kind, file string, lines []markdown.Line) map[string][]ChoiceLink {
	var refs map[string][]ChoiceLink
	dir := path.Dir(file)
	for _, line := range lines {
		for i, link := range line.Links {
			if !strings.Contains(link.Target, "#") {
				continue
			}
			u, err := url.Parse(link.Target)
			if err != nil || u.IsAbs() || u.Host != "" || path.IsAbs(u.Path) {
				continue
			}
			if u.Path == "" {
				if kind != Review {
					continue
				}
			} else if path.Join(dir, u.Path) != path.Join(dir, "review.md") {
				continue
			}
			if m := findingAnchor.FindStringSubmatch(u.Fragment); m != nil {
				if refs == nil {
					refs = make(map[string][]ChoiceLink)
				}
				id := strings.ToUpper(m[1])
				relation := "Linked from"
				if len(u.Fragment) > len(m[1]) {
					relation = headingReference
				}
				refs[id] = append(refs[id], ChoiceLink{relation, kind + ".md", line.LinkLines[i]})
			}
		}
	}
	return refs
}

var researchID = regexp.MustCompile(`^REF-[0-9]+$`)

// Resolve links once in their own document. A reference definition can
// follow the selected block, and code samples cannot introduce citations.
func (d *Document) researchCitations(lines []markdown.Line) []ChoiceLink {
	dir := path.Dir(d.Path)
	var links []ChoiceLink
	for _, l := range lines {
		for i, link := range l.Links {
			if researchID.MatchString(link.Label) && researchTarget(dir, link.Target) {
				links = append(links, ChoiceLink{Relation: citesReference, ID: link.Label, Line: l.LinkLines[i]})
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
		if research == nil || research != d && !research.Valid() || !slices.Contains(research.References, link.ID) {
			d.Problem(link.Line, "reference", "Unknown research source "+link.ID)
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

// Removing a block can expose a later reference definition. Even the same
// total number of citations can then belong to different passages. Verify
// each remaining occurrence before inserting the reservation.
func (d *Document) withoutDeclaration(start, end, first, last int) ([]byte, error) {
	// Consume the declaration's own line ending. If it stood between
	// blank lines, keep one separator and leave any extra spacing intact.
	end = d.afterLine(end)
	if bytes.HasSuffix(d.source[:start], []byte("\n\n")) || bytes.HasSuffix(d.source[:start], []byte("\n\r\n")) {
		end = d.afterLine(end)
	}
	without := append(slices.Clone(d.source[:start]), d.source[end:]...)
	removed := bytes.Count(d.source[start:end], []byte("\n"))
	var retained []ChoiceLink
	for _, link := range d.citations {
		if link.Line >= first && link.Line <= last {
			continue
		}
		if link.Line > last {
			link.Line -= removed
		}
		retained = append(retained, link)
	}
	if !slices.Equal(retained, d.researchCitations(markdown.Parse(without))) {
		return nil, fmt.Errorf("the removal would change research citations outside its permitted scope")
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
