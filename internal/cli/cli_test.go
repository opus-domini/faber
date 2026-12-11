package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/doctor"
	"github.com/opus-domini/faber/internal/scaffold"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/internal/updater"
)

type stubDoctorRunner struct {
	paths    map[string]string
	versions map[string]string
}

func (s stubDoctorRunner) LookPath(name string) (string, error) {
	if p, ok := s.paths[name]; ok {
		return p, nil
	}
	return "", errors.New("not found")
}

func (s stubDoctorRunner) VersionOutput(_ context.Context, name string, _ ...string) (string, error) {
	return s.versions[name], nil
}

func healthyDoctorDeps() runtimeDeps {
	return runtimeDeps{
		doctorRunner: stubDoctorRunner{
			paths: map[string]string{
				"go":            "/usr/bin/go",
				"git":           "/usr/bin/git",
				"make":          "/usr/bin/make",
				"golangci-lint": "/usr/bin/golangci-lint",
				"mise":          "/usr/bin/mise",
			},
			versions: map[string]string{
				"go":            "go version go1.27.4 linux/amd64",
				"git":           "git version 2.50.0",
				"make":          "GNU Make 4.4.1",
				"golangci-lint": "2.15.0",
				"mise":          "2026.12.3",
			},
		},
		stdinIsTTY:  func() bool { return false },
		stdoutIsTTY: func() bool { return false },
	}
}

func TestCLIHelpAndVersion(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"--help"}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("help exit code = %d, stderr = %s", code, errBuf.String())
	}
	for _, group := range []string{"SETUP COMMANDS", "CORE COMMANDS", "ADDITIONAL COMMANDS"} {
		if !strings.Contains(out.String(), group) {
			t.Errorf("expected help to contain %q, got:\n%s", group, out.String())
		}
	}

	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"version"}, healthyDoctorDeps())
	if code != exitOK || !strings.Contains(out.String(), "faber version") {
		t.Fatalf("version failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
}

func TestCLIHelpCountsMatchCanonicalHarness(t *testing.T) {
	files, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatalf("CanonicalHarnessFiles: %v", err)
	}
	skills := fmt.Sprintf("%d sdlc-* skills", len(templates.CanonicalSkillNames()))
	harness := fmt.Sprintf("%d canonical", len(files))
	cases := map[string][]string{
		"check":  {skills},
		"init":   {skills, harness},
		"update": {skills, harness},
		"new":    {fmt.Sprintf("%d canonical SDLC skills", len(templates.CanonicalSkillNames()))},
	}
	for cmd, wants := range cases {
		var out, errBuf bytes.Buffer
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{cmd, "--help"}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("%s --help exit = %d, stderr = %s", cmd, code, errBuf.String())
		}
		for _, want := range wants {
			if !strings.Contains(out.String(), want) {
				t.Errorf("faber %s --help must state %q to match the embedded harness:\n%s", cmd, want, out.String())
			}
		}
	}
}

func TestCLINewCheckAndSyncJSONWorkflow(t *testing.T) {
	target := filepath.Join(t.TempDir(), "flag-service")
	var out, errBuf bytes.Buffer

	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "flag-service",
		"--dir", target,
		"--module", "github.com/acme/flag-service",
		"--cli", "--api", "--storage", "sqlite", "--omarchy",
		"--git-init=false",
		"--non-interactive",
		"--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("new exit code = %d, stderr = %s", code, errBuf.String())
	}

	var genRes scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &genRes); err != nil {
		t.Fatalf("decode new json: %v", err)
	}
	if genRes.Project.Name != "flag-service" || len(genRes.Files) == 0 {
		t.Fatalf("unexpected generate result: %+v", genRes)
	}
	if genRes.Project.DocsLang != "en" || genRes.Project.SpecsLang != "en" {
		t.Fatalf("expected default en locales, got docs=%q specs=%q", genRes.Project.DocsLang, genRes.Project.SpecsLang)
	}

	// Attempting to overwrite target without --force returns exit 1.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "flag-service", "--dir", target, "--git-init=false", "--non-interactive",
	}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("overwrite without --force exit code = %d, want %d", code, exitGeneric)
	}

	// Audit newly created repo.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"check", target, "--json"}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("check exit code = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	var auditRep audit.Report
	if err := json.Unmarshal(out.Bytes(), &auditRep); err != nil {
		t.Fatalf("decode check json: %v", err)
	}
	if !auditRep.Passed {
		t.Fatalf("expected passing audit, got %+v", auditRep)
	}

	// Remove a canonical skill to verify check fails and sync restores it.
	skillPath := filepath.Join(target, ".agents", "skills", "sdlc-docs", "SKILL.md")
	if err := os.Remove(skillPath); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"check", target}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("check after drift exit code = %d, want %d", code, exitGeneric)
	}
	if !strings.Contains(out.String(), "[FAIL]") {
		t.Fatalf("expected [FAIL] in output, got:\n%s", out.String())
	}

	// Update dry-run then apply (and verify `sync` alias works).
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"update", target, "--dry-run", "--json"}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("update dry-run exit code = %d, err=%s", code, errBuf.String())
	}
	var updateRep updater.Report
	if err := json.Unmarshal(out.Bytes(), &updateRep); err != nil {
		t.Fatalf("decode update json: %v", err)
	}
	if !updateRep.DryRun || updateRep.Created != 1 {
		t.Fatalf("unexpected update dry-run report: %+v", updateRep)
	}

	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"sync", target}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("sync alias apply exit code = %d, err=%s", code, errBuf.String())
	}

	// Local customization triggers conflict (exit 1) until --force is passed.
	customSkill := filepath.Join(target, ".agents", "skills", "sdlc-review", "SKILL.md")
	if err := os.WriteFile(customSkill, []byte("# team override\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"update", target}, healthyDoctorDeps())
	if code != exitGeneric || !strings.Contains(out.String(), "[conflict") || !strings.Contains(out.String(), "(unchanged)") {
		t.Fatalf("expected conflict exit 1 with manifest unchanged status, got code=%d out=%s", code, out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"update", target, "--force"}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("update --force exit code = %d, err=%s", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"check", target}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("check after update exit code = %d, out=%s", code, out.String())
	}
}

func TestCLINewInteractiveWizardAndAutoTTY(t *testing.T) {
	t.Setenv("CI", "")
	t.Setenv("FABER_NON_INTERACTIVE", "")
	t.Setenv("FABER_LANG", "")
	t.Setenv("FABER_DOCS_LANG", "")
	t.Setenv("FABER_SPECS_LANG", "")
	t.Setenv("TERM", "xterm-256color")

	// 1. 0-arg `faber new` on interactive TTY (both stdin + stdout) auto-triggers the wizard.
	target := filepath.Join(t.TempDir(), "wizard-app")
	answers := strings.Join([]string{
		"wizard-app",
		"github.com/acme/wizard-app",
		"Wizard generated service",
		"",  // Docs & specs language (defaults to en)
		"y", // CLI
		"y", // API
		"y", // Storage
		"",  // Storage engine (defaults to sqlite)
		"n", // Web
		"n", // Daemon
		"n", // Omarchy
		"y", // Proceed?
	}, "\n") + "\n"

	var out, errBuf bytes.Buffer
	deps := healthyDoctorDeps()
	deps.stdinIsTTY = func() bool { return true }
	deps.stdoutIsTTY = func() bool { return true }

	code := execute(context.Background(), strings.NewReader(answers), &out, &errBuf, []string{
		"new",
		"--dir", target,
		"--git-init=false",
	}, deps)
	if code != exitOK {
		t.Fatalf("interactive 0-arg TTY new exit code = %d, err=%s out=%s", code, errBuf.String(), out.String())
	}
	if !strings.Contains(errBuf.String(), "Faber Interactive Project Wizard") {
		t.Fatalf("expected prompts on stderr, got: %q", errBuf.String())
	}
	if !strings.Contains(out.String(), "Created wizard-app") {
		t.Fatalf("expected summary output on stdout, got:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "storage", "sqlite", "store.go")); err != nil {
		t.Fatalf("expected sqlite adapter created by wizard: %v", err)
	}

	// 2. Supplying <name> on a TTY NEVER ambushes with the wizard unless --interactive is explicit.
	noAmbushTarget := filepath.Join(t.TempDir(), "no-ambush")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "no-ambush",
		"--dir", noAmbushTarget,
		"--git-init=false",
	}, deps)
	if code != exitOK {
		t.Fatalf("new <name> on TTY exit code = %d, err=%s", code, errBuf.String())
	}
	if strings.Contains(errBuf.String(), "Faber Interactive Project Wizard") {
		t.Fatalf("supplying <name> on TTY must not trigger wizard, got stderr: %q", errBuf.String())
	}

	// 3. Stdin-only TTY (stdout piped) must NOT auto-trigger the wizard.
	stdinOnlyDeps := healthyDoctorDeps()
	stdinOnlyDeps.stdinIsTTY = func() bool { return true }
	stdinOnlyDeps.stdoutIsTTY = func() bool { return false }
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"new"}, stdinOnlyDeps)
	if code != exitUsage || strings.Contains(errBuf.String(), "Faber Interactive Project Wizard") {
		t.Fatalf("stdin-only TTY must not trigger wizard: code=%d err=%q", code, errBuf.String())
	}

	// 4. TERM=dumb must NOT auto-trigger the wizard even when both TTYs are true.
	t.Setenv("TERM", "dumb")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"new"}, deps)
	if code != exitUsage || strings.Contains(errBuf.String(), "Faber Interactive Project Wizard") {
		t.Fatalf("TERM=dumb must not trigger wizard: code=%d err=%q", code, errBuf.String())
	}
}

