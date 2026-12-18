package templates_test

import (
	"regexp"
	"slices"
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
	theme := portalFile(t, "docs/assets/faber/theme.css")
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

// A diagram takes every color from a variable of the theme, so a team that sets one in its
// own sheet changes every diagram. The script that draws them holds a table from each key
// of Mermaid to a variable and no color of its own. Each variable it names is declared in
// the theme's :root, each public --diagram-* variable there is read by a diagram, and each
// private mix is a color-mix() of its hue, so one value moves the hue and its wash.
func TestDiagramsTakeEveryColorFromTheTheme(t *testing.T) {
	script := portalFile(t, "docs/assets/faber/mermaid.js")
	theme := portalFile(t, "docs/assets/faber/theme.css")

	literal := regexp.MustCompile(`(?i)#[0-9a-f]{3,8}\b|\b(rgba?|hsla?)\(\s*[0-9.][^)]*\)`)
	for number, line := range strings.Split(script, "\n") {
		if found := literal.FindString(line); found != "" {
			t.Errorf("mermaid.js:%d writes a color as a literal (%s): %s", number+1, found, strings.TrimSpace(line))
		}
	}

	table := regexp.MustCompile(`(?s)const PALETTE = \{(.*?)\n  \};`).FindStringSubmatch(script)
	if table == nil {
		t.Fatal("mermaid.js has no PALETTE table")
	}
	keys := map[string][]string{}
	var given []string
	for _, entry := range regexp.MustCompile(`(?m)^\s*(\w+): '(--[a-z_-]+)',?$`).FindAllStringSubmatch(table[1], -1) {
		keys[entry[2]] = append(keys[entry[2]], entry[1])
		given = append(given, entry[1])
	}
	// Every color Mermaid would otherwise derive on its own is given, so none escapes the theme.
	want := []string{
		"primaryColor", "primaryTextColor", "primaryBorderColor",
		"secondaryColor", "secondaryTextColor", "secondaryBorderColor",
		"tertiaryColor", "tertiaryTextColor", "tertiaryBorderColor",
		"lineColor", "textColor", "classText", "transitionLabelColor",
		"mainBkg", "nodeBorder", "nodeTextColor", "clusterBkg", "clusterBorder",
		"titleColor", "edgeLabelBackground", "flowchartEdgeLabelColor",
		"actorBkg", "actorBorder", "actorTextColor",
		"actorLineColor", "signalColor", "signalTextColor", "noteBkgColor", "noteTextColor",
		"noteBorderColor", "labelBoxBkgColor", "labelBoxBorderColor", "labelTextColor",
		"loopTextColor", "activationBkgColor", "activationBorderColor",
	}
	for _, key := range want {
		if !slices.Contains(given, key) {
			t.Errorf("the PALETTE table of mermaid.js gives no %s, which Mermaid then derives itself", key)
		}
	}
	for _, key := range given {
		if !slices.Contains(want, key) {
			t.Errorf("the PALETTE table of mermaid.js gives %s, which this test does not know", key)
		}
	}

	root := regexp.MustCompile(`(?s)\n:root \{\n(.*?)\n\}`).FindStringSubmatch(theme)
	if root == nil {
		t.Fatal("theme.css has no :root rule")
	}
	declared := map[string]string{}
	for _, declaration := range regexp.MustCompile(`(?m)^\s*(--[a-z_-]+):\s*(.+);$`).FindAllStringSubmatch(root[1], -1) {
		declared[declaration[1]] = declaration[2]
	}

	for name, fed := range keys {
		if _, ok := declared[name]; !ok {
			t.Errorf("theme.css declares no %s, which mermaid.js gives %s", name, strings.Join(fed, ", "))
		}
	}
	for name := range declared {
		if (strings.HasPrefix(name, "--diagram-") || strings.HasPrefix(name, "--_diagram-")) && keys[name] == nil {
			t.Errorf("theme.css declares %s, which no diagram reads", name)
		}
	}
	// A rule of the theme that styles what Mermaid draws takes its color from a variable too.
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(theme, "")
	inside := regexp.MustCompile(`(^|,)\s*\.mermaid(-lightbox)?\s+[^\s,{]`)
	drawing := 0
	for _, rule := range regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(css, -1) {
		if !inside.MatchString(rule[1]) {
			continue
		}
		drawing++
		if found := literal.FindString(rule[2]); found != "" {
			t.Errorf("theme.css colors a drawing with a literal (%s): %s", found, strings.Join(strings.Fields(rule[1]), " "))
		}
	}
	if drawing == 0 {
		t.Error("theme.css has no rule for what Mermaid draws")
	}

	mix := regexp.MustCompile(`^color-mix\(in srgb, var\((--[a-z-]+)\) \d+%, #[0-9a-f]{6}\)$`)
	for name, value := range declared {
		if !strings.HasPrefix(name, "--_diagram-") {
			continue
		}
		hue := mix.FindStringSubmatch(value)
		if hue == nil || (hue[1] != "--accent" && !strings.HasPrefix(hue[1], "--diagram-")) {
			t.Errorf("%s is not a mix of a hue of the theme: %s", name, value)
		}
	}
}

func portalFile(t *testing.T, path string) string {
	t.Helper()
	files, err := templates.PortalFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if file.Path == path {
			return string(file.Content)
		}
	}
	t.Fatalf("the portal ships no %s", path)
	return ""
}
