package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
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

// cliError runs a command that must stop with exit 1 and returns what it told the person
// on stderr.
func cliError(t *testing.T, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	if got := execute(t.Context(), strings.NewReader(""), &out, &diag, args, defaultDeps()); got != 1 || out.Len() > 0 {
		t.Fatalf("%v: exit=%d want 1 %s %s", args, got, out.String(), diag.String())
	}
	return diag.String()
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
	cliResult(t, 0, "check", "-C", dir)
	cliResult(t, 0, "update", "-C", dir)
	if out := cliResult(t, 0, "config", "show", "-C", dir); out != "docs-lang   en\nspecs-lang  pt-BR\n" {
		t.Fatal(out)
	}
	if err := os.WriteFile(filepath.Join(dir, "specs/README.md"), []byte("local"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"check", "update"} {
		cliResult(t, 1, cmd, "-C", dir)
		cliResult(t, 1, cmd, "-C", dir, "--json")
	}
	cliResult(t, 0, "update", "-C", dir, "--force")
}

// A project is adopted once. A second init changes nothing and says so, and the hint is
// the command for what the person was trying to do.
func TestInitRunsOnce(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--specs-lang", "pt-BR")
	stored, err := os.ReadFile(".faber.json")
	if err != nil {
		t.Fatal(err)
	}
	const verify = "Error: this project already uses Faber\nHint: Run `faber check` to verify it\n"
	const change = "Error: this project already uses Faber\nHint: Run `faber config set` with the same language flags to change them\n"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"init"}, verify},
		{[]string{"init", "--dry-run"}, verify},
		{[]string{"init", "--docs-lang", "es"}, change},
		{[]string{"init", "--lang", "es", "--dry-run"}, change},
	} {
		if got := cliError(t, tc.args...); got != tc.want {
			t.Fatalf("%v:\n got: %q\nwant: %q", tc.args, got, tc.want)
		}
		assertFile(t, ".faber.json", string(stored))
	}
	// A new clone has no .work/, and init is still not the command that prepares it.
	if err := os.RemoveAll(".work"); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 1, "init")
	assertMissing(t, ".work")
	if out := cliResult(t, 1, "init", "--json"); !strings.Contains(out, `"code": "operational_error"`) || !strings.Contains(out, `"message": "this project already uses Faber"`) {
		t.Fatal(out)
	}
	// A hint for another directory names it.
	t.Chdir(t.TempDir())
	const dir = "other project"
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "-C", dir, "init")
	if out := cliError(t, "-C", dir, "init"); !strings.Contains(out, "Hint: Run `faber -C 'other project' check` to verify it\n") {
		t.Fatal(out)
	}
}

