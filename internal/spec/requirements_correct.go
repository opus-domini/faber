package spec

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
)

const (
	noMatch          = "no_match"
	ambiguousPassage = "ambiguous_passage"
)

func (b *draftBatch) correction(i int) (RequirementChange, error) {
	op := b.ops[i]
	item := b.index.byID[op.ID]
	if item == nil {
		return RequirementChange{}, op.failure(i, unknownID, "id", "Use the index to find an existing item.")
	}
	if !item.editable() {
		return RequirementChange{}, op.blocked(i, "id", item)
	}
	c := RequirementChange{Index: i, Op: op.Op, ID: op.ID, Kind: item.Kind, Old: op.Old, New: op.New}
	var err *RequirementError
	if op.Op == replaceCell {
		if b.cells == nil {
			b.cells = markdown.CellText(b.index.doc.source)
		}
		c.Offset, c.Cell, err = op.cell(i, item, b.cells)
	} else {
		if b.plain == nil {
			b.plain = markdown.PlainText(b.index.doc.source)
		}
		c.Offset, c.ProseColumn, err = op.prose(i, item, b.plain)
	}
	if err != nil {
		if err.Line == 0 {
			err.Line = item.Line
		}
		return RequirementChange{}, err
	}
	at := c.Offset - item.start
	if at < 0 || at >= len(item.Block) || !strings.HasPrefix(item.Block[at:], op.Old) {
		return RequirementChange{}, op.failure(i, lockedDraft, "old", "Inspect the original source range.")
	}
	c.expected = item.Block[:at] + op.New + item.Block[at+len(op.Old):]
	for _, l := range item.Links {
		if l.Relation != citesReference {
			c.targets = append(c.targets, l.ID)
		}
	}
	return c, nil
}

// Work from the clauses already recognized by the record grammar, not
// every paragraph below the declaration. A second paragraph is editorial.
func (item *draftItem) proseLines() map[int]int {
	offsets := map[int]int{item.Line: strings.IndexByte(item.lines[0].Raw, ':') + 1}
	if item.Area != "" {
		if _, after, ok := strings.Cut(item.lines[0].Raw, "** — "); ok {
			offsets[item.Line] = len(item.lines[0].Raw) - len(after)
		}
	}
	if c := item.criterion; c != nil {
		for _, a := range c.Constraints {
			offsets[a.Line] = len("  - Constraint:")
		}
		for _, a := range c.Notes {
			if strings.HasPrefix(a.Text, "Note:") {
				offsets[a.Line] = len("  - Note:")
			}
		}
		for _, s := range c.Scenarios {
			for _, step := range s.Steps {
				offsets[step.Line] = len("  - ") + len(step.Keyword) + 1
			}
		}
	} else {
		for _, l := range item.lines[1:] {
			if !l.Continued {
				break
			}
			offsets[l.Number] = 0
		}
	}
	return offsets
}

// Compare how much unmodified text on either side remains in the same
// literal run. Replacing a letter can turn adjacent underscores into emphasis.
func literalContext(spans []markdown.Span, at, size int) ([2]int, bool) {
	i, _ := slices.BinarySearchFunc(spans, at, func(s markdown.Span, pos int) int { return s.End - 1 - pos })
	if i == len(spans) || spans[i].Start > at || at+size > spans[i].End {
		return [2]int{}, false
	}
	return [2]int{at - spans[i].Start, spans[i].End - at - size}, true
}

var protectedProse = regexp.MustCompile(parameter.String() + `|\b(?:` + localID + `|(?:IMP|Q|DEC|AMD|REF|REV|EV|EVAL)-[0-9]{2,}|M[0-9]{2,}(?:\.(?:TASK|VAL|CLOSE)[0-9]{2,})?|FINAL[0-9]{2,})\b`)

func plainPassage(protected [][]int, at, size int) bool {
	i, _ := slices.BinarySearchFunc(protected, at, func(m []int, pos int) int { return m[1] - 1 - pos })
	return i == len(protected) || at+size <= protected[i][0]
}

// Go's regexp word boundaries cover ASCII only. Treat an adjoining
// letter, number or combining mark from any script as part of the word.
func wordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r)
}

// A change to punctuation can join or split an adjacent identifier
// without touching any of its bytes. Check both sides of the splice.
func sameProtection(line []byte, at int, old, next string) bool {
	before := string(line[:at]) + old + string(line[at+len(next):])
	firstOld, _ := utf8.DecodeRuneInString(old)
	firstNew, _ := utf8.DecodeRuneInString(next)
	lastOld, _ := utf8.DecodeLastRuneInString(old)
	lastNew, _ := utf8.DecodeLastRuneInString(next)
	original := protectedProse.FindAllStringIndex(before, -1)
	result := protectedProse.FindAllIndex(line, -1)
	if len(original) != len(result) || !plainPassage(result, at, len(next)) {
		return false
	}
	for i, token := range original {
		if before[token[0]] != '<' && (token[1] == at && wordRune(firstOld) != wordRune(firstNew) ||
			token[0] == at+len(old) && wordRune(lastOld) != wordRune(lastNew)) {
			return false
		}
		shift := 0
		if token[0] >= at {
			shift = len(next) - len(old)
		}
		if token[0]+shift != result[i][0] || token[1]+shift != result[i][1] {
			return false
		}
	}
	return true
}

