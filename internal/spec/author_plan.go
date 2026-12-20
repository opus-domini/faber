package spec

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

func (d *Document) addDraftItem(kind string, op DraftEdit) (ChoiceChange, error) {
	var change ChoiceChange
	at, prefix, phase, err := d.draftGroup(kind, op)
	if err != nil {
		return change, err
	}
	id, err := d.draftID(prefix)
	if err != nil {
		return change, err
	}
	text, err := op.draftText(op.Kind)
	if err != nil {
		return change, err
	}
	links, err := op.declarationLinks()
	if err != nil {
		return change, err
	}
	body := "- " + id + links + ": " + text
	if op.Kind == "M" {
		body = "### " + id + ": " + text
		for _, heading := range milestoneHeadings(bytes.Contains(d.source, []byte("> Registro · pt-BR ·"))) {
			body += "\n\n#### " + id + " " + heading
		}
	}
	if phase {
		body = "### " + op.Parent + "\n\n" + body
	}
	change = ChoiceChange{ID: id, Target: op.Kind, Source: insertDraftBlock(d.source, at, body)}
	if op.Parent != "" {
		change.Selector = map[string]string{"parent": op.Parent}
	}
	return change, nil
}

// draftGroup returns the end of the exact owning group, the allocation
// prefix and whether to open the explicitly named new final phase.
func (d *Document) draftGroup(kind string, op DraftEdit) (int, string, bool, error) {
	switch {
	case kind == Research && op.Kind == draftREF && op.Parent == "":
		headings, end, err := d.choiceHeadings(2)
		if len(headings) > 0 {
			end = headings[0].Offset
		}
		return end, "REF-", false, err
	case kind != Plan:
		return 0, "", false, fmt.Errorf("expected a research source")
	case op.Kind == "M" && op.Parent == "":
		_, end, err := d.choiceHeadings(5)
		return end, "M", false, err
	case op.Kind == "FINAL" && validPhase.MatchString(op.Parent):
		at, present, err := d.groupEnd(6, []string{"### " + op.Parent})
		return at, "FINAL", !present, err
	}
	i := slices.Index(milestoneKinds, op.Kind)
	if i < 0 || planFamily(op.Parent) != "M" || !slices.ContainsFunc(d.Milestones, func(m Passage) bool { return m.ID == op.Parent }) {
		return 0, "", false, fmt.Errorf("select a live milestone and child group or a named final phase")
	}
	prefix := "#### " + op.Parent + " "
	at, present, err := d.groupEnd(5, []string{prefix + milestoneHeadings(false)[i], prefix + milestoneHeadings(true)[i]})
	if err != nil || !present {
		return 0, "", false, fmt.Errorf("missing or ambiguous %s group in %s", op.Kind, op.Parent)
	}
	return at, op.Parent + "." + op.Kind, false, nil
}

func (d *Document) groupEnd(section int, titles []string) (int, bool, error) {
	// Stop at any heading, even a subheading for unstructured notes.
	found, active := false, false
	end := len(d.source)
	for _, line := range markdown.Parse(d.source) {
		if line.Level == 0 {
			continue
		}
		if active {
			end, active = line.Offset, false
		}
		if line.Level == 2 {
			section--
			if section < 0 {
				if !found {
					end = line.Offset
				}
				break
			}
		}
		if section == 0 && slices.Contains(titles, line.Raw) {
			if found {
				return 0, false, fmt.Errorf("ambiguous group %s", line.Raw)
			}
			found, active = true, true
		}
	}
	if section > 0 {
		return 0, false, fmt.Errorf("missing numbered plan section")
	}
	return end, found, nil
}

func (op DraftEdit) declarationLinks() (string, error) {
	if len(op.Impacts) > 0 && op.Kind != draftTASK || len(op.Criteria) > 0 && op.Kind != draftVAL || op.Kind == draftVAL && len(op.Criteria) == 0 {
		return "", fmt.Errorf("only TASK addresses impacts and VAL requires criteria")
	}
	ids := slices.Concat(op.Impacts, op.Criteria)
	if len(ids) == 0 {
		return "", nil
	}
	for _, id := range ids {
		if !validItemTarget(op.Kind, id) {
			return "", fmt.Errorf("invalid %s target %q", op.Kind, id)
		}
	}
	return " (" + strings.Join(ids, ", ") + ")", nil
}

func validItemTarget(family, id string) bool {
	return retiredIDs[Requirements].MatchString(id) &&
		(family == draftTASK && strings.HasPrefix(id, "IMP-") || family == draftVAL && strings.HasPrefix(id, "AC-"))
}

