package spec

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

func (idx *draftIndex) editField(op RequirementOperation, c *RequirementChange) (string, error) {
	d := idx.doc
	if op.Old != "" {
		_, line, err := d.RequirementSection(op.fieldName())
		if err != nil {
			return "", err
		}
		c.PriorCitations = d.sectionCitations(op.Old, line)
	}
	switch op.Op {
	case sectionSet, sectionClear:
		return d.replaceNarrative(Requirements, op.Field, op.Old, op.New)
	case trackSet:
		track, ok := d.header().field(trackLabel)
		if d.draft.compact || !ok || track.value != op.Old || op.New != standardTrack && op.New != architecturalTrack {
			return "", fmt.Errorf("use the exact track on a pending full draft and choose standard or architectural")
		}
		return idx.replace(track.start, track.start+len(track.value), op.New), nil
	case absenceSet, absenceClear:
		return idx.editAbsence(op)
	}
	return "", fmt.Errorf("expected a named field")
}

func (idx *draftIndex) editAbsence(op RequirementOperation) (string, error) {
	d := idx.doc
	if len(d.draft.impacts) > 0 || op.Op == absenceSet && !visibleLine(op.New) {
		return "", fmt.Errorf("a single visible reason is exclusive with impacts")
	}
	text := ""
	if op.New != "" {
		text = "- No impacts: " + op.New
	}
	if d.draft.noImpacts != nil {
		previous, line, end := d.absenceParagraph()
		if previous != op.Old || line.Number == 0 || end != line.ItemEnd {
			return "", fmt.Errorf("inspect the exact single-paragraph reason")
		}
		start := line.Offset
		if text == "" {
			start = d.clearStart(start, end)
		}
		return idx.replace(start, end, text), nil
	}
	if op.Old != "" || op.Op != absenceSet {
		return "", fmt.Errorf("no previous reason is present")
	}
	at, err := idx.anchor(0, RequirementOperation{Kind: impactKind})
	if err != nil {
		return "", err
	}
	return idx.replace(at, at, ending(d.source, "\n\n"+text)), nil
}

// The reading view joins soft breaks. Editing needs the exact source of
// the opening paragraph, including continuation lines and their citations.
func (d *Document) absenceParagraph() (string, markdown.Line, int) {
	for i, line := range d.draft.lines {
		if line.Number != d.draft.noImpacts.Line {
			continue
		}
		start := line.Offset + len("- No impacts:")
		end := line.Offset + len(line.Raw)
		for _, next := range d.draft.lines[i+1 : i+line.ItemLines] {
			if !next.Continued {
				break
			}
			end = next.Offset + len(next.Raw)
		}
		return strings.TrimLeft(string(d.source[start:end]), " \t"), line, end
	}
	return "", markdown.Line{}, 0
}

func (idx *draftIndex) replace(start, end int, value string) string {
	return string(idx.doc.source[:start]) + value + string(idx.doc.source[end:])
}

func (idx *draftIndex) editSubject(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	switch op.Op {
	case removeItem:
		return idx.retire(item, op, c)
	case moveItem:
		return idx.moveImpact(item, op, c)
	case linkItem, unlinkItem:
		return idx.edgeChange(item, op, c)
	case areaSet, areaClear:
		return idx.editArea(item, op)
	case fillItem:
		return idx.fillSubject(item, op, c)
	case editScenario, editStep, editExample:
		return idx.editCriterion(item, op, c)
	}
	return idx.editResponse(item, op, c)
}

func (idx *draftIndex) retire(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	if len(item.Responses) > 0 {
		return "", fmt.Errorf("remove the individual risk responses before retiring %s", item.ID)
	}
	if item.Block != op.Old && (item.Line != item.EndLine || item.Value != op.Old) {
		return "", fmt.Errorf("provide the exact block for a multiline declaration or its current single-line value")
	}
	at := 0
	for _, l := range idx.doc.draft.lines {
		if l.Level == 2 {
			at = l.Offset
			break
		}
	}
	if at == 0 || at >= item.start {
		return "", fmt.Errorf("missing reservation boundary")
	}
	c.Old, c.New = item.Block, "- Retired: "+item.ID
	c.Effects = item.Links
	without, err := idx.doc.withoutDeclaration(item.start, item.end)
	if err != nil {
		return "", err
	}
	return insertDraftBlock(without, at, c.New), nil
}

func (idx *draftIndex) fillSubject(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	if item.Line != item.EndLine || item.Value != op.Old || !markdown.Empty(op.Old) {
		return "", fmt.Errorf("complete only the exact placeholder in a single-line declaration")
	}
	c.EditLine = item.Line
	c.PriorCitations = idx.doc.citationsBetween(item.Line, item.EndLine)
	_, v, ok := strings.Cut(item.Block, ":")
	if !ok {
		return "", fmt.Errorf("missing declaration")
	}
	if item.Area != "" {
		_, v, ok = strings.Cut(v, "** —")
	}
	if !ok || strings.TrimSpace(v) != op.Old {
		return "", fmt.Errorf("preserve the original area and links")
	}
	return idx.replace(item.end-len(v), item.end, " "+op.New), nil
}

