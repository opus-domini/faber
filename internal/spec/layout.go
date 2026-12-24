package spec

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
)

// titleLimit keeps the first line of an item, an entry or a finding on one line
// of the lists that show it.
const titleLimit = 100

// layout is the outline that faber writes for a record in one language.
type layout struct {
	title    string
	sections []string
}

func form(kind string, compact, pt bool) layout {
	switch kind {
	case Requirements:
		if compact && pt {
			return layout{"Requisitos", []string{"Problema e escopo (incluindo fora de escopo)", "Requisitos (FR / NFR)", "Critérios de aceitação", "Consequências, riscos e questões em aberto"}}
		}
		if compact {
			return layout{"Requirements", []string{"Problem and Scope (Including Out of Scope)", "Requirements (FR / NFR)", "Acceptance Criteria", "Impacts and Risks (Code, Docs, and Open Questions)"}}
		}
		if pt {
			return layout{"Requisitos", []string{"Resumo e problema", "Contexto atual e evidências", "Objetivos", "Fora de escopo", "Requisitos funcionais", "Requisitos não funcionais e invariantes", "Critérios de aceitação", "Consequências esperadas", "Riscos e mitigação", "Decisões e questões em aberto"}}
		}
		return layout{"Requirements", []string{"Summary and Problem", "Current Context (Repository Evidence)", "Goals", "Out of Scope (Non-Goals)", "Functional Requirements", "Non-Functional Requirements and Invariants", "Acceptance Criteria", "Expected Impacts (Architecture, Contracts, CLI/API, Docs)", "Risks and Mitigations", "Decisions and Open Questions"}}
	case Plan:
		if pt {
			return layout{"Plano", []string{"Resumo e objetivo", "Decisões e partes", "Estratégia e sequência", "Marcos de implementação", "Validação integrada final"}}
		}
		return layout{"Plan", []string{"Summary and Goal", "Decisions and Parts", "Strategy and Order", "Milestones", "Final Validation"}}
	case Execution:
		return layout{title: executionForm(pt).title}
	case Review:
		return layout{title: reviewForm(pt).title}
	case Research:
		if pt {
			return layout{"Pesquisa", []string{"Resposta", "Recomendações e pontos em aberto", "Fontes", "Evidências"}}
		}
		return layout{"Research", []string{"Answer", "Recommendations and Open Points", "Sources", "Evidence"}}
	}
	return layout{}
}

// checkLayout wants what every record shares: the name of the record in its
// title, and a blank line around each heading, so the source reads like the page.
func (d *Document) checkLayout(kind string, lines []markdown.Line) {
	name := "# " + form(kind, false, d.portuguese()).title + " — "
	if len(lines) == 0 || lines[0].Level != 1 || markdown.Empty(strings.TrimPrefix(lines[0].Raw, name)) || !strings.HasPrefix(lines[0].Raw, name) {
		d.Problem(3, "title", "Open the record with "+name+"followed by one line that names the change")
	}
	source := strings.Split(newlines(d.source), "\n")
	blank := func(n int) bool { return n < 1 || n > len(source) || strings.TrimSpace(source[n-1]) == "" }
	for _, l := range lines {
		if (l.Level > 0 || l.NestedHeading) && strings.HasPrefix(strings.TrimSpace(l.Raw), "#") && (!blank(l.Number-1) || !blank(l.Number+1)) {
			d.Problem(l.Number, "heading", "Leave a blank line before and after this heading")
		}
	}
}

var leftover = regexp.MustCompile(`^[\s*+-]*(?:\d+[.)]\s+)?(?:\.\.\.|…)\s*$`)

// findLeftovers reports each line that a draft still has to fill, unless a
// reader of the section already did.
func (d *Document) findLeftovers(lines []markdown.Line) {
	reported := map[int]bool{}
	for _, issue := range d.Issues {
		reported[issue.Line] = true
	}
	heading := 0
	for _, l := range lines {
		if l.Level > 0 {
			heading = l.Number
		}
		if leftover.MatchString(l.Raw) && !reported[l.Number] && !reported[heading] {
			d.Incomplete(l.Number, "this line, or remove it")
		}
	}
}