func TestCLIUsageExitCodesAndCompletion(t *testing.T) {
	cases := [][]string{
		{"bogus"},
		{"new", "--non-interactive"},
		{"new", "--interactive", "--non-interactive"},
		{"new", "--interactive", "--json"},
		{"new", "../invalid", "--non-interactive"},
		{"new", "demo", "--unknown-flag"},
		{"update", "a", "b"},
		{"update", "--unknown-flag"},
		{"completion"},
		{"completion", "powershell"},
		{"version", "extra-arg"},
	}
	for _, args := range cases {
		var out, errBuf bytes.Buffer
		code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, args, healthyDoctorDeps())
		if code != exitUsage {
			t.Errorf("args %v exit code = %d, want %d (stderr=%q)", args, code, exitUsage, errBuf.String())
		}
	}

	for _, shell := range []string{"bash", "zsh", "fish"} {
		var out, errBuf bytes.Buffer
		code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"completion", shell}, healthyDoctorDeps())
		if code != exitOK || out.Len() == 0 {
			t.Errorf("completion %s failed: code=%d len=%d err=%q", shell, code, out.Len(), errBuf.String())
		}
	}
}

func TestCLIDoctorJSONAndTextModes(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor", "--json"}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("doctor json exit code = %d, err=%s out=%s", code, errBuf.String(), out.String())
	}
	var rep doctor.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("decode doctor json: %v", err)
	}
	if !rep.Healthy {
		t.Fatalf("expected healthy report, got %+v", rep)
	}

	// Human-readable healthy output (includes WARN for optional tools).
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor"}, healthyDoctorDeps())
	if code != exitOK || !strings.Contains(out.String(), "[PASS]") || !strings.Contains(out.String(), "[WARN]") {
		t.Fatalf("unexpected doctor text output: code=%d out=%s", code, out.String())
	}

	// Human-readable unhealthy output (FAIL on missing required tools).
	unhealthy := runtimeDeps{
		doctorRunner: stubDoctorRunner{
			paths:    map[string]string{"go": "/usr/bin/go"},
			versions: map[string]string{"go": "go version go1.27.4"},
		},
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor"}, unhealthy)
	if code != exitGeneric || !strings.Contains(out.String(), "[FAIL]") {
		t.Fatalf("expected unhealthy doctor exit 1 with [FAIL], got code=%d out=%s", code, out.String())
	}
}

func TestCLINewUsesEnvPrefixAndAuthor(t *testing.T) {
	t.Setenv("FABER_MODULE_PREFIX", "github.com/my-org/")
	t.Setenv("FABER_AUTHOR", "Acme Platform")

	target := filepath.Join(t.TempDir(), "env-app")
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "env-app",
		"--dir", target,
		"--git-init=false",
		"--non-interactive",
		"--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("new with env defaults failed: code=%d err=%s", code, errBuf.String())
	}

	var res scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if res.Project.Module != "github.com/my-org/env-app" {
		t.Errorf("module = %q, want github.com/my-org/env-app", res.Project.Module)
	}
	if res.Project.Author != "Acme Platform" {
		t.Errorf("author = %q, want Acme Platform", res.Project.Author)
	}
}

func TestCLINewStorageFlagVariantsAndWizardEngine(t *testing.T) {
	cases := []struct {
		name        string
		extraArgs   []string
		wantStorage string
		wantFile    string
	}{
		{"bare trailing --storage defaults to sqlite", []string{"--non-interactive", "--storage"}, "sqlite", "internal/storage/sqlite/store.go"},
		{"bare --storage before flag defaults to sqlite", []string{"--storage", "--api", "--non-interactive"}, "sqlite", "internal/storage/sqlite/store.go"},
		{"explicit postgres", []string{"--storage", "postgres", "--non-interactive"}, "postgres", "internal/storage/postgres/store.go"},
		{"explicit mysql with equals", []string{"--storage=mysql", "--non-interactive"}, "mysql", "internal/storage/mysql/store.go"},
		{"explicit mariadb", []string{"--storage", "mariadb", "--non-interactive"}, "mariadb", "internal/storage/mariadb/store.go"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "db-demo")
			args := append([]string{"new", "db-demo", "--dir", target, "--git-init=false", "--json"}, tc.extraArgs...)
			var out, errBuf bytes.Buffer
			code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, args, healthyDoctorDeps())
			if code != exitOK {
				t.Fatalf("args %v exit code = %d, err=%s", args, code, errBuf.String())
			}
			var res scaffold.Result
			if err := json.Unmarshal(out.Bytes(), &res); err != nil {
				t.Fatalf("decode json: %v", err)
			}
			if string(res.Project.Storage) != tc.wantStorage {
				t.Fatalf("storage = %q, want %q", res.Project.Storage, tc.wantStorage)
			}
			if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(tc.wantFile))); err != nil {
				t.Fatalf("expected %s: %v", tc.wantFile, err)
			}
		})
	}

	// Unsupported storage engine returns usage exit code 64.
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "bad-db", "--dir", filepath.Join(t.TempDir(), "bad-db"), "--storage", "mongodb", "--non-interactive",
	}, healthyDoctorDeps())
	if code != exitUsage {
		t.Fatalf("unsupported storage exit code = %d, want %d (stderr=%q)", code, exitUsage, errBuf.String())
	}

	// Interactive wizard selecting postgres.
	t.Setenv("FABER_LANG", "")
	t.Setenv("FABER_DOCS_LANG", "")
	t.Setenv("FABER_SPECS_LANG", "")
	wizTarget := filepath.Join(t.TempDir(), "wiz-pg")
	answers := strings.Join([]string{
		"wiz-pg",
		"github.com/acme/wiz-pg",
		"Postgres wizard service",
		"",         // Language (defaults to en)
		"n",        // CLI
		"y",        // API
		"y",        // Storage
		"postgres", // Engine
		"n",        // Web
		"n",        // Daemon
		"n",        // Omarchy
		"y",        // Proceed?
	}, "\n") + "\n"
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(answers), &out, &errBuf, []string{
		"new", "wiz-pg", "--dir", wizTarget, "--git-init=false", "--interactive",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("interactive postgres exit code = %d, err=%s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(wizTarget, "internal", "storage", "postgres", "store.go")); err != nil {
		t.Fatalf("expected postgres store.go created by wizard: %v", err)
	}
}

