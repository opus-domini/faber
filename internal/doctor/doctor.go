// Package doctor inspects the local developer toolchain required by faber and
// Golden Path Go repositories.
package doctor

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
)

// ToolCheck describes the discovery result for a single toolchain binary.
// Installed means found on PATH. Healthy is true only when the tool is usable:
// found on PATH, answering its version probe, and (for golangci-lint)
// compatible with the target Go version.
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

// Report aggregates all local toolchain checks. MissingRequired lists the
// required tools not found on PATH.
type Report struct {
	Healthy         bool        `json:"healthy"`
	MissingRequired []string    `json:"missing_required,omitempty"`
	Checks          []ToolCheck `json:"checks"`
}

// Options configures Run.
type Options struct {
	// Dir is where the search for the nearest go.mod starts. Like the go command,
	// the search walks up to the filesystem root; that go.mod's `go` directive is
	// the Go major.minor golangci-lint must have been built with. When Dir is
	// empty or no go.mod is found, the build-version comparison is skipped.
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
)

var (
	golangciVersionRe   = regexp.MustCompile(`(?i)\bhas\s+version\s+v?([0-9A-Za-z._+-]+)`)
	golangciBuiltWithRe = regexp.MustCompile(`(?i)\bbuilt\s+with\s+go(\d+\.\d+(?:\.\d+)?)`)
	goModVersionRe      = regexp.MustCompile(`(?m)^go[ \t]+(\d+\.\d+(?:\.\d+)?)`)
)

type osRunner struct{}

func (osRunner) LookPath(name string) (string, error) {
	return exec.LookPath(name)
}

func (osRunner) VersionOutput(ctx context.Context, name string, args ...string) (string, error) {
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	//nolint:gosec // G204: tool names and version flags come from the static probes allowlist.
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

// parseGolangciVersion extracts the linter version and the Go toolchain version
// used to compile golangci-lint (for example "2.15.0" and "go1.27.0") from the
// output of `golangci-lint version`.
func parseGolangciVersion(out string) (version, builtWith string) {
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

// Run probes every toolchain binary through runner (the host PATH when nil) and
// checks golangci-lint against the nearest go.mod in or above opts.Dir.
func Run(ctx context.Context, runner Runner, opts Options) Report {
	if runner == nil {
		runner = osRunner{}
	}
	target := findGoTarget(opts.Dir)
	report := Report{
		Healthy: true,
		Checks:  make([]ToolCheck, 0, len(probes)),
	}

	for _, p := range probes {
		tc, missing := runProbe(ctx, runner, p, target)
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

func runProbe(ctx context.Context, runner Runner, p probeSpec, target goTarget) (ToolCheck, bool) {
	path, err := runner.LookPath(p.name)
	if err != nil {
		return ToolCheck{
			Name:      p.name,
			Required:  p.required,
			Installed: false,
			Healthy:   false,
			Message:   p.hint,
		}, p.required
	}

	rawVer, verErr := runner.VersionOutput(ctx, p.name, p.args...)
	if verErr != nil {
		return ToolCheck{
			Name:      p.name,
			Required:  p.required,
			Installed: true,
			Healthy:   false,
			Path:      path,
			Message:   "installed (version probe failed)",
		}, false
	}

	if p.name == golangciLintTool {
		return evaluateGolangciLint(p, path, rawVer, target), false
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

// evaluateGolangciLint rejects releases before v2, which cannot load the v2
// `.golangci.yml`, and builds whose Go major.minor is older than the target's.
func evaluateGolangciLint(p probeSpec, path, rawVer string, target goTarget) ToolCheck {
	ver, builtWith := parseGolangciVersion(rawVer)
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
	switch {
	case preV2(ver):
		tc.Healthy = false
		tc.Message = fmt.Sprintf("version %s predates v2; %s", ver, p.hint)
	case target.version != "" && builtWith != "" && goMinorOlder(builtWith, target.version):
		required := majorMinor(target.version)
		tc.Healthy = false
		tc.Message = fmt.Sprintf(
			"built with %s, older than go%s targeted by %s (run `mise install` where mise.toml pins it, or reinstall golangci-lint with Go >= %s)",
			builtWith,
			required,
			target.goMod,
			required,
		)
	}
	return tc
}

// preV2 reports whether ver is a golangci-lint release before v2. Unparsable
// versions are not rejected.
func preV2(ver string) bool {
	major, _, _ := strings.Cut(strings.TrimPrefix(ver, "v"), ".")
	n, err := strconv.Atoi(major)
	return err == nil && n >= 0 && n < 2
}

// goTarget is the Go version golangci-lint must support: the `go` directive of
// the nearest go.mod. The zero value means there is no target.
type goTarget struct {
	version string
	goMod   string
}

// findGoTarget walks up from dir to the filesystem root and returns the `go`
// directive of the first go.mod it finds. It returns no target when dir is
// empty, no go.mod exists, or the nearest go.mod is unreadable, a symlink, or
// declares no go version.
func findGoTarget(dir string) goTarget {
	if strings.TrimSpace(dir) == "" {
		return goTarget{}
	}
	cur, err := filepath.Abs(dir)
	if err != nil {
		return goTarget{}
	}
	for {
		data, err := readGoMod(cur)
		if err == nil {
			m := goModVersionRe.FindSubmatch(data)
			if len(m) != 2 {
				return goTarget{}
			}
			return goTarget{version: string(m[1]), goMod: filepath.Join(cur, goModFile)}
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return goTarget{}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return goTarget{}
		}
		cur = parent
	}
}

func readGoMod(dir string) ([]byte, error) {
	_, rootFS, err := safefs.OpenDir(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rootFS.Close() }()
	return safefs.ReadRegularNoSymlink(rootFS, goModFile)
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
