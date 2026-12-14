package templates_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

// A team changes the accent color of its site with one variable. A tint written as a
// literal color would stay behind in the shipped one, so the theme mixes every tint from
// --accent. The status colors of the decision catalog are colors of their own.
func TestThemeMixesItsTintsFromTheAccent(t *testing.T) {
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
	accent := regexp.MustCompile(`(?m)^\s*--accent:\s*#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2});$`).FindStringSubmatch(theme)
	if accent == nil {
		t.Fatal("the theme declares no --accent as a six-digit color")
	}
	var channels []string
	for _, hex := range accent[1:] {
		value, err := strconv.ParseUint(hex, 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		channels = append(channels, strconv.FormatUint(value, 10))
	}
	literal := fmt.Sprintf("rgba(%s,", strings.Join(channels, ", "))
	for number, line := range strings.Split(theme, "\n") {
		if strings.Contains(line, literal) && !strings.HasPrefix(strings.TrimSpace(line), "--status-") {
			t.Errorf("theme.css:%d writes a tint of the accent as a literal color: %s", number+1, strings.TrimSpace(line))
		}
	}
	for _, name := range []string{"--accent-soft", "--accent-ring"} {
		if !strings.Contains(theme, name+": color-mix(in srgb, var(--accent) ") {
			t.Errorf("%s does not follow --accent", name)
		}
	}
}