func TestCLIAgentJSONContractDryRunErrorsAndEnvSafety(t *testing.T) {
	// 1. version --json emits version, go_version, and schema_version.
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"version", "--json"}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("version --json exit = %d, err=%s", code, errBuf.String())
	}
	var ver versionOutput
	if err := json.Unmarshal(out.Bytes(), &ver); err != nil {
		t.Fatalf("decode version json: %v (raw=%q)", err, out.String())
	}
	if ver.Version == "" || ver.GoVersion == "" || ver.SchemaVersion < 1 {
		t.Fatalf("unexpected version json: %+v", ver)
	}

	// 2. new --dry-run --json previews files and capabilities without touching disk.
	dryTarget := filepath.Join(t.TempDir(), "dry-portal")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "dry-portal",
		"--dir", dryTarget,
		"--storage", "postgres",
		"--web",
		"--dry-run",
		"--non-interactive",
		"--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("new --dry-run --json exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	var dryRes scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &dryRes); err != nil {
		t.Fatalf("decode dry-run json: %v", err)
	}
	if !dryRes.DryRun || len(dryRes.Files) == 0 || len(dryRes.Capabilities) == 0 || len(dryRes.NextSteps) == 0 {
		t.Fatalf("unexpected dry-run result: %+v", dryRes)
	}
	if _, err := os.Stat(dryTarget); !os.IsNotExist(err) {
		t.Fatalf("expected --dry-run not to create %s, stat err=%v", dryTarget, err)
	}

	// Human dry-run prints Planned header without touching disk.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "dry-portal", "--dir", dryTarget, "--dry-run", "--non-interactive",
	}, healthyDoctorDeps())
	if code != exitOK || !strings.Contains(out.String(), "Planned (dry-run)") {
		t.Fatalf("unexpected human dry-run: code=%d out=%s", code, out.String())
	}

	// 3. Usage error with --json emits structured JSON error envelope to stdout (exit 64).
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "../bad", "--non-interactive", "--json",
	}, healthyDoctorDeps())
	if code != exitUsage || errBuf.Len() != 0 {
		t.Fatalf("expected exit 64 with empty stderr, got code=%d stderr=%q", code, errBuf.String())
	}
	var errEnv cliErrorEnvelope
	if err := json.Unmarshal(out.Bytes(), &errEnv); err != nil {
		t.Fatalf("decode usage error json: %v (out=%q)", err, out.String())
	}
	if errEnv.OK || errEnv.Error.Code != "usage_error" || errEnv.Error.ExitCode != exitUsage || errEnv.Error.Hint == "" {
		t.Fatalf("unexpected usage error envelope: %+v", errEnv)
	}

	// 4. Operational error with --json emits structured JSON error envelope (exit 1).
	nonEmpty := t.TempDir()
	if err := os.WriteFile(filepath.Join(nonEmpty, "keep.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "clash-app", "--dir", nonEmpty, "--non-interactive", "--json",
	}, healthyDoctorDeps())
	if code != exitGeneric || errBuf.Len() != 0 {
		t.Fatalf("expected exit 1 with empty stderr, got code=%d stderr=%q", code, errBuf.String())
	}
	var opEnv cliErrorEnvelope
	if err := json.Unmarshal(out.Bytes(), &opEnv); err != nil {
		t.Fatalf("decode operational error json: %v (out=%q)", err, out.String())
	}
	if opEnv.OK || opEnv.Error.Code != "operational_error" || !strings.Contains(opEnv.Error.Hint, "--force") {
		t.Fatalf("unexpected operational error envelope: %+v", opEnv)
	}

	// Missing directory in check --json also emits structured JSON error.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"check", filepath.Join(t.TempDir(), "missing"), "--json",
	}, healthyDoctorDeps())
	if code != exitGeneric || errBuf.Len() != 0 {
		t.Fatalf("expected check missing dir exit 1, got code=%d stderr=%q", code, errBuf.String())
	}
	if err := json.Unmarshal(out.Bytes(), &opEnv); err != nil || opEnv.OK {
		t.Fatalf("expected valid json error envelope, err=%v out=%q", err, out.String())
	}

	// 5. Human usage error prints actionable Hint on stderr.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "../bad", "--non-interactive",
	}, healthyDoctorDeps())
	if code != exitUsage || !strings.Contains(errBuf.String(), "Hint:") || !strings.Contains(errBuf.String(), "faber new --help") {
		t.Fatalf("expected usage hint on stderr, got code=%d stderr=%q", code, errBuf.String())
	}

	// 6. FABER_NON_INTERACTIVE=1 suppresses auto-wizard even on a 0-arg TTY.
	t.Setenv("FABER_NON_INTERACTIVE", "1")
	ttyDeps := healthyDoctorDeps()
	ttyDeps.stdinIsTTY = func() bool { return true }
	ttyDeps.stdoutIsTTY = func() bool { return true }
	ttyTarget := filepath.Join(t.TempDir(), "ci-safe")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "ci-safe", "--dir", ttyTarget, "--git-init=false",
	}, ttyDeps)
	if code != exitOK || strings.Contains(errBuf.String(), "Interactive Project Wizard") {
		t.Fatalf("expected FABER_NON_INTERACTIVE=1 to bypass wizard: code=%d stderr=%q", code, errBuf.String())
	}

	// 7. Unhealthy doctor --json populates missing_required (git, make, golangci-lint).
	unhealthy := runtimeDeps{
		doctorRunner: stubDoctorRunner{
			paths:    map[string]string{"go": "/usr/bin/go"},
			versions: map[string]string{"go": "go version go1.27.4"},
		},
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor", "--json"}, unhealthy)
	if code != exitGeneric {
		t.Fatalf("expected unhealthy doctor exit 1, got %d", code)
	}
	var docRep doctor.Report
	if err := json.Unmarshal(out.Bytes(), &docRep); err != nil {
		t.Fatalf("decode doctor json: %v", err)
	}
	if docRep.Healthy || len(docRep.MissingRequired) != 3 {
		t.Fatalf("expected 3 missing required tools (git, make, golangci-lint), got %+v", docRep)
	}

	// 8. Check failure includes actionable hint, update requires .faber.json (hinting init), and update conflict includes next_action.
	if err := os.WriteFile(filepath.Join(ttyTarget, ".agents", "skills", "sdlc-review", "SKILL.md"), []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"update", ttyTarget, "--dry-run", "--json"}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("expected update conflict exit 1, got %d", code)
	}
	var updRep updater.Report
	if err := json.Unmarshal(out.Bytes(), &updRep); err != nil {
		t.Fatalf("decode update json: %v", err)
	}
	if updRep.Conflicts == 0 || updRep.NextAction == "" {
		t.Fatalf("expected conflicts and next_action in update report, got %+v", updRep)
	}

	if err := os.Remove(filepath.Join(ttyTarget, ".faber.json")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"check", ttyTarget, "--json"}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("expected check drift exit 1, got %d", code)
	}
	var checkRep audit.Report
	if err := json.Unmarshal(out.Bytes(), &checkRep); err != nil {
		t.Fatalf("decode check json: %v", err)
	}
	foundHint := false
	for _, f := range checkRep.Findings {
		if !f.Passed && f.Hint != "" {
			foundHint = true
		}
	}
	if !foundHint {
		t.Fatalf("expected actionable hint on failed findings: %+v", checkRep.Findings)
	}

	// update without .faber.json returns structured operational error hinting `faber init`.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"update", ttyTarget, "--json"}, healthyDoctorDeps())
	if code != exitGeneric || errBuf.Len() != 0 {
		t.Fatalf("expected update without manifest exit 1, got code=%d stderr=%q", code, errBuf.String())
	}
	if err := json.Unmarshal(out.Bytes(), &opEnv); err != nil || opEnv.OK || !strings.Contains(opEnv.Error.Hint, "faber init") {
		t.Fatalf("expected json error hinting faber init, err=%v out=%q", err, out.String())
	}
}