func (idx *draftIndex) editArea(item *draftItem, op RequirementOperation) (string, error) {
	if item.Kind != impactKind || op.Old != item.Area || strings.Contains(op.New, "*") {
		return "", fmt.Errorf("supply the exact old area and visible text for one impact")
	}
	line := item.lines[0].Raw
	_, v, _ := strings.Cut(line, ":")
	start := item.start + len(line) - len(v)
	tail := v
	if item.Area != "" {
		var ok bool
		tail, ok = strings.CutPrefix(strings.TrimLeft(v, " \t"), "**"+item.Area+"** —")
		if !ok {
			return "", fmt.Errorf("unrecognized area boundary")
		}
	}
	prefix := ""
	if op.New != "" {
		prefix = " **" + op.New + "** —"
		if !strings.HasPrefix(tail, " ") {
			prefix += " "
		}
	}
	return idx.replace(start, start+len(v)-len(tail), prefix), nil
}

// Reorder only the declaration blocks, preserving every gap. Reject a move
// across unrelated prose, a heading or an owner-protected declaration.
func (idx *draftIndex) moveImpact(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	other, key := op.Before, "before"
	if op.After != "" {
		other, key = op.After, "after"
	}
	peer := idx.byID[other]
	if item.Kind != impactKind || peer == nil || peer == item || peer.Kind != item.Kind {
		return "", fmt.Errorf("choose a different live impact as the anchor")
	}
	c.Selector = map[string]string{key: other}
	i, j := slices.Index(idx.ordered, item), slices.Index(idx.ordered, peer)
	if key == "after" && j < i {
		j++
	} else if key == "before" && j > i {
		j--
	}
	if i == j {
		return "", fmt.Errorf("the requested order already holds")
	}
	return idx.reorder(item, i, j)
}

func (idx *draftIndex) reorder(item *draftItem, i, j int) (string, error) {
	span := idx.ordered[min(i, j) : max(i, j)+1]
	blocks := make([]string, len(span))
	for k, entry := range span {
		if entry.Kind != impactKind || !entry.editable() {
			return "", fmt.Errorf("move only complete, unprotected impacts")
		}
		blocks[k] = entry.Block
	}
	if i < j {
		copy(blocks, blocks[1:])
		blocks[len(blocks)-1] = item.Block
	} else {
		copy(blocks[1:], blocks)
		blocks[0] = item.Block
	}
	var out strings.Builder
	cursor := span[0].start
	for k, entry := range span {
		space := idx.doc.source[cursor:entry.start]
		if len(bytes.TrimSpace(space)) != 0 {
			return "", fmt.Errorf("an unrelated passage separates these declarations")
		}
		out.Write(space)
		out.WriteString(blocks[k])
		cursor = entry.end
	}
	return idx.replace(span[0].start, cursor, out.String()), nil
}

// Reordering blocks can change which definition resolves a reference.
// Match each link by its byte offset within its own declaration, including
// the declarations displaced by a larger or smaller neighbor.
func (idx *draftIndex) preservesMovedLinks(next *draftIndex) bool {
	return markdown.PreservesLinks(idx.doc.source, next.doc.source, func(pos int) int {
		i, _ := slices.BinarySearchFunc(idx.ordered, pos, func(item *draftItem, at int) int { return item.end - at })
		if i == len(idx.ordered) || pos < idx.ordered[i].start {
			return pos
		}
		item := idx.ordered[i]
		return next.byID[item.ID].start + (pos - item.start)
	})
}

func (idx *draftIndex) edgeChange(item *draftItem, op RequirementOperation, c *RequirementChange) (string, error) {
	var rel string
	switch item.Kind {
	case functional, nonfunctional:
		rel = "Supports"
	case acceptance:
		rel = "Covers"
	case impactKind:
		rel = impactSource
	default:
		return "", fmt.Errorf("only rules, criteria or impacts support this relation")
	}
	var targets []string
	for _, l := range item.Links {
		if l.Relation == rel {
			targets = append(targets, l.ID)
		}
	}
	next, err := idx.changedTargets(targets, rel, op, c)
	if err != nil {
		return "", err
	}
	prefix := "- " + item.ID
	_, _, found := strings.Cut(item.lines[0].Raw, ":")
	if !found || !strings.HasPrefix(item.lines[0].Raw, prefix) {
		return "", fmt.Errorf("missing declaration prefix")
	}
	return idx.replace(item.start+len(prefix), item.start+strings.IndexByte(item.lines[0].Raw, ':'), targetList(next)), nil
}

func targetList(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return " (" + strings.Join(ids, ", ") + ")"
}

func (idx *draftIndex) changedTargets(ids []string, rel string, op RequirementOperation, c *RequirementChange) ([]string, error) {
	if err := idx.checkTarget(op.Target); err != nil {
		return nil, err
	}
	at := slices.Index(ids, op.Target)
	remove := op.Op == unlinkItem || op.Op == responseUnlink
	if (at >= 0) != remove {
		return nil, fmt.Errorf("the requested link is already in that state")
	}
	c.Effects = []ChoiceLink{{Relation: rel, ID: op.Target}}
	if remove {
		return slices.Delete(slices.Clone(ids), at, at+1), nil
	}
	return append(slices.Clone(ids), op.Target), nil
}

func (idx *draftIndex) checkTarget(id string) error {
	target := idx.byID[id]
	if target == nil || !target.Complete {
		return fmt.Errorf("target %s is missing or incomplete", id)
	}
	if len(target.ProtectedBy) > 0 {
		return fmt.Errorf("target %s is protected by %s", id, strings.Join(target.ProtectedBy, ", "))
	}
	return nil
}
