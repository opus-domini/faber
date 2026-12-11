package audit

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
)

// Assessment contains static evidence shared by adoption, audit and upgrade.
// Inference and recipe hints never change which capability rules run.
type Assessment struct {
	Capabilities []Capability `json:"capabilities"`
	RetiredFiles []string     `json:"retired_files"`
	Advice       []string     `json:"advice"`
}

// Capability separates project intent from layout evidence and active checks.
type Capability struct {
	Name     string   `json:"name"`
	Declared bool     `json:"declared"`
	Inferred bool     `json:"inferred"`
	Rules    []string `json:"rules"`
}

// Assess returns the findings for team-owned files and a deterministic
// inventory of signals. Only the embedded file list determines ownership.
func Assess(root *os.Root, m manifest.Manifest, canonical []templates.File) Report {
	a, caps := assessCapabilities(root, m, canonical)
	report := finalizeReport(root.Name(), append(nonHarnessChecks(root), caps...))
	report.Assessment = &a
	return report
}

func assessCapabilities(root *os.Root, m manifest.Manifest, canonical []templates.File) (Assessment, []Finding) {
	a := Assessment{Capabilities: []Capability{}, RetiredFiles: []string{}, Advice: []string{}}
	inferred := manifest.InferFromRepo(root, root.Name())
	names := slices.Concat(m.Project.Capabilities, inferred.Project.Capabilities)
	slices.Sort(names)
	var findings []Finding
	for _, name := range slices.Compact(names) {
		c := Capability{
			Name: name, Declared: m.HasCapability(name),
			Inferred: inferred.HasCapability(name), Rules: []string{},
		}
		if c.Declared {
			for _, f := range capabilityChecks(root, name) {
				c.Rules = append(c.Rules, f.ID)
				findings = append(findings, f)
			}
		}
		a.Capabilities = append(a.Capabilities, c)
	}
	for path := range m.ManagedFiles {
		if !slices.ContainsFunc(canonical, func(f templates.File) bool { return f.Path == path }) {
			a.RetiredFiles = append(a.RetiredFiles, path)
		}
	}
	slices.Sort(a.RetiredFiles)

	// Only report a visible direct call. Custom wrappers may already enforce
	// stricter checks and cannot be evaluated without executing project code.
	if data, err := safefs.ReadRegularNoSymlink(root, "Makefile"); err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			active, _, _ := strings.Cut(line, "#")
			if strings.Contains(active, "TestDocsSidebar") && strings.Contains(active, " test ") && strings.Contains(active, "-run") {
				a.Advice = append(a.Advice, "Makefile: guard each named test separately. Keep all tests, packages and local flags. Example: ./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$$' ./internal/contract")
				break
			}
		}
	}
	return a, findings
}

// checkMakeGates recognizes literal targets and either prerequisites or a
// recipe. It deliberately does not evaluate variables, includes or shells.
func checkMakeGates(root *os.Root) Finding {
	const id = "makefile-gates"
	f := Finding{ID: id, Name: "Makefile ci-fast/ci-full/docs-check gates", Category: categoryQuality}
	data, err := safefs.ReadRegularNoSymlink(root, "Makefile")
	if err != nil {
		f.Message = fmt.Sprintf("cannot read Makefile (%v)", err)
		return f
	}
	gates := []string{"ci-fast", "ci-full", "docs-check"}
	implemented := make(map[string]bool)
	var target string
	for line := range strings.SplitSeq(string(data), "\n") {
		line, _, _ = strings.Cut(line, "#")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(line, "\t") {
			if target != "" {
				implemented[target] = true
			}
			continue
		}
		name, body, found := strings.Cut(strings.TrimSpace(line), ":")
		target = ""
		if found && slices.Contains(gates, name) && !strings.HasPrefix(body, "=") {
			target = name
			if strings.Trim(body, " \t;|:") != "" {
				implemented[target] = true
			}
		}
	}
	missing := slices.DeleteFunc(gates, func(name string) bool { return implemented[name] })
	if len(missing) > 0 {
		f.Message = "Makefile has missing or empty targets: " + strings.Join(missing, ", ")
		return f
	}
	f.Passed = true
	f.Message = "ci-fast, ci-full and docs-check have prerequisites or recipes"
	return f
}