func TestCLIUpdateHintsUpgradeOnlyForNewerManifestSchema(t *testing.T) {
	cases := []struct {
		name        string
		schema      int
		wantUpgrade bool
	}{
		{name: "newer schema asks to upgrade faber", schema: 99, wantUpgrade: true},
		{name: "invalid schema gets no upgrade hint", schema: 0, wantUpgrade: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			manifestJSON := fmt.Sprintf(`{"schema_version":%d,"faber_version":"9.0.0","project":{"name":"app","module":"example.com/app"},"managed_files":{}}`, tc.schema)
			if err := os.WriteFile(filepath.Join(repo, ".faber.json"), []byte(manifestJSON), 0o644); err != nil {
				t.Fatal(err)
			}
			var out, errBuf bytes.Buffer
			code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"update", repo, "--json"}, healthyDoctorDeps())
			if code != exitGeneric {
				t.Fatalf("expected exit 1, got %d stdout=%q stderr=%q", code, out.String(), errBuf.String())
			}
			var env cliErrorEnvelope
			if err := json.Unmarshal(out.Bytes(), &env); err != nil || env.OK || env.Error.Code != "operational_error" {
				t.Fatalf("expected operational error envelope, err=%v out=%q", err, out.String())
			}
			if !strings.Contains(env.Error.Message, "schema_version") {
				t.Fatalf("expected schema_version in error message, got %q", env.Error.Message)
			}
			if got := strings.Contains(env.Error.Hint, "Upgrade faber"); got != tc.wantUpgrade {
				t.Fatalf("upgrade hint = %v, want %v (hint %q)", got, tc.wantUpgrade, env.Error.Hint)
			}
		})
	}
}

func TestCLIInitAndAdoptWorkflow(t *testing.T) {
	t.Setenv("FABER_AUTHOR", "Env Maintainer")

	repo := filepath.Join(t.TempDir(), "brownfield-cli")
	if err := os.MkdirAll(filepath.Join(repo, ".agents", "skills", "legacy-task"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module github.com/acme/brownfield-cli\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".agents", "skills", "legacy-task", "SKILL.md"), []byte("# legacy\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Bare `--storage` before a path-like token (`./...` or absolute path) defaults to sqlite.
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", "--storage", repo, "--dry-run", "--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("init --storage <path> --dry-run exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	var dryRep updater.InitReport
	if err := json.Unmarshal(out.Bytes(), &dryRep); err != nil {
		t.Fatalf("decode init json: %v", err)
	}
	if !dryRep.DryRun || dryRep.ManifestWritten || dryRep.Project.Author != "Env Maintainer" {
		t.Fatalf("unexpected init dry-run report: %+v", dryRep)
	}
	if len(dryRep.Project.Capabilities) != 1 || dryRep.Project.Capabilities[0] != "storage:sqlite" {
		t.Fatalf("expected storage:sqlite from bare --storage, got %v", dryRep.Project.Capabilities)
	}
	if len(dryRep.LegacySkills) != 1 || dryRep.LegacySkills[0] != "legacy-task" {
		t.Fatalf("expected legacy-task preserved, got %v", dryRep.LegacySkills)
	}

	// 2. Invalid storage engine still exits 64 with usage hint pointing to `faber init --help`.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", repo, "--storage", "mongodb", "--json",
	}, healthyDoctorDeps())
	if code != exitUsage {
		t.Fatalf("expected exit 64 for bad storage, got %d (out=%s err=%s)", code, out.String(), errBuf.String())
	}
	var usageEnv cliErrorEnvelope
	if err := json.Unmarshal(out.Bytes(), &usageEnv); err != nil || !strings.Contains(usageEnv.Error.Hint, "faber init --help") {
		t.Fatalf("unexpected usage error envelope: err=%v out=%q", err, out.String())
	}

	// 3. Apply via `adopt` alias in human mode: exits 0 even though manual checklist items remain!
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"adopt", repo, "--omarchy", "--author", "Explicit Author",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("adopt apply exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	for _, want := range []string{
		"Faber Repository Adoption (apply)",
		"  Summary: ",
		"Explicit Author",
		"Warnings:",
		"[WARN]",
		"Manual checklist",
		"[TODO]",
		"hint:",
		"Next:",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("human init output missing %q:\n%s", want, out.String())
		}
	}

	// 4. Re-running init without --force exits 1 and hints `faber update` and `--force`.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", repo, "--json",
	}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("re-init without --force exit = %d, want 1", code)
	}
	var reinitEnv cliErrorEnvelope
	if err := json.Unmarshal(out.Bytes(), &reinitEnv); err != nil || !strings.Contains(reinitEnv.Error.Hint, "faber update") {
		t.Fatalf("expected re-init hint mentioning faber update, err=%v out=%q", err, out.String())
	}

	// 5. Missing go.mod exits 1 and hints `go mod init`.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", t.TempDir(), "--json",
	}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("init missing go.mod exit = %d, want 1", code)
	}
	var noModEnv cliErrorEnvelope
	if err := json.Unmarshal(out.Bytes(), &noModEnv); err != nil || !strings.Contains(noModEnv.Error.Hint, "go mod init") {
		t.Fatalf("expected missing go.mod hint, err=%v out=%q", err, out.String())
	}

	// 6. Conflict on init without --force emits full JSON InitReport and exits 1.
	conflictRepo := filepath.Join(t.TempDir(), "conflict-cli")
	if err := os.MkdirAll(filepath.Join(conflictRepo, "specs"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(conflictRepo, "go.mod"), []byte("module example.com/conflict-cli\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(conflictRepo, "specs", "README.md"), []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", conflictRepo, "--json",
	}, healthyDoctorDeps())
	if code != exitGeneric || errBuf.Len() != 0 {
		t.Fatalf("expected conflict init exit 1 with clean stderr, got code=%d stderr=%q", code, errBuf.String())
	}
	var confRep updater.InitReport
	if err := json.Unmarshal(out.Bytes(), &confRep); err != nil || confRep.Conflicts != 1 || confRep.ManifestWritten {
		t.Fatalf("unexpected conflict init json: err=%v rep=%+v", err, confRep)
	}

	// 7. The same conflict in human mode labels the run as aborted and its tallies as planned,
	// and nothing reaches disk (neither the planned managed files nor .faber.json).
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", conflictRepo,
	}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("human conflict init exit = %d, want 1 (out=%s err=%s)", code, out.String(), errBuf.String())
	}
	if confRep.Created == 0 {
		t.Fatalf("expected the conflicting init to plan created files, got %+v", confRep)
	}
	for _, want := range []string{
		"Faber Repository Adoption (aborted: no files written)",
		fmt.Sprintf("  Planned (not applied): %d created, 0 updated, 0 unchanged, 1 conflict(s)", confRep.Created),
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("aborted init output missing %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "(apply)") || strings.Contains(out.String(), "  Summary:") {
		t.Errorf("aborted init output must not read as an applied run:\n%s", out.String())
	}
	for _, rel := range []string{".faber.json", "scripts/go-test-nonempty.sh"} {
		if _, err := os.Stat(filepath.Join(conflictRepo, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("aborted init must not write %s, stat err=%v", rel, err)
		}
	}
}

func TestCLIWizardRetriesNumberedStorageImplicationsAndAbort(t *testing.T) {
	// 1. Retry loop recovers from invalid name, invalid language, invalid bool, and invalid storage; numbered selector chooses mariadb;
	// implication hints fire for --web (api) and --omarchy (cli).
	t.Setenv("FABER_LANG", "")
	t.Setenv("FABER_DOCS_LANG", "")
	t.Setenv("FABER_SPECS_LANG", "")
	target := filepath.Join(t.TempDir(), "retry-app")
	answers := strings.Join([]string{
		"../bad",                    // invalid name attempt 1
		"retry-app",                 // valid name attempt 2
		"github.com/acme/retry-app", // module
		"Wizard retry test",         // description
		"bad_lang",                  // invalid BCP-47 language attempt 1
		"pt-br",                     // valid language attempt 2 (normalized to pt-BR)
		"maybe",                     // invalid bool attempt 1
		"n",                         // CLI = false
		"n",                         // API = false
		"y",                         // Storage = true
		"9",                         // invalid storage attempt 1
		"4",                         // numbered selection -> mariadb
		"y",                         // Web = true (implies api)
		"n",                         // Daemon = false
		"y",                         // Omarchy = true (implies cli)
		"y",                         // Proceed? = true
	}, "\n") + "\n"

	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(answers), &out, &errBuf, []string{
		"new", "--dir", target, "--git-init=false", "--interactive",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("wizard retry recovery exit = %d, err=%s out=%s", code, errBuf.String(), out.String())
	}
	for _, want := range []string{
		"Docs & specs language [en]:",
		"Language:     pt-BR",
		"1) sqlite [default]  2) postgres  3) mysql  4) mariadb",
		"--web -> enables api",
		"--omarchy -> enables cli",
		"Note: --web enables --api automatically.",
		"Note: --omarchy enables --cli automatically.",
		"Proceed? (Y/n)",
	} {
		if !strings.Contains(errBuf.String(), want) {
			t.Errorf("wizard stderr missing %q:\n%s", want, errBuf.String())
		}
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "storage", "mariadb", "store.go")); err != nil {
		t.Fatalf("expected mariadb adapter from numbered selection 4: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "api", "server.go")); err != nil {
		t.Fatalf("expected implied api layer from --web: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "cli", "cli.go")); err != nil {
		t.Fatalf("expected implied cli layer from --omarchy: %v", err)
	}

	// 2. Answering 'n' to Proceed? aborts cleanly (exit 1) without creating target dir.
	abortTarget := filepath.Join(t.TempDir(), "aborted-app")
	abortAnswers := strings.Join([]string{
		"aborted-app",
		"github.com/acme/aborted-app",
		"Aborted",
		"", // language default
		"n", "n", "n", "n", "n", "n",
		"n", // Proceed? -> no
	}, "\n") + "\n"
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(abortAnswers), &out, &errBuf, []string{
		"new", "--dir", abortTarget, "--git-init=false", "--interactive",
	}, healthyDoctorDeps())
	if code != exitGeneric {
		t.Fatalf("aborted wizard exit = %d, want %d (err=%s)", code, exitGeneric, errBuf.String())
	}
	if _, err := os.Stat(abortTarget); !os.IsNotExist(err) {
		t.Fatalf("expected aborted wizard not to create %s, stat err=%v", abortTarget, err)
	}

	// 3. Exceeding max 3 invalid attempts fails with usage exit code 64.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader("BAD1\nBAD2\nBAD3\n"), &out, &errBuf, []string{
		"new", "--interactive",
	}, healthyDoctorDeps())
	if code != exitUsage {
		t.Fatalf("3 invalid attempts exit = %d, want %d (err=%s)", code, exitUsage, errBuf.String())
	}
}

