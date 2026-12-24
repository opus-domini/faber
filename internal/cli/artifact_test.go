package cli

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

func TestRecordsJoinTheSpecAcrossDays(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	const slug = "share-dated-records"
	const id = "2024-02/29-" + slug
	cliResult(t, 0, "spec", "new", slug, "--date", "2024-02-29")
	before := cliResult(t, 0, "requirements", "show", id)
	preview := cliResult(t, 0, "research", "new", slug, "--dry-run", "--json")
	if !strings.Contains(preview, id+"/research.md") {
		t.Fatal(preview)
	}
	assertMissing(t, "specs/"+id+"/research.md")
	if got := cliResult(t, 0, "research", "new", slug); got != id+"\n" {
		t.Fatal(got)
	}
	// A spec is created once, whatever the day it is asked for again.
	if out := cliError(t, "spec", "new", slug); !strings.Contains(out, "spec "+id+" already exists") || !strings.Contains(out, "faber status "+id) {
		t.Fatal(out)
	}
	cliResult(t, 1, "research", "new", slug)
	assertFile(t, "specs/"+id+"/requirements.md", before)
	if out := cliResult(t, 0, "status"); strings.Count(out, slug) != 1 {
		t.Fatal(out)
	}
}

// A record never starts a spec: a slug nobody created is an error for every kind.
func TestRecordsNeedAnExistingSpec(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	cliResult(t, 0, "spec", "new", "expire-stale-reservations")
	before := cliResult(t, 0, "status")
	for _, kind := range []string{"requirements", "research", "plan", "review"} {
		out := cliError(t, kind, "new", "expire-stale-reservation")
		if !strings.Contains(out, `no spec matches "expire-stale-reservation"`) || !strings.Contains(out, "start one with `faber spec new`") {
			t.Fatalf("%s: %s", kind, out)
		}
		cliResult(t, 64, kind, "new", "expire-stale-reservations", "--date", "2026-01-05")
	}
	if got := cliResult(t, 0, "status"); got != before {
		t.Fatal(got)
	}
}

// A spec can exist without requirements: an earlier release let research start one, and
// a file can be deleted. Such a spec is not a dead end. Every answer on the way names
// the command that adds the draft, and only that command writes it.
func TestRequirementsJoinASpecThatHasNone(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	const slug = "compare-queue-backends"
	const id = "2026-01/20-" + slug
	const file = "specs/" + id + "/requirements.md"
	putFile(t, "specs/"+id+"/research.md", "research")
	for _, args := range [][]string{{"spec", "new", slug}, {"spec", "new", slug, "--date", "2026-01-20"}} {
		if out := cliError(t, args...); !strings.Contains(out, "spec "+id+" already exists") {
			t.Fatalf("%v: %s", args, out)
		}
	}
	if out := cliResult(t, 0, "status", slug); !strings.Contains(out, "requirements.md  absent") {
		t.Fatal(out)
	}
	for _, kind := range []string{"plan", "review"} {
		if out := cliError(t, kind, "new", slug); !strings.Contains(out, id+" has no requirements yet. Draft them with `faber requirements new "+id+"`") {
			t.Fatalf("%s: %s", kind, out)
		}
	}
	cliResult(t, 64, "requirements", "new", slug, "--track", "fast")
	cliResult(t, 64, "requirements", "new", slug, "--track", "architectural", "--compact")
	cliResult(t, 0, "requirements", "new", slug, "--compact", "--dry-run")
	assertMissing(t, file)
	if got := cliResult(t, 0, "requirements", "new", slug, "--compact"); got != id+"\n" {
		t.Fatal(got)
	}
	draft := cliResult(t, 0, "requirements", "show", slug)
	if !strings.Contains(draft, "- **Track** standard (compact)") || strings.Count(draft, "\n## ") != 4 {
		t.Fatal(draft)
	}
	// The draft exists now, and from here on the answers change with it.
	if out := cliError(t, "requirements", "new", slug); !strings.Contains(out, file+" already exists. Read it with `faber requirements show "+id+"`") {
		t.Fatal(out)
	}
	if out := cliError(t, "plan", "new", slug); !strings.Contains(out, "the requirements of "+id+" are not complete yet. See what is missing with `faber requirements check "+id+"`") {
		t.Fatal(out)
	}
	assertFile(t, file, draft)
	assertFile(t, "specs/"+id+"/research.md", "research")
}

