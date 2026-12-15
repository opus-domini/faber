package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

// The guide to the portal lists every public diagram variable the shipped theme declares, and
// no other, so a team reads the whole palette it may set and nothing the theme lacks.
func TestDocsNameEveryDiagramVariable(t *testing.T) {
	files, err := templates.PortalFiles()
	if err != nil {
		t.Fatal(err)
	}
	var theme string
	for _, file := range files {
		if file.Path == "docs/assets/faber/theme.css" {
			theme = string(file.Content)
		}
	}
	var declared []string
	for _, match := range regexp.MustCompile(`(?m)^\s*(--diagram-[a-z-]+):`).FindAllStringSubmatch(theme, -1) {
		declared = append(declared, match[1])
	}
	if len(declared) == 0 {
		t.Fatal("the shipped theme.css declares no --diagram-* variable")
	}

	guide, err := os.ReadFile(filepath.Join("..", "..", "docs", "project", "documentation.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(guide), "\n### Color the diagrams\n")
	if !found {
		t.Fatal("docs/project/documentation.md has no section \"Color the diagrams\"")
	}
	if end := strings.Index(section, "\n#"); end >= 0 {
		section = section[:end]
	}
	var listed []string
	for _, match := range regexp.MustCompile("(?m)^\\| `(--[a-z_-]+)` \\|").FindAllStringSubmatch(section, -1) {
		listed = append(listed, match[1])
	}

	for _, name := range declared {
		if !slices.Contains(listed, name) {
			t.Errorf("theme.css declares %s, which \"Color the diagrams\" does not list", name)
		}
	}
	for _, name := range listed {
		if !slices.Contains(declared, name) {
			t.Errorf("\"Color the diagrams\" lists %s, which theme.css does not declare", name)
		}
	}
}
