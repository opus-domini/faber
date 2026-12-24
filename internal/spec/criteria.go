package spec

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// Criterion is the unit of traceability, even when several examples describe it.
type Criterion struct {
	ID           string     `json:"id"`
	Text         string     `json:"text"`
	Line         int        `json:"line"`
	Requirements []string   `json:"requirements"`
	Constraints  []Clause   `json:"constraints"`
	Scenarios    []Scenario `json:"scenarios"`
	Notes        []Clause   `json:"notes"`
}

// Clause is a shared constraint or an explanatory note.
type Clause struct {
	Text string `json:"text"`
	Line int    `json:"line"`
}

// Scenario has a title when explicitly named and examples only for an outline.
type Scenario struct {
	Title    string    `json:"title"`
	Line     int       `json:"line"`
	Steps    []Step    `json:"steps"`
	Examples *Examples `json:"examples"`
}

// Step retains the author's conjunction and the phase it continues.
type Step struct {
	Keyword string `json:"keyword"`
	Phase   string `json:"phase"`
	Text    string `json:"text"`
	Line    int    `json:"line"`
}

// Examples binds every placeholder in one outline to a column of its table.
type Examples struct {
	Line       int        `json:"line"`
	HeaderLine int        `json:"header_line"`
	Columns    []string   `json:"columns"`
	Rows       [][]string `json:"rows"`
}

