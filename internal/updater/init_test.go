package updater_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/pkg/faber"
)

func boolPtr(v bool) *bool       { return &v }
func stringPtr(v string) *string { return &v }

func seedAllowlistBrownfieldRepo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "brownfield-sim")
	files := map[string]string{
		"go.mod":                                "module github.com/acme/brownfield-sim\n\ngo 1.27.4\n",
		"mise.toml":                             "[tools]\ngo = \"1.27.4\"\n",
		".golangci.yml":                         "version: \"2\"\nlinters:\n  enable:\n    - depguard\n",
		"Makefile":                              "ci-fast: docs-check\nci-full: ci-fast\ndocs-check:\n\tgo test ./internal/contract\n",
		".github/workflows/ci.yml":              "name: CI\njobs:\n  ci:\n    steps:\n      - run: make ci-fast\n",
		"AGENTS.md":                             "# Guidelines\n",
		".gitignore":                            "*\n!/.gitignore\n!/cmd\n!/internal\n!/scripts\n",
		"docs/.nojekyll":                        "",
		"docs/index.html":                       "<!doctype html>\n",
		"docs/_sidebar.md":                      "- [Home](/)\n",
		"internal/cli/cli.go":                   "package cli\n",
		"internal/omarchy/plugin/manifest.json": `{"id":"acme.brownfield-sim"}`,
		".agents/skills/make-analysis/SKILL.md": "# legacy analysis\n",
		".agents/skills/make-plan/SKILL.md":     "# legacy plan\n",
		"cmd/brownfield-sim/main.go":            "package main\nfunc main() {}\n",
	}
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestInitBrownfieldAllowlistDryRunApplyAndReinit(t *testing.T) {
	dir := seedAllowlistBrownfieldRepo(t)

	// Dry-run previews 13 created files, legacy skills, allowlist gitignore warning, and exact 1 manual checklist item (ci-workflow).
	dry, err := updater.Init(dir, updater.InitOptions{
		DryRun:    true,
		Omarchy:   boolPtr(true),
		Author:    "Platform Team",
		DocsLang:  "pt-br",
		SpecsLang: "es",
	})
	if err != nil {
		t.Fatalf("Init(dry-run): %v", err)
	}
	if !dry.DryRun || dry.ManifestWritten || dry.Created != 13 || dry.Conflicts != 0 {
		t.Fatalf("unexpected dry-run report: %+v", dry)
	}
	if !slices.Equal(dry.Project.Capabilities, []string{"cli", "omarchy"}) {
		t.Fatalf("dry-run capabilities = %v, want [cli omarchy]", dry.Project.Capabilities)
	}
	if dry.Project.Author != "Platform Team" {
		t.Fatalf("dry-run author = %q, want Platform Team", dry.Project.Author)
	}
	if dry.Project.DocsLang != "pt-BR" || dry.Project.SpecsLang != "es" {
		t.Fatalf("dry-run langs = (%q, %q), want (pt-BR, es)", dry.Project.DocsLang, dry.Project.SpecsLang)
	}
	if !slices.Equal(dry.LegacySkills, []string{"make-analysis", "make-plan"}) {
		t.Fatalf("legacy_skills = %v, want [make-analysis make-plan]", dry.LegacySkills)
	}
	if len(dry.Warnings) != 2 {
		t.Fatalf("expected 2 warnings (legacy skills + allowlist gitignore), got %v", dry.Warnings)
	}
	// The legacy-skill advisory names the preserved skills, states that faber never manages them,
	// and asks to remove only duplicates of sdlc-* skills (custom skills are a supported extension point).
	skillWarning := dry.Warnings[0]
	for _, want := range []string{
		"preserved in .agents/skills/: make-analysis, make-plan",
		"faber never manages them",
		"remove only those that duplicate an sdlc-* skill",
	} {
		if !strings.Contains(skillWarning, want) {
			t.Fatalf("legacy-skill warning %q missing %q", skillWarning, want)
		}
	}
	if strings.Contains(skillWarning, "remove manually") || strings.Contains(skillWarning, "after migrating") {
		t.Fatalf("legacy-skill warning must not ask to remove every custom skill: %q", skillWarning)
	}
	if dry.AuditPassed || len(dry.Checklist) != 1 || dry.Checklist[0].ID != "ci-workflow" {
		t.Fatalf("expected 1 residual checklist item (ci-workflow), got passed=%v checklist=%+v", dry.AuditPassed, dry.Checklist)
	}
	if _, statErr := os.Stat(filepath.Join(dir, manifest.FileName)); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("dry-run must not write .faber.json, stat err=%v", statErr)
	}

	// Real apply writes all 13 harness files + .faber.json while preserving business code and legacy skills.
	applied, err := updater.Init(dir, updater.InitOptions{
		Omarchy:   boolPtr(true),
		Author:    "Platform Team",
		DocsLang:  "pt-br",
		SpecsLang: "es",
	})
	if err != nil {
		t.Fatalf("Init(apply): %v", err)
	}
	if applied.DryRun || !applied.ManifestWritten || applied.Created != 13 || applied.Conflicts != 0 {
		t.Fatalf("unexpected apply report: %+v", applied)
	}
	if applied.Project.DocsLang != "pt-BR" || applied.Project.SpecsLang != "es" {
		t.Fatalf("apply langs = (%q, %q), want (pt-BR, es)", applied.Project.DocsLang, applied.Project.SpecsLang)
	}
	if applied.AuditPassed || len(applied.Checklist) != 1 || applied.Checklist[0].ID != "ci-workflow" {
		t.Fatalf("expected 1 residual checklist item after apply, got %+v", applied.Checklist)
	}
	wantNext := "Resolve the 1 manual checklist item(s) above, then run `faber check` to confirm that every audit rule passes"
	if !slices.Equal(applied.NextActions, []string{wantNext}) {
		t.Fatalf("next_actions after apply with residual items = %q, want [%q]", applied.NextActions, wantNext)
	}
	// Legacy skills and business code must remain untouched.
	for _, preserved := range []string{
		".agents/skills/make-analysis/SKILL.md",
		".agents/skills/make-plan/SKILL.md",
		"cmd/brownfield-sim/main.go",
		".gitignore",
	} {
		if _, statErr := os.Stat(filepath.Join(dir, filepath.FromSlash(preserved))); statErr != nil {
			t.Fatalf("expected %s to be preserved: %v", preserved, statErr)
		}
	}

	// Re-running Init without --force must refuse because .faber.json already exists.
	if _, err := updater.Init(dir, updater.InitOptions{}); err == nil || !strings.Contains(err.Error(), ".faber.json already exists") {
		t.Fatalf("expected already-initialized error, got %v", err)
	}

	// Re-running Init with --force succeeds, marks Reinitialized=true, preserves custom author and locales,
	// and honors tri-state capability overrides (disable cli, enable daemon, set storage=postgres, disable omarchy).
	reinit, err := updater.Init(dir, updater.InitOptions{
		Force:   true,
		CLI:     boolPtr(false),
		Daemon:  boolPtr(true),
		Storage: stringPtr("postgres"),
		Omarchy: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("Init(--force reinit): %v", err)
	}
	if !reinit.Reinitialized || !reinit.ManifestWritten || reinit.Conflicts != 0 {
		t.Fatalf("unexpected reinit report: %+v", reinit)
	}
	if reinit.Project.Author != "Platform Team" {
		t.Fatalf("expected reinit to preserve custom author, got %q", reinit.Project.Author)
	}
	if reinit.Project.DocsLang != "pt-BR" || reinit.Project.SpecsLang != "es" {
		t.Fatalf("expected reinit to preserve existing locales (pt-BR, es), got (%q, %q)", reinit.Project.DocsLang, reinit.Project.SpecsLang)
	}
	if !slices.Equal(reinit.Project.Capabilities, []string{"storage:postgres", "daemon"}) {
		t.Fatalf("reinit capabilities = %v, want [storage:postgres daemon]", reinit.Project.Capabilities)
	}

	// Re-running Init with --force and explicit DocsLang overrides docs_lang while preserving specs_lang.
	reinitOverride, err := updater.Init(dir, updater.InitOptions{
		Force:    true,
		DocsLang: "en",
	})
	if err != nil {
		t.Fatalf("Init(--force override docs_lang): %v", err)
	}
	if reinitOverride.Project.DocsLang != "en" || reinitOverride.Project.SpecsLang != "es" {
		t.Fatalf("expected (en, es) after docs_lang override, got (%q, %q)", reinitOverride.Project.DocsLang, reinitOverride.Project.SpecsLang)
	}
}

