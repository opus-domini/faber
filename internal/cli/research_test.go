package cli

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	researchDraftFile = workflowDir + "research.md"
	researchBody      = `- **Examined** 2026-01-05 on 65d2842

## 1. Answer

**Which clock decides that a reservation expired?**

The server clock. Both callers read one shared deadline.

- **Limit** Nothing ran offline.

## 2. Recommendations and Open Points

- REC-01 (REF-01): **Adopt** — Read the server clock once per request

- REC-02: **Keep** — The hourly cleanup

## 3. Sources

- REF-01: Timers manual, version 4.
`
)

// fillResearch completes the research that research new created.
func fillResearch(t *testing.T) {
	t.Helper()
	header, _, ok := strings.Cut(readFile(t, researchDraftFile), "- **Examined** ")
	if !ok {
		t.Fatal("the research has another form")
	}
	putFile(t, researchDraftFile, header+researchBody)
	cliResult(t, 0, "research", "check", workflowID)
}

// citedBy lists the lines of the other records that cite an item of the research.
func citedBy(t *testing.T, id string) []spec.ChoiceLink {
	t.Helper()
	return slices.DeleteFunc(readDraftFocus(t, "research", "--item", id).Item.Incoming, func(l spec.ChoiceLink) bool { return l.Relation != "Cited by" })
}

func TestResearchDraft(t *testing.T) {
	for _, tc := range []struct{ lang, headings string }{
		{"en", "Answer|Recommendations and Open Points|Sources"},
		{"pt-BR", "Resposta|Recomendações e pontos em aberto|Fontes"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			t.Chdir(t.TempDir())
			cliResult(t, 0, "init", "--specs-lang", tc.lang)
			cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
			cliResult(t, 0, "research", "new", workflowID, "--dry-run")
			assertMissing(t, researchDraftFile)
			cliResult(t, 0, "research", "new", workflowID)
			draft := readFile(t, researchDraftFile)
			contains(t, draft, "- **Examined** "+today()+"\n", "\n**...**\n")
			for i, heading := range strings.Split(tc.headings, "|") {
				contains(t, draft, "\n## "+strconv.Itoa(i+1)+". "+heading+"\n")
			}
			contains(t, cliResult(t, 1, "research", "check", workflowID), "partial", "Complete the question", "Complete the title of REC-01", "Complete REF-01")
			fillResearch(t)
		})
	}
	// The draft names the commit that the author is about to read.
	t.Run("in a checkout", func(t *testing.T) {
		t.Chdir(t.TempDir())
		gitRun(t, "init", "-q")
		cliResult(t, 0, "init", "--lang", "en")
		cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
		gitRun(t, "add", "-A")
		gitRun(t, "-c", "user.name=Ana", "-c", "user.email=ana@example.org", "commit", "-qm", "start")
		cliResult(t, 0, "research", "new", workflowID)
		if !regexp.MustCompile(`\n- \*\*Examined\*\* ` + today() + ` on [0-9a-f]{7,}\n`).MatchString(readFile(t, researchDraftFile)) {
			t.Fatal(readFile(t, researchDraftFile))
		}
	})
}

// The commands that lead to a decision name the points of the research that no
// item answers. The records stay valid, because only a person can judge that.
func TestUnansweredResearch(t *testing.T) {
	researchLinkProject(t)
	const title = "Points of the research that no item answers"
	const row = "REC-01  unanswered  Adopt — Read the server clock once per request"
	const shown = "REC-01  Adopt  Read the server clock once per request"
	answer := func(file, from string) {
		t.Helper()
		putFile(t, file, strings.Replace(readFile(t, file), from, from+" [REC-01](research.md)", 1))
	}
	contains(t, cliResult(t, 0, "requirements", "check", workflowID), "requirements.md", row, "[REC-01](research.md)")
	scope := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(scope, "Show the deadline.", "...", 1))
	contains(t, cliResult(t, 1, "requirements", "check", workflowID), "Complete FR-02", row)
	putFile(t, scopeFile, scope)
	first := cliResult(t, 0, "approve", workflowID, "--dry-run")
	contains(t, first, title, shown)
	without(t, first, "Open points")
	var view approvalReport
	if err := json.Unmarshal([]byte(cliResult(t, 0, "approve", workflowID, "--dry-run", "--json")), &view); err != nil || len(view.Unanswered) != 1 || view.Unanswered[0].ID != "REC-01" {
		t.Fatal(view, err)
	}
	approveFixture(t, "requirements")
	without(t, cliResult(t, 0, "requirements", "check", workflowID), row)
	approved := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(approved, "Show the deadline.", "Show the new deadline.", 1))
	contains(t, cliResult(t, 0, "requirements", "check", workflowID), row)
	putFile(t, scopeFile, approved)
	publishDraftEdit(t, spec.Requirements, `[{"op":"amend","actor":"Engineer","source":"Planning session","date":"2026-12-19","title":"Name the hour","changes":["FR-02"],"before":"Show the deadline.","after":"Show the hour.","why":"The desk plans the day.","impact":"Repeat AC-01."}]`,
		`{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-02"}]},{"op":"invalidate","target":"requirements"}`, true)
	contains(t, cliResult(t, 0, "requirements", "check", workflowID), row)
	putFile(t, scopeFile, approved)

	cliResult(t, 0, "plan", "new", workflowID)
	putFile(t, planDraftFile, filled(readFile(t, planDraftFile)))
	contains(t, cliResult(t, 0, "plan", "check", workflowID), "plan.md", row)
	contains(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), title, shown)
	answer(planDraftFile, "- M01.TASK01: Confirm timeouts")
	without(t, cliResult(t, 0, "plan", "check", workflowID), row)
	without(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), title)
	if by := citedBy(t, "REC-01"); len(by) != 1 || by[0].ID != planDraftFile {
		t.Fatal(by)
	}
}

// A decision never says that nothing is open when Faber could not read the
// research.
func TestUnreadResearch(t *testing.T) {
	researchLinkProject(t)
	putFile(t, researchDraftFile, strings.Replace(readFile(t, researchDraftFile), "**Adopt** —", "**Maybe** —", 1))
	view := cliResult(t, 0, "approve", workflowID, "--dry-run")
	contains(t, view, "Research", "invalid, so its points were not compared")
	without(t, view, "Open points")
	contains(t, cliResult(t, 0, "requirements", "check", workflowID), "The research is invalid", "faber research check "+workflowID)
	contains(t, cliResult(t, 0, "requirements", "check", workflowID, "--json"), `"unread_research": "invalid"`)
}

// Whoever reads one item sees both sides of it, and a challenge reaches the
// author with the command that checks the research.
func TestResearchLinks(t *testing.T) {
	researchLinkProject(t)
	source := readDraftFocus(t, "research", "--item", "REF-01").Item
	if !slices.ContainsFunc(source.Incoming, func(l spec.ChoiceLink) bool { return l.Relation == "Supports" && l.ID == "REC-01" }) {
		t.Fatal(source.Incoming)
	}
	var h challengeHandoff
	raw := callEdit(t, 0, challengeInput, "challenge", "handoff", researchDraftFile, "--field", "recommendations", "--input", "-", "--json")
	if err := json.Unmarshal([]byte(raw), &h); err != nil || h.Owner != spec.Research || h.Command != "research check "+workflowID || !strings.Contains(h.Current, "The hourly cleanup") {
		t.Fatal(err, raw)
	}
}
