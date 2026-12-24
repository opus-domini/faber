package spec

import (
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
			if d.checkProof(e, link, l.LinkLines[i], execution) && !slices.Contains(sources, id) {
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

// checkProof tells whether a link reaches something that the evaluation could
// have read.
func (d *Document) checkProof(e *Evaluation, link markdown.Link, line int, execution *Document) bool {
	id := link.Label
	evidence := strings.HasPrefix(id, "EV-")
	target, valid := d.proofTarget(id, e, execution)
	if !valid && evidence {
		d.missingProof = append(d.missingProof, id)
	}
	switch {
	case evidence && execution.broken():
		if !slices.ContainsFunc(d.Issues, func(issue markdown.Issue) bool { return issue.Code == "evidence" }) {
			d.Problem(line, "evidence", "Cannot resolve "+id+" or any other evidence until execution.md passes its check")
		}
		return false
	case !valid || link.Target != target:
		d.Problem(line, "proof", "Expected an earlier evaluation or evidence that "+e.ID+" could have read, linked as "+idLink(id, Review)+", got "+link.Target)
		return false
	}
	return true
}

// checkFindingLink wants a link inside this review to reach a finding that is
// already there.
func (d *Document) checkFindingLink(link markdown.Link, line int) {
	known := slices.ContainsFunc(d.Findings, func(f Finding) bool { return f.ID == link.Label })
	if strings.HasPrefix(link.Target, "#") && (!known || link.Target != destination(link.Label, Review)) {
		d.Problem(line, "finding", "Expected a finding that this evaluation or an earlier one raises, got "+link.Label+" at "+link.Target)
	}
}

// linkList matches links to one family of records, for a value that opens with
// them or holds them in parentheses. readLinks then checks each target.
func linkList(family string) string {
	return `((?:\[` + family + `-[0-9]{3,}\]\([^()\s]*\)(?:, )?)+)`
}

var recordLink = regexp.MustCompile(`^\[([A-Z]+-[0-9]{3,})\]\(([^()\s]*)\)$`)

// owner names the record that gives a heading to an ID of this family.
var owner = map[string]string{"EV": Execution, "EVAL": Review, "REV": Review}

// destination is where a link in one record reaches the heading of an ID.
func destination(id, from string) string {
	target := "#" + strings.ToLower(id)
	family, _, _ := strings.Cut(id, "-")
	if kind := owner[family]; kind != from {
		return kind + ".md" + target
	}
	return target
}

func idLink(id, from string) string { return "[" + id + "](" + destination(id, from) + ")" }

func idLinks(ids []string, from string) string {
	links := make([]string, len(ids))
	for i, id := range ids {
		links[i] = idLink(id, from)
	}
	return strings.Join(links, ", ")
}

// readLinks reads what idLinks wrote.
func readLinks(value, from string) ([]string, error) {
	var ids []string
	for part := range strings.SplitSeq(strings.TrimSuffix(value, ", "), ", ") {
		m := recordLink.FindStringSubmatch(part)
		if m == nil || m[2] != destination(m[1], from) || slices.Contains(ids, m[1]) {
			example := "EV-001"
			if m != nil {
				example = m[1]
			}
			return nil, fmt.Errorf("link each ID once, to its own heading, as %s", idLink(example, from))
		}
		ids = append(ids, m[1])
	}
	return ids, nil
}

// mentioned finds the IDs that have a heading somewhere in a spec.
var mentioned = regexp.MustCompile(`\b(?:(?:EV|EVAL|REV)-[0-9]{3,}|(?:DEC|Q)-[0-9]{2,})\b`)

// choiceTarget is where a link from an execution or a review reaches a decision
// or a question, or nothing if this spec does not have it.
func (r Report) choiceTarget(id string) string {
	for _, kind := range []string{Requirements, Plan} {
		if slices.ContainsFunc(r.Records[kind].Choices, func(c Choice) bool { return c.ID == id }) {
			return kind + ".md#" + strings.ToLower(id)
		}
	}
	return ""
}

// proofTarget tells whether an evaluation can rest on a record: an entry that it
// had read, or one from no later than its day.
func (d *Document) proofTarget(id string, e *Evaluation, execution *Document) (string, bool) {
	var valid bool
	if strings.HasPrefix(id, "EVAL-") {
		valid = slices.ContainsFunc(d.Evaluations, func(old Evaluation) bool { return old.ID == id })
	} else if execution != nil && execution.Replays() {
		valid = slices.ContainsFunc(execution.Evidence, func(ev Event) bool {
			read := e.After != "" && !laterID(id, e.After)
			return ev.ID == id && !ev.archived() && (read || e.Date == unrecorded || ev.Date <= e.Date)
		})
	}
	return destination(id, Review), valid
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
				links = append(links, ChoiceLink{Relation: cites, ID: strings.TrimSpace(id), Line: l.LinkLines[i]})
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
