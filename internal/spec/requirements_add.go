package spec

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

var families = []string{"G", nonGoal, functional, nonfunctional, acceptance, impactKind, riskKind}

func (idx *draftIndex) numbers() (map[string]uint64, error) {
	high := map[string]uint64{}
	seen := map[string]bool{}
	register := func(id string, line int) error {
		kind, suffix, _ := strings.Cut(id, "-")
		n, err := strconv.ParseUint(suffix, 10, 64)
		key := numericID(id)
		if err != nil || seen[key] {
			return &RequirementError{Reason: lockedDraft, ID: id, Line: line, Detail: "Check repeated numeric suffixes or an ID outside the uint64 range."}
		}
		seen[key] = true
		high[kind] = max(high[kind], n)
		return nil
	}
	for _, retired := range idx.doc.Retired {
		if itemID.MatchString(retired.ID) {
			if err := register(retired.ID, retired.Line); err != nil {
				return nil, err
			}
		}
	}
	for _, item := range idx.ordered {
		if err := register(item.ID, item.Line); err != nil {
			return nil, err
		}
	}
	return high, nil
}

func (b *draftBatch) allocate(high map[string]uint64) error {
	edited := map[string]bool{}
	for i, op := range b.ops {
		if err := op.Validate(i); err != nil {
			return err
		}
		if op.Op != addOperation {
			if edited[op.ID] {
				return op.failure(i, duplicateTarget, "id", "Supply just one correction per existing item.")
			}
			edited[op.ID] = true
			continue
		}
		if op.ID != "" {
			return op.failure(i, invalidInput, "id", "Faber assigns the new ID.")
		}
		if high[op.Kind] == math.MaxUint64 {
			return op.failure(i, lockedDraft, "kind", "No larger ID is available.")
		}
		high[op.Kind]++
		id := fmt.Sprintf("%s-%02d", op.Kind, high[op.Kind])
		b.ops[i].ID = id
		if op.As != "" {
			if b.aliases[op.As] != "" {
				return op.failure(i, duplicateTarget, "as", "Choose a distinct alias.")
			}
			b.aliases[op.As] = id
		}
	}
	return nil
}

func (b *draftBatch) resolveLinks(i int) ([]string, error) {
	op := b.ops[i]
	field, refs := goalsField, op.Goals
	switch op.Kind {
	case acceptance:
		field, refs = "covers", op.Covers
	case impactKind:
		field, refs = "sources", op.Sources
	}
	targets := make([]string, 0, len(refs))
	seen := map[string]bool{}
	for _, ref := range refs {
		id := ref
		var item *draftItem
		if name, alias := strings.CutPrefix(ref, "@"); alias {
			id = b.aliases[name]
			if id == "" {
				return nil, op.failure(i, "unknown_alias", field, "Declare the alias in the same request.")
			}
		} else {
			item = b.index.byID[id]
			if item == nil {
				return nil, op.failure(i, unknownID, field, "Link an existing ID or use @alias for new items.")
			}
		}
		kind, _, _ := strings.Cut(id, "-")
		if field != goalsField && kind != functional && kind != nonfunctional || field == goalsField && kind != "G" {
			return nil, op.failure(i, wrongFamily, field, "Use G for goals and FR or NFR for coverage and impact sources.")
		}
		if item != nil && !item.editable() {
			return nil, op.blocked(i, field, item)
		}
		if seen[id] {
			return nil, op.failure(i, duplicateTarget, field, "List each target only once.")
		}
		seen[id] = true
		targets = append(targets, id)
	}
	return targets, nil
}

func (op RequirementOperation) blocked(i int, field string, item *draftItem) *RequirementError {
	reason := "Inspect the numbered placeholder and complete it explicitly."
	if item.Complete {
		reason = "Review the governing choice " + strings.Join(item.ProtectedBy, ", ") + " with the owner."
	}
	e := op.failure(i, lockedDraft, field, reason)
	e.ID, e.Line = item.ID, item.Line
	return e
}

