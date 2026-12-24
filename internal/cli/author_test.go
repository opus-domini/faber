package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	scopeFile     = workflowDir + "requirements.md"
	planFile      = workflowDir + "plan.md"
	archiveFile   = ".work/tmp/saved-edit/proposal.json"
	completeDraft = `<!-- faber:requirements v8 en -->

# Requirements — date limits

- **Track** standard (compact)
- **Status** pending

## 1. Problem and Scope (Including Out of Scope)

- G-01: Protect the customer.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Reject late payments.
- FR-02: Show the deadline.
- FR-03: Verify behavior checks.
- NFR-01: Keep one clock.

## 3. Acceptance Criteria

- AC-10 (FR-01, NFR-01): Reject invalid changes

  #### Scenario Outline: Reject an invalid edit

  - When I submit <edit>
  - Then I see <reason>

  ##### Examples:

  | edit | reason |
  | --- | --- |
  | NG-10a | malformed ID |
  | NG-1 |  malformed ID  |

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- **No impacts** Compare the clock.
`

	// The two smallest edits that a guarded command can publish.
	guideInput = `[{"op":"set-link","name":"Guide","old":"","new":"/guide.md"}]`
	guideGrant = `{"op":"set-link","target":"Guide","links":[{"relation":"Links","id":"/guide.md"}]}`
	clockInput = `[{"op":"set-link","name":"Clock","old":"","new":"/guide.md"}]`
	clockGrant = `{"op":"set-link","target":"Clock","links":[{"relation":"Links","id":"/guide.md"}]}`
)

func draftProject(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05", "--compact")
	putFile(t, scopeFile, completeDraft)
	if err := os.Chmod(scopeFile, 0o600); err != nil {
		t.Fatal(err)
	}
}

// readFocus reads a record as an agent does.
func readFocus(t *testing.T, kind string, args ...string) spec.Focus {
	t.Helper()
	var f spec.Focus
	raw := cliResult(t, 0, append([]string{kind, "show", workflowID, "--json"}, args...)...)
	if err := json.Unmarshal([]byte(raw), &f); err != nil || f.ID != workflowID {
		t.Fatal(err, raw)
	}
	return f
}

func approval(t *testing.T, kind, by, source string) []string {
	t.Helper()
	call := []string{"approve", workflowID, "--expect", digest(readFile(t, workflowDir+kind+".md")), "--by", by, "--source", source}
	if kind == spec.Plan {
		call = append(call, "--requirements", digest(readFile(t, scopeFile)))
	}
	return call
}

// approveFixture records a decision for a test about something else.
func approveFixture(t *testing.T, kind string) string {
	t.Helper()
	path := workflowDir + kind + ".md"
	cliResult(t, 0, approval(t, kind, "Project owner", "Planning session")...)
	body := readFile(t, path)
	if !strings.Contains(strings.ReplaceAll(body, "\r\n", "\n"), "- **Status** approved\n- **Decided by** Project owner\n") {
		t.Fatalf("the decision was not the one on %s\n%s", path, body)
	}
	return body
}

func projectTree(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files[path] = info.Mode().String()
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files[path] += digest(string(data))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func callEdit(t *testing.T, code int, input string, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	rc := execute(t.Context(), strings.NewReader(input), &out, &stderr, args, defaultDeps())
	if rc != code || stderr.Len() != 0 || strings.Contains(out.String(), "\x1b") || slices.Contains(args, "--json") && !json.Valid(out.Bytes()) {
		t.Fatalf("%v: got %d want %d %.1200s %s", args, rc, code, out.String(), stderr.String())
	}
	return out.String()
}

// refusal is the error of a command as an agent reads it.
type refusal struct {
	problem
	Message  string `json:"message"`
	ExitCode int    `json:"exit_code"`
	Hint     string `json:"hint"`
}

func refusedEdit(t *testing.T, rc int, reason, input string, args ...string) refusal {
	t.Helper()
	before := projectTree(t)
	out := callEdit(t, rc, input, args...)
	var reply struct {
		OK    bool
		Error refusal
	}
	if err := json.Unmarshal([]byte(out), &reply); err != nil || reply.Error.Reason != reason || reply.Error.Hint == "" || reply.Error.ExitCode != rc || reply.OK || !maps.Equal(before, projectTree(t)) {
		t.Fatalf("expected %s, got %.500s (%v)", reason, out, err)
	}
	return reply.Error
}

// guideProject has a sidebar to edit and a page to link. It returns the sidebar.
func guideProject(t *testing.T) string {
	t.Helper()
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "docs", "init")
	putFile(t, "docs/guide.md", "# Guide\n")
	if err := os.Chmod(testSidebar, 0o600); err != nil {
		t.Fatal(err)
	}
	return readFile(t, testSidebar)
}