func TestCLILanguageFlagsEnvPrecedenceWizardAndInit(t *testing.T) {
	// 1. Precedence matrix on `faber new`:
	//    --docs-lang > $FABER_DOCS_LANG > --lang > $FABER_LANG > en
	//    --specs-lang > $FABER_SPECS_LANG > --lang > $FABER_LANG > en
	newCases := []struct {
		name      string
		env       map[string]string
		extraArgs []string
		wantDocs  string
		wantSpecs string
	}{
		{
			name:      "defaults to en",
			wantDocs:  "en",
			wantSpecs: "en",
		},
		{
			name:      "FABER_LANG sets both normalized",
			env:       map[string]string{"FABER_LANG": "pt-br"},
			wantDocs:  "pt-BR",
			wantSpecs: "pt-BR",
		},
		{
			name:      "flag --lang overrides FABER_LANG",
			env:       map[string]string{"FABER_LANG": "pt-BR"},
			extraArgs: []string{"--lang", "es"},
			wantDocs:  "es",
			wantSpecs: "es",
		},
		{
			name:      "FABER_DOCS_LANG overrides --lang while specs uses --lang",
			env:       map[string]string{"FABER_LANG": "fr", "FABER_DOCS_LANG": "pt-br"},
			extraArgs: []string{"--lang", "es"},
			wantDocs:  "pt-BR",
			wantSpecs: "es",
		},
		{
			name:      "FABER_SPECS_LANG overrides --lang",
			env:       map[string]string{"FABER_SPECS_LANG": "pt-br"},
			extraArgs: []string{"--lang", "en"},
			wantDocs:  "en",
			wantSpecs: "pt-BR",
		},
		{
			name:      "explicit --docs-lang and --specs-lang beat env vars",
			env:       map[string]string{"FABER_LANG": "fr", "FABER_DOCS_LANG": "de", "FABER_SPECS_LANG": "it"},
			extraArgs: []string{"--lang", "es", "--docs-lang", "en", "--specs-lang", "pt-br"},
			wantDocs:  "en",
			wantSpecs: "pt-BR",
		},
	}

	for _, tc := range newCases {
		t.Run("new/"+tc.name, func(t *testing.T) {
			t.Setenv("FABER_LANG", "")
			t.Setenv("FABER_DOCS_LANG", "")
			t.Setenv("FABER_SPECS_LANG", "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			target := filepath.Join(t.TempDir(), "lang-app")
			args := append([]string{"new", "lang-app", "--dir", target, "--dry-run", "--non-interactive", "--json"}, tc.extraArgs...)
			var out, errBuf bytes.Buffer
			code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, args, healthyDoctorDeps())
			if code != exitOK {
				t.Fatalf("exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
			}
			var res scaffold.Result
			if err := json.Unmarshal(out.Bytes(), &res); err != nil {
				t.Fatalf("decode json: %v", err)
			}
			if res.Project.DocsLang != tc.wantDocs || res.Project.SpecsLang != tc.wantSpecs {
				t.Fatalf("got (docs=%q, specs=%q), want (%q, %q)", res.Project.DocsLang, res.Project.SpecsLang, tc.wantDocs, tc.wantSpecs)
			}
		})
	}

	// 2. Invalid language flags/env exit 64 on both `new` and `init`.
	for _, badArgs := range [][]string{
		{"new", "bad-lang", "--lang", "en_US", "--non-interactive"},
		{"new", "bad-lang", "--docs-lang", "english", "--non-interactive"},
		{"new", "bad-lang", "--specs-lang", "123", "--non-interactive"},
		{"new", "bad-lang", "--lang", "", "--non-interactive"},
		{"init", t.TempDir(), "--lang", "en_US"},
		{"init", t.TempDir(), "--docs-lang", "bad_tag"},
		{"init", t.TempDir(), "--specs-lang", ""},
	} {
		var out, errBuf bytes.Buffer
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, badArgs, healthyDoctorDeps()); code != exitUsage {
			t.Errorf("args %v exit = %d, want %d (stderr=%q)", badArgs, code, exitUsage, errBuf.String())
		}
	}

	// 3. Interactive wizard honors $FABER_LANG default when user presses Enter.
	t.Setenv("FABER_LANG", "pt-br")
	t.Setenv("FABER_DOCS_LANG", "")
	t.Setenv("FABER_SPECS_LANG", "")
	wizTarget := filepath.Join(t.TempDir(), "wiz-pt")
	wizAnswers := strings.Join([]string{
		"wiz-pt",
		"github.com/acme/wiz-pt",
		"PT wizard service",
		"", // accept $FABER_LANG default [pt-BR]
		"n", "n", "n", "n", "n", "n",
		"y",
	}, "\n") + "\n"
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(wizAnswers), &out, &errBuf, []string{
		"new", "--dir", wizTarget, "--git-init=false", "--interactive",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("wizard $FABER_LANG exit = %d, err=%s", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "Docs & specs language [pt-BR]:") {
		t.Fatalf("expected wizard prompt with [pt-BR] default, got:\n%s", errBuf.String())
	}
	agentsBytes, err := os.ReadFile(filepath.Join(wizTarget, "AGENTS.md"))
	if err != nil || !strings.Contains(string(agentsBytes), "# Diretrizes do Repositório: wiz-pt") {
		t.Fatalf("expected pt-BR AGENTS.md from wizard, err=%v", err)
	}

	// 3b. A docs/specs split resolved from flags or environment skips the combined language
	// prompt, so the wizard cannot collapse it into one language.
	splitCases := []struct {
		name      string
		env       map[string]string
		extraArgs []string
	}{
		{name: "flags", extraArgs: []string{"--docs-lang", "en", "--specs-lang", "pt-br"}},
		{name: "env", env: map[string]string{"FABER_SPECS_LANG": "pt-br"}},
	}
	for _, tc := range splitCases {
		t.Run("wizard keeps split from "+tc.name, func(t *testing.T) {
			t.Setenv("FABER_LANG", "")
			t.Setenv("FABER_DOCS_LANG", "")
			t.Setenv("FABER_SPECS_LANG", "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			target := filepath.Join(t.TempDir(), "wiz-split")
			answers := strings.Join([]string{
				"wiz-split",
				"github.com/acme/wiz-split",
				"Split language service",
				"n", "n", "n", "n", "n", "n", // no language answer: the prompt is skipped
				"y",
			}, "\n") + "\n"
			args := append([]string{"new", "--dir", target, "--git-init=false", "--interactive"}, tc.extraArgs...)
			var out, errBuf bytes.Buffer
			if code := execute(context.Background(), strings.NewReader(answers), &out, &errBuf, args, healthyDoctorDeps()); code != exitOK {
				t.Fatalf("split wizard exit = %d, err=%s", code, errBuf.String())
			}
			if !strings.Contains(errBuf.String(), "Languages: docs=en, specs=pt-BR (from flags/env)") {
				t.Errorf("expected wizard to report the resolved split, got:\n%s", errBuf.String())
			}
			if strings.Contains(errBuf.String(), "Docs & specs language") {
				t.Errorf("wizard must not prompt for a combined language when docs and specs differ:\n%s", errBuf.String())
			}
			raw, err := os.ReadFile(filepath.Join(target, ".faber.json"))
			if err != nil {
				t.Fatal(err)
			}
			var written struct {
				Project struct {
					DocsLang  string `json:"docs_lang"`
					SpecsLang string `json:"specs_lang"`
				} `json:"project"`
			}
			if err := json.Unmarshal(raw, &written); err != nil {
				t.Fatalf("decode .faber.json: %v", err)
			}
			if written.Project.DocsLang != "en" || written.Project.SpecsLang != "pt-BR" {
				t.Fatalf(".faber.json langs = (%q, %q), want (en, pt-BR)", written.Project.DocsLang, written.Project.SpecsLang)
			}
		})
	}

	// 4. `faber init` precedence including preserving existing .faber.json on `--force`.
	t.Setenv("FABER_LANG", "")
	t.Setenv("FABER_DOCS_LANG", "")
	t.Setenv("FABER_SPECS_LANG", "")
	initRepo := filepath.Join(t.TempDir(), "init-lang")
	if err := os.MkdirAll(initRepo, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(initRepo, "go.mod"), []byte("module github.com/acme/init-lang\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", initRepo, "--docs-lang", "pt-br", "--specs-lang", "es", "--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("init with langs exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	var initRep updater.InitReport
	if err := json.Unmarshal(out.Bytes(), &initRep); err != nil {
		t.Fatalf("decode init json: %v", err)
	}
	if initRep.Project.DocsLang != "pt-BR" || initRep.Project.SpecsLang != "es" {
		t.Fatalf("init langs = (%q, %q), want (pt-BR, es)", initRep.Project.DocsLang, initRep.Project.SpecsLang)
	}

	// Re-init with --force and no lang flags/env preserves existing (pt-BR, es).
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", initRepo, "--force", "--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("init --force preserve exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	if err := json.Unmarshal(out.Bytes(), &initRep); err != nil {
		t.Fatalf("decode reinit json: %v", err)
	}
	if initRep.Project.DocsLang != "pt-BR" || initRep.Project.SpecsLang != "es" {
		t.Fatalf("reinit should preserve (pt-BR, es), got (%q, %q)", initRep.Project.DocsLang, initRep.Project.SpecsLang)
	}

	// Re-init with --force + FABER_LANG overrides existing .faber.json.
	t.Setenv("FABER_LANG", "fr")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"init", initRepo, "--force", "--docs-lang", "en", "--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("init --force override exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	if err := json.Unmarshal(out.Bytes(), &initRep); err != nil {
		t.Fatalf("decode override json: %v", err)
	}
	if initRep.Project.DocsLang != "en" || initRep.Project.SpecsLang != "fr" {
		t.Fatalf("expected (en, fr) from --docs-lang + FABER_LANG, got (%q, %q)", initRep.Project.DocsLang, initRep.Project.SpecsLang)
	}
}

func TestCLIANSIStylerTTYAndEnvGuards(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR", "")
	t.Setenv("TERM", "xterm-256color")

	ttyDeps := healthyDoctorDeps()
	ttyDeps.stdoutIsTTY = func() bool { return true }

	// 1. TTY human output emits ANSI styling for doctor badges.
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor"}, ttyDeps)
	if code != exitOK {
		t.Fatalf("tty doctor exit = %d, err=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "\033[") {
		t.Fatalf("expected ANSI escape codes on TTY stdout, got:\n%s", out.String())
	}

	// 2. --json on TTY emits ZERO ANSI codes.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor", "--json"}, ttyDeps)
	if code != exitOK || strings.Contains(out.String(), "\033[") {
		t.Fatalf("expected plain JSON on TTY: code=%d out=%q", code, out.String())
	}

	// 3. Piped (stdoutIsTTY=false) emits ZERO ANSI codes.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor"}, healthyDoctorDeps())
	if code != exitOK || strings.Contains(out.String(), "\033[") {
		t.Fatalf("expected plain text when piped: code=%d out=%q", code, out.String())
	}

	// 4. NO_COLOR=1, CLICOLOR=0, and TERM=dumb each disable ANSI even on TTY.
	for _, env := range []struct{ k, v string }{
		{"NO_COLOR", "1"},
		{"CLICOLOR", "0"},
		{"TERM", "dumb"},
	} {
		t.Run(env.k+"="+env.v, func(t *testing.T) {
			t.Setenv(env.k, env.v)
			var buf, ebuf bytes.Buffer
			c := execute(context.Background(), strings.NewReader(""), &buf, &ebuf, []string{"doctor"}, ttyDeps)
			if c != exitOK || strings.Contains(buf.String(), "\033[") {
				t.Fatalf("expected %s=%s to disable ANSI: code=%d out=%q", env.k, env.v, c, buf.String())
			}
		})
	}
}

func FuzzNormalizeArgs(f *testing.F) {
	seeds := []string{
		"",
		"new\x00app\x00--storage",
		"new\x00app\x00--storage\x00--api",
		"new\x00app\x00--storage\x00postgres",
		"new\x00app\x00--\x00--storage",
		"init\x00--storage\x00.",
		"init\x00--storage\x00../repo",
		"adopt\x00--storage\x00/tmp/demo",
		"check\x00--storage",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		var orig []string
		if raw != "" {
			orig = strings.Split(raw, "\x00")
		}
		snapshot := slices.Clone(orig)

		out := normalizeArgs(orig)
		if !slices.Equal(orig, snapshot) {
			t.Fatalf("normalizeArgs mutated input slice: got %v, want %v", orig, snapshot)
		}
		if len(out) != len(orig) {
			t.Fatalf("len(out)=%d, want %d", len(out), len(orig))
		}
		if len(orig) > 0 && orig[0] != "new" && orig[0] != "init" && orig[0] != "adopt" {
			if !slices.Equal(out, orig) {
				t.Fatalf("non-new/init command modified: %v -> %v", orig, out)
			}
		}
		// Arguments after "--" must remain untouched.
		if idx := slices.Index(orig, "--"); idx >= 0 {
			if !slices.Equal(out[idx:], orig[idx:]) {
				t.Fatalf("args after -- modified: %v -> %v", orig[idx:], out[idx:])
			}
		}
		// Must be idempotent.
		again := normalizeArgs(out)
		if !slices.Equal(again, out) {
			t.Fatalf("normalizeArgs not idempotent: %v -> %v -> %v", orig, out, again)
		}
	})
}

func TestCLINewNextStepsOfferSkillsLinkWithoutWritingVendorPaths(t *testing.T) {
	const skillsLinkStep = "make skills-link   # optional: link .agents/skills into .claude/skills for Claude Code"

	// 1. JSON: faber runs git init, so next_steps offers the optional link step before the baseline commit.
	target := filepath.Join(t.TempDir(), "steps-demo")
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "steps-demo", "--dir", target, "--api", "--non-interactive", "--json",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	var res scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	wantTail := []string{skillsLinkStep, `git add -A && git commit -m "chore: scaffold steps-demo with faber"`}
	if !res.GitInited || len(res.NextSteps) < 2 || !slices.Equal(res.NextSteps[len(res.NextSteps)-2:], wantTail) {
		t.Fatalf("git_inited=%v next_steps=%q, want tail %q", res.GitInited, res.NextSteps, wantTail)
	}
	if _, err := os.Lstat(filepath.Join(target, ".claude")); !os.IsNotExist(err) {
		t.Fatalf("faber new must not write under .claude/, lstat err=%v", err)
	}

	// 2. Human: without git init there is no commit step, but the optional link step is still listed.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "steps-human", "--dir", filepath.Join(t.TempDir(), "steps-human"), "--git-init=false", "--non-interactive",
	}, healthyDoctorDeps())
	if code != exitOK {
		t.Fatalf("human exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	if !strings.Contains(out.String(), "Next steps:\n") || !strings.HasSuffix(out.String(), "  "+skillsLinkStep+"\n") {
		t.Fatalf("human summary must end with the optional skills-link step:\n%s", out.String())
	}
	if strings.Contains(out.String(), "git commit") {
		t.Fatalf("human summary must not suggest a commit when git init did not run:\n%s", out.String())
	}
}

func TestCLIFindingIDColumnAlignsToLongestID(t *testing.T) {
	// assertAligned requires every finding row to start its name at one shared column,
	// at least one space after the longest ID in the listing.
	assertAligned := func(t *testing.T, output, badge string, findings []audit.Finding) {
		t.Helper()
		longest := 0
		for _, f := range findings {
			longest = max(longest, len(f.ID))
		}
		lines := strings.Split(output, "\n")
		nameCol := -1
		for _, f := range findings {
			prefix := "  [" + badge + "] " + f.ID + " "
			row := ""
			for _, line := range lines {
				if strings.HasPrefix(line, prefix) {
					row = line
					break
				}
			}
			if row == "" {
				t.Fatalf("no %s row for %q in output:\n%s", badge, f.ID, output)
			}
			col := strings.Index(row, " "+f.Name+" (") + 1
			if col <= len("  ["+badge+"] ")+longest {
				t.Fatalf("name of %q starts at column %d, not after the %d-char ID column:\n%s", f.ID, col, longest, output)
			}
			if nameCol == -1 {
				nameCol = col
			} else if col != nameCol {
				t.Fatalf("name of %q starts at column %d, want %d (misaligned):\n%s", f.ID, col, nameCol, output)
			}
		}
	}

	t.Run("check", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "align-check")
		var out, errBuf bytes.Buffer
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
			"new", "align-check", "--dir", target, "--git-init=false", "--non-interactive", "--json",
		}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("new exit = %d, err=%s", code, errBuf.String())
		}
		out.Reset()
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"check", target, "--json"}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("check --json exit = %d, out=%s", code, out.String())
		}
		var rep audit.Report
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("decode check json: %v", err)
		}
		out.Reset()
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"check", target}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("check exit = %d, out=%s", code, out.String())
		}
		assertAligned(t, out.String(), "PASS", rep.Findings)
	})

	t.Run("init checklist", func(t *testing.T) {
		repo := t.TempDir()
		if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.com/align-init\n\ngo 1.27.4\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// A root coverage profile puts the longest base rule ID into the residual checklist.
		if err := os.WriteFile(filepath.Join(repo, "coverage.out"), []byte("mode: set\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errBuf bytes.Buffer
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"init", repo, "--dry-run", "--json"}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("init --dry-run --json exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
		}
		var rep updater.InitReport
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("decode init json: %v", err)
		}
		if len(rep.Checklist) < 2 {
			t.Fatalf("expected several checklist items to compare, got %+v", rep.Checklist)
		}
		out.Reset()
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"init", repo, "--dry-run"}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("init --dry-run exit = %d, out=%s", code, out.String())
		}
		assertAligned(t, out.String(), "TODO", rep.Checklist)
	})
}