func sectionFor(kind string, compact bool) int {
	n := slices.Index(families, kind)
	if compact {
		if kind == impactKind || kind == riskKind {
			return 4
		}
		return n/2 + 1
	}
	return n + 3
}

// Anchor at an existing item's physical end. For a missing family stop
// before its compact sibling, editorial subheadings or the next section.
func (idx *draftIndex) anchor(i int, op RequirementOperation) (int, error) {
	facts := idx.doc.draft
	section := sectionFor(op.Kind, facts.compact)
	last := -1
	preceding := 0
	ahead := len(idx.doc.source)
	for _, item := range idx.ordered {
		if !slices.Contains(families, item.Kind) {
			continue
		}
		if item.Kind == op.Kind {
			if !item.Complete {
				return 0, op.blocked(i, "kind", item)
			}
			last = item.end
		} else if sectionFor(item.Kind, facts.compact) == section {
			if slices.Index(families, item.Kind) > slices.Index(families, op.Kind) {
				ahead = min(ahead, item.start)
			} else {
				preceding = item.end
			}
		}
	}
	if last >= 0 {
		return last, nil
	}
	return idx.sectionAnchor(i, op, section, ahead, preceding)
}

func (idx *draftIndex) sectionAnchor(i int, op RequirementOperation, section, ahead, preceding int) (int, error) {
	count := 0
	for _, l := range idx.doc.draft.lines {
		if l.Level == 2 {
			count++
		}
		if count > section || count == section && (l.Level > 2 || op.Kind == impactKind && startsImpactNeighbor(l)) {
			ahead = min(ahead, l.Offset)
			break
		}
	}
	if count < section || ahead < preceding {
		return 0, op.failure(i, lockedDraft, "kind", "Inspect the missing or ambiguous section boundary.")
	}
	return len(bytes.TrimRight(idx.doc.source[:ahead], "\r\n")), nil
}

// Reference definitions are global even when nested in a list. Goldmark
// can consume one without leaving a visible paragraph for the AC parser.
var definitionLine = regexp.MustCompile(`(?m)^[\t ]*\[.*\]:`)

func (op RequirementOperation) declaration(id string, links []string) string {
	text := "- " + id
	if len(links) > 0 {
		text += " (" + strings.Join(links, ", ") + ")"
	}
	if op.Kind == impactKind && op.Area != "" {
		return text + ": **" + op.Area + "** — " + op.Text
	}
	if op.Kind != acceptance {
		return text + ": " + op.Text
	}
	var buf strings.Builder
	buf.WriteString(text + ": " + op.Title)
	body := strings.Trim(op.Body, "\n")
	if strings.HasPrefix(body, "#### ") {
		buf.WriteString("\n")
	}
	for line := range strings.SplitSeq(body, "\n") {
		buf.WriteByte('\n')
		if line != "" {
			buf.WriteString("  " + line)
		}
	}
	return buf.String()
}

func (b *draftBatch) addition(i int) (RequirementChange, error) {
	op := b.ops[i]
	targets, err := b.resolveLinks(i)
	if err != nil {
		return RequirementChange{}, err
	}
	at, err := b.index.anchor(i, op)
	if err != nil {
		return RequirementChange{}, err
	}
	if definitionLine.MatchString(op.Body) || markdown.HasComment(op.Body) {
		return RequirementChange{}, op.failure(i, invalidInput, "body", "Use only steps, clauses, scenario headings and example tables.")
	}
	source := b.index.doc.source
	newline := "\n"
	if bytes.HasPrefix(source[at:], []byte("\r\n")) || at == len(source) && bytes.Contains(source, []byte("\r\n")) {
		newline = "\r\n"
	}
	block := strings.ReplaceAll(op.declaration(op.ID, targets), "\n", newline)
	sep := newline + newline
	if op.Kind != acceptance {
		for _, item := range b.index.ordered {
			if item.end == at && item.Kind == op.Kind {
				sep = newline
				break
			}
		}
	}
	return RequirementChange{Index: i, Op: op.Op, ID: op.ID, Kind: op.Kind, As: op.As, Offset: at, New: sep + block, expected: block, targets: targets}, nil
}