func TestSharedSlugNeedsTheFullID(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	const slug = "share-dated-records"
	const first = "2024-02/29-" + slug
	const second = "2024-03/01-" + slug
	cliResult(t, 0, "spec", "new", slug, "--date", "2024-02-29")
	// A second spec under the same slug is started on purpose, by naming its day.
	if got := cliResult(t, 0, "spec", "new", slug, "--date", "2024-03-01"); got != second+"\n" {
		t.Fatal(got)
	}
	before := cliResult(t, 0, "status")
	for _, kind := range []string{"research", "plan", "review"} {
		out := cliResult(t, 1, kind, "new", slug, "--json")
		if !strings.Contains(out, first) || !strings.Contains(out, second) {
			t.Fatal(out)
		}
	}
	cliResult(t, 1, "spec", "new", slug)
	cliResult(t, 1, "spec", "new", slug, "--date", "2024-03-01")
	cliResult(t, 64, "spec", "new", slug, "--date=")
	cliResult(t, 64, "spec", "new", first, "--date", "2024-02-29")
	cliResult(t, 64, "spec", "new", "2024-04/01-"+slug)
	if got := cliResult(t, 0, "status"); got != before {
		t.Fatal(got)
	}
	if got := cliResult(t, 0, "research", "new", first); got != first+"\n" {
		t.Fatal(got)
	}
	assertMissing(t, "specs/"+second+"/research.md")
}

var artifactKinds = []string{"research", "requirements", "plan", "execution", "review", "adr"}

// Only decisions have a list of their own, because faber status lists the specs.
func operationsOf(kind string) []string {
	if kind == "adr" {
		return []string{"new", "list", "show", "check"}
	}
	return []string{"new", "show", "check"}
}

// A record has one word. The skill that writes it, the command that acts on it and the
// file itself all carry it, so nobody has to translate between the three.
func TestOneWordPerRecord(t *testing.T) {
	shipped, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	const slug = "expire-stale-reservations"
	cliResult(t, 0, "spec", "new", slug)
	var status struct {
		Records map[string]struct {
			Path string `json:"path"`
		} `json:"records"`
	}
	if err := json.Unmarshal([]byte(cliResult(t, 0, "status", slug, "--json")), &status); err != nil {
		t.Fatal(err)
	}
	if len(status.Records) != 5 {
		t.Fatalf("records: %v", status.Records)
	}
	for word, record := range status.Records {
		if !strings.HasSuffix(record.Path, "/"+word+".md") {
			t.Errorf("%s is kept in %s", word, record.Path)
		}
		skill := ".agents/skills/faber-" + word + "/SKILL.md"
		if !slices.ContainsFunc(shipped, func(f templates.File) bool { return f.Path == skill }) {
			t.Errorf("no skill named faber-%s writes %s", word, record.Path)
		}
		for _, action := range []string{"new", "show", "check"} {
			if cmd, rest, err := newRoot(defaultDeps()).Find([]string{word, action}); err != nil || len(rest) != 0 || cmd.Name() != action {
				t.Errorf("no command faber %s %s acts on %s", word, action, record.Path)
			}
		}
	}
}

func TestArtifactGrammar(t *testing.T) {
	guide, err := os.ReadFile("../../docs/reference/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil {
		t.Fatal(err)
	}
	// A spec is started by its own command. Reading one is faber status.
	if !slices.Contains(v.Capabilities, "spec new") {
		t.Fatalf("capabilities: %v", v.Capabilities)
	}
	for _, op := range []string{"list", "show", "check"} {
		if slices.Contains(v.Capabilities, "spec "+op) {
			t.Errorf("faber spec %s would read what faber status already reads", op)
		}
	}
	for _, kind := range artifactKinds {
		t.Run(kind, func(t *testing.T) {
			help := cliResult(t, 0, kind, "--help")
			for _, op := range operationsOf(kind) {
				if !slices.Contains(v.Capabilities, kind+" "+op) || !strings.Contains(help, "\n  "+op+" ") {
					t.Errorf("missing %s %s in help or capabilities", kind, op)
					continue
				}
				call := "faber " + kind + " " + op
				if !strings.Contains(string(guide), "`"+call+"`") || !strings.Contains(help, call) {
					t.Errorf("missing %s example in CLI reference or help", call)
				}
				detail := cliResult(t, 0, kind, op, "--help")
				if !strings.Contains(detail, "--json") || !strings.Contains(detail, "--dir") || strings.Contains(detail, "--dry-run") != (op == "new") {
					t.Fatal(detail)
				}
				if op == "list" {
					cliResult(t, 64, kind, op, "unexpected", "--json")
				} else {
					cliResult(t, 64, kind, op, "--json")
				}
			}
		})
	}
}