func previewArgs(mode ...string) []string {
	return append([]string{"docs", "edit", testSidebar, "--input", "-", "--scope", portalScope("docs", testSidebar, guideGrant), "--json"}, mode...)
}

func publishArgs(review string) []string {
	return []string{"docs", "edit", testSidebar, "--from", "-", "--review", review, "--json"}
}

func previewLink(t *testing.T, input, grant string) portalProposal {
	t.Helper()
	return portalPreview(t, "docs", testSidebar, input, portalScope("docs", testSidebar, grant))
}

func previewGuide(t *testing.T) portalProposal {
	t.Helper()
	return previewLink(t, guideInput, guideGrant)
}

func (p portalProposal) outcome(t *testing.T, code int, extra ...string) authorReconciliation {
	t.Helper()
	before := projectTree(t)
	args := []string{p.kind, "reconcile", p.id, "--from", "-", "--review", p.Review, "--json"}
	output := callEdit(t, code, p.raw, append(args, extra...)...)
	var r authorReconciliation
	if err := json.Unmarshal([]byte(output), &r); err != nil || r.OK != (code == 0) || r.Review != p.Review || !maps.Equal(before, projectTree(t)) {
		t.Fatal(err, output)
	}
	return r
}

func requireEvidence(t *testing.T, r authorReconciliation, facts ...string) {
	t.Helper()
	for _, fact := range facts {
		if !strings.Contains(r.EvidenceLimit, fact) {
			t.Errorf("missing %q in %q", fact, r.EvidenceLimit)
		}
	}
}

func parseEditInput(input string) error {
	data, err := readAuthorStdin(strings.NewReader(input), "input", authorInputLimit)
	if err != nil {
		return err
	}
	if err := validateAuthorJSON(data, "input", '['); err != nil {
		return err
	}
	_, err = sidebarChanges(data)
	return err
}

func TestAuthorInput(t *testing.T) {
	const link = `{"op":"set-link","name":"Guide","old":"","new":"/guide.md"}`
	one := "[" + link + "]"
	check := func(input string, ok bool) {
		t.Helper()
		if err := parseEditInput(input); ok && err != nil || !ok && ExitCode(err) != 64 {
			t.Fatalf("input %.160q got %v", input, err)
		}
	}
	check(one, true)
	for _, bad := range []string{"", "null", "{}", "[null]", "[]", "[{}]", one + " null", one + "[", one[:len(one)-1],
		`[{"op":"no"}]`, `[{"op":"set-link","name":null,"old":"","new":"/a.md"}]`, `[{"op":"set-link","n\u0061me":"a","name":"b","old":"","new":"/a.md"}]`,
		`[{"op":"set-link","name":["a"],"old":"","new":"/a.md"}]`, strings.Repeat("[", 2000) + strings.Repeat("]", 2000)} {
		check(bad, false)
	}
	for _, v := range []string{"\xff", `\ud800`, `\udfff`, `\ud800\u0041`} {
		check(strings.Replace(one, "Guide", v, 1), false)
	}
	for _, name := range []string{"Name", "id", "title"} {
		check(strings.Replace(one, `"name"`, `"`+name+`"`, 1), false)
	}
	for _, n := range []int{authorOperations - 1, authorOperations, authorOperations + 1} {
		check("["+strings.Repeat(link+",", n-1)+link+"]", n <= authorOperations)
	}
	for _, n := range []int{authorInputLimit - 1, authorInputLimit, authorInputLimit + 1} {
		check(one+strings.Repeat(" ", n-len(one)), n <= authorInputLimit)
	}
	if got := diagnosticLabel(strings.Repeat("<", 1<<20)); got != "[omitted]" {
		t.Fatal(len(got))
	}
}

func FuzzAuthorInput(f *testing.F) {
	for _, s := range []string{guideInput, clockInput, "[" + guideInput + ",", strings.Repeat("[", 129), `[{"op":"set-link","name":"x","name":null}]`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if parseEditInput(s) != nil {
			return
		}
		var input []map[string]any
		if !json.Valid([]byte(s)) || json.Unmarshal([]byte(s), &input) != nil || len(input) == 0 || len(input) > authorOperations || len(s) > authorInputLimit {
			t.Fatal("invalid request accepted")
		}
	})
}

func TestAuthorModes(t *testing.T) {
	guideProject(t)
	scope := portalScope("docs", testSidebar, guideGrant)
	for _, flags := range [][]string{
		{"--from", "-"},
		{"--review", "abc"},
		{"--input", "-", "--scope", scope},
		{"--input", "-", "--scope", scope, "--save", archiveFile, "--dry-run"},
		{"--input", "-", "--scope", scope, "--dry-run=false"},
		{"--input", "-", "--scope", scope, "--dry-run", "--from", "-"},
		{"--input", "file", "--scope", scope, "--dry-run"},
	} {
		refusedEdit(t, 64, badInput, guideInput, append([]string{"docs", "edit", testSidebar, "--json"}, flags...)...)
	}
}

