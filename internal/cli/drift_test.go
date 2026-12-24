package cli

import (
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

// A check names what the owner approved and is no longer there. The text shows
// the items, and JSON holds the lines too.
func TestCheckNamesWhatChangedSinceTheApproval(t *testing.T) {
	const again = "  The owner has to approve this text again\n"
	check := func(kind string, args ...string) string {
		t.Helper()
		return strings.ReplaceAll(cliResult(t, 0, append([]string{kind, "check", workflowID}, args...)...), today(), "<date>")
	}
	committedScope(t, holdScope)
	openPlan(t)
	approveNow(t, spec.Plan)
	commitAll(t)
	without(t, check("requirements")+check("plan"), "changed since")

	replaceOnce(t, scopeFile, "Refuse a second hold on a room.", "Refuse any second hold.", "- NG-01: Prices.\n", "- NG-02: Prices.\n")
	contains(t, check("requirements"), `  requirements.md changed since Ana Lima approved it on <date>
    NG-02  new
    FR-01  changed  cited by AC-01, AC-02
    NG-01  gone
`+again)
	contains(t, check("requirements", "--json"), `"since_approval": [`, `"actor": "Ana Lima"`, "- NG-01: Prices.", `"cited_by": [`, `"AC-01"`)

	// A word outside the items counts too, because the owner read it.
	replaceOnce(t, scopeFile, "Refuse any second hold.", "Refuse a second hold on a room.", "- NG-02: Prices.\n", "- NG-01: Prices.\n", "The desk finds out at check-in.", "Nobody finds out.")
	contains(t, check("requirements"), "  requirements.md changed since Ana Lima approved it on <date>, outside its items\n"+again)
	replaceOnce(t, scopeFile, "Nobody finds out.", "The desk finds out at check-in.")

	replaceOnce(t, planFile, "- M02.TASK01: Send the name.", "- M02.TASK01: Send the full name.")
	contains(t, check("plan"), "  plan.md changed since Ana Lima approved it on <date>\n    M02.TASK01  changed\n"+again)
	// Nobody can tell what changed under an approval that is gone, and the scope did not.
	kept := readFile(t, planFile)
	start, end := strings.Index(kept, "- **Status** approved"), strings.Index(kept, " -->\n\n## 1.")
	putFile(t, planFile, kept[:start]+"- **Status** pending"+kept[end+len(" -->"):])
	lost := check("plan")
	contains(t, lost, "What changed in plan.md since then is unknown, so read the whole record\n", again)
	without(t, lost, "requirements.md changed")
	putFile(t, planFile, kept)
	// Taking the approval off by hand hides nothing.
	replaceOnce(t, planFile, "- **Status** approved\n- **Decided by** Ana Lima\n", "- **Status** pending\n")
	contains(t, check("plan"), "  plan.md changed since Ana Lima approved it on <date>\n    M02.TASK01  changed\n"+again)
}

// The index lists what a record declares, and one item comes with both sides of
// its links.
func TestShowOneItem(t *testing.T) {
	committedScope(t, holdScope)
	openPlan(t)
	approveNow(t, spec.Plan)
	show := func(kind string, args ...string) string {
		t.Helper()
		return cliResult(t, 0, append([]string{kind, "show", workflowID}, args...)...)
	}
	contains(t, show("requirements", "--index"), "  requirements.md  recognized  sha256:", "  Approval         approved\n",
		"    L25  G-01     Give a room to one guest.\n", "    L46  AC-02    Free the room at the deadline\n")
	index := show("plan", "--index")
	contains(t, index, "M01          Refuse a second hold\n", "M01.TASK01   Take the lock.\n", "M02          Tell the desk\n", "FINAL03      Ask the desk.\n")
	if strings.Count(index, "  M01  ") != 1 {
		t.Fatal("the groups of a milestone are not items\n" + index)
	}
	contains(t, show("requirements", "--item", "FR-01"), `
  FR-01  L34

- FR-01 (G-01, G-02): Refuse a second hold on a room.

    Names     G-01   Supports  requirements.md:34
    Names     G-02   Supports  requirements.md:34
    Named by  AC-01  Covers    requirements.md:43
    Named by  AC-02  Covers    requirements.md:46
`)
	contains(t, show("requirements", "--item", "AC-01"), "  AC-01  L43–L45\n", "  - Then the service refuses at once\n", "Named by  M01.VAL01  Validates  plan.md:")
	contains(t, cliFailure(t, "plan", "show", workflowID, "--item", "M09"), "plan.md has no M09. `faber plan show "+workflowID+" --index` lists what it has")
}

// Section 1 belongs to Faber. A line that someone wrote there goes away with the
// next entry, in plain sight.
func TestRecordShowsTheLinesThatItDrops(t *testing.T) {
	committedScope(t, holdScope)
	openPlan(t)
	approveNow(t, spec.Plan)
	cliResult(t, 0, "execution", "new", workflowID)
	const file = workflowDir + "execution.md"
	record := func(args ...string) string {
		t.Helper()
		return callEdit(t, 0, `[{"op":"title","text":"The lock holds"},{"op":"done","ids":["M01.TASK01"]}]`,
			append([]string{"execution", "record", workflowID, "--expect", digest(readFile(t, file)), "--input", "-"}, args...)...)
	}
	replaceOnce(t, file, "- [ ] M02.TASK01", "- [x] M02.TASK01")
	contains(t, cliResult(t, 1, "execution", "check", workflowID), "computed  Section 1 does not match the evidence. The next `faber execution record` writes it again\n")
	const dropped, why = "    -  - [x] M02.TASK01: Send the name.\n", "  Warning  The lines after - were in section 1 and Faber did not write them\n"
	contains(t, record("--dry-run"), "Would update  execution.md\n", dropped, "[x]  M01.TASK01\n", why)
	contains(t, record(), "Updated  execution.md", dropped, why)
	without(t, readFile(t, file), "- [x] M02.TASK01")
	contains(t, cliResult(t, 0, "execution", "check", workflowID), "recognized")
}