func TestCLIManagedPathColumnAlignsToLongestPath(t *testing.T) {
	const reason = "(new managed harness file)"
	// assertAligned requires every created row to start its reason at one shared
	// column, with at least one long sdlc-preview asset path among the rows.
	assertAligned := func(t *testing.T, output string, wantRows int) {
		t.Helper()
		reasonCol, rows, previewRows := -1, 0, 0
		for line := range strings.SplitSeq(output, "\n") {
			col := strings.Index(line, reason)
			if col < 0 {
				continue
			}
			rows++
			if strings.Contains(line, ".agents/skills/sdlc-preview/assets/") || strings.Contains(line, ".agents/skills/sdlc-preview/scripts/") {
				previewRows++
			}
			if reasonCol == -1 {
				reasonCol = col
			} else if col != reasonCol {
				t.Fatalf("reason starts at column %d, want %d (misaligned) in %q:\n%s", col, reasonCol, line, output)
			}
		}
		if rows < wantRows || previewRows == 0 {
			t.Fatalf("got %d created rows (%d sdlc-preview asset rows), want at least %d including a preview asset:\n%s", rows, previewRows, wantRows, output)
		}
	}

	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.com/align-paths\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. init creates every managed harness file.
	var out, errBuf bytes.Buffer
	if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"init", repo}, healthyDoctorDeps()); code != exitOK {
		t.Fatalf("init exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	harness, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatal(err)
	}
	assertAligned(t, out.String(), len(harness))

	// 2. A short and a long managed path go missing after adoption, so update recreates both.
	for _, rel := range []string{".agents/skills/sdlc-docs/SKILL.md", ".agents/skills/sdlc-preview/assets/preview-shell.html"} {
		if err := os.Remove(filepath.Join(repo, filepath.FromSlash(rel))); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	errBuf.Reset()
	if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"update", repo}, healthyDoctorDeps()); code != exitOK {
		t.Fatalf("update exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	assertAligned(t, out.String(), 2)
}

func TestCLIDoctorFailsWhenGolangciLintBuiltWithOlderGoMinor(t *testing.T) {
	// doctor runs from a subdirectory of a module whose go.mod targets go 1.27, so the
	// command must hand its working directory to doctor, which walks up to that go.mod.
	module := t.TempDir()
	goMod := filepath.Join(module, "go.mod")
	if err := os.WriteFile(goMod, []byte("module example.com/app\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	subdir := filepath.Join(module, "internal", "pkg")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(subdir)

	d := runtimeDeps{
		doctorRunner: stubDoctorRunner{
			paths: map[string]string{
				"go":            "/usr/bin/go",
				"git":           "/usr/bin/git",
				"make":          "/usr/bin/make",
				"golangci-lint": "/usr/bin/golangci-lint",
			},
			versions: map[string]string{
				"go":            "go version go1.27.4 linux/amd64",
				"git":           "git version 2.49.0",
				"make":          "GNU Make 4.4.1",
				"golangci-lint": "golangci-lint has version 2.5.0 built with go1.25.1 from abc on 2025-10-01",
			},
		},
		stdinIsTTY:  func() bool { return false },
		stdoutIsTTY: func() bool { return false },
	}
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor", "--json"}, d)
	if code != exitGeneric {
		t.Fatalf("doctor exit = %d, want %d (out=%s err=%s)", code, exitGeneric, out.String(), errBuf.String())
	}
	var rep doctor.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("decode doctor json: %v", err)
	}
	if rep.Healthy {
		t.Fatalf("expected healthy=false, got %+v", rep)
	}
	foundLint := false
	for _, c := range rep.Checks {
		if c.Name == "golangci-lint" {
			foundLint = true
			if c.Healthy || c.BuiltWith != "go1.25.1" || !strings.Contains(c.Message, "older than go1.27") || !strings.Contains(c.Message, "go.mod") || !strings.Contains(c.Message, "mise install") {
				t.Fatalf("unexpected golangci-lint check: %+v", c)
			}
		}
	}
	if !foundLint {
		t.Fatal("missing golangci-lint check in doctor report")
	}
}

func TestCLIDoctorToolNameColumnAlignsToLongestName(t *testing.T) {
	assertAligned := func(t *testing.T, output string, checks []doctor.ToolCheck) {
		t.Helper()
		longest := 0
		for _, c := range checks {
			longest = max(longest, len(c.Name))
		}
		lines := strings.Split(output, "\n")
		detailCol := -1
		for _, c := range checks {
			badge := "PASS"
			detail := c.Version
			if c.BuiltWith != "" && detail != "" {
				detail = fmt.Sprintf("%s (built with %s)", detail, c.BuiltWith)
			}
			if !c.Healthy {
				if c.Required {
					badge = "FAIL"
				} else {
					badge = "WARN"
				}
				detail = c.Message
			} else if detail == "" {
				detail = c.Message
			}
			prefix := "  [" + badge + "] " + c.Name + " "
			row := ""
			for _, line := range lines {
				if strings.HasPrefix(line, prefix) {
					row = line
					break
				}
			}
			if row == "" {
				t.Fatalf("no %s row for %q in output:\n%s", badge, c.Name, output)
			}
			col := strings.Index(row, " "+detail) + 1
			if col <= len("  ["+badge+"] ")+longest {
				t.Fatalf("detail for %q starts at column %d, not after the %d-char name column:\n%s", c.Name, col, longest, output)
			}
			if detailCol == -1 {
				detailCol = col
			} else if col != detailCol {
				t.Fatalf("detail for %q starts at column %d, want %d (misaligned):\n%s", c.Name, col, detailCol, output)
			}
		}
	}

	t.Run("real doctor report", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor", "--json"}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("doctor --json exit = %d, out=%s", code, out.String())
		}
		var rep doctor.Report
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("decode doctor json: %v", err)
		}
		out.Reset()
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"doctor"}, healthyDoctorDeps()); code != exitOK {
			t.Fatalf("doctor exit = %d, out=%s", code, out.String())
		}
		assertAligned(t, out.String(), rep.Checks)
	})

	t.Run("tool name longer than previous 14-char fixed width", func(t *testing.T) {
		rep := doctor.Report{
			Healthy: true,
			Checks: []doctor.ToolCheck{
				{Name: "go", Required: true, Installed: true, Healthy: true, Version: "go1.27.4", Message: "ok"},
				{Name: "golangci-lint-extra-long", Required: true, Installed: true, Healthy: true, Version: "2.15.0", BuiltWith: "go1.27.0", Message: "ok"},
			},
		}
		var out bytes.Buffer
		printDoctorReport(&out, rep, styler{})
		assertAligned(t, out.String(), rep.Checks)
	})
}

