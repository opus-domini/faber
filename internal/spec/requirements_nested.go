package spec

import (
	"fmt"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// A response has no public ID. Require an unambiguous kind and value within
// this risk. Its links are separate operations from changes to its text.
func (idx *draftIndex) editResponse(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	if item.Kind != riskKind {
		return "", fmt.Errorf("select a risk for this operation")
	}
	c.Selector = map[string]string{"kind": op.Kind}
	if duplicateResponse(item, op) {
		return "", fmt.Errorf("avoid a duplicate response selector under %s", item.ID)
	}
	if op.Op == responseAdd {
		return idx.addResponse(item, op, c)
	}
	c.Selector["text"] = op.Old
	matched, err := item.selectResponse(op.Kind, op.Old)
	if err != nil {
		return "", err
	}
	for i, l := range item.lines {
		if l.Number != matched.Line {
			continue
		}
		end := l.Offset + len(l.Raw)
		for _, next := range item.lines[i+1:] {
			if !next.Continued {
				break
			}
			end = next.Offset + len(next.Raw)
		}
		if op.Op == responseReplace || op.Op == responseRemove {
			c.EditLine = l.Number
			c.PriorCitations = item.paragraphCitations(l.Number)
		}
		return idx.responsePassage(l, end, *matched, op, c)
	}
	return "", fmt.Errorf("the selected response has no addressable line")
}

func (item *draftItem) selectResponse(kind, text string) (*Response, error) {
	var matched *Response
	for i, r := range item.Responses {
		if r.Kind == kind && r.Text == text {
			if matched != nil {
				return nil, fmt.Errorf("ambiguous response under %s", item.ID)
			}
			matched = &item.Responses[i]
		}
	}
	if matched == nil {
		return nil, fmt.Errorf("no such response under %s", item.ID)
	}
	return matched, nil
}

func (idx *draftIndex) addResponse(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	for _, id := range op.Targets {
		if err := idx.checkTarget(id); err != nil {
			return "", err
		}
		c.Effects = append(c.Effects, ChoiceLink{Relation: op.Kind, ID: id})
	}
	c.New = op.Text
	c.EditLine = item.EndLine + 1
	text := "\n  - " + op.Kind + targetList(op.Targets) + ": " + op.Text
	return idx.replace(item.end, item.end, ending(idx.doc.source, text)), nil
}

func (idx *draftIndex) responsePassage(l markdown.Line, end int, r Response, op RequirementOperation, c *RequirementChange) (string, error) {
	colon := l.Offset + strings.IndexByte(l.Raw, ':')
	switch op.Op {
	case responseReplace:
		return idx.replace(colon+1, end, " "+op.New), nil
	case responseRemove:
		for _, id := range r.Targets {
			if err := idx.checkTarget(id); err != nil {
				return "", err
			}
			c.Effects = append(c.Effects, ChoiceLink{Relation: r.Kind, ID: id})
		}
		return idx.replace(l.Offset, idx.doc.afterLine(end), ""), nil
	default:
		next, err := idx.changedTargets(r.Targets, r.Kind, op, c)
		if err != nil {
			return "", err
		}
		return idx.replace(l.Offset+len("  - "+op.Kind), colon, targetList(next)), nil
	}
}

func (idx *draftIndex) editCriterion(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	if item.criterion == nil {
		return "", fmt.Errorf("select an acceptance criterion")
	}
	name := op.Scenario
	switch op.Op {
	case editScenario:
		name = op.Old
	case editExample:
		name = op.Outline
	}
	var match *Scenario
	for i, s := range item.criterion.Scenarios {
		if op.Op == editScenario && s.Title == op.New {
			return "", fmt.Errorf("the new scenario title is already in use")
		}
		if s.Title == name {
			if match != nil {
				return "", fmt.Errorf("ambiguous scenario name")
			}
			match = &item.criterion.Scenarios[i]
		}
	}
	if match == nil {
		return "", fmt.Errorf("no such scenario in %s", item.ID)
	}
	if op.Op == editExample {
		return idx.editRow(item, *match, op, c)
	}
	c.Selector = map[string]string{"scenario": name}
	return idx.editStep(item, *match, op, c)
}
func (idx *draftIndex) editStep(item *draftItem, match Scenario, op RequirementOperation, c *RequirementChange) (string, error) {
	line := match.Line
	if op.Op == editStep {
		c.Selector["keyword"] = op.Keyword
		c.Selector["text"] = op.Old
		line = 0
		for _, step := range match.Steps {
			if step.Keyword == op.Keyword && step.Text == op.Old {
				if line != 0 {
					return "", fmt.Errorf("ambiguous step in %s", match.Title)
				}
				line = step.Line
			}
		}
	}
	return idx.changeStepLine(item, line, op, c)
}

func (idx *draftIndex) changeStepLine(item *draftItem, line int, op RequirementOperation, c *RequirementChange) (string, error) {
	for _, l := range item.lines {
		if line != l.Number {
			continue
		}
		at := strings.LastIndex(l.Raw, op.Old)
		if at < 0 || strings.TrimSpace(l.Raw[at:]) != op.Old || markdown.HasComment(op.New) {
			break
		}
		c.EditLine = l.Number
		c.PriorCitations = item.paragraphCitations(l.Number)
		return idx.replace(l.Offset+at, l.Offset+at+len(op.Old), op.New), nil
	}
	return "", fmt.Errorf("expected one exact scenario or step value")
}

func (idx *draftIndex) editRow(item *draftItem, s Scenario, op RequirementOperation, c *RequirementChange) (string, error) {
	table := s.Examples
	key := op.Where
	if table == nil || key == nil || !plainCell(key.Value) || len(table.Columns) != len(op.Prior) || len(op.Prior) != len(op.Values) || op.Prior[key.Column] != key.Value || op.Values[key.Column] != key.Value {
		return "", fmt.Errorf("supply one named key and the complete prior and new example, preserving the key")
	}
	col := slices.Index(table.Columns, key.Column)
	if col < 0 {
		return "", fmt.Errorf("missing key column")
	}
	row := -1
	for n, values := range table.Rows {
		if values[col] == key.Value {
			if row != -1 {
				return "", fmt.Errorf("the key selects more than one example")
			}
			row = n
		}
	}
	if row < 0 {
		return "", fmt.Errorf("no example matches this key")
	}
	c.Selector = map[string]string{"outline": s.Title, "key": key.Column, "value": key.Value}
	return idx.replaceRow(item, table, row, op, c)
}

func (idx *draftIndex) replaceRow(item *draftItem, table *Examples, row int, op RequirementOperation, c *RequirementChange) (string, error) {
	for _, l := range item.lines {
		if l.Number != table.HeaderLine+2+row {
			continue
		}
		cells := strings.Split(l.Raw, "|")
		for i, column := range table.Columns {
			old, value := op.Prior[column], op.Values[column]
			if table.Rows[row][i] != old || !plainCell(old) || !plainCell(value) {
				return "", fmt.Errorf("expected the exact original row and plain replacement cells")
			}
			cells[i+1] = strings.Replace(cells[i+1], old, value, 1)
		}
		c.Old, c.New = l.Raw, strings.Join(cells, "|")
		next := idx.replace(l.Offset, l.Offset+len(l.Raw), c.New)
		if !plainExampleRow(markdown.CellText(idx.doc.source), l.Offset, c.Old) || !plainExampleRow(markdown.CellText([]byte(next)), l.Offset, c.New) {
			return "", fmt.Errorf("use plain example cells, including the key, without resolved Markdown links")
		}
		return next, nil
	}
	return "", fmt.Errorf("the selected example row is unavailable")
}

// A shortcut reference can look like literal text outside its document.
// Inspect both revisions with the same Markdown context as replace-cell.
func plainExampleRow(spans []markdown.Span, start int, row string, columns ...int) bool {
	column := -1 // The first segment precedes the opening pipe.
	for cell := range strings.SplitSeq(row, "|") {
		if value := strings.TrimSpace(cell); value != "" && (len(columns) == 0 || slices.Contains(columns, column)) {
			if _, ok := literalContext(spans, start+strings.Index(cell, value), len(value)); !ok {
				return false
			}
		}
		start += len(cell) + 1
		column++
	}
	return true
}

func duplicateResponse(item *draftItem, op RequirementOperation) bool {
	if op.Op != responseAdd && op.Op != responseReplace {
		return false
	}
	return slices.ContainsFunc(item.Responses, func(r Response) bool { return r.Kind == op.Kind && (r.Text == op.New || r.Text == op.Text) })
}
