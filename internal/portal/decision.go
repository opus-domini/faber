package portal

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/pkg/faber"
)

func (d Decision) slug() string {
	return strings.TrimSuffix(strings.TrimPrefix(path.Base(d.Path), d.ID+"-"), ".md")
}

// ReadDecision selects a catalog entry, never a user-supplied file path.
func ReadDecision(root *os.Root, query string) (Decision, []byte, error) {
	if !adrSlug.MatchString(query) {
		return Decision{}, nil, fmt.Errorf("%w: expected a four-digit ADR ID or a slug", faber.ErrUsage)
	}
	entries, err := Decisions(root)
	if err != nil {
		return Decision{}, nil, err
	}
	var selected Decision
	byID := adrNumber.MatchString(query)
	for _, entry := range entries {
		if query != entry.ID && (byID || query != entry.slug()) {
			continue
		}
		if selected.ID != "" {
			return Decision{}, nil, fmt.Errorf("ambiguous ADR %q, use its four-digit ID", query)
		}
		selected = entry
	}
	if selected.ID == "" {
		return Decision{}, nil, fmt.Errorf("no decision for %q. Use `faber adr list` to see the catalog", query)
	}
	data, err := safefs.ReadRegularNoSymlink(root, selected.Path)
	return selected, data, err
}

var decisionField = regexp.MustCompile(`^\s*(?:[-+*]|\d+[.)])\s+\*\*(Status|Date|Data):\*\*\s*(.*)$`)

// Check compares the decision to its catalog entry and checks the numbered
// sections. A proposed decision can have a complete document.
func (d Decision) Check(data []byte) markdown.Report {
	report := markdown.Report{Path: d.Path, State: markdown.Recognized, Digest: manifest.HashContent(data)}
	lines := markdown.Parse(data)
	report.CheckSections(lines, make([]string, len(decisionSections)))
	var heading bool
	section := 0
	for _, l := range lines {
		if l.Level == 2 && section < len(decisionSections) {
			checkDecisionSection(l, section, &report)
			section++
		}
		if l.Level == 1 {
			if heading || section != 0 {
				report.Problem(l.Number, "heading", "Use one ADR heading before the numbered sections")
			}
			heading = true
			if l.Raw != "# ADR "+d.ID+" — "+d.Title || markdown.Empty(strings.TrimPrefix(l.WithLabels, "ADR "+d.ID+" —")) {
				report.Problem(l.Number, "title", "Match the ID and title in the decision catalog")
			}
		}
	}
	if !heading {
		report.Problem(1, "heading", "Use one ADR heading")
	}
	d.checkFields(lines, &report)
	report.Sort()
	return report
}

// Teams can translate the headings. A shipped label for another field,
// however, contradicts the section addressed by its number.
func checkDecisionSection(line markdown.Line, section int, report *markdown.Report) {
	_, title, _ := strings.Cut(line.WithLabels, ".")
	if markdown.Empty(title) {
		report.Problem(line.Number, "section", "Give each numbered ADR section a visible heading")
		return
	}
	title = strings.TrimFunc(title, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) })
	title = strings.Join(strings.Fields(title), " ")
	for i, known := range decisionSections {
		if i != section && (strings.EqualFold(title, known.english) || strings.EqualFold(title, known.portuguese)) {
			report.Problem(line.Number, "section", fmt.Sprintf("Use section %d for %s", i+1, known.field))
		}
	}
}

func (d Decision) checkFields(lines []markdown.Line, report *markdown.Report) {
	var status, date, header bool
	for i, l := range lines {
		if l.Level > 0 {
			header = l.Level == 1
		}
		if !l.List {
			continue
		}
		fields := decisionField.FindStringSubmatch(l.Raw)
		if fields == nil {
			continue
		}
		if !header {
			report.Problem(l.Number, "metadata", "Keep status and date between the ADR heading and its sections")
		}
		if i+1 < len(lines) && lines[i+1].Continued {
			report.Problem(l.Number, "metadata", "Keep each ADR status or date on one line")
		}
		matches := d.matchesMetadata(fields[1], strings.TrimSpace(fields[2]), l.WithLabels)
		if fields[1] == "Status" {
			if status || !matches {
				report.Problem(l.Number, "status", "Declare the catalog status exactly once")
			}
			status = true
		} else {
			if date || !matches {
				report.Problem(l.Number, "date", "Declare the catalog date once in YYYY-MM-DD format")
			}
			date = true
		}
	}
	if !status {
		report.Problem(1, "status", "Include the catalog status")
	}
	if !date {
		report.Problem(1, "date", "Include the catalog date in YYYY-MM-DD format")
	}
}

func (d Decision) matchesMetadata(field, value, rendered string) bool {
	_, visible, _ := strings.Cut(rendered, ":")
	if markdown.Empty(visible) {
		return false
	}
	if field == "Status" {
		return value == d.Status
	}
	_, err := time.Parse(time.DateOnly, value)
	return err == nil && value == d.Date
}
