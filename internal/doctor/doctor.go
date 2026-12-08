// Package doctor inspects the local developer toolchain required by faber and
// Golden Path Go repositories.
package doctor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
)

// ToolCheck describes the discovery result for a single toolchain binary.
type ToolCheck struct {
	Name      string `json:"name"`
	Required  bool   `json:"required"`
	Installed bool   `json:"installed"`
	Healthy   bool   `json:"healthy"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	BuiltWith string `json:"built_with,omitempty"`
	Message   string `json:"message"`
}

// Report aggregates all local toolchain checks.
type Report struct {
	Healthy         bool        `json:"healthy"`
	MissingRequired []string    `json:"missing_required,omitempty"`
	Checks          []ToolCheck `json:"checks"`
}

// Options configures optional context for toolchain verification.
type Options struct {
	// Dir is the working directory inspected for go.mod or mise.toml to determine
	// the required Go major.minor version. When empty, spec.DefaultGoVersion is used.
	Dir string
}

// Runner abstracts binary lookup and version probing so doctor is fully testable.
type Runner interface {
	LookPath(name string) (string, error)
	VersionOutput(ctx context.Context, name string, args ...string) (string, error)
}

const (
	flagVersion      = "--version"
	probeTimeout     = 5 * time.Second
	golangciLintTool = "golangci-lint"
	goModFile        = "go.mod"
	miseConfigFile   = "mise.toml"
)

var (
	golangciVersionRe   = regexp.MustCompile(`(?i)\bhas\s+version\s+v?([0-9A-Za-z._+-]+)`)
	golangciBuiltWithRe = regexp.MustCompile(`(?i)\bbuilt\s+with\s+go(\d+\.\d+(?:\.\d+)?)`)
	goModVersionRe      = regexp.MustCompile(`(?m)^go[ \t]+(\d+\.\d+(?:\.\d+)?)`)
	miseGoVersionRe     = regexp.MustCompile(`(?m)^\s*go\s*=\s*["'](\d+\.\d+(?:\.\d+)?)["']`)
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

// ParseGolangciVersion extracts the linter version and the Go toolchain version
// used to compile golangci-lint (for example "2.15.0" and "go1.27.0") from the
// output of `golangci-lint version`.
func ParseGolangciVersion(out string) (version, builtWith string) {
	trimmed := strings.TrimSpace(out)
	if trimmed == "" {
		return "", ""
	}
	if m := golangciVersionRe.FindStringSubmatch(trimmed); len(m) == 2 {
		version = m[1]
	} else {
		version = firstLine(trimmed)
	}
	if m := golangciBuiltWithRe.FindStringSubmatch(trimmed); len(m) == 2 {
		builtWith = "go" + m[1]
	}
	return version, builtWith
}

var probes = []probeSpec{
	{name: "go", required: true, args: []string{"version"}, hint: "install Go (mise install where mise.toml pins it; otherwise https://go.dev/dl/)", parse: firstLine},
	{name: "git", required: true, args: []string{flagVersion}, hint: "install Git from system packages", parse: firstLine},
	{name: "make", required: true, args: []string{flagVersion}, hint: "install GNU Make from system packages", parse: firstLine},
	{name: golangciLintTool, required: true, args: []string{"version"}, hint: "install golangci-lint v2 (mise install where mise.toml pins it; otherwise https://golangci-lint.run/docs/welcome/install/)", parse: firstLine},
	{name: "mise", required: false, args: []string{flagVersion}, hint: "recommended for pinned local toolchains (https://mise.jdx.dev)", parse: firstLine},
	{name: "govulncheck", required: false, args: []string{"-version"}, hint: "needed for make ci-full / vuln scanning", parse: parseGovulncheckVersion},
	{name: "node", required: false, args: []string{flagVersion}, hint: "needed only for projects with --web", parse: firstLine},
	{name: "npm", required: false, args: []string{flagVersion}, hint: "needed only for projects with --web", parse: firstLine},
}

// Run executes toolchain checks using the default host runner and current working directory.
func Run(ctx context.Context) Report {
	cwd, _ := os.Getwd()
	return RunWithOptions(ctx, osRunner{}, Options{Dir: cwd})
}

// RunWithRunner executes toolchain checks using an injected Runner against spec defaults.
func RunWithRunner(ctx context.Context, runner Runner) Report {
	return RunWithOptions(ctx, runner, Options{})
}

// RunWithOptions executes toolchain checks using an injected Runner and explicit options.
func RunWithOptions(ctx context.Context, runner Runner, opts Options) Report {
	if runner == nil {
		runner = osRunner{}
	}
	targetGo := resolveTargetGoVersion(opts.Dir)
	report := Report{
		Healthy: true,
		Checks:  make([]ToolCheck, 0, len(probes)),
	}

	for _, p := range probes {
		tc, missing := runProbe(ctx, runner, p, targetGo)
		if missing {
			report.MissingRequired = append(report.MissingRequired, p.name)
		}
		if p.required && !tc.Healthy {
			report.Healthy = false
		}
		report.Checks = append(report.Checks, tc)
	}

	return report
}

func runProbe(ctx context.Context, runner Runner, p probeSpec, targetGo string) (ToolCheck, bool) {
	path, err := runner.LookPath(p.name)
	if err != nil {
		return ToolCheck{
			Name:      p.name,
			Required:  p.required,
			Installed: false,
			Healthy:   !p.required,
			Message:   p.hint,
		}, p.required
	}

	rawVer, verErr := runner.VersionOutput(ctx, p.name, p.args...)
	if verErr != nil {
		return ToolCheck{
			Name:      p.name,
			Required:  p.required,
			Installed: !p.required,
			Healthy:   !p.required,
			Path:      path,
			Message:   "installed (version probe failed)",
		}, p.required
	}

	if p.name == golangciLintTool {
		return evaluateGolangciLint(p, path, rawVer, targetGo), false
	}

	return ToolCheck{
		Name:      p.name,
		Required:  p.required,
		Installed: true,
		Healthy:   true,
		Path:      path,
		Version:   p.parse(rawVer),
		Message:   "ok",
	}, false
}

func evaluateGolangciLint(p probeSpec, path, rawVer, targetGo string) ToolCheck {
	ver, builtWith := ParseGolangciVersion(rawVer)
	tc := ToolCheck{
		Name:      p.name,
		Required:  p.required,
		Installed: true,
		Healthy:   true,
		Path:      path,
		Version:   ver,
		BuiltWith: builtWith,
		Message:   "ok",
	}
	if builtWith != "" && goMinorOlder(builtWith, targetGo) {
		tc.Healthy = false
		tc.Message = fmt.Sprintf(
			"built with %s, older than go%s required (run `mise install` where mise.toml pins it, or reinstall golangci-lint with Go >= %s)",
			builtWith,
			majorMinor(targetGo),
			majorMinor(targetGo),
		)
	}
	return tc
}

func resolveTargetGoVersion(dir string) string {
	if strings.TrimSpace(dir) == "" {
		return spec.DefaultGoVersion
	}
	_, rootFS, err := safefs.OpenDir(dir)
	if err != nil {
		return spec.DefaultGoVersion
	}
	defer func() { _ = rootFS.Close() }()

	if data, err := safefs.ReadRegularNoSymlink(rootFS, goModFile); err == nil {
		if m := goModVersionRe.FindSubmatch(data); len(m) == 2 {
			return string(m[1])
		}
	}
	if data, err := safefs.ReadRegularNoSymlink(rootFS, miseConfigFile); err == nil {
		if m := miseGoVersionRe.FindSubmatch(data); len(m) == 2 {
			return string(m[1])
		}
	}
	return spec.DefaultGoVersion
}

func goMinorOlder(builtWith, required string) bool {
	bMaj, bMin, okB := parseMajorMinor(builtWith)
	rMaj, rMin, okR := parseMajorMinor(required)
	if !okB || !okR {
		return false
	}
	return bMaj < rMaj || (bMaj == rMaj && bMin < rMin)
}

func majorMinor(v string) string {
	maj, minVer, ok := parseMajorMinor(v)
	if !ok {
		return strings.TrimPrefix(v, "go")
	}
	return fmt.Sprintf("%d.%d", maj, minVer)
}

func parseMajorMinor(raw string) (major, minor int, ok bool) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "go")
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return 0, 0, false
	}
	maj, err1 := strconv.Atoi(parts[0])
	minVer, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || maj < 0 || minVer < 0 {
		return 0, 0, false
	}
	return maj, minVer, true
}
