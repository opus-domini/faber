package portal

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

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
	report.CheckSections(lines, 4)
	var heading bool
	for _, l := range lines {
		if l.Level == 1 {
			if heading {
				report.Problem(l.Number, "heading", "Use one ADR heading")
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

func (d Decision) checkFields(lines []markdown.Line, report *markdown.Report) {
	var status, date bool
	for _, l := range lines {
		if !l.List {
			continue
		}
		fields := decisionField.FindStringSubmatch(l.Raw)
		if fields == nil {
			continue
		}
		value := strings.TrimSpace(fields[2])
		if fields[1] == "Status" {
			if status || value != d.Status || markdown.EmptyInline(value) {
				report.Problem(l.Number, "status", "Declare the catalog status exactly once")
			}
			status = true
		} else {
			if _, err := time.Parse(time.DateOnly, value); err != nil || date || value != d.Date {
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
