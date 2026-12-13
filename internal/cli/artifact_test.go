package cli

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestCrossDayArtifactIdentity(t *testing.T) {
	for _, pair := range [][2]string{{"spec", "research"}, {"research", "spec"}} {
		t.Run(pair[0]+"-first", func(t *testing.T) {
			t.Chdir(t.TempDir())
			cliResult(t, 0, "init")
			const slug = "share-dated-records"
			const id = "2024-02/29-" + slug
			first, second := pair[0], pair[1]
			cliResult(t, 0, first, "new", slug, "--date", "2024-02-29")
			before := cliResult(t, 0, first, "show", id)
			preview := cliResult(t, 0, second, "new", slug, "--dry-run", "--json")
			if !strings.Contains(preview, id+"/"+second+".md") {
				t.Fatal(preview)
			}
			assertMissing(t, "specs/"+id+"/"+second+".md")
			if got := cliResult(t, 0, second, "new", slug); got != id+"\n" {
				t.Fatal(got)
			}
			cliResult(t, 1, first, "new", slug)
			assertFile(t, "specs/"+id+"/"+first+".md", before)
			if out := cliResult(t, 0, "status"); strings.Count(out, slug) != 1 {
				t.Fatal(out)
			}
		})
	}
}

func TestAmbiguousCreationRequiresDateOrID(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	const slug = "share-dated-records"
	const first = "2024-02/29-" + slug
	const second = "2024-03/01-" + slug
	cliResult(t, 0, "research", "new", slug, "--date", "2024-02-29")
	cliResult(t, 0, "research", "new", slug, "--date", "2024-03-01")
	before := cliResult(t, 0, "status")
	for _, kind := range []string{"spec", "research", "plan", "review"} {
		out := cliResult(t, 1, kind, "new", slug, "--json")
		if !strings.Contains(out, first) || !strings.Contains(out, second) {
			t.Fatal(out)
		}
	}
	if got := cliResult(t, 0, "status"); got != before {
		t.Fatal(got)
	}
	cliResult(t, 64, "spec", "new", slug, "--date=")
	cliResult(t, 64, "spec", "new", first, "--date", "2024-02-29")
	cliResult(t, 1, "spec", "new", "2024-04/01-"+slug)
	if got := cliResult(t, 0, "spec", "new", slug, "--date", "2024-03-01"); got != second+"\n" {
		t.Fatal(got)
	}
	if got := cliResult(t, 0, "spec", "new", first); got != first+"\n" {
		t.Fatal(got)
	}
}

var artifactKinds = []string{"research", "spec", "plan", "review", "adr"}

func TestArtifactGrammar(t *testing.T) {
	guide, err := os.ReadFile("../../docs/reference/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil {
		t.Fatal(err)
	}
	for _, kind := range artifactKinds {
		t.Run(kind, func(t *testing.T) {
			help := cliResult(t, 0, kind, "--help")
			for _, op := range []string{"new", "list", "show", "check"} {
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
			switch kind {
			case "adr":
				cliResult(t, 0, "docs", "init")
			case "plan", "review":
				cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05", "--compact")
				putFile(t, workflowDir+"spec.md", filled(cliResult(t, 0, "spec", "show", workflowID)))
			}
			if out := cliResult(t, 0, kind, "list", "--json"); strings.TrimSpace(out) != "[]" {
				t.Fatal(out)
			}
			var preview struct {
				artifactID
				DryRun           bool   `json:"dry_run"`
				Language         string `json:"language"`
				TemplateLanguage string `json:"template_language"`
			}
			out := cliResult(t, 0, kind, "new", workflowSlug, "--dry-run", "--json")
			if err := json.Unmarshal([]byte(out), &preview); err != nil || preview.Kind != kind || preview.Path == "" || preview.ID == "" || !preview.DryRun || preview.Language != "pt-BR" || preview.TemplateLanguage != "pt-BR" {
				t.Fatal(out, err)
			}
			assertMissing(t, preview.Path)
			if got := cliResult(t, 0, kind, "new", workflowSlug); got != preview.ID+"\n" {
				t.Fatalf("stdout %q, expected the ID %s", got, preview.ID)
			}
			body, err := os.ReadFile(preview.Path)
			if err != nil {
				t.Fatal(err)
			}
			cliResult(t, 1, kind, "new", workflowSlug, "--json")
			var entries []artifactID
			out = cliResult(t, 0, kind, "list", "--json")
			if err := json.Unmarshal([]byte(out), &entries); err != nil || len(entries) != 1 || entries[0] != preview.artifactID {
				t.Fatal(out, err)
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
	cliResult(t, 0, "research", "new", workflowSlug, "--date", "2026-01-05")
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
			good := filled(cliResult(t, 0, "adr", "show", "0001"))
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

func TestExistingInitiativeNames(t *testing.T) {
	for _, pair := range [][2]string{{"research", "spec"}, {"spec", "research"}} {
		t.Run(pair[0]+"-first", func(t *testing.T) {
			t.Chdir(t.TempDir())
			cliResult(t, 0, "init")
			first, second := pair[0], pair[1]
			const early, late = "2024-01/01-short", "2024-02/29-short"
			putFile(t, "specs/"+early+"/"+first+".md", "Existing notes\n")
			preview := cliResult(t, 0, second, "new", "short", "--dry-run", "--json")
			if !strings.Contains(preview, early+"/"+second+".md") {
				t.Fatal(preview)
			}
			assertMissing(t, "specs/"+early+"/"+second+".md")
			cliResult(t, 64, second, "new", "short", "--date", "2024-02-01")
			putFile(t, "specs/"+late+"/"+first+".md", "Other notes\n")
			conflict := cliResult(t, 1, second, "new", "short", "--json")
			if !strings.Contains(conflict, early) || !strings.Contains(conflict, late) {
				t.Fatal(conflict)
			}
			out := cliResult(t, 0, second, "new", "short", "--date", "2024-02-29", "--json")
			var created artifactID
			want := artifactID{second, late, "specs/" + late + "/" + second + ".md"}
			if err := json.Unmarshal([]byte(out), &created); err != nil || created != want {
				t.Fatal(out, err)
			}
			assertMissing(t, "specs/"+early+"/"+second+".md")
			assertFile(t, "specs/"+late+"/"+first+".md", "Other notes\n")
			if got := cliResult(t, 0, second, "new", early); got != early+"\n" {
				t.Fatal(got)
			}
		})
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
	putFile(t, dir+"0002-later.md", filled(body))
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
	for _, tc := range []struct{ kind, file, heading string }{
		{"adr", "docs/internals/adr/0001-" + workflowSlug + ".md", "## 4. Consequências"},
		{"research", workflowDir + "research.md", "## 8. Questões em aberto"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			args := []string{tc.kind, "new", workflowSlug}
			if tc.kind == "research" {
				args = append(args, "--date", "2026-01-05")
			}
			id := strings.TrimSpace(cliResult(t, 0, args...))
			good := filled(cliResult(t, 0, tc.kind, "show", id)) + "\n## Local evidence\n\n~~~md\n" + tc.heading + "\n~~~\n\n"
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
	good := filled(cliResult(t, 0, "adr", "show", "0001")) + "\n~~~md\n1. **Status:** Accepted\n- **Data:** 2001-01-01\n~~~\n"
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