var (
	scenarioHeading = regexp.MustCompile(`^  #### Scenario( Outline)?: *(.*)$`)
	stepLine        = regexp.MustCompile(`^  - (Given|When|Then|And|But)(?: +(.*))?$`)
	listMarkers     = regexp.MustCompile(`^(?:(?:[-*+]|[0-9]+[.)])\s+)+`)
	orphanClause    = regexp.MustCompile(`^(?:(?:Given|When|Then|And|But)(?:\s|$)|Constraint:|Note(?::| of ))`)
	orphanBlock     = regexp.MustCompile(`^(?:####\s+Scenario(?:\s|:)|#####\s+Examples:|\|)`)
	parameter       = regexp.MustCompile(`<([^>]*)>`)
	parameterName   = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*$`)
	inlineComment   = regexp.MustCompile(`<!--(?:-?>|.*?-->)`)
	separator       = regexp.MustCompile(`^:?-{3,}:?$`)
)

// An Outline step may name a parameter such as <template> or <style>.
// Reserve only its inline tokens. Actual HTML elsewhere in the record
// still controls the visibility of subsequent sections.
func outlineParameters(data []byte) map[int]bool {
	if !bytes.Contains(data, []byte("#### Scenario Outline:")) {
		return nil
	}
	params := make(map[int]bool)
	active, offset := false, 0
	for line := range bytes.Lines(data) {
		start := offset
		offset += len(line)
		raw := string(bytes.TrimRight(line, "\r\n"))
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if active && stepLine.MatchString(raw) {
			for _, at := range parameter.FindAllStringSubmatchIndex(raw, -1) {
				if parameterName.MatchString(raw[at[2]:at[3]]) {
					params[start+at[0]] = true
				}
			}
			continue
		}
		m := scenarioHeading.FindStringSubmatch(raw)
		active = m != nil && m[1] != ""
	}
	return params
}

// Each recognized AC consumes its entire list item. A step or example still
// seen here has no owner, even inside another list item.
func (d *Document) checkCriterionBoundary(l markdown.Line) {
	raw := strings.TrimSpace(l.Raw)
	markers := listMarkers.FindString(raw)
	body := raw[len(markers):]
	if orphanBlock.MatchString(body) || markers != "" && orphanClause.MatchString(body) {
		d.Problem(l.Number, "criterion", "Indent the criterion body by two spaces under its AC declaration")
	}
	// A Setext underline can turn the declaration into a heading.
	if l.ItemLines == 0 && markers != "" && strings.HasPrefix(body, "AC-") {
		d.Problem(l.Number, "criterion", "Start each AC with a top-level list item and a single-line title")
	}
}

// A comment alone cannot complete a draft. Keep the original text in the
// declaration, including examples that quote comment syntax in code spans.
func emptyCriterionValue(value string) bool {
	return markdown.Empty(inlineComment.ReplaceAllString(value, ""))
}

func (d *Document) readCriterion(c *Criterion, body []markdown.Line) {
	for len(body) > 0 && strings.HasPrefix(body[0].Raw, "  - Constraint:") {
		l := body[0]
		value := strings.TrimSpace(strings.TrimPrefix(l.Raw, "  - Constraint:"))
		if markdown.EmptyInline(value) {
			d.Incomplete(l.Number, "the constraint")
		}
		c.Constraints = append(c.Constraints, Clause{value, l.Number})
		body = body[1:]
	}
	end := len(body)
	for end > 0 && isNote(body[end-1].Raw) {
		end--
	}
	for _, l := range body[end:] {
		text := strings.TrimPrefix(l.Raw, "  - ")
		_, description, _ := strings.Cut(text, ":")
		if markdown.EmptyInline(description) {
			d.Incomplete(l.Number, "the note")
		}
		c.Notes = append(c.Notes, Clause{text, l.Number})
	}
	body = body[:end]
	if len(body) == 0 {
		if len(c.Constraints) == 0 {
			d.Incomplete(c.Line, c.ID+" with a scenario or constraint")
		}
		return
	}
	for len(body) > 0 {
		end := 1
		for end < len(body) && !scenarioHeading.MatchString(body[end].Raw) {
			end++
		}
		if end < len(body) && !scenarioHeading.MatchString(body[0].Raw) {
			d.Problem(body[0].Number, "scenario", "Name every scenario when there is more than one")
		}
		c.Scenarios = append(c.Scenarios, d.readScenario(body[:end]))
		body = body[end:]
	}
}

func isNote(raw string) bool {
	return strings.HasPrefix(raw, "  - Note:") || strings.HasPrefix(raw, "  - Note of ")
}

func (d *Document) readScenario(lines []markdown.Line) Scenario {
	s := Scenario{Line: lines[0].Number, Steps: []Step{}}
	outline := false
	if match := scenarioHeading.FindStringSubmatch(lines[0].Raw); match != nil {
		outline, s.Title = match[1] != "", strings.TrimSpace(match[2])
		if markdown.EmptyInline(s.Title) {
			d.Incomplete(s.Line, "the scenario title")
		}
		lines = lines[1:]
	}
	phase := ""
	for len(lines) > 0 && strings.TrimRight(lines[0].Raw, " \t") != "  ##### Examples:" {
		l := lines[0]
		lines = lines[1:]
		match := stepLine.FindStringSubmatch(l.Raw)
		if match == nil {
			message := "Indent each step by two spaces under its criterion"
			if strings.HasPrefix(l.Raw, "  - ") {
				message = "Open each step with Given, When, Then, And or But, without bold and in English, as in - Given text"
			}
			d.Problem(l.Number, "step", message)
			continue
		}
		keyword, value := match[1], strings.TrimSpace(match[2])
		if emptyStep(value, outline) {
			d.Incomplete(l.Number, "the "+keyword+" step")
		}
		phase = d.nextPhase(l.Number, phase, keyword)
		s.Steps = append(s.Steps, Step{keyword, phase, value, l.Number})
	}
	if phase != "Then" {
		d.Incomplete(s.Line, "the scenario with When and Then")
	}
	if outline {
		s.Examples = d.readExamples(s, lines)
	} else if len(lines) != 0 {
		d.Problem(lines[0].Number, "examples", "Only a Scenario Outline takes Examples")
	}
	return s
}

// An outline parameter can supply the entire step. Treat a valid name as
// content here, then check it against the actual column in checkColumns.
func emptyStep(value string, outline bool) bool {
	if outline {
		value = parameter.ReplaceAllStringFunc(value, func(s string) string {
			if parameterName.MatchString(s[1 : len(s)-1]) {
				return "parameter"
			}
			return s
		})
	}
	return markdown.EmptyInline(value)
}

func (d *Document) nextPhase(line int, previous, keyword string) string {
	switch keyword {
	case "And", "But":
		if previous == "" {
			d.Problem(line, "step", keyword+" needs a preceding step")
		}
		return previous
	case "Given":
		if previous != "" {
			d.Problem(line, "step", "Start a new scenario for a different context")
		}
	case "When":
		if previous == "When" {
			d.Problem(line, "step", "Use And or But to continue an action before Then")
		}
	case "Then":
		if previous != "When" {
			d.Problem(line, "step", "Then must follow an action")
		}
	}
	return keyword
}

func (d *Document) readExamples(s Scenario, lines []markdown.Line) *Examples {
	if len(lines) < 4 {
		d.Incomplete(s.Line, "the outline with Examples, a header, a separator and at least one row")
		return nil
	}
	e := &Examples{Line: lines[0].Number, HeaderLine: lines[1].Number, Columns: cells(lines[1].Raw), Rows: [][]string{}}
	d.checkColumns(s.Steps, e.Columns, e.HeaderLine)
	for i, l := range lines[2:] {
		row := cells(l.Raw)
		if l.Number != e.HeaderLine+i+1 || len(row) == 0 || len(row) != len(e.Columns) {
			d.Problem(l.Number, "examples", "Keep a single table with the same number of cells in every row")
			continue
		}
		for _, cell := range row {
			if i == 0 && !separator.MatchString(cell) {
				d.Problem(l.Number, "examples", "Separate the header with --- in every column")
			} else if markdown.EmptyInline(cell) {
				d.Incomplete(l.Number, "each example value")
			}
		}
		if i > 0 {
			e.Rows = append(e.Rows, row)
		}
	}
	return e
}

func (d *Document) checkColumns(steps []Step, columns []string, line int) {
	names := map[string]bool{}
	for _, step := range steps {
		// A comment must neither declare a parameter nor join two pieces of one.
		text := inlineComment.ReplaceAllString(step.Text, " ")
		for _, match := range parameter.FindAllStringSubmatch(text, -1) {
			if !parameterName.MatchString(match[1]) {
				d.Problem(step.Line, "examples", "Invalid outline parameter "+match[0]+". Use an ASCII letter or underscore first, then letters, digits, underscores or hyphens")
				continue
			}
			names[match[1]] = true
		}
	}
	if len(columns) == 0 || len(columns) != len(names) {
		d.Problem(line, "examples", "Give each <parameter> exactly one column")
	}
	for _, column := range columns {
		if !names[column] {
			d.Problem(line, "examples", "Unknown or repeated column "+column)
		}
		delete(names, column)
	}
}

func cells(raw string) []string {
	raw = strings.TrimRight(raw, " \t")
	if !strings.HasPrefix(raw, "  |") || len(raw) < 4 || !strings.HasSuffix(raw, "|") || strings.Contains(raw, `\|`) {
		return nil
	}
	row := strings.Split(raw[3:len(raw)-1], "|")
	for i := range row {
		row[i] = strings.TrimSpace(row[i])
	}
	return row
}