func TestInitAllOrNothingOnConflictAndForceAdoption(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "conflict-repo")
	if err := os.MkdirAll(filepath.Join(dir, "specs"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/conflict-repo\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Pre-existing divergent specs/README.md; other 12 harness files are missing.
	if err := os.WriteFile(filepath.Join(dir, "specs", "README.md"), []byte("# custom specs\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Without --force: must NOT write ANY of the 12 missing files or .faber.json (all-or-nothing!).
	rep, err := updater.Init(dir, updater.InitOptions{})
	if err != nil {
		t.Fatalf("Init(conflict): %v", err)
	}
	if rep.Conflicts != 1 || rep.Created != 12 || rep.ManifestWritten {
		t.Fatalf("unexpected conflict report: %+v", rep)
	}
	if _, err := os.Stat(filepath.Join(dir, manifest.FileName)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("conflict init must not write .faber.json, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "scripts", "go-test-nonempty.sh")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("all-or-nothing violation: missing harness file was written despite conflict")
	}
	// Also verify missing docs/_sidebar.md advisory warning is emitted.
	foundSidebarWarn := false
	for _, w := range rep.Warnings {
		if strings.Contains(w, "docs/_sidebar.md") {
			foundSidebarWarn = true
		}
	}
	if !foundSidebarWarn {
		t.Fatalf("expected missing docs/_sidebar.md warning, got %v", rep.Warnings)
	}

	// With --force: creates 12, overwrites 1, writes .faber.json cleanly.
	forced, err := updater.Init(dir, updater.InitOptions{
		Force:  true,
		Module: "github.com/acme/custom-mod",
		Web:    boolPtr(true),
	})
	if err != nil {
		t.Fatalf("Init(--force): %v", err)
	}
	if forced.Conflicts != 0 || forced.Created != 12 || forced.Updated != 1 || !forced.ManifestWritten {
		t.Fatalf("unexpected forced init report: %+v", forced)
	}
	if forced.Project.Module != "github.com/acme/custom-mod" {
		t.Fatalf("module override = %q, want github.com/acme/custom-mod", forced.Project.Module)
	}
	if !slices.Equal(forced.Project.Capabilities, []string{"api", "web"}) {
		t.Fatalf("web override should imply api: got %v", forced.Project.Capabilities)
	}

	// Subsequent `faber update` is strictly idempotent.
	upd, err := updater.Update(dir, updater.Options{})
	if err != nil {
		t.Fatalf("Update after Init: %v", err)
	}
	if upd.Created != 0 || upd.Updated != 0 || upd.Conflicts != 0 || upd.ManifestUpdated {
		t.Fatalf("expected idempotent update after init, got %+v", upd)
	}

	// Sanity check audit sees .faber.json cleanly.
	auditRep, err := audit.Check(dir)
	if err != nil {
		t.Fatalf("audit.Check: %v", err)
	}
	for _, f := range auditRep.Findings {
		if f.ID == "faber-manifest" && !f.Passed {
			t.Fatalf("expected faber-manifest to pass after init, got %+v", f)
		}
	}
}

func TestInitGuardrailsMissingGoModSymlinksAndValidation(t *testing.T) {
	// 1. Validation errors wrap ErrUsage (exit 64).
	for _, opts := range []updater.InitOptions{
		{Module: "../bad-mod"},
		{Author: "bad\nauthor"},
		{DocsLang: "en_US"},
		{DocsLang: "   "},
		{SpecsLang: "english"},
		{Storage: stringPtr("mongodb")},
	} {
		if _, err := updater.Init(t.TempDir(), opts); !errors.Is(err, faber.ErrUsage) {
			t.Fatalf("Init(%+v): got err=%v, want ErrUsage", opts, err)
		}
	}

	// 2. Directory without go.mod is refused.
	emptyDir := t.TempDir()
	if _, err := updater.Init(emptyDir, updater.InitOptions{}); err == nil || !strings.Contains(err.Error(), "no go.mod found") {
		t.Fatalf("expected missing go.mod error, got %v", err)
	}

	// 3. Symlinked go.mod is refused.
	symGoModDir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.mod")
	if err := os.WriteFile(outside, []byte("module example.com/x\n\ngo 1.27.4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(symGoModDir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Init(symGoModDir, updater.InitOptions{}); err == nil {
		t.Fatal("expected symlinked go.mod to be refused")
	}

	// 4. Symlinked .faber.json is refused even with --force.
	symManifestDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(symManifestDir, "go.mod"), []byte("module example.com/x\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(symManifestDir, manifest.FileName)); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Init(symManifestDir, updater.InitOptions{Force: true}); err == nil {
		t.Fatal("expected symlinked .faber.json to be refused even with --force")
	}

	// 5. Ancestor symlink directory at .agents is refused even with --force.
	symAgentsDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(symAgentsDir, "go.mod"), []byte("module example.com/x\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(symAgentsDir, ".agents")); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Init(symAgentsDir, updater.InitOptions{Force: true}); err == nil {
		t.Fatal("expected symlinked .agents directory to be refused")
	}
}

func TestInitAdvisesOnLegacyRootEphemeralDirsWithoutMovingThem(t *testing.T) {
	dir := seedAllowlistBrownfieldRepo(t)
	refsMarker := filepath.Join(dir, ".refs", "keep.txt")
	notesMarker := filepath.Join(dir, ".notes", "scratch.md")
	for _, p := range []string{refsMarker, notesMarker} {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("precious\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	rep, err := updater.Init(dir, updater.InitOptions{DryRun: true, Omarchy: boolPtr(true)})
	if err != nil {
		t.Fatalf("Init(dry-run): %v", err)
	}
	foundAdvisory := false
	for _, w := range rep.Warnings {
		if strings.Contains(w, ".refs/") && strings.Contains(w, ".notes/") && strings.Contains(w, ".work/") {
			foundAdvisory = true
		}
	}
	if !foundAdvisory {
		t.Fatalf("expected legacy root ephemeral dir migration warning, got %v", rep.Warnings)
	}
	for _, p := range []string{refsMarker, notesMarker} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected legacy file %s to remain untouched: %v", p, err)
		}
	}
}

func TestInitAdvisesOnAllowlistAgentsMDAndDuplicateDocsSidebarTest(t *testing.T) {
	dir := seedAllowlistBrownfieldRepo(t)
	// Allowlist .gitignore tracks .faber.json, .agents, and specs, but omits !/AGENTS.md.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n!/.faber.json\n!/.agents\n!/specs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Pre-existing duplicate TestDocsSidebar in internal/contract/contract_test.go.
	contractDir := filepath.Join(dir, "internal", "contract")
	if err := os.MkdirAll(contractDir, 0o750); err != nil {
		t.Fatal(err)
	}
	dupTest := "package contract_test\n\nimport \"testing\"\n\nfunc TestDocsSidebar(t *testing.T) {}\n"
	if err := os.WriteFile(filepath.Join(contractDir, "contract_test.go"), []byte(dupTest), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := updater.Init(dir, updater.InitOptions{DryRun: true, Omarchy: boolPtr(true)})
	if err != nil {
		t.Fatalf("Init(dry-run): %v", err)
	}
	foundAgentsMD := false
	foundDuplicate := false
	for _, w := range rep.Warnings {
		if strings.Contains(w, "!/AGENTS.md") {
			foundAgentsMD = true
		}
		if strings.Contains(w, "internal/contract/contract_test.go") && strings.Contains(w, "TestDocsSidebar") {
			foundDuplicate = true
		}
	}
	if !foundAgentsMD {
		t.Fatalf("expected allowlist warning mentioning !/AGENTS.md, got %v", rep.Warnings)
	}
	if !foundDuplicate {
		t.Fatalf("expected duplicate TestDocsSidebar warning, got %v", rep.Warnings)
	}

	// Once !/AGENTS.md is added and duplicate is only in a comment, both warnings disappear.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n!/.faber.json\n!/AGENTS.md\n!/.agents\n!/specs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contractDir, "contract_test.go"), []byte("package contract_test\n// func TestDocsSidebar(t *testing.T) {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	clean, err := updater.Init(dir, updater.InitOptions{DryRun: true, Omarchy: boolPtr(true)})
	if err != nil {
		t.Fatalf("Init(clean dry-run): %v", err)
	}
	for _, w := range clean.Warnings {
		if strings.Contains(w, "!/AGENTS.md") || strings.Contains(w, "TestDocsSidebar") {
			t.Fatalf("unexpected residual warning after fixing allowlist and duplicate: %v", clean.Warnings)
		}
	}
}

func TestReinitPreservesCapabilityExclusions(t *testing.T) {
	dir := seedAllowlistBrownfieldRepo(t)
	initial, err := updater.Init(dir, updater.InitOptions{
		Web: boolPtr(true), API: boolPtr(false), Omarchy: boolPtr(true), CLI: boolPtr(false),
	})
	if err != nil || !slices.Equal(initial.Project.Capabilities, []string{"web", "omarchy"}) {
		t.Fatalf("unexpected adoption: %+v, %v", initial.Project, err)
	}
	for _, dryRun := range []bool{true, false} {
		got, err := updater.Init(dir, updater.InitOptions{DryRun: dryRun, Force: true})
		if err != nil || !slices.Equal(got.Project.Capabilities, initial.Project.Capabilities) {
			t.Fatalf("dry run %t lost explicit exclusions: %+v, %v", dryRun, got.Project, err)
		}
	}
	forced, err := updater.Init(dir, updater.InitOptions{Force: true, Web: boolPtr(true)})
	if err != nil || !slices.Equal(forced.Project.Capabilities, []string{"api", "web", "omarchy"}) {
		t.Fatalf("expected only the requested web implication: %+v, %v", forced.Project, err)
	}
}
