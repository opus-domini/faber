package spec

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

const (
	challengeField   = "challenge"
	challengeHeading = "### Adversarial Consensus Summary"
)

var draftSections = map[string][]string{
	Requirements: {"problem", "context", goalsField, "non-goals", "functional", "non-functional", "criteria", "impact-context", "risks", "choices"},
	Research:     {"answer", "recommendations", "sources", "evidence"},
	Plan:         {"summary", "decisions", strategyField, "", ""},
}

var compactFields = []string{"scope", "rules", "criteria", "impact-context"}

// RequirementFields lists each supported prose selector once. A focused
// index narrows the list to the sections present in a particular draft.
func RequirementFields() []string {
	fields := slices.Clone(draftSections[Requirements])
	for _, field := range compactFields {
		if !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	return append(fields, challengeField)
}

type sectionRange struct {
	start, end, line int
	hidden           bool
}

// HandoffSection locates an existing visible destination. The owning
// editor can still inspect and clear a hidden field by its exact value.
func (d *Document) HandoffSection(kind, field string) (string, int, error) {
	span, err := d.namedSection(kind, field)
	if err != nil {
		return "", 0, err
	}
	if span.hidden {
		return "", 0, fmt.Errorf("the %s field in %s is not visible. Inspect the source before handing off a summary", field, kind)
	}
	return string(d.source[span.start:span.end]), span.line, nil
}

func (d *Document) narrativeLines(kind string) []markdown.Line {
	if kind == Requirements && d.draft != nil {
		return d.draft.lines
	}
	return markdown.Parse(d.source)
}

func (d *Document) namedSection(kind, field string) (sectionRange, error) {
	if d == nil || !strings.HasSuffix(d.Path, "/"+kind+".md") {
		return sectionRange{}, fmt.Errorf("missing or mismatched record for %s", kind)
	}
	if !draftReadable(d) {
		return sectionRange{}, fmt.Errorf("cannot inspect %s (%s). Check the structure, UTF-8 text without NUL bytes and current digest", kind, d.State)
	}
	fields, err := d.narrativeRanges(kind, d.narrativeLines(kind))
	if err != nil {
		return sectionRange{}, err
	}
	span, ok := fields[field]
	if !ok {
		if len(fields) == 0 {
			return sectionRange{}, fmt.Errorf("no narrative fields available in %s", kind)
		}
		return sectionRange{}, fmt.Errorf("no such narrative field in %s. Available fields are %s", kind, strings.Join(slices.Sorted(maps.Keys(fields)), ", "))
	}
	return span, nil
}

func (d *Document) narrativeRanges(kind string, lines []markdown.Line) (map[string]sectionRange, error) {
	names := draftSections[kind]
	if kind == Requirements && d.draft != nil && d.draft.compact {
		names = compactFields
	}
	fields := map[string]sectionRange{}
	section := 0
	for i, l := range lines {
		field := ""
		switch l.Level {
		case 2:
			section++
			if section <= len(names) {
				field = names[section-1]
			}
		case 3:
			field = d.groupField(kind, section, l.Raw)
		}
		if field == "" {
			continue
		}
		if _, duplicate := fields[field]; duplicate {
			return nil, &RequirementError{Reason: ambiguousPassage, Field: field, Line: l.Number, Detail: "Multiple groups address the same field in " + kind + "."}
		}
		fields[field] = d.narrativeRange(kind, field, l, lines[i+1:])
	}
	return fields, nil
}

// narrativeRange selects the prose under a heading. In a plan the strategy
// begins after its branch.
func (d *Document) narrativeRange(kind, field string, heading markdown.Line, rest []markdown.Line) sectionRange {
	opener := heading
	if field == strategyField && len(rest) > 0 && d.Branch != nil && d.Branch.Line == rest[0].Number {
		opener, rest = rest[0], rest[1:]
	}
	start := opener.Offset + len(opener.Raw)
	body := d.source[start:d.narrativeEnd(kind, start, rest)]
	value := bytes.Trim(body, "\r\n")
	first := opener.Number + 1
	if len(value) != 0 {
		prefix := len(body) - len(bytes.TrimLeft(body, "\r\n"))
		start += prefix
		first = opener.Number + bytes.Count(body[:prefix], []byte("\n"))
	}
	hidden := markdown.Empty(heading.WithLabels) || len(value) > 0 && !visibleNarrative(rest, start, start+len(value))
	return sectionRange{start: start, end: start + len(value), line: first, hidden: hidden}
}

func (d *Document) challengeSection() int {
	if d.draft == nil || !d.draft.compact {
		return 9
	}
	return 4
}

// groupField names the prose under a subordinate heading, or nothing when the
// record has no field for it.
func (d *Document) groupField(kind string, section int, heading string) string {
	if kind == Plan && section == planStrategy && slices.Contains(riskHeadings, heading) {
		return risksField
	}
	if kind == Requirements && section == d.challengeSection() && (heading == challengeHeading || heading == "### Resumo do consenso adversarial") {
		return challengeField
	}
	return ""
}

// An opaque line locates content, not necessarily the opening fence.
// Stop at the last visible prose line before examples and hidden comments. No
// command edits a research, so its reader gets each section whole.
func (d *Document) narrativeEnd(kind string, at int, lines []markdown.Line) int {
	if kind == Research {
		if next := slices.IndexFunc(lines, func(l markdown.Line) bool { return l.Level == 2 }); next >= 0 {
			return lines[next].Offset
		}
		return len(d.source)
	}
	for _, l := range lines {
		if l.Offset < at || l.Opaque || l.Level > 0 || kind == Requirements && structuredNarrative(l) {
			break
		}
		if len(bytes.TrimSpace(d.source[at:l.Offset])) != 0 {
			break
		}
		at = l.Offset + len(l.Raw)
	}
	return at
}
