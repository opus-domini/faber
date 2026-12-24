package spec

import (
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// ScopeItem names an optional objective, boundary or risk. Responses belong
// to one risk and have no independent identity or completion state.
type ScopeItem struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Line      int        `json:"line"`
	Text      string     `json:"text"`
	Responses []Response `json:"responses"`
}

// Response preserves the order and targets of one mitigation or check.
type Response struct {
	Kind    string   `json:"kind"`
	Line    int      `json:"line"`
	Text    string   `json:"text"`
	Targets []string `json:"targets"`
}

// A rule citing a boundary should report the wrong family at the rule.
const (
	guaranteeKind  = "NFR"
	impactKind     = "IMP"
	riskKind       = "RISK"
	validationKind = "VAL"
)
const localID = `(?:N?FR|AC|G|NG|RISK|REF)-[0-9]{2,}`
const localTargets = localID + `(?:, *` + localID + `)*`

// These prefixes recognize intent even when the exact grammar below fails.
// With no separator, require a colon to distinguish "NG 01:" from "G20 leaders".
// Parenthetical prose after "Check" is ordinary text unless it starts a target list.
const (
	listPrefix = `^\s*(?:[-*+]|\d+[.)])\s+`
	numbered   = `[-_][^:(),\s]*[0-9]`
)

var (
	scopeStart = regexp.MustCompile(listPrefix +
		`(?:(?i:G|NG|RISK)(?:` + numbered + `|\s*[-_]?\s*[0-9]+\s*:)|(?:G|NG|RISK)-(?:[A-Za-z]*:|\s|$))`)
	responseStart = regexp.MustCompile(listPrefix +
		`(?i)(?:Mitigation|Check)\s*(?::|\(\s*(?:\)|(?:N?FR|AC|G|NG|RISK|REF|DEC|Q)` + numbered + `))`)
	scopeDeclaration = regexp.MustCompile(`^- ((G|NG|RISK)-[0-9]{2,}): *(.*)$`)
	riskResponse     = regexp.MustCompile(`^  - (Mitigation|Check)(?: \((` + localTargets + `)\))?: *(.*)$`)
)

// Scope families are optional, unlike the families checked by declarations.
// Build the scope before reading rules and resolve responses after criteria.
func (d *Document) readScope(lines []markdown.Line, compact bool) {
	sections := map[string]int{"G": 3, "NG": 4, riskKind: 9}
	if compact {
		sections = map[string]int{"G": 1, "NG": 1, riskKind: 4}
	}
	section := 0
	choice := false
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if l.Level == 2 {
			section++
		}
		if l.Level != 0 {
			choice = choiceHeading.MatchString(l.Raw)
		}
		if !listOpener(l) {
			continue
		}
		if responseStart.MatchString(l.Raw) {
			d.Problem(l.Number, "response", "Indent the response under its risk")
			continue
		}
		if !scopeStart.MatchString(l.Raw) {
			continue
		}
		m := scopeDeclaration.FindStringSubmatch(l.Raw)
		if l.ItemLines == 0 || m == nil {
			d.Problem(l.Number, "scope", "Use - G-01:, - NG-01: or - RISK-01: followed by text")
			continue
		}
		id, kind := m[1], m[2]
		d.claimID(id, l.Number)
		if choice || sections[kind] != section {
			d.Problem(l.Number, "location", "Move "+id+" to "+d.place(kind)+", outside a choice")
		}
		d.addScope(lines[i:i+l.ItemLines], id, kind, m[3])
		i += l.ItemLines - 1
	}
}

// The inline reader sees the whole paragraph, including link labels and
// literal code, but omits HTML comments even across soft line breaks.
func emptyDescription(l markdown.Line) bool {
	_, text, _ := strings.Cut(l.WithLabels, ":")
	return markdown.Empty(text)
}

func (d *Document) addScope(lines []markdown.Line, id, kind, title string) {
	if emptyDescription(lines[0]) {
		d.Incomplete(lines[0].Number, id)
	}
	item := ScopeItem{ID: id, Kind: kind, Line: lines[0].Number, Text: paragraphValue(title, lines[1:]), Responses: []Response{}}
	for i, l := range lines[1:] {
		if l.Continued {
			continue
		}
		match := riskResponse.FindStringSubmatch(l.Raw)
		if kind != riskKind {
			d.Problem(l.Number, "scope", id+" takes no list and no second paragraph. Continue its text on the next line, or write another item")
			continue
		}
		if !l.NestedItem || match == nil {
			d.Problem(l.Number, "response", "Write each response two spaces in and without bold, as in - Mitigation (FR-01): text or - Check (AC-01): text")
			continue
		}
		response := Response{Kind: match[1], Line: l.Number, Text: paragraphValue(match[3], lines[i+2:]), Targets: []string{}}
		if emptyDescription(l) {
			d.Incomplete(l.Number, match[1]+" text")
		}
		if match[2] != "" {
			response.Targets = d.distinctTargets(l.Number, match[2])
		} else if response.Kind == "Check" {
			d.Problem(l.Number, "response", "A check must name an acceptance criterion")
		}
		item.Responses = append(item.Responses, response)
	}
	d.Scope = append(d.Scope, item)
}

func (d *Document) distinctTargets(line int, refs string) []string {
	targets := strings.Split(refs, ",")
	seen := map[string]bool{}
	for i, ref := range targets {
		id := strings.TrimSpace(ref)
		if seen[id] {
			d.Problem(line, "duplicate", "Duplicate target "+id)
		}
		seen[id] = true
		targets[i] = id
	}
	return targets
}

func (d *Document) checkResponses() {
	for _, item := range d.Scope {
		for _, response := range item.Responses {
			for _, id := range response.Targets {
				switch {
				case response.Kind == "Check":
					if !slices.Contains(d.Criteria, id) {
						d.Problem(response.Line, "response", "Expected a declared AC in Check, got "+id)
						continue
					}
					d.scopeLink(id, "Checks", item.ID, response.Line)
				case d.Rules[id].Line != 0:
					d.scopeLink(id, "Mitigates", item.ID, response.Line)
				default:
					d.Problem(response.Line, "response", "Expected a declared FR or NFR in Mitigation, got "+id)
				}
			}
		}
	}
}

func (d *Document) hasScope(id, kind string) bool {
	return slices.ContainsFunc(d.Scope, func(s ScopeItem) bool { return s.ID == id && (kind == "" || s.Kind == kind) })
}

// The line is where the relation was written. Keep repeated response
// occurrences distinct even when they refer to the same rule.
func (d *Document) scopeLink(from, relation, to string, line int) {
	if d.ScopeLinks == nil {
		d.ScopeLinks = map[string][]ChoiceLink{}
	}
	d.ScopeLinks[from] = append(d.ScopeLinks[from], ChoiceLink{Relation: relation, ID: to, Line: line})
}