// family is one kind of declaration, with the form that a refusal shows.
type family struct{ pattern, example string }

var families = map[string]family{
	"G":                {"G", "- G-01: outcome"},
	"NG":               {"NG", "- NG-01: exclusion"},
	"FR":               {"FR", "- FR-01 (G-01): rule"},
	guaranteeKind:      {guaranteeKind, "- NFR-01 (G-01): guarantee"},
	"AC":               {"AC", "- AC-01 (FR-01): title"},
	impactKind:         {impactKind, "- IMP-01 (FR-01): **Area** — consequence"},
	riskKind:           {riskKind, "- RISK-01: what can happen"},
	recommendationKind: {recommendationKind, "- REC-01 (REF-01): **" + fixWord + "** — title"},
	referenceKind:      {referenceKind, "- REF-01: source"},
	"TASK":             {`M\d+\.TASK`, "- M01.TASK01: title"},
	validationKind:     {`M\d+\.` + validationKind, "- M01.VAL01 (AC-01): title"},
	"CLOSE":            {`M\d+\.CLOSE`, "- M01.CLOSE01: title"},
	"M":                {"M", "### M01: title"},
	finalGroup:         {finalGroup, "- FINAL01: title"},
	"Q":                {"Q", "#### Q-01, with its title in bold below it"},
	decisionKind:       {decisionKind, "#### DEC-01, with its title in bold below it"},
}

// itemSection says what one numbered section declares. In a strict one every
// item of a list has an ID, because an item without it would drop out in silence.
type itemSection struct {
	families []string
	strict   bool
}

func itemSections(kind string, compact bool) map[int]itemSection {
	choices := []string{"Q", decisionKind}
	switch {
	case kind == Requirements && compact:
		return map[int]itemSection{
			1: {[]string{"G", "NG"}, false}, 2: {[]string{"FR", guaranteeKind}, true}, 3: {[]string{"AC"}, true},
			4: {append([]string{impactKind, riskKind}, choices...), false},
		}
	case kind == Requirements:
		return map[int]itemSection{
			3: {[]string{"G"}, false}, 4: {[]string{"NG"}, false}, 5: {[]string{"FR"}, true}, 6: {[]string{guaranteeKind}, true},
			7: {[]string{"AC"}, true}, 8: {[]string{impactKind}, false}, 9: {[]string{riskKind}, false}, 10: {choices, false},
		}
	case kind == Research:
		return map[int]itemSection{researchRecommendations: {[]string{recommendationKind}, true}, researchSources: {[]string{referenceKind}, true}}
	case kind == Plan:
		return map[int]itemSection{planDecisions: {[]string{decisionKind}, false}, planMilestones: {slices.Concat(milestoneKinds, []string{"M"}), true}, planFinal: {[]string{finalGroup}, true}}
	}
	return nil
}

var (
	// openingMarks is what can stand before an ID: the edge of a table, a
	// heading, a list, a checkbox or emphasis.
	openingMarks = regexp.MustCompile("^[\\s|]*(?:#{1,6}\\s+)?(?:(?:[-*+]|\\d+[.)])\\s+)*(?:\\[[ xX]?\\]\\s*)?[*_`~\\[]*")
	// declares follows an ID that a paragraph uses the way an item does. An ID
	// that opens a sentence is ordinary prose.
	declares = regexp.MustCompile("^\\s*(?:\\([^)]*\\))?[*_`~]*\\s*(?::|—|–|\\||$)")
)

var (
	openings = func() map[string]*regexp.Regexp {
		out := map[string]*regexp.Regexp{}
		for name, f := range families {
			out[name] = regexp.MustCompile(`^(?i:` + f.pattern + `)([-_]|\s?)\d+`)
		}
		return out
	}()
	tableRow = regexp.MustCompile(`^\s*\|`)
	closesID = regexp.MustCompile("^(?:\\s*\\([^)]*\\))?[*_`~]*\\s*:")
)

