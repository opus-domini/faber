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
	Research:     {"question", "", "comparison", "recommendation"},
	Plan:         {"summary", "decisions", "docs", "strategy", "", ""},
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
}

// AuthorSection locates the editable narrative directly under a named
// heading. It excludes subordinate groups, decisions and adjacent sections.
func (d *Document) AuthorSection(kind, field string) (string, int, error) {
	if d == nil || !strings.HasSuffix(d.Path, "/"+kind+".md") {
		return "", 0, fmt.Errorf("missing or mismatched record for %s", kind)
	}
	if !draftReadable(d) {
		return "", 0, fmt.Errorf("cannot inspect %s (%s). Check the structure, UTF-8 text without NUL bytes and current digest", kind, d.State)
	}
	fields, err := d.narrativeRanges(kind, markdown.Parse(d.source))
	if err != nil {
		return "", 0, err
	}
	span, ok := fields[field]
	if !ok {
		if len(fields) == 0 {
			return "", 0, fmt.Errorf("no narrative fields available in %s", kind)
		}
		return "", 0, fmt.Errorf("no such narrative field in %s. Available fields are %s", kind, strings.Join(slices.Sorted(maps.Keys(fields)), ", "))
	}
	return string(d.source[span.start:span.end]), span.line, nil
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
		if l.Level == 2 {
			section++
			if section <= len(names) {
				field = names[section-1]
			}
		} else if d.isChallengeHeading(kind, section, l) {
			field = challengeField
		}
		if field == "" {
			continue
		}
		if _, duplicate := fields[field]; duplicate {
			return nil, &RequirementError{Reason: ambiguousPassage, Field: field, Line: l.Number, Detail: "Multiple groups address the same field in " + kind + "."}
		}
		start := l.Offset + len(l.Raw)
		end := d.narrativeEnd(kind, start, lines[i+1:])
		body := d.source[start:end]
		value := bytes.Trim(body, "\r\n")
		first := l.Number + 1
		if len(value) != 0 {
			prefix := len(body) - len(bytes.TrimLeft(body, "\r\n"))
			start += prefix
			first = l.Number + bytes.Count(body[:prefix], []byte("\n"))
		}
		fields[field] = sectionRange{start: start, end: start + len(value), line: first}
	}
	return fields, nil
}

func (d *Document) challengeSection(kind string) int {
	switch kind {
	case Requirements:
		if d.draft != nil && d.draft.compact {
			return 4
		}
		return 9
	case Research:
		return 4
	default:
		return 2 // Plan
	}
}

func (d *Document) isChallengeHeading(kind string, section int, line markdown.Line) bool {
	eligible := section == d.challengeSection(kind) || kind == Research && section == 3
	if line.Level != 3 || !eligible {
		return false
	}
	return line.Raw == challengeHeading || line.Raw == "### Resumo do consenso adversarial"
}

// An opaque line locates content, not necessarily the opening fence.
// Stop at the last visible prose line before examples and hidden comments.
func (d *Document) narrativeEnd(kind string, at int, lines []markdown.Line) int {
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