func proseStart(raw string, start int) int {
	return len(raw) - len(strings.TrimLeftFunc(raw[start:], unicode.IsSpace))
}

func (op RequirementOperation) prose(i int, item *draftItem, spans []markdown.Span) (int, int, *RequirementError) {
	found := -1
	var column, prior int
	starts := item.proseLines()
	for _, l := range item.lines {
		start, ok := starts[l.Number]
		if !ok {
			continue
		}
		// The identifier, links and impact area can all change in the
		// same batch. Only count the text after that structural prefix.
		first := proseStart(l.Raw, start)
		protected := protectedProse.FindAllStringIndex(l.Raw, -1)
		for start < len(l.Raw) {
			n := strings.Index(l.Raw[start:], op.Old)
			if n < 0 {
				break
			}
			at := start + n
			start = at + 1 // Count overlapping literals, such as ana in banana.
			if _, ok := literalContext(spans, l.Offset+at, len(op.Old)); !ok || !plainPassage(protected, at, len(op.Old)) {
				continue
			}
			if found >= 0 {
				return 0, 0, op.failure(i, ambiguousPassage, "old", "Name a longer unique passage.")
			}
			found = l.Offset + at
			column = prior + at - first + 1
		}
		if item.Criterion == nil {
			prior += len(strings.TrimSpace(l.Raw[first:])) + 1
		}
	}
	if found < 0 {
		return 0, 0, op.failure(i, noMatch, "old", "Select one exact occurrence in editable prose.")
	}
	return found, column, nil
}

func (op RequirementOperation) cell(i int, item *draftItem, spans []markdown.Span) (int, *ExampleEdit, *RequirementError) {
	var table *Examples
	for _, s := range item.criterion.Scenarios {
		if s.Examples == nil || s.Title != op.Outline {
			continue
		}
		if table != nil {
			return 0, nil, op.failure(i, ambiguousPassage, "outline", "More than one outline has that title.")
		}
		table = s.Examples
	}
	if table == nil {
		return 0, nil, op.failure(i, noMatch, "outline", "Read the exact outline title.")
	}
	col := slices.Index(table.Columns, op.Column)
	if col < 0 {
		return 0, nil, op.failure(i, noMatch, "column", "Read the available example columns.")
	}
	row, err := op.row(i, table, col)
	if err != nil {
		return 0, nil, err
	}
	loc := table.HeaderLine + 2 + row
	selectors := &ExampleEdit{Outline: op.Outline, Column: op.Column, Columns: table.Columns, Row: table.Rows[row]}
	if op.Where != nil {
		selectors.Where = map[string]string{op.Where.Column: op.Where.Value}
	}
	for _, l := range item.lines {
		if l.Number == loc {
			// readExamples has already checked the row, delimiters and width.
			offset := func(column int) int {
				raw := l.Raw[3:]
				for range column {
					_, raw, _ = strings.Cut(raw, "|")
				}
				return l.Offset + len(l.Raw) - len(strings.TrimLeftFunc(raw, unicode.IsSpace))
			}
			if key := op.Where; key != nil {
				if _, ok := literalContext(spans, offset(slices.Index(table.Columns, key.Column)), len(key.Value)); !ok {
					return 0, nil, op.failure(i, invalidInput, "where", "Choose a plain key cell.")
				}
			}
			at := offset(col)
			if _, ok := literalContext(spans, at, len(op.Old)); !ok {
				return 0, nil, op.failure(i, invalidInput, "old", "Choose a plain value cell.")
			}
			return at, selectors, nil
		}
	}
	return 0, nil, op.failure(i, lockedDraft, "column", "The original row is unavailable.")
}

func (op RequirementOperation) row(i int, table *Examples, col int) (int, *RequirementError) {
	lookup, value, field := col, op.Old, "old"
	if w := op.Where; w != nil {
		lookup, value, field = slices.Index(table.Columns, w.Column), w.Value, "where"
		if lookup < 0 {
			return 0, op.failure(i, noMatch, field, "The key column is absent.")
		}
	}
	found := -1
	for n, row := range table.Rows {
		if row[lookup] != value {
			continue
		}
		if found >= 0 {
			return 0, op.failure(i, ambiguousPassage, field, "The selector matches multiple rows.")
		}
		found = n
	}
	if found < 0 {
		return 0, op.failure(i, noMatch, field, "No complete value matches the selector.")
	}
	if table.Rows[found][col] != op.Old {
		problem := op.failure(i, "old_mismatch", "old", "The selected row holds a different value.")
		problem.Line = table.HeaderLine + 2 + found
		return 0, problem
	}
	return found, nil
}