// Nothing that a caller supplies twice may replace the first value in silence.
func TestAuthorFlagsTakeOneValue(t *testing.T) {
	guideProject(t)
	p := previewGuide(t)
	before := projectTree(t)
	preview, publish := previewArgs("--dry-run"), publishArgs(p.Review)
	recoverArgs := []string{"docs", "reconcile", testSidebar, "--from", "-", "--review", p.Review, "--json"}
	const secret = "sensitive prior evidence"
	for _, args := range [][]string{
		append(slices.Clone(preview), "--scope="+secret),
		append(slices.Clone(preview), "--input=-"),
		append(slices.Clone(preview), "--dry-run=false"),
		append(slices.Clone(publish), "--review", secret),
		append(slices.Clone(publish), "--from=-"),
		append(slices.Clone(publish), "-C", secret, "--dir=."),
		append(slices.Clone(recoverArgs), "--writer-status=unknown", "--writer-status", "0"),
		append(slices.Clone(recoverArgs), "--receipt", secret, "--receipt", "{}"),
	} {
		raw := callEdit(t, 64, p.raw, args...)
		if strings.Contains(raw, secret) || !strings.Contains(raw, "only once") || !maps.Equal(before, projectTree(t)) {
			t.Fatal(args, raw)
		}
	}
	// A name that a terminal would hide never comes back in the message.
	var out, stderr bytes.Buffer
	body := strings.Replace(guideInput, `"op"`, `"\u202ehidden":true,"op"`, 1)
	args := []string{"docs", "edit", testSidebar, "--input", "-", "--scope", portalScope("docs", testSidebar, guideGrant), "--dry-run"}
	if code := execute(t.Context(), strings.NewReader(body), &out, &stderr, args, defaultDeps()); code != 64 || strings.Contains(stderr.String(), "\u202e") || !maps.Equal(before, projectTree(t)) {
		t.Fatal(code, out.String(), stderr.String())
	}
}

func TestAuthorScope(t *testing.T) {
	t.Run("closed and independent of the input", func(t *testing.T) {
		guideProject(t)
		good := portalScope("docs", testSidebar, guideGrant)
		for _, scope := range []string{
			portalScope("docs", testSidebar, clockGrant),
			portalScope("docs", testSidebar, guideGrant+","+guideGrant),
			portalScope("docs", testSidebar, guideGrant+","+clockGrant),
			portalScope("docs", "docs/README.md", guideGrant),
			portalScope("reviewer", testSidebar, guideGrant),
			strings.Replace(good, `"exclude":[]`, `"exclude":["Guide"]`, 1),
			strings.Replace(good, `"exclude":[]`, `"exclude":["set-link"]`, 1),
			strings.Replace(good, `"exclude":[]`, `"exclude":null`, 1),
			strings.Replace(good, `"origin"`, `"origin":"other","origin"`, 1),
			strings.Replace(good, "team request", "\u200b", 1),
			strings.Replace(good, "team request", "&#x3164;", 1),
			strings.Replace(good, `"role"`, `"Role"`, 1),
			strings.Replace(good, `"role"`, `"unused":true,"role"`, 1),
			strings.Replace(good, `"/guide.md"`, `"/README.md"`, 1),
		} {
			before := projectTree(t)
			out := callEdit(t, 64, guideInput, "docs", "edit", testSidebar, "--input", "-", "--scope", scope, "--save", archiveFile, "--json")
			if !strings.Contains(out, "scope") || !maps.Equal(before, projectTree(t)) {
				t.Fatal(scope, out)
			}
		}
		p := previewGuide(t)
		if p.Proposal.Scope.Origin != "team request" || p.Proposal.Effects[0].Target != "Guide" || p.Proposal.Check == nil {
			t.Fatal(p.raw)
		}
	})
}

// The catalog of operations is what an agent reads before it touches a project.
func TestAuthoringIsAdvertisedOutsideAProject(t *testing.T) {
	t.Chdir(t.TempDir())
	out := cliResult(t, 0, "-C", "missing", "version", "--json")
	var version versionOutput
	if err := json.Unmarshal([]byte(out), &version); err != nil || version.Authoring.Limits != authorLimits() {
		t.Fatal(err, out)
	}
	commands := map[string]bool{}
	for _, op := range version.Authoring.Operations {
		commands[op.Command] = true
	}
	want := []string{"adr edit", "adr new", "adr show", "docs edit"}
	if got := slices.Sorted(maps.Keys(commands)); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	assertMissing(t, "missing")
}
