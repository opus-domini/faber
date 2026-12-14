package templates_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

// A team changes a color of its site with one variable of the theme. A tint written as a
// literal color would stay behind in the shipped one, so the theme mixes every tint of
// the accent from --accent and every wash of a warning from --warn-accent. No rule may
// write either color in any spelling. The palette declares its colors in the rules named
// :root, and the colors of highlighted code are a palette of their own.
func TestThemeMixesEveryTintFromItsVariable(t *testing.T) {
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
	lines := strings.Split(theme, "\n")
	for _, name := range []string{"--accent", "--warn-accent"} {
		declared := regexp.MustCompile(`(?m)^\s*` + name + `:\s*#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2});$`).FindStringSubmatch(theme)
		if declared == nil {
			t.Fatalf("the theme declares no %s as a six-digit color", name)
		}
		var channels []string
		for _, hex := range declared[1:] {
			value, err := strconv.ParseUint(hex, 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			channels = append(channels, strconv.FormatUint(value, 10))
		}
		// The color as hex digits, with or without an alpha, or as the channels of rgb().
		literal := regexp.MustCompile(`(?i)#` + strings.Join(declared[1:], "") + `|rgba?\(\s*` + strings.Join(channels, `\s*[, ]\s*`) + `\b`)
		rule, pending := "", ""
		for number, line := range lines {
			text := strings.TrimSpace(line)
			switch {
			case strings.HasSuffix(text, "{"):
				rule, pending = pending+text, ""
			case strings.HasSuffix(text, ","):
				pending += text
			case text == "}":
				rule, pending = "", ""
			}
			palette := strings.HasPrefix(rule, ":root") && strings.HasPrefix(text, "--")
			if !literal.MatchString(text) || palette || strings.HasPrefix(rule, ".token.") {
				continue
			}
			t.Errorf("theme.css:%d writes the color of %s as a literal: %s", number+1, name, text)
		}
	}
	for _, name := range []string{"--accent-soft", "--accent-ring"} {
		if !strings.Contains(theme, name+": color-mix(in srgb, var(--accent) ") {
			t.Errorf("%s does not follow --accent", name)
		}
	}
}
