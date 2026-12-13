package templates_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

func TestCheckPreviewScript(t *testing.T) {
	files, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatalf("CanonicalHarnessFiles: %v", err)
	}
	byPath := map[string]templates.File{}
	for _, f := range files {
		byPath[f.Path] = f
	}

	scriptAsset, ok := byPath[".agents/skills/faber-preview/scripts/check-preview.sh"]
	if !ok {
		t.Fatal("missing check-preview.sh canonical asset")
	}
	shellAsset, ok := byPath[".agents/skills/faber-preview/assets/preview-shell.html"]
	if !ok {
		t.Fatal("missing preview-shell.html canonical asset")
	}

	repoDir := t.TempDir()
	scriptPath := filepath.Join(repoDir, ".agents", "skills", "faber-preview", "scripts", "check-preview.sh")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(scriptPath, scriptAsset.Content, 0o755); err != nil {
		t.Fatal(err)
	}

	runGuard := func(args ...string) (string, int) {
		t.Helper()
		cmd := exec.CommandContext(context.Background(), scriptPath, args...)
		cmd.Dir = repoDir
		out, runErr := cmd.CombinedOutput()
		if runErr == nil {
			return string(out), 0
		}
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			return string(out), exitErr.ExitCode()
		}
		t.Fatalf("exec check-preview.sh: %v", runErr)
		return "", -1
	}

	t.Run("usage error exits 64", func(t *testing.T) {
		out, code := runGuard()
		if code != 64 || !strings.Contains(out, "Usage:") {
			t.Fatalf("got code=%d out=%q, want code=64 with Usage", code, out)
		}
	})

	// The shell is a starting point: copied as it ships, its banner names no record yet, and
	// the guard says so. With the source named and nothing else changed, it passes.
	t.Run("preview-shell.html passes once its banner names the source record", func(t *testing.T) {
		const placeholder = "specs/{YYYY-MM}/{DD}-{slug}/plan.md"
		shell := string(shellAsset.Content)
		if strings.Count(shell, placeholder) != 1 {
			t.Fatalf("preview-shell.html must show the placeholder source %q exactly once", placeholder)
		}
		target := filepath.Join(repoDir, ".work", "tmp", "previews", "auth-flow", "ui.html")
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, shellAsset.Content, 0o644); err != nil {
			t.Fatal(err)
		}
		out, code := runGuard(".work/tmp/previews/auth-flow/ui.html")
		if code != 1 || !strings.HasPrefix(out, "FAIL: the banner still shows the placeholder source. Name the record this preview comes from: ") {
			t.Fatalf("expected the untouched shell to be refused, got code=%d out=%q", code, out)
		}
		named := strings.Replace(shell, placeholder, "specs/2026-12/13-auth-flow/plan.md", 1)
		if err := os.WriteFile(target, []byte(named), 0o644); err != nil {
			t.Fatal(err)
		}
		out, code = runGuard(".work/tmp/previews/auth-flow/ui.html")
		if code != 0 || !strings.HasPrefix(out, "OK: file://") || !strings.HasSuffix(strings.TrimSpace(out), "/.work/tmp/previews/auth-flow/ui.html") {
			t.Fatalf("expected pass with file:// URL, got code=%d out=%q", code, out)
		}
	})

	t.Run("flat preview with local img and anchor link passes", func(t *testing.T) {
		target := filepath.Join(repoDir, ".work", "tmp", "previews", "logos.html")
		content := `<!DOCTYPE html><html><body>
<header data-faber-preview="non-authoritative"></header>
<img src="01-logo.png" alt="local" />
<a href="https://example.com/docs">external reference link</a>
</body></html>`
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		out, code := runGuard(".work/tmp/previews/logos.html")
		if code != 0 || !strings.HasPrefix(out, "OK: file://") {
			t.Fatalf("expected pass for flat preview with local img and anchor, got code=%d out=%q", code, out)
		}
	})

	negativeCases := []struct {
		name    string
		relPath string
		content string
		wantMsg string
	}{
		{
			name:    "outside previews directory",
			relPath: "specs/2026-12/07-demo/preview.html",
			content: string(shellAsset.Content),
			wantMsg: "must live inside .work/tmp/previews/",
		},
		{
			name:    "wrong extension inside previews",
			relPath: ".work/tmp/previews/demo/notes.txt",
			content: string(shellAsset.Content),
			wantMsg: "end in .html or .htm",
		},
		{
			name:    "missing non-authoritative banner",
			relPath: ".work/tmp/previews/demo/no-banner.html",
			content: "<!DOCTYPE html><html><body><h1>Hi</h1></body></html>",
			wantMsg: "missing required banner marker",
		},
		{
			name:    "external CDN script blocked",
			relPath: ".work/tmp/previews/demo/cdn-script.html",
			content: `<html><head><script src="https://cdn.example.com/app.js"></script></head><body data-faber-preview="non-authoritative"></body></html>`,
			wantMsg: "external <script src=...>",
		},
		{
			name:    "external stylesheet link blocked",
			relPath: ".work/tmp/previews/demo/cdn-link.html",
			content: `<html><head><link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter" /></head><body data-faber-preview="non-authoritative"></body></html>`,
			wantMsg: "external <link href=...>",
		},
		{
			name:    "external CSS import blocked",
			relPath: ".work/tmp/previews/demo/css-import.html",
			content: `<html><head><style>@import url("https://cdn.example.com/theme.css");</style></head><body data-faber-preview="non-authoritative"></body></html>`,
			wantMsg: "external CSS @import",
		},
		{
			name:    "ES module script blocked for file:// CORS",
			relPath: ".work/tmp/previews/demo/esm.html",
			content: `<html><body data-faber-preview="non-authoritative"><script type="module">console.log(1)</script></body></html>`,
			wantMsg: `type="module"`,
		},
		{
			name:    "fetch call blocked",
			relPath: ".work/tmp/previews/demo/fetch.html",
			content: `<html><body data-faber-preview="non-authoritative"><script>fetch("/api/status")</script></body></html>`,
			wantMsg: "network fetch/XMLHttpRequest",
		},
		{
			name:    "XMLHttpRequest blocked",
			relPath: ".work/tmp/previews/demo/xhr.html",
			content: `<html><body data-faber-preview="non-authoritative"><script>new XMLHttpRequest()</script></body></html>`,
			wantMsg: "network fetch/XMLHttpRequest",
		},
	}

	for _, tc := range negativeCases {
		t.Run(tc.name, func(t *testing.T) {
			full := filepath.Join(repoDir, filepath.FromSlash(tc.relPath))
			if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			out, code := runGuard(tc.relPath)
			if code != 1 || !strings.Contains(out, tc.wantMsg) {
				t.Fatalf("got code=%d out=%q, want code=1 containing %q", code, out, tc.wantMsg)
			}
		})
	}

	t.Run("symlink preview rejected", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "real.html")
		if err := os.WriteFile(outside, shellAsset.Content, 0o600); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(repoDir, ".work", "tmp", "previews", "demo", "link.html")
		if err := os.Symlink(outside, link); err != nil {
			t.Fatal(err)
		}
		out, code := runGuard(".work/tmp/previews/demo/link.html")
		if code != 1 || !strings.Contains(out, "symlink") {
			t.Fatalf("expected symlink rejection, got code=%d out=%q", code, out)
		}
	})

	t.Run("dotdot traversal outside previews rejected", func(t *testing.T) {
		escaped := filepath.Join(repoDir, "escaped.html")
		if err := os.WriteFile(escaped, shellAsset.Content, 0o644); err != nil {
			t.Fatal(err)
		}
		out, code := runGuard(".work/tmp/previews/../../../escaped.html")
		if code != 1 || !strings.Contains(out, "must live inside .work/tmp/previews/") {
			t.Fatalf("expected traversal rejection, got code=%d out=%q", code, out)
		}
	})
}
