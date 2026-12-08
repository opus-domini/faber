// Package doctor inspects the local developer toolchain required by faber and
// Golden Path Go repositories.
package doctor

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// ToolCheck describes the discovery result for a single toolchain binary.
type ToolCheck struct {
	Name      string `json:"name"`
	Required  bool   `json:"required"`
	Installed bool   `json:"installed"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	Message   string `json:"message"`
}

// Report aggregates all local toolchain checks.
type Report struct {
	Healthy         bool        `json:"healthy"`
	MissingRequired []string    `json:"missing_required,omitempty"`
	Checks          []ToolCheck `json:"checks"`
}

// Runner abstracts binary lookup and version probing so doctor is fully testable.
type Runner interface {
	LookPath(name string) (string, error)
	VersionOutput(ctx context.Context, name string, args ...string) (string, error)
}

const (
	flagVersion  = "--version"
	probeTimeout = 5 * time.Second
)

type osRunner struct{}

func (osRunner) LookPath(name string) (string, error) {
	return exec.LookPath(name)
}

func (osRunner) VersionOutput(ctx context.Context, name string, args ...string) (string, error) {
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	//nolint:gosec // G204: tool names and version flags come from a static allowlist in Run.
	cmd := exec.CommandContext(probeCtx, name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

type probeSpec struct {
	name     string
	required bool
	args     []string
	hint     string
	parse    func(string) string
}

func firstLine(out string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	return strings.TrimSpace(line)
}

func parseGovulncheckVersion(out string) string {
	for line := range strings.SplitSeq(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if val, ok := strings.CutPrefix(trimmed, "Scanner:"); ok {
			return strings.TrimSpace(val)
		}
	}
	return firstLine(out)
}

var probes = []probeSpec{
	{name: "go", required: true, args: []string{"version"}, hint: "install Go (mise install where mise.toml pins it; otherwise https://go.dev/dl/)", parse: firstLine},
	{name: "git", required: true, args: []string{flagVersion}, hint: "install Git from system packages", parse: firstLine},
	{name: "make", required: true, args: []string{flagVersion}, hint: "install GNU Make from system packages", parse: firstLine},
	{name: "golangci-lint", required: true, args: []string{"version", "--short"}, hint: "install golangci-lint v2 (mise install where mise.toml pins it; otherwise https://golangci-lint.run/docs/welcome/install/)", parse: firstLine},
	{name: "mise", required: false, args: []string{flagVersion}, hint: "recommended for pinned local toolchains (https://mise.jdx.dev)", parse: firstLine},
	{name: "govulncheck", required: false, args: []string{"-version"}, hint: "needed for make ci-full / vuln scanning", parse: parseGovulncheckVersion},
	{name: "node", required: false, args: []string{flagVersion}, hint: "needed only for projects with --web", parse: firstLine},
	{name: "npm", required: false, args: []string{flagVersion}, hint: "needed only for projects with --web", parse: firstLine},
}

// Run executes toolchain checks using the default host runner.
func Run(ctx context.Context) Report {
	return RunWithRunner(ctx, osRunner{})
}

// RunWithRunner executes toolchain checks using an injected Runner.
func RunWithRunner(ctx context.Context, runner Runner) Report {
	if runner == nil {
		runner = osRunner{}
	}
	report := Report{
		Healthy: true,
		Checks:  make([]ToolCheck, 0, len(probes)),
	}

	for _, p := range probes {
		path, err := runner.LookPath(p.name)
		if err != nil {
			tc := ToolCheck{
				Name:      p.name,
				Required:  p.required,
				Installed: false,
				Message:   p.hint,
			}
			if p.required {
				report.Healthy = false
				report.MissingRequired = append(report.MissingRequired, p.name)
			}
			report.Checks = append(report.Checks, tc)
			continue
		}

		rawVer, verErr := runner.VersionOutput(ctx, p.name, p.args...)
		if verErr != nil {
			if p.required {
				report.Healthy = false
				report.MissingRequired = append(report.MissingRequired, p.name)
			}
			report.Checks = append(report.Checks, ToolCheck{
				Name:      p.name,
				Required:  p.required,
				Installed: !p.required,
				Path:      path,
				Message:   "installed (version probe failed)",
			})
			continue
		}

		ver := p.parse(rawVer)
		report.Checks = append(report.Checks, ToolCheck{
			Name:      p.name,
			Required:  p.required,
			Installed: true,
			Path:      path,
			Version:   ver,
			Message:   "ok",
		})
	}

	return report
}