type artifactID struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Path string `json:"path"`
}

func TestArtifactRoundTrip(t *testing.T) {
	for _, kind := range artifactKinds {
		t.Run(kind, func(t *testing.T) {
			t.Chdir(t.TempDir())
			cliResult(t, 0, "init", "--lang", "pt-BR")
			create := []string{kind, "new", workflowSlug}
			switch kind {
			case "adr":
				cliResult(t, 0, "docs", "init")
			case "requirements":
				create[0] = "spec"
			case "research":
				cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05", "--compact")
			case "plan", "execution", "review":
				cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05", "--compact")
				putFile(t, workflowDir+"requirements.md", completeScope(cliResult(t, 0, "requirements", "show", workflowID)))
				if kind != "review" {
					approveFixture(t, "requirements")
				}
				if kind == "execution" {
					cliResult(t, 0, "plan", "new", workflowID)
					putFile(t, workflowDir+"plan.md", filled(cliResult(t, 0, "plan", "show", workflowID)))
					approveFixture(t, "plan")
				}
			}
			var preview struct {
				artifactID
				DryRun           bool   `json:"dry_run"`
				Language         string `json:"language"`
				TemplateLanguage string `json:"template_language"`
			}
			out := cliResult(t, 0, append(create, "--dry-run", "--json")...)
			if err := json.Unmarshal([]byte(out), &preview); err != nil || preview.Kind != kind || preview.Path == "" || preview.ID == "" || !preview.DryRun || preview.Language != "pt-BR" || preview.TemplateLanguage != "pt-BR" {
				t.Fatal(out, err)
			}
			assertMissing(t, preview.Path)
			if got := cliResult(t, 0, create...); got != preview.ID+"\n" {
				t.Fatalf("stdout %q, expected the ID %s", got, preview.ID)
			}
			body, err := os.ReadFile(preview.Path)
			if err != nil {
				t.Fatal(err)
			}
			cliResult(t, 1, append(create, "--json")...)
			if kind == "adr" {
				var entries []artifactID
				out = cliResult(t, 0, kind, "list", "--json")
				if err := json.Unmarshal([]byte(out), &entries); err != nil || len(entries) != 1 || entries[0] != preview.artifactID {
					t.Fatal(out, err)
				}
			}
			for _, query := range []string{preview.ID, workflowSlug} {
				var shown struct {
					artifactID
					Content string `json:"content"`
				}
				out = cliResult(t, 0, kind, "show", query, "--json")
				if err := json.Unmarshal([]byte(out), &shown); err != nil || shown.artifactID != preview.artifactID || shown.Content != string(body) {
					t.Fatal(out, err)
				}
				if got := cliResult(t, 0, kind, "show", query); got != string(body) {
					t.Fatal("show must be byte exact")
				}
				if kind == "execution" {
					cliResult(t, 0, kind, "check", query, "--json")
					if !strings.Contains(string(body), "## 1. Progresso") || !strings.Contains(string(body), "## 2. Evidências") {
						t.Fatal(string(body))
					}
					continue
				}
				out = cliResult(t, 1, kind, "check", query, "--json")
				var check struct {
					artifactID
					OK     *bool `json:"ok"`
					Record struct {
						Path, State string
						Diagnostics []struct{ Line int }
					} `json:"record"`
				}
				if err := json.Unmarshal([]byte(out), &check); err != nil || check.OK == nil || *check.OK || check.artifactID != preview.artifactID || check.Record.Path != preview.Path || len(check.Record.Diagnostics) == 0 || check.Record.Diagnostics[0].Line == 0 {
					t.Fatal(out, err)
				}
			}
			assertFile(t, preview.Path, string(body))
		})
	}
}