// openingID returns the ID that opens a line, however it is written, its family
// and what follows it. A sentence such as "G20 leaders" opens with none.
func openingID(raw string, names []string) (id, name, rest string) {
	body := raw[len(openingMarks.FindString(raw)):]
	for _, name := range names {
		m := openings[name].FindStringSubmatch(body)
		if m == nil {
			continue
		}
		rest := body[len(m[0]):]
		joined := name == "M" || name == finalGroup || slices.Contains(milestoneKinds, name)
		if joined || strings.Trim(m[1], "-_") != m[1] || closesID.MatchString(rest) {
			return m[0], name, rest
		}
	}
	return "", "", ""
}

// checkOpenings finds what looks like an item and is none. Every reader has taken
// its own items by now, so whatever is left would drop out in silence.
func (d *Document) checkOpenings(kind string, lines []markdown.Line, compact bool) {
	sections := itemSections(kind, compact)
	reported := map[int]bool{}
	for _, issue := range d.Issues {
		reported[issue.Line] = true
	}
	section := 0
	for _, l := range lines {
		if l.Level == 2 {
			section++
			continue
		}
		s := sections[section]
		if len(s.families) == 0 || d.claimed[l.Number] || reported[l.Number] || l.Quote || l.Opaque {
			continue
		}
		if id, example := d.nearMiss(l, s.families); id != "" {
			d.Problem(l.Number, "declaration", id+" opens this line and declares nothing. Write "+example+", at the start of a line, or open the sentence with another word")
		} else if s.strict && l.List && l.ItemLines > 0 && !d.opensField(l) {
			d.Problem(l.Number, "declaration", "Give each item of this section an ID, as "+strings.Join(s.examples(), " or "))
		}
	}
}

// nearMiss returns the ID of a line that reads as a declaration, and the form
// that would make it one. A table can name an item that stands elsewhere.
func (d *Document) nearMiss(l markdown.Line, names []string) (id, example string) {
	id, name, rest := openingID(l.Raw, names)
	item := listOpener(l) && listMarkers.MatchString(strings.TrimSpace(l.Raw))
	marked := !l.Continued && strings.ContainsAny(openingMarks.FindString(l.Raw), "*_~#")
	// The groups of a milestone repeat its ID.
	group := name == "M" && l.Level == 4
	if id == "" || tableRow.MatchString(l.Raw) && d.identities[numericID(id)] != "" || !item && (group || l.Level == 0 && !marked && !declares.MatchString(rest)) {
		return "", ""
	}
	return id, families[name].example
}

func (s itemSection) examples() []string {
	var out []string
	for _, name := range s.families {
		if name != "M" {
			out = append(out, families[name].example)
		}
	}
	return out
}

func (d *Document) opensField(l markdown.Line) bool {
	return slices.ContainsFunc(d.Milestones, func(m Milestone) bool { return m.Delivers != nil && m.Delivers.Line == l.Number })
}

// wraps tells whether the first paragraph of an item goes on in the next line.
func wraps(lines []markdown.Line) bool { return len(lines) > 1 && lines[1].Continued }

// checkFirstLine keeps the line that names an item short enough for the lists
// that show it. The ID and its links do not count.
func (d *Document) checkFirstLine(line int, id, text string, wrapped bool) {
	switch n := utf8.RuneCountInString(strings.TrimSpace(text)); {
	case wrapped:
		d.Problem(line, "title", "Write the title of "+id+" on one line, and the rest in indented lines below it")
	case n > titleLimit:
		d.Problem(line, "title", fmt.Sprintf("The title of %s has %d characters. Use up to %d and put the rest in indented lines below it", id, n, titleLimit))
	}
}

// place names the section of a family, for a refusal of one in another place.
func (d *Document) place(name string) string {
	kind := strings.TrimSuffix(path.Base(d.Path), ".md")
	compact := kind == Requirements && d.header().value(trackLabel) == compactTrack
	sections := itemSections(kind, compact)
	for _, n := range slices.Sorted(maps.Keys(sections)) {
		if slices.Contains(sections[n].families, name) {
			return fmt.Sprintf("section %d, %s", n, form(kind, compact, d.portuguese()).sections[n-1])
		}
	}
	return "its numbered section"
}