func TestUpgradeAssessment(t *testing.T) {
	dir := t.TempDir()
	run := func(want int, args ...string) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := execute(t.Context(), strings.NewReader(""), &out, &stderr, args, healthyDoctorDeps()); code != want {
			t.Fatalf("%v: exit %d, want %d: %s %s", args, code, want, &out, &stderr)
		}
		return out.Bytes()
	}
	run(0, "new", "sample", "--dir", dir, "--git-init=false", "--cli", "--storage=sqlite", "--json")
	path := filepath.Join(dir, ".faber.json")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := bytes.Replace(original, []byte(`"cli"`), []byte(`"daemon"`), 1)
	changed = bytes.Replace(changed, []byte(`"managed_files": {`), []byte(`"managed_files": {"retired.txt":"sha256:`+strings.Repeat("a", 64)+`",`), 1)
	makefile := "ci-fast:\nci-full: ci-fast\ndocs-check:\n\tgo test -run '^(TestDocsSidebar|TestDocsReferences)$$' ./internal/contract\n"
	for p, b := range map[string][]byte{".faber.json": changed, "retired.txt": []byte("keep"), "Makefile": []byte(makefile)} {
		if err := os.WriteFile(filepath.Join(dir, p), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var report audit.Report
	if err := json.Unmarshal(run(1, "check", dir, "--json"), &report); err != nil {
		t.Fatal(err)
	}
	if report.FailedCount != 1 || report.Assessment == nil {
		t.Fatalf("expected one empty target: %+v", report)
	}
	var preview updater.Report
	raw := run(0, "update", dir, "--dry-run", "--json")
	var wire struct {
		Assessment struct {
			Capabilities []struct {
				Rules []string `json:"rules"`
			} `json:"capabilities"`
			RetiredFiles []string `json:"retired_files"`
			Advice       []string `json:"advice"`
		} `json:"assessment"`
		PreviewOnly *bool             `json:"preview_only"`
		Checklist   []json.RawMessage `json:"checklist"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if wire.PreviewOnly == nil || *wire.PreviewOnly || len(wire.Checklist) != 1 ||
		len(wire.Assessment.Capabilities) != 3 || wire.Assessment.Capabilities[0].Rules == nil ||
		len(wire.Assessment.RetiredFiles) != 1 || len(wire.Assessment.Advice) != 1 {
		t.Fatalf("incomplete JSON assessment: %s", raw)
	}
	if err := json.Unmarshal(raw, &preview); err != nil {
		t.Fatal(err)
	}
	a := preview.Assessment
	if a == nil || len(preview.Checklist) != 1 || preview.Checklist[0].Hint == "" || preview.Checklist[0].ID != "makefile-gates" || len(a.Advice) != 1 || !slices.Equal(a.RetiredFiles, []string{"retired.txt"}) {
		t.Fatalf("missing upgrade actions: %+v", preview)
	}
	for _, v := range []*audit.Assessment{a, report.Assessment} {
		c := v.Capabilities
		if len(c) != 3 || c[0].Name != "cli" || c[0].Declared || !c[0].Inferred || c[1].Name != "daemon" || !c[1].Declared || c[1].Inferred || len(c[1].Rules) > 0 || !slices.Equal(c[2].Rules, []string{"cap-sqlite-depguard"}) {
			t.Fatalf("bad capabilities: %+v", c)
		}
	}
	for _, word := range []string{"retired.txt", "ci-fast", "no active rules", "go-test-nonempty.sh", "Keep all tests"} {
		if !strings.Contains(string(run(0, "update", dir, "--dry-run")), word) {
			t.Errorf("missing %q", word)
		}
	}
	if raw, err := os.ReadFile(path); err != nil || !bytes.Equal(raw, changed) {
		t.Fatalf("preview mutated manifest: %v", err)
	}
	run(0, "update", dir, "--force")
	for name, want := range map[string]string{"Makefile": makefile, "retired.txt": "keep"} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != want {
			t.Errorf("%s changed: %v", name, err)
		}
	}
	var initReport updater.InitReport
	if err := json.Unmarshal(run(0, "init", dir, "--force", "--dry-run", "--json"), &initReport); err != nil {
		t.Fatal(err)
	}
	if len(initReport.Checklist) != 1 || initReport.Checklist[0].Hint != preview.Checklist[0].Hint {
		t.Errorf("inconsistent hints: %+v", initReport.Checklist)
	}
	if !slices.Contains(initReport.Project.Capabilities, "daemon") || slices.Contains(initReport.Project.Capabilities, "cli") {
		t.Fatalf("lost declared intent: %+v", initReport.Project)
	}
}