func TestResearchSources(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
	cliResult(t, 0, "research", "new", workflowSlug)
	file := workflowDir + "research.md"
	valid := filled(cliResult(t, 0, "research", "show", workflowID)) + "\n~~~md\n- REF-01: ignored example\n~~~\n"
	putFile(t, file, valid)
	cliResult(t, 0, "research", "check", workflowSlug)
	for _, bad := range []string{"", "- REF-01: ...", "- REF-X: unknown", "- REF-01: A\n- REF-01: B", " - REF-01: A"} {
		broken := strings.Replace(valid, "- REF-01: Confirm timeouts", bad, 1)
		putFile(t, file, broken)
		cliResult(t, 1, "research", "check", workflowID)
		if out := cliResult(t, 0, "status", workflowID, "--json"); !strings.Contains(out, "diagnostics") {
			t.Fatal(out)
		}
		assertFile(t, file, broken)
	}
}

func TestDecisionCatalogCheck(t *testing.T) {
	for _, lang := range []string{"en", "pt-BR"} {
		t.Run(lang, func(t *testing.T) {
			t.Chdir(t.TempDir())
			cliResult(t, 0, "init", "--docs-lang", lang)
			cliResult(t, 0, "docs", "init")
			cliResult(t, 0, "adr", "new", "expiry-boundary", "--title", "Enforce on read")
			const file = "docs/internals/adr/0001-expiry-boundary.md"
			good := filledDecision(cliResult(t, 0, "adr", "show", "0001"))
			putFile(t, file, good)
			cliResult(t, 0, "adr", "check", "expiry-boundary")
			cliResult(t, 0, "adr", "check", "0001", "--json")
			cliResult(t, 64, "adr", "show", "../invalid", "--json")
			cliResult(t, 1, "adr", "check", "0002", "--json")
			for _, bad := range []string{strings.Replace(good, "# ADR 0001", "# ADR 9999", 1), strings.Replace(good, "Proposed", "Accepted", 1), strings.Replace(good, "Enforce on read", "We changed our mind", 1), strings.Replace(good, "## 3.", "## 4.", 1), strings.Replace(good, "**Status:**", "**Estado:**", 1)} {
				putFile(t, file, bad)
				cliResult(t, 1, "adr", "check", "0001", "--json")
				if cliResult(t, 0, "adr", "show", "0001") != bad {
					t.Fatal("invalid ADR no longer readable")
				}
			}
			if err := os.Rename(file, file+".original"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("0001-expiry-boundary.md.original", file); err != nil {
				t.Fatal(err)
			}
			cliResult(t, 1, "adr", "show", "0001")
			cliResult(t, 1, "adr", "check", "0001")
		})
	}
}

// A spec named before the slug rule existed stays addressable by every command.
func TestExistingSpecNames(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	const early, late = "2024-01/01-short", "2024-02/29-short"
	putFile(t, "specs/"+early+"/requirements.md", "Existing notes\n")
	preview := cliResult(t, 0, "research", "new", "short", "--dry-run", "--json")
	if !strings.Contains(preview, early+"/research.md") {
		t.Fatal(preview)
	}
	assertMissing(t, "specs/"+early+"/research.md")
	// The name is taken: that answer comes before the rule a new name has to follow.
	if out := cliError(t, "spec", "new", "short"); !strings.Contains(out, "spec "+early+" already exists") {
		t.Fatal(out)
	}
	cliResult(t, 64, "spec", "new", "short", "--date", "2024-02-01")
	putFile(t, "specs/"+late+"/requirements.md", "Other notes\n")
	conflict := cliResult(t, 1, "research", "new", "short", "--json")
	if !strings.Contains(conflict, early) || !strings.Contains(conflict, late) {
		t.Fatal(conflict)
	}
	out := cliResult(t, 0, "research", "new", late, "--json")
	var created artifactID
	want := artifactID{"research", late, "specs/" + late + "/research.md"}
	if err := json.Unmarshal([]byte(out), &created); err != nil || created != want {
		t.Fatal(out, err)
	}
	assertMissing(t, "specs/"+early+"/research.md")
	assertFile(t, "specs/"+late+"/requirements.md", "Other notes\n")
	if got := cliResult(t, 0, "research", "new", early); got != early+"\n" {
		t.Fatal(got)
	}
}

func TestDecisionIDPrecedence(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	cliResult(t, 0, "docs", "init")
	cliResult(t, 64, "adr", "new", "0002")
	cliResult(t, 0, "adr", "new", "earlier")
	// An existing catalog may already have a four-digit slug.
	const dir = "docs/internals/adr/"
	const old = "0001-earlier.md"
	const numeric = "0001-0002.md"
	if err := os.Rename(dir+old, dir+numeric); err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(dir + "README.md")
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, dir+"README.md", strings.Replace(string(index), old, numeric, 1))
	earlier := cliResult(t, 0, "adr", "show", "0001")
	cliResult(t, 1, "adr", "show", "0002")
	id := strings.TrimSpace(cliResult(t, 0, "adr", "new", "later"))
	if id != "0002" {
		t.Fatal(id)
	}
	body := cliResult(t, 0, "adr", "show", id)
	if !strings.Contains(body, "# ADR 0002 — later") {
		t.Fatal(body)
	}
	putFile(t, dir+"0002-later.md", filledDecision(body))
	cliResult(t, 0, "adr", "check", id)
	assertFile(t, dir+numeric, earlier)
}