func (d *Document) changeDraftItem(kind string, op DraftEdit, f *DraftField) (ChoiceChange, error) {
	var change ChoiceChange
	if f == nil || f.Retired || f.Kind == sectionField || f.Kind == decisionKind {
		return change, fmt.Errorf("select a live %s declaration, preserving decision history", kind)
	}
	change.ID, change.Target = f.ID, f.ID
	if op.Op == draftLink || op.Op == draftUnlink {
		source, err := d.editItemLink(op, f)
		change.Source = source
		return change, err
	}
	if op.Old != f.Text {
		return change, fmt.Errorf("stale text for %s", f.ID)
	}
	if op.Op == draftRemove {
		source, err := d.removeDraftItem(f)
		change.Source = source
		return change, err
	}
	if (op.Op == "complete") != markdown.Empty(f.Text) {
		return change, fmt.Errorf("use complete for placeholders and replace for authored values")
	}
	text, err := op.draftText(f.Kind)
	if err != nil {
		return change, err
	}
	first, _, _ := strings.Cut(f.Block, "\n")
	first = strings.TrimSuffix(first, "\r")
	if !strings.HasSuffix(first, op.Old) {
		return change, fmt.Errorf("could not select %s text on its declaration line", f.ID)
	}
	end := f.start + len(first)
	change.Source = string(d.source[:end-len(op.Old)]) + text + string(d.source[end:])
	return change, nil
}

func (d *Document) editItemLink(op DraftEdit, f *DraftField) (string, error) {
	if !validItemTarget(f.Kind, op.Target) {
		return "", fmt.Errorf("link TASK to an impact or VAL to a criterion")
	}
	if hasDraftTarget(f.Links, op.Target) != (op.Op == draftUnlink) {
		return "", fmt.Errorf("expected a different link state for %s and %s", f.ID, op.Target)
	}
	var ids []string
	for _, link := range f.Links {
		if link.Relation != citesReference && link.ID != op.Target {
			ids = append(ids, link.ID)
		}
	}
	if op.Op == draftLink {
		ids = append(ids, op.Target)
	}
	if f.Kind == draftVAL && len(ids) == 0 {
		return "", fmt.Errorf("keep at least one criterion on %s", f.ID)
	}
	value := ""
	if len(ids) > 0 {
		value = " (" + strings.Join(ids, ", ") + ")"
	}
	colon := strings.IndexByte(f.Block, ':')
	if colon < len("- "+f.ID) {
		return "", fmt.Errorf("missing declaration for %s", f.ID)
	}
	return string(d.source[:f.start+len("- "+f.ID)]) + value + string(d.source[f.start+colon:]), nil
}

func (d *Document) removeDraftItem(f *DraftField) (string, error) {
	if f.Incoming == nil {
		return "", fmt.Errorf("unknown dependencies for %s", f.ID)
	}
	if len(f.Incoming) != 0 {
		var blockers []string
		for _, edge := range f.Incoming {
			blockers = append(blockers, fmt.Sprintf("%s %s L%d", edge.Relation, edge.ID, edge.Line))
		}
		return "", fmt.Errorf("cannot remove %s: %s", f.ID, strings.Join(blockers, ", "))
	}
	if f.Line != f.EndLine {
		return "", fmt.Errorf("%s has additional content outside the selected text", f.ID)
	}
	end := f.end
	if f.Kind == "M" {
		var err error
		end, err = d.emptyMilestoneEnd(f)
		if err != nil {
			return "", err
		}
	}
	for _, line := range markdown.Parse(d.source[:f.start]) {
		if line.Level == 2 {
			without, err := d.withoutDeclaration(f.start, end, f.Line, f.EndLine)
			if err != nil {
				return "", err
			}
			return insertDraftBlock(without, line.Offset, "- Retired: "+f.ID), nil
		}
	}
	return "", fmt.Errorf("missing preamble for retirement")
}

func (d *Document) emptyMilestoneEnd(f *DraftField) (int, error) {
	end := len(d.source)
	for _, line := range markdown.Parse(d.source) {
		if line.Offset > f.start && line.Level != 0 && line.Level <= 3 {
			end = line.Offset
			break
		}
	}
	for line := range strings.SplitSeq(string(d.source[f.end:end]), "\n") {
		value := strings.TrimSuffix(line, "\r")
		if value == "" {
			continue
		}
		heading, found := strings.CutPrefix(value, "#### "+f.ID+" ")
		en, pt := milestoneHeadings(false), milestoneHeadings(true)
		if !found || !slices.Contains(en[:], heading) && !slices.Contains(pt[:], heading) {
			return 0, fmt.Errorf("preserve the remaining content of %s", f.ID)
		}
	}
	return len(bytes.TrimRight(d.source[:end], "\r\n")), nil
}