// Settings have their own commands: show prints them, set changes them and nothing else.
func TestConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	// The environment chooses defaults for an adoption only. It never changes a stored setting.
	t.Setenv("FABER_LANG", "fr")
	for _, args := range [][]string{{"config", "show"}, {"config", "set", "--lang", "es"}} {
		if out := cliError(t, args...); !strings.Contains(out, "missing .faber.json") || !strings.Contains(out, "Run `faber init` to adopt this project") {
			t.Fatalf("%v: %s", args, out)
		}
	}
	assertMissing(t, ".faber.json")
	cliResult(t, 0, "init", "--lang", "en")
	if out := cliResult(t, 0, "config", "show"); out != "docs-lang   en\nspecs-lang  en\n" {
		t.Fatal(out)
	}
	var shown manifest.ProjectInfo
	if err := json.Unmarshal([]byte(cliResult(t, 0, "config", "show", "--json")), &shown); err != nil || shown != (manifest.ProjectInfo{DocsLang: "en", SpecsLang: "en"}) {
		t.Fatalf("%+v %v", shown, err)
	}

	stored, err := os.ReadFile(".faber.json")
	if err != nil {
		t.Fatal(err)
	}
	// Nothing to set, a tag that is no language and a stray argument are usage errors.
	for _, args := range [][]string{{"config", "set"}, {"config", "set", "--docs-lang", "brazilian portuguese"}, {"config", "set", "--lang", "_"},
		{"config", "set", "pt-BR"}, {"config", "show", "docs-lang"}, {"config", "get"}, {"config", "set", "--docs-lang", ""}} {
		cliResult(t, 64, args...)
		assertFile(t, ".faber.json", string(stored))
	}
	if out := cliResult(t, 0, "config", "set", "--docs-lang", "pt-br", "--dry-run"); !strings.Contains(out, "\n  Would update  docs-lang  en → pt-BR\nDry run. No files written.\nHint: Run `faber config set --docs-lang pt-br` to apply\n") {
		t.Fatal(out)
	}
	assertFile(t, ".faber.json", string(stored))

	var change struct {
		DryRun, Changed   bool
		Previous, Project manifest.ProjectInfo
	}
	if err := json.Unmarshal([]byte(cliResult(t, 0, "config", "set", "--docs-lang", "pt-br", "--json")), &change); err != nil {
		t.Fatal(err)
	}
	if change.DryRun || !change.Changed || change.Previous.DocsLang != "en" || change.Project != (manifest.ProjectInfo{DocsLang: "pt-BR", SpecsLang: "en"}) {
		t.Fatalf("%+v", change)
	}
	if out := cliResult(t, 0, "config", "show"); out != "docs-lang   pt-BR\nspecs-lang  en\n" {
		t.Fatal(out)
	}
	// Only the two languages changed: the version and every file hash are the ones init wrote.
	var before, after manifest.Manifest
	now, err := os.ReadFile(".faber.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(json.Unmarshal(stored, &before), json.Unmarshal(now, &after)); err != nil {
		t.Fatal(err)
	}
	before.Project = after.Project
	if !reflect.DeepEqual(before, after) || len(after.ManagedFiles) != 10 {
		t.Fatalf("config set changed more than the languages:\n%s", now)
	}
	cliResult(t, 0, "check")

	if out := cliResult(t, 0, "config", "set", "--docs-lang", "pt-BR"); !strings.HasSuffix(out, "\nAlready set. No changes required.\n") || strings.Contains(out, "Updated") {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "config", "set", "--docs-lang", "pt-BR", "--dry-run"); !strings.HasSuffix(out, "\nDry run. Nothing to change.\n") || strings.Contains(out, "to apply") {
		t.Fatal(out)
	}
	// --lang fills in the language that has no flag of its own.
	cliResult(t, 0, "config", "set", "--lang", "es", "--specs-lang", "de")
	if out := cliResult(t, 0, "config", "show"); out != "docs-lang   es\nspecs-lang  de\n" {
		t.Fatal(out)
	}
	// A change does not depend on the state of the harness, and does not hide it either.
	putFile(t, "specs/README.md", "team edits")
	cliResult(t, 0, "config", "set", "--specs-lang", "en")
	cliResult(t, 1, "check")
	assertFile(t, "specs/README.md", "team edits")
}

// A flag value spelled like the output flag stays a value, for every flag any
// command declares. The list is read from the command tree, never repeated here.
func TestOutputFlagOrdering(t *testing.T) {
	root := newRoot(defaultDeps())
	for _, tc := range []struct{ args, want []string }{
		{[]string{"status", "--json"}, []string{"--json", "status"}},
		{[]string{"-C", "--json", "check", "--json=true"}, []string{"--json=true", "-C", "--json", "check"}},
		{[]string{"execution", "record", "x", "--evidence", "--json", "--json"}, []string{"--json", "execution", "record", "x", "--evidence", "--json"}},
		{[]string{"adr", "new", "x", "--title", "--json"}, []string{"adr", "new", "x", "--title", "--json"}},
		{[]string{"docs", "serve", "--port", "--json"}, []string{"docs", "serve", "--port", "--json"}},
		{[]string{"spec", "new", "x", "--dry-run", "--json"}, []string{"--json", "spec", "new", "x", "--dry-run"}},
		{[]string{"requirements", "show", "--index", "--expect", "--json"}, []string{"--json", "requirements", "show", "--index", "--expect"}},
		{[]string{"requirements", "show", "--item", "--json"}, []string{"requirements", "show", "--item", "--json"}},
		{[]string{"requirements", "edit", "--input", "--json"}, []string{"requirements", "edit", "--input", "--json"}},
		{[]string{"requirements", "show", "--", "--json"}, []string{"requirements", "show", "--", "--json"}},
	} {
		if got := outputFlagsFirst(root, tc.args); !slices.Equal(got, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.args, got, tc.want)
		}
	}
	prepareWorkflow(t, true)
	approveFixture(t, workflowID, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	execution := cliResult(t, 0, "execution", "show", workflowID)
	var out, diag bytes.Buffer
	args := []string{"execution", "record", workflowID, "--done", "M01.TASK01,M01.VAL01", "--expect", digest(execution),
		"--phase", "local", "--revision", "working-diff", "--dry-run", "--evidence", "--json"}
	if code := execute(t.Context(), strings.NewReader(""), &out, &diag, args, defaultDeps()); code != exitOK ||
		json.Valid(out.Bytes()) || !strings.Contains(out.String(), "--json") {
		t.Fatalf("exit=%d %s %s", code, out.String(), diag.String())
	}
}
