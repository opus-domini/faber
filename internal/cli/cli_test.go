package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCLIANSIStylerTTYAndEnvGuards(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR", "")
	t.Setenv("TERM", "xterm-256color")

	ttyDeps := defaultDeps()
	ttyDeps.stdoutIsTTY = func() bool { return true }

	// 1. TTY human output emits ANSI styling for check badges.
	var out, errBuf bytes.Buffer
	code := execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"check", "-C", "../.."}, ttyDeps)
	if code != exitOK {
		t.Fatalf("tty check exit = %d, err=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "\033[") {
		t.Fatalf("expected ANSI escape codes on TTY stdout, got:\n%s", out.String())
	}

	// 2. --json on TTY emits ZERO ANSI codes.
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"check", "-C", "../..", "--json"}, ttyDeps)
	if code != exitOK || strings.Contains(out.String(), "\033[") {
		t.Fatalf("expected plain JSON on TTY: code=%d out=%q", code, out.String())
	}

	// 3. Piped (stdoutIsTTY=false) emits ZERO ANSI codes.
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"check", "-C", "../.."}, defaultDeps())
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
			c := execute(t.Context(), strings.NewReader(""), &buf, &ebuf, []string{"check", "-C", "../.."}, ttyDeps)
			if c != exitOK || strings.Contains(buf.String(), "\033[") {
				t.Fatalf("expected %s=%s to disable ANSI: code=%d out=%q", env.k, env.v, c, buf.String())
			}
		})
	}
}

func cliResult(t *testing.T, code int, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	got := execute(t.Context(), strings.NewReader(""), &out, &diag, args, defaultDeps())
	if got != code {
		t.Fatalf("%v: exit=%d want %d %s %s", args, got, code, out.String(), diag.String())
	}
	if slices.Contains(args, "--json") && (!json.Valid(out.Bytes()) || diag.Len() > 0) {
		t.Fatalf("JSON %v: %s %s", args, out.String(), diag.String())
	}
	return out.String()
}
func TestHarnessCLI(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", "")
	t.Setenv("FABER_LANG", "pt-br")
	t.Setenv("FABER_DOCS_LANG", "en")
	t.Setenv("FABER_SPECS_LANG", "")
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".work/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"unknown"}, {"init", "-C", dir, "--lang", "_"}, {"init", "--force"}, {"init", "."}, {"update", "--unknown"}} {
		cliResult(t, 64, append(args, "--json")...)
	}
	for _, cmd := range []string{"init", "check", "update", "version"} {
		cliResult(t, 0, cmd, "--help")
	}
	cliResult(t, 0, "--help")
	cliResult(t, 0, "completion", "bash")
	cliResult(t, 0, "version", "--json")
	cliResult(t, 1, "check", "-C", dir, "--json")
	cliResult(t, 1, "update", "-C", dir, "--json")
	s := cliResult(t, 0, "init", "-C", dir, "--dry-run", "--json")
	if !strings.Contains(s, `"specs_lang": "pt-BR"`) || !strings.Contains(s, `"docs_lang": "en"`) {
		t.Fatal(s)
	}
	cliResult(t, 0, "init", "-C", dir)
	cliResult(t, 0, "init", "-C", dir, "--json")
	cliResult(t, 0, "check", "-C", dir)
	cliResult(t, 0, "update", "-C", dir)
	if err := os.WriteFile(filepath.Join(dir, "specs/README.md"), []byte("local"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"init", "check", "update"} {
		cliResult(t, 1, cmd, "-C", dir)
		cliResult(t, 1, cmd, "-C", dir, "--json")
	}
	cliResult(t, 0, "update", "-C", dir, "--force")
}

// A flag value spelled like the output flag stays a value, for every flag any
// command declares. The list is read from the command tree, never repeated here.
func TestOutputFlagOrdering(t *testing.T) {
	root := newRoot(defaultDeps())
	for _, tc := range []struct{ args, want []string }{
		{[]string{"status", "--json"}, []string{"--json", "status"}},
		{[]string{"-C", "--json", "check", "--json=true"}, []string{"--json=true", "-C", "--json", "check"}},
		{[]string{"plan", "record", "x", "--evidence", "--json", "--json"}, []string{"--json", "plan", "record", "x", "--evidence", "--json"}},
		{[]string{"adr", "new", "x", "--title", "--json"}, []string{"adr", "new", "x", "--title", "--json"}},
		{[]string{"docs", "serve", "--port", "--json"}, []string{"docs", "serve", "--port", "--json"}},
		{[]string{"spec", "new", "x", "--dry-run", "--json"}, []string{"--json", "spec", "new", "x", "--dry-run"}},
		{[]string{"spec", "show", "--", "--json"}, []string{"spec", "show", "--", "--json"}},
	} {
		if got := outputFlagsFirst(root, tc.args); !slices.Equal(got, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.args, got, tc.want)
		}
	}
	prepareWorkflow(t, true)
	plan := cliResult(t, 0, "plan", "show", workflowID)
	var out, diag bytes.Buffer
	args := []string{"plan", "record", workflowID, "--done", "M01.TASK01,M01.VAL01", "--expect", digest(plan),
		"--phase", "local", "--revision", "working-diff", "--dry-run", "--evidence", "--json"}
	if code := execute(t.Context(), strings.NewReader(""), &out, &diag, args, defaultDeps()); code != exitOK ||
		json.Valid(out.Bytes()) || !strings.Contains(out.String(), "· --json") {
		t.Fatalf("exit=%d %s %s", code, out.String(), diag.String())
	}
}