func assertDiagnostic(t *testing.T, result, code string, line int) {
	t.Helper()
	var check struct {
		Record struct {
			Diagnostics []struct {
				Code string
				Line int
			}
		}
	}
	if err := json.Unmarshal([]byte(result), &check); err != nil {
		t.Fatal(err)
	}
	for _, issue := range check.Record.Diagnostics {
		if issue.Code == code && issue.Line == line {
			return
		}
	}
	t.Fatalf("missing diagnostic %q at line %d in %s", code, line, result)
}

func TestExtraNumberedSections(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "pt-BR")
	cliResult(t, 0, "docs", "init")
	for _, tc := range []struct {
		kind, file, heading string
		fill                func(string) string
	}{
		{"adr", "docs/internals/adr/0001-" + workflowSlug + ".md", "## 4. Consequências", filledDecision},
		{"research", workflowDir + "research.md", "## 8. Questões em aberto", filled},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			if tc.kind == "research" {
				cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
			}
			id := strings.TrimSpace(cliResult(t, 0, tc.kind, "new", workflowSlug))
			good := tc.fill(cliResult(t, 0, tc.kind, "show", id)) + "\n## Local evidence\n\n~~~md\n" + tc.heading + "\n~~~\n\n"
			putFile(t, tc.file, good)
			cliResult(t, 0, tc.kind, "check", id)
			putFile(t, tc.file, good+tc.heading+"\n\nRepeated.\n")
			assertDiagnostic(t, cliResult(t, 1, tc.kind, "check", id, "--json"), "section", strings.Count(good, "\n")+1)
		})
	}
}

func TestDecisionFieldDiagnostics(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "pt-BR")
	cliResult(t, 0, "docs", "init")
	cliResult(t, 0, "adr", "new", "record")
	const file = "docs/internals/adr/0001-record.md"
	good := filledDecision(cliResult(t, 0, "adr", "show", "0001")) + "\n~~~md\n1. **Status:** Accepted\n- **Data:** 2001-01-01\n~~~\n"
	putFile(t, file, strings.ReplaceAll(good, "\n", "\r\n"))
	cliResult(t, 0, "adr", "check", "0001")
	for _, tc := range []struct {
		name, code, body string
		line             int
	}{
		{"status differs", "status", strings.Replace(good, "Proposed", "Accepted", 1), 3},
		{"date differs", "date", strings.Replace(good, "**Data:** ", "**Data:** 000", 1), 4},
		{"ordered status", "status", strings.Replace(good, "\n## 1.", "\n1. **Status:** Accepted\n\n## 1.", 1), 6},
		{"ordered date", "date", strings.Replace(good, "\n## 1.", "\n1) **Date:** 2001-01-01\n\n## 1.", 1), 6},
		{"same status twice", "status", strings.Replace(good, "\n## 1.", "\n* **Status:** Proposed\n\n## 1.", 1), 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			putFile(t, file, tc.body)
			assertDiagnostic(t, cliResult(t, 1, "adr", "check", "0001", "--json"), tc.code, tc.line)
		})
	}
}
