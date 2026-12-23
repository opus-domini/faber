package cli

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
)

// The spec these tests decide on. It has two goals, two FRs, one NFR and three
// criteria, and nothing in it is open.
const holdScope = `<!-- faber:requirements v7 en -->
# Requirements — hold one room

- **Track** standard
- **Status** pending

## 1. Summary and Problem

Two guests can hold one room. The desk finds out at check-in.

## 2. Current Context (Repository Evidence)

The booking service writes without a lock.

## 3. Goals

- G-01: Give a room to one guest.
- G-02: Tell the desk at once.

## 4. Out of Scope (Non-Goals)

- NG-01: Prices.

## 5. Functional Requirements

- FR-01 (G-01, G-02): Refuse a second hold on a room.
- FR-02 (G-02): Show the holder.

## 6. Non-Functional Requirements and Invariants

- NFR-01: Read one clock.

## 7. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Refuse the second guest
  - When a second guest asks for a held room
  - Then the service refuses at once
- AC-02 (FR-01): Free the room at the deadline

  #### Scenario Outline: Check the boundary

  - When a guest asks at <time>
  - Then the room is <state>

  ##### Examples:

  | time     | state |
  | -------- | ----- |
  | 11:59:59 | held  |
  | 12:00:00 | free  |

- AC-03 (FR-02): Show the holder
  - When the desk opens the room
  - Then the desk reads the name of the holder

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: Change the booking guide.

## 9. Risks and Mitigations

- RISK-01: A clock that jumps frees a room early.

## 10. Decisions and Open Questions

The owner keeps every choice here.
`

const (
	openQuestion = `
#### Q-01

**Who can end a hold?**

- **For** Owner
- Affects FR-02

**Impact** The desk needs a button.

**Suggested** The desk only.
`
	delegatedQuestion = `
#### Q-02

**Where does the lock live?**

- **Delegated to** Plan
- Affects FR-01

**Impact** Two services write.
`
	pendingAmendment = `
#### AMD-01

**Refuse for a day**

- Changes FR-02
- **Changed** 2026-12-13
- **Confirmation** Pending

**Before** Show the holder.

**After** Show the holder and the hour.

**Why** The desk plans the day.

**Impact** AC-03 needs the hour.
`
)

// approveProject adopts a directory without Git and writes the example spec.
func approveProject(t *testing.T, scope string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("NO_COLOR", "1")
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
	putFile(t, scopeFile, scope)
}

func gitName(t *testing.T, name string) {
	t.Helper()
	putFile(t, filepath.Join(os.Getenv("HOME"), ".gitconfig"), "[user]\n\tname = "+name+"\n\temail = desk@example.com\n")
}

func gitRun(t *testing.T, args ...string) {
	t.Helper()
	// A commit starts maintenance in the background, whose files come and go
	// while a test reads the project.
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-c", "maintenance.auto=false"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func commitAll(t *testing.T) {
	t.Helper()
	gitRun(t, "add", "-A")
	gitRun(t, "commit", "-q", "-m", "Save")
}

// replaceOnce edits a file by hand. The old text must occur once.
func replaceOnce(t *testing.T, path string, pairs ...string) {
	t.Helper()
	body := readFile(t, path)
	for i := 0; i < len(pairs); i += 2 {
		if strings.Count(body, pairs[i]) != 1 {
			t.Fatalf("%q occurs %d times in %s", pairs[i], strings.Count(body, pairs[i]), path)
		}
		body = strings.Replace(body, pairs[i], pairs[i+1], 1)
	}
	putFile(t, path, body)
}

// approveNow records the decision that waits, the way a script does.
func approveNow(t *testing.T, kind string) approvalReport {
	t.Helper()
	path := workflowDir + kind + ".md"
	before := readFile(t, path)
	call := append(approval(t, kind, "Ana Lima", "PR 12"), "--json")
	var r approvalReport
	if err := json.Unmarshal([]byte(cliResult(t, 0, call...)), &r); err != nil {
		t.Fatal(err)
	}
	if r.Kind != kind || r.Path != path || r.Digest != digest(before) || r.After != digest(readFile(t, path)) || r.Approval.State != spec.GateApproved {
		t.Fatalf("%+v", r)
	}
	return r
}

// holdPlan has two milestones and three final checks. Six items is the least that
// two complete milestones can have.
const holdPlan = `
Use one lock for every hold.

## 2. Architectural Decisions and Boundaries

The booking service owns the lock.

## 3. Impact on docs and ADRs

Revise the booking guide.

## 4. Execution Strategy and Ordering

Add the lock before the name.

## 5. Implementation Milestones

### M01: Refuse a second hold

#### M01 Tasks

- M01.TASK01 (IMP-01): Take the lock.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Ask twice for one room.

#### M01 Closure criteria

- M01.CLOSE01: No room has two guests.

### M02: Tell the desk

#### M02 Tasks

- M02.TASK01: Send the name.

#### M02 Validations

- M02.VAL01 (AC-03): Read the desk.

#### M02 Closure criteria

- M02.CLOSE01: The desk agrees.

## 6. Final Integrated Validation

### Local

- FINAL01: Run every test.
- FINAL02: Read the guide.
- FINAL03: Ask the desk.
`

func openPlan(t *testing.T) {
	t.Helper()
	cliResult(t, 0, "plan", "new", workflowID)
	const summary = "## 1. Executive Summary and Target State\n"
	header, _, ok := strings.Cut(readFile(t, planDraftFile), summary)
	if !ok {
		t.Fatal("the plan has another form")
	}
	putFile(t, planDraftFile, header+summary+holdPlan)
	cliResult(t, 0, "plan", "check", workflowID)
}

func approvalOf(t *testing.T, kind string) spec.Approval {
	t.Helper()
	f := readDraftFocus(t, kind, "--index")
	if f.Approval == nil {
		t.Fatal("no approval", f)
	}
	return *f.Approval
}

func today() string { return time.Now().Format(time.DateOnly) }

// contains checks that every fragment is there, in this order.
func contains(t *testing.T, text string, fragments ...string) {
	t.Helper()
	rest := text
	for _, f := range fragments {
		_, after, ok := strings.Cut(rest, f)
		if !ok {
			t.Fatalf("missing %q, or it comes too early, in\n%s", f, text)
		}
		rest = after
	}
}

func TestApproveHelp(t *testing.T) {
	help := cliResult(t, 0, "approve", "--help")
	contains(t, help, "Faber records who decided, when, where and on which exact text. It does not\nverify the person.")
	for _, bad := range []string{"authenticated", "verified", "guarantees"} {
		if strings.Contains(help, bad) {
			t.Fatalf("the help promises too much with %q:\n%s", bad, help)
		}
	}
	for _, args := range [][]string{{"approve"}, {"approve", "a", "b"}} {
		cliResult(t, 64, args...)
	}
}

// The seal and the order of the lines are a contract with every record that
// already exists, so read them from the file and not through the code.
func TestApprovalBlock(t *testing.T) {
	approveProject(t, holdScope)
	sealedAs := func(t *testing.T, path, block string) {
		t.Helper()
		body := readFile(t, path)
		contains(t, body, block)
		_, seal, _ := strings.Cut(body, block)
		seal, _, _ = strings.Cut(seal, " -->\n\n## 1.")
		if want := digest(path + "\x00" + strings.Replace(body, seal, "", 1)); seal != want {
			t.Fatalf("seal %s, want %s", seal, want)
		}
	}
	decision := "- **Status** approved\n- **Decided by** Ana Lima\n- **Date** " + today() + "\n- **Source** PR 12\n\n<!-- faber:approval\n"
	scope := approveNow(t, spec.Requirements)
	sealedAs(t, scopeFile, "# Requirements — hold one room\n\n- **Track** standard\n"+decision+"     reviewed "+scope.Digest+"\n     bound ")
	openPlan(t)
	plan := approveNow(t, spec.Plan)
	sealedAs(t, planDraftFile, "\n\n- **Requirements** [requirements.md](requirements.md)\n"+decision+"     reviewed "+plan.Digest+"\n     scope "+scope.After+"\n     bound ")
	// The next approval keeps one line about this one.
	_, seal, _ := strings.Cut(readFile(t, scopeFile), "bound ")
	seal, _, _ = strings.Cut(seal, " -->")
	replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
	scope = approveNow(t, spec.Requirements)
	sealedAs(t, scopeFile, decision+"     earlier "+seal+" "+today()+" Ana Lima, PR 12\n     reviewed "+scope.Digest+"\n     bound ")
	cliResult(t, 0, "check")
}

func TestApproveOperationIsGone(t *testing.T) {
	approveProject(t, holdScope)
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil {
		t.Fatal(err)
	}
	for _, op := range v.Authoring.Operations {
		if op.Action == "approve" {
			t.Fatalf("%+v still offers an approval", op)
		}
	}
	send := func(kind, request string) string {
		t.Helper()
		return inspectDraftEdit(t, kind, request, `{"op":"approve","target":"`+kind+`"}`, 64)
	}
	old := func(kind string) string {
		return `{"op":"approve","digest":"` + digest(readFile(t, workflowDir+kind+".md")) + `","actor":"Ana Lima","date":"2026-12-19","source":"PR 12"}`
	}
	const goal = `{"op":"add","kind":"G","text":"Another goal."}`
	for _, request := range []string{"[" + old(spec.Requirements) + "]", "[" + goal + "," + old(spec.Requirements) + "]", `[{"op":"approve"}]`} {
		contains(t, send(spec.Requirements, request), "`faber approve "+workflowID+"`")
	}
	approveNow(t, spec.Requirements)
	openPlan(t)
	contains(t, send(spec.Plan, "["+old(spec.Plan)+"]"), "`faber approve "+workflowID+"`")
	for _, kind := range []string{spec.Requirements, spec.Plan} {
		help := cliResult(t, 0, kind, "edit", "--help")
		contains(t, help, "faber approve")
		if strings.Contains(help, "  approve  ") || strings.Contains(help, "Grant approve") {
			t.Fatal(help)
		}
	}
}

func TestApproveIsTheCommand(t *testing.T) {
	approveProject(t, holdScope)
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil || !slices.Contains(v.Capabilities, "approve") {
		t.Fatal(v.Capabilities, err)
	}
	contains(t, cliError(t, "plan", "new", workflowID), "`faber approve "+workflowID+"`")
	approveNow(t, spec.Requirements)
	openPlan(t)
	contains(t, cliError(t, "execution", "new", workflowID), "`faber approve "+workflowID+"`")
}

func TestApproveIgnoresAWrongDate(t *testing.T) {
	// The block of an earlier version could carry any date. Write one with its seal.
	sealed := func(t *testing.T) {
		t.Helper()
		approveNow(t, spec.Requirements)
		body := strings.Replace(readFile(t, scopeFile), "- **Date** "+today(), "- **Date** 2030-01-01", 1)
		head, tail, _ := strings.Cut(body, "bound ")
		_, tail, _ = strings.Cut(tail, " -->")
		head += "bound "
		tail = " -->" + tail
		putFile(t, scopeFile, head+digest(scopeFile+"\x00"+head+tail)+tail)
		if g := approvalOf(t, spec.Requirements); g.State != spec.GateApproved || g.Date != "2030-01-01" {
			t.Fatal(g)
		}
	}
	t.Run("continue to the plan", func(t *testing.T) {
		approveProject(t, holdScope)
		sealed(t)
		openPlan(t)
		if r := approveNow(t, spec.Plan); r.Approval.Date != today() {
			t.Fatal(r)
		}
		cliResult(t, 0, "execution", "new", workflowID, "--dry-run")
	})
	t.Run("approve the same record again", func(t *testing.T) {
		approveProject(t, holdScope)
		sealed(t)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		if r := approveNow(t, spec.Requirements); r.Approval.Date != today() {
			t.Fatal(r)
		}
		if body := readFile(t, scopeFile); strings.Count(body, "     earlier sha256:") != 1 || !strings.Contains(body, " 2030-01-01 Ana Lima, PR 12\n") {
			t.Fatal(body)
		}
	})
}

func TestApproveFromEveryState(t *testing.T) {
	scope := func(t *testing.T) { t.Helper(); approveProject(t, holdScope); approveNow(t, spec.Requirements) }
	both := func(t *testing.T) { t.Helper(); scope(t); openPlan(t); approveNow(t, spec.Plan) }
	amend := func(t *testing.T) {
		t.Helper()
		scope(t)
		publishDraftEdit(t, spec.Requirements, `[{"op":"amend","actor":"Engineer","source":"Planning session","date":"2026-12-19","title":"Name the hour","changes":["FR-02"],"before":"Show the holder.","after":"Show the holder and the hour.","why":"The desk plans the day.","impact":"Repeat AC-03."}]`,
			`{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-02"}]},{"op":"invalidate","target":"requirements"}`, true)
	}
	for _, tc := range []struct {
		name, kind, from string
		start            func(*testing.T)
		// kept is text that the approval must leave in the file.
		kept    []string
		earlier int
		screen  string
	}{
		{name: "pending", kind: spec.Requirements, from: spec.GatePending, screen: "none yet",
			start: func(t *testing.T) { approveProject(t, holdScope) }},
		{name: "research in an unknown form", kind: spec.Requirements, from: spec.GatePending, screen: "none yet",
			start: func(t *testing.T) {
				approveProject(t, holdScope)
				putFile(t, workflowDir+"research.md", "# Notes\n\nNo marker.\n")
			}},
		{name: "decided before Faber wrote approvals", kind: spec.Requirements, from: spec.GateUnrecorded, screen: "not recorded, because it came before Faber wrote approvals",
			start: func(t *testing.T) {
				approveProject(t, strings.Replace(holdScope, "- **Status** pending\n", "- **Status** unrecorded\n\nAna Lima approved it on 2026-12-01.\n", 1))
			},
			kept: []string{" -->\n\nAna Lima approved it on 2026-12-01.\n\n## 1."}},
		{name: "scope with one word changed", kind: spec.Requirements, from: spec.GateReopened, earlier: 1, screen: "reopened, because the file changed after it",
			start: func(t *testing.T) { scope(t); replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.") }},
		{name: "plan with one word changed", kind: spec.Plan, from: spec.GateReopened, earlier: 1, screen: "reopened, because the file changed after it",
			start: func(t *testing.T) { both(t); replaceOnce(t, planDraftFile, "Send the name.", "Send the full name.") }},
		{name: "plan for an earlier scope", kind: spec.Plan, from: spec.GateReopened, earlier: 1, screen: "reopened, because the scope changed after it",
			start: func(t *testing.T) {
				both(t)
				replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
				approveNow(t, spec.Requirements)
			}},
		{name: "confirmed amendment", kind: spec.Requirements, from: spec.GateReopened, earlier: 1, screen: "reopened, because AMD-01 was confirmed",
			start: func(t *testing.T) {
				amend(t)
				publishDraftEdit(t, spec.Requirements, `[{"op":"confirm","id":"AMD-01","actor":"Owner","date":"2026-12-19","source":"Recorded confirmation"},{"op":"replace-text","id":"FR-02","old":"Show the holder.","new":"Show the holder and the hour."}]`,
					`{"op":"confirm","target":"AMD-01"},{"op":"replace-text","target":"FR-02","exact":"Show the holder and the hour."}`, true)
			},
			kept: []string{"- FR-02 (G-02): Show the holder and the hour.\n", "**Confirmed by** Owner"}},
		{name: "unconfirmed amendment", kind: spec.Requirements, from: spec.GateProposed, earlier: 1, screen: "on hold since AMD-01 was proposed",
			start: amend,
			kept:  []string{"- FR-02 (G-02): Show the holder.\n", "- **Confirmation** Pending"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.start(t)
			path := workflowDir + tc.kind + ".md"
			if g := approvalOf(t, tc.kind); g.State != tc.from {
				t.Fatalf("the test starts from %s, want %s", g.State, tc.from)
			}
			before := readFile(t, path)
			shown := cliResult(t, 0, "approve", workflowID, "--dry-run")
			contains(t, shown, "  Approval ", tc.screen+"\n")
			if tc.from == spec.GateProposed {
				contains(t, shown, "Amendments without a confirmation\n  AMD-01  Name the hour\n")
			}
			approveNow(t, tc.kind)
			body := readFile(t, path)
			if got := strings.Count(body, "     earlier sha256:"); got != tc.earlier || strings.Count(body, "\n- **Status** approved\n") != 1 {
				t.Fatalf("%d earlier approvals, want %d\n%s", got, tc.earlier, body)
			}
			// Every line above the status stays.
			header, _, _ := strings.Cut(before, "- **Status** ")
			if !strings.HasPrefix(body, header+"- **Status** ") {
				t.Fatal("the approval changed the header above its lines")
			}
			contains(t, body, tc.kept...)
			_, prose, _ := strings.Cut(before, "\n## 1.")
			if !strings.HasSuffix(body, "\n## 1."+prose) {
				t.Fatal("the approval changed the record below its header")
			}
			cliResult(t, 0, tc.kind, "check", workflowID)
			if tc.kind == spec.Plan {
				cliResult(t, 0, "execution", "new", workflowID, "--dry-run")
			}
		})
	}
	t.Run("new criterion that the plan does not validate", func(t *testing.T) {
		both(t)
		replaceOnce(t, scopeFile, "- AC-03 (FR-02)", "- AC-04 (NFR-01): Read one clock\n  - When both services ask for the time\n  - Then they read one value\n- AC-03 (FR-02)")
		next := []string{"plan.md is not ready", "AC-04", "`faber plan check " + workflowID + "`"}
		contains(t, cliResult(t, 0, approval(t, spec.Requirements, "Ana Lima", "PR 12")...), append([]string{"Recorded in " + scopeFile}, next...)...)
		contains(t, cliError(t, "approve", workflowID), next...)
	})
	t.Run("next step", func(t *testing.T) {
		both(t)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		contains(t, cliResult(t, 0, approval(t, spec.Requirements, "Ana Lima", "PR 12")...), "Recorded in "+scopeFile, "Decide on the plan with `faber approve "+workflowID+"`")
		contains(t, cliResult(t, 0, approval(t, spec.Plan, "Ana Lima", "PR 12")...), "Recorded in "+planDraftFile, "`faber execution new "+workflowID+"`")
	})
}

// The states of an approval and what moves a record from one to the next, as the
// diagram of the lifecycle page draws them.
func TestApprovalStates(t *testing.T) {
	const drop, rule = "Read one clock.", "Read one shared clock."
	is := func(t *testing.T, scope, plan string) {
		t.Helper()
		if got := approvalOf(t, spec.Requirements).State; got != scope {
			t.Fatalf("requirements.md is %s, want %s", got, scope)
		}
		if plan == "" {
			return
		}
		if got := approvalOf(t, spec.Plan).State; got != plan {
			t.Fatalf("plan.md is %s, want %s", got, plan)
		}
	}
	both := func(t *testing.T) {
		t.Helper()
		approveProject(t, holdScope)
		is(t, spec.GatePending, "")
		approveNow(t, spec.Requirements)
		openPlan(t)
		is(t, spec.GateApproved, spec.GatePending)
		approveNow(t, spec.Plan)
		is(t, spec.GateApproved, spec.GateApproved)
	}
	t.Run("an edit reopens, and undoing it restores the approval", func(t *testing.T) {
		both(t)
		replaceOnce(t, scopeFile, drop, rule)
		is(t, spec.GateReopened, spec.GateReopened)
		cliResult(t, 1, "execution", "new", workflowID)
		replaceOnce(t, scopeFile, rule, drop)
		is(t, spec.GateApproved, spec.GateApproved)
		replaceOnce(t, planDraftFile, "Send the name.", "Send the full name.")
		is(t, spec.GateApproved, spec.GateReopened)
	})
	t.Run("a new approval closes what was reopened", func(t *testing.T) {
		both(t)
		replaceOnce(t, scopeFile, drop, rule)
		approveNow(t, spec.Requirements)
		is(t, spec.GateApproved, spec.GateReopened)
		approveNow(t, spec.Plan)
		is(t, spec.GateApproved, spec.GateApproved)
	})
	t.Run("the editor changes a reopened plan and refuses an approved one", func(t *testing.T) {
		both(t)
		const edit, grant = `[{"op":"replace","id":"M01.TASK01","old":"Take one lock.","text":"Take a lock."}]`, `{"op":"replace","target":"M01.TASK01"}`
		if out := inspectDraftEdit(t, spec.Plan, strings.Replace(edit, "one lock", "the lock", 1), grant, 1); !strings.Contains(out, "the approval of plan.md is approved, so plan edit is closed") {
			t.Fatal(out)
		}
		replaceOnce(t, planDraftFile, "Take the lock.", "Take one lock.")
		publishDraftEdit(t, spec.Plan, edit, grant, true)
		is(t, spec.GateApproved, spec.GateReopened)
		approveNow(t, spec.Plan)
	})
	t.Run("an edit under an amendment names no amendment", func(t *testing.T) {
		approveProject(t, holdScope)
		approveNow(t, spec.Requirements)
		publishDraftEdit(t, spec.Requirements, `[{"op":"amend","actor":"Engineer","source":"Planning session","date":"2026-12-19","title":"Name the hour","changes":["FR-02"],"before":"Show the holder.","after":"Show the holder and the hour.","why":"The desk plans the day.","impact":"Repeat AC-03."}]`,
			`{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-02"}]},{"op":"invalidate","target":"requirements"}`, true)
		is(t, spec.GateProposed, "")
		replaceOnce(t, scopeFile, drop, rule)
		if g := approvalOf(t, spec.Requirements); g.State != spec.GateReopened || g.Amendment != "" {
			t.Fatal(g)
		}
		contains(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), "reopened, because the file changed after it\n")
	})
	t.Run("nothing reopens once the work began", func(t *testing.T) {
		both(t)
		cliResult(t, 0, "execution", "new", workflowID)
		is(t, spec.GateApproved, spec.GateApproved)
		replaceOnce(t, scopeFile, drop, rule)
		is(t, spec.GateInvalid, spec.GateInvalid)
		contains(t, cliError(t, "approve", workflowID), "approvals are closed", "Undo any later edit")
		replaceOnce(t, scopeFile, rule, drop)
		is(t, spec.GateApproved, spec.GateApproved)
	})
	t.Run("a damaged approval covers nothing", func(t *testing.T) {
		both(t)
		replaceOnce(t, scopeFile, "- **Decided by** Ana Lima\n", "")
		is(t, spec.GateInvalid, spec.GateReopened)
	})
}

func TestApproveRefusals(t *testing.T) {
	both := func(t *testing.T) {
		t.Helper()
		approveProject(t, holdScope)
		approveNow(t, spec.Requirements)
		openPlan(t)
		approveNow(t, spec.Plan)
	}
	closed := []string{"approvals are closed", "Undo any later edit", "new spec"}
	for _, tc := range []struct {
		name  string
		start func(*testing.T)
		next  []string
	}{
		{"no requirements", func(t *testing.T) {
			approveProject(t, holdScope)
			putFile(t, workflowDir+"research.md", "# Notes\n")
			if err := os.Remove(scopeFile); err != nil {
				t.Fatal(err)
			}
		}, []string{"requirements.md does not exist", "`faber requirements new " + workflowID + "`"}},
		{"incomplete criterion", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "  - Then the desk reads the name of the holder\n", "", 1))
		}, []string{"requirements.md is not ready", "Complete the scenario with When and Then", "`faber requirements check " + workflowID + "`"}},
		{"two decisions in the header", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "- **Status** pending\n", "- **Status** pending\n- **Status** pending\n", 1))
		}, []string{"requirements.md is not ready for a decision. L6: Repeated field Status", "`faber requirements check " + workflowID + "`"}},
		{"another decision below the first", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "- **Status** pending\n", "- **Status** pending\n\n- **Decided by** Ana Lima\n", 1))
		}, []string{"requirements.md is not ready for a decision. L7: Keep Decided by at the top, with the other fields", "`faber requirements check " + workflowID + "`"}},
		{"decision by hand", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "- **Status** pending\n", "- **Status** approved by Ana Lima\n", 1))
		}, []string{"requirements.md is not ready for a decision. L5: Expected - **Status** pending. Only `faber approve` records a decision", "`faber requirements check " + workflowID + "`"}},
		{"an approved scope with another decision", func(t *testing.T) {
			committedScope(t, holdScope)
			replaceOnce(t, scopeFile, "- **Status** approved\n", "- **Status** rejected\n")
		}, []string{"requirements.md is not ready for a decision. L5: Expected - **Status** pending"}},
		{"no status", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "- **Status** pending\n", "", 1))
		}, []string{"requirements.md is not ready for a decision. L1: Add - **Status** pending to the list under the title"}},
		{"requirements missing under a plan", func(t *testing.T) {
			both(t)
			if err := os.Remove(scopeFile); err != nil {
				t.Fatal(err)
			}
		}, []string{"requirements.md is missing and plan.md follows it", "Restore requirements.md from the Git history or from a copy"}},
		{"text that is not UTF-8", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "NG-01: Prices.", "NG-01: Caf\xe9.", 1))
			cliResult(t, 0, "requirements", "check", workflowID)
		}, []string{"requirements.md is not ready", "UTF-8", "`faber requirements check " + workflowID + "`"}},
		{"NUL byte", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "NG-01: Prices.", "NG-01: Prices\x00.", 1))
		}, []string{"requirements.md is not ready", "NUL", "`faber requirements check " + workflowID + "`"}},
		{"no plan", func(t *testing.T) {
			approveProject(t, holdScope)
			approveNow(t, spec.Requirements)
		}, []string{"plan.md does not exist", "`faber plan new " + workflowID + "`"}},
		{"incomplete plan", func(t *testing.T) {
			approveProject(t, holdScope)
			approveNow(t, spec.Requirements)
			cliResult(t, 0, "plan", "new", workflowID)
		}, []string{"plan.md is not ready", "`faber plan check " + workflowID + "`"}},
		{"both approved", both, []string{"the scope and the plan are approved", "`faber execution new " + workflowID + "`"}},
		{"execution", func(t *testing.T) {
			both(t)
			cliResult(t, 0, "execution", "new", workflowID)
		}, closed},
		{"execution after an edit", func(t *testing.T) {
			both(t)
			cliResult(t, 0, "execution", "new", workflowID)
			replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		}, closed},
		{"review with incomplete requirements", func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "Read one clock.", "...", 1))
			putFile(t, workflowDir+"review.md", "# A review\n")
		}, closed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.start(t)
			before := projectTree(t)
			for _, args := range [][]string{nil, {"--dry-run"}, {"--by", "Ana Lima"}, {"--expect", "sha256:0", "--by", "Ana Lima", "--source", "PR 12"}} {
				contains(t, cliError(t, append([]string{"approve", workflowID}, args...)...), tc.next...)
			}
			var failure struct {
				Error struct{ Code, Message string }
			}
			if err := json.Unmarshal([]byte(cliResult(t, 1, "approve", workflowID, "--json")), &failure); err != nil {
				t.Fatal(err)
			}
			contains(t, failure.Error.Message, tc.next...)
			refusedAtATerminal(t, tc.next)
			if !maps.Equal(before, projectTree(t)) {
				t.Fatal("a refusal changed the project")
			}
		})
	}
}

// Nobody should answer a question whose answer cannot be written.
func TestApproveAFileItCannotReplace(t *testing.T) {
	for reason, start := range map[string]func() error{
		"read-only":             func() error { return os.Chmod(scopeFile, 0o400) },
		"hard link not allowed": func() error { return os.Link(scopeFile, "copy.md") },
	} {
		t.Run(reason, func(t *testing.T) {
			approveProject(t, holdScope)
			gitName(t, "Ana Lima")
			if err := start(); err != nil {
				t.Fatal(err)
			}
			before := projectTree(t)
			for _, args := range [][]string{{"approve", workflowID, "--dry-run"}, approval(t, spec.Requirements, "Ana Lima", "PR 12")} {
				contains(t, cliError(t, args...), reason, scopeFile)
			}
			refusedAtATerminal(t, []string{reason, scopeFile})
			if !maps.Equal(before, projectTree(t)) {
				t.Fatal("a refusal changed the project")
			}
		})
	}
}

// Two commands must not write at once, so the decision takes the project lock.
func TestApproveWaitsForNobody(t *testing.T) {
	approveProject(t, holdScope)
	call := approval(t, spec.Requirements, "Ana Lima", "PR 12")
	root, err := os.OpenRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	lock, err := safefs.Lock(root)
	if err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "approve", workflowID, "--dry-run")
	var out, diag strings.Builder
	if code := execute(t.Context(), strings.NewReader(""), &out, &diag, call, defaultDeps()); code != 1 || !strings.Contains(diag.String(), "another faber command is writing to it") {
		t.Fatal(code, out.String(), diag.String())
	}
	assertFile(t, scopeFile, holdScope)
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, call...)
}

// The date is the day of the person who decides, not the day in UTC. One of
// these two zones is always on another day than UTC.
func TestApproveOnTheLocalDay(t *testing.T) {
	for _, zone := range []string{"Pacific/Kiritimati", "Pacific/Pago_Pago"} {
		t.Run(zone, func(t *testing.T) {
			there, err := time.LoadLocation(zone)
			if err != nil {
				t.Skip("this system has no time zones", err)
			}
			approveProject(t, holdScope)
			call := append([]string{"approve", workflowID, "--by", "'Ana Lima'", "--source", "'PR 12'", "--expect"}, digest(holdScope))
			before := time.Now().In(there).Format(time.DateOnly)
			if code, out := inShell(t, "TZ="+zone+" faber "+strings.Join(call, " ")); code != 0 {
				t.Fatal(code, out)
			}
			after := time.Now().In(there).Format(time.DateOnly)
			if got := approvalOf(t, spec.Requirements).Date; got != before && got != after {
				t.Fatalf("%s, want %s", got, before)
			}
		})
	}
}

// An interrupted call that has every value still writes nothing.
func TestApproveInterrupted(t *testing.T) {
	approveProject(t, holdScope)
	before := projectTree(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out, diag strings.Builder
	if code := execute(ctx, strings.NewReader(""), &out, &diag, approval(t, spec.Requirements, "Ana Lima", "PR 12"), defaultDeps()); code != 1 {
		t.Fatal(code, out.String(), diag.String())
	}
	contains(t, diag.String(), "nothing was recorded, because the command was interrupted")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("an interrupted command changed the project")
	}
}

// lateContext is cancelled, and tells so only when the answer is there too.
type lateContext struct{ context.Context }

func (c lateContext) Done() <-chan struct{} {
	time.Sleep(2 * time.Millisecond)
	return c.Context.Done()
}

func TestReadAnswerInterrupted(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	// Chance must not decide between the two.
	for range 40 {
		if answer, err := readAnswer(lateContext{ctx}, strings.NewReader("y\n")); err == nil {
			t.Fatalf("%q counts after an interruption", answer)
		}
	}
	// The signal can take a moment longer than the line that came after it.
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	if answer, err := readAnswer(ctx, thenCancel{strings.NewReader("y\n"), cancel}); err == nil {
		t.Fatalf("%q counts before an interruption", answer)
	}
}

type thenCancel struct {
	io.Reader
	cancel func()
}

func (r thenCancel) Read(p []byte) (int, error) {
	defer time.AfterFunc(time.Millisecond, r.cancel)
	return r.Reader.Read(p)
}

// A call that names another text or record must not come back as a command that
// decides on this one.
func TestApproveNeverReusesAnotherDecision(t *testing.T) {
	refused := func(t *testing.T, args []string, want ...string) {
		t.Helper()
		before := projectTree(t)
		for _, extra := range [][]string{nil, {"--dry-run"}} {
			text := cliError(t, append(slices.Clone(args), extra...)...)
			contains(t, text, want...)
			if printedCommand.MatchString(text) {
				t.Fatal("the refusal offers a command", text)
			}
		}
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("a refusal changed the project")
		}
	}
	t.Run("text that changed", func(t *testing.T) {
		approveProject(t, holdScope)
		args := []string{"approve", workflowID, "--expect", digest(holdScope), "--by", "Ana Lima"}
		replaceOnce(t, scopeFile, "Refuse a second hold", "Accept a second hold")
		refused(t, args, "requirements.md is not the text you name", digest(readFile(t, scopeFile)), "Nothing was recorded")
	})
	t.Run("scope decision sent again", func(t *testing.T) {
		approveProject(t, holdScope)
		args := approval(t, spec.Requirements, "Ana Lima", "Comment on the scope")
		cliResult(t, 0, args...)
		openPlan(t)
		refused(t, args, "the decision that waits is on plan.md", digest(readFile(t, planDraftFile)), "Nothing was recorded")
	})
	t.Run("start of the digest", func(t *testing.T) {
		approveProject(t, holdScope)
		before := projectTree(t)
		_, hash, _ := strings.Cut(digest(holdScope), ":")
		for _, part := range []string{"sha256:" + hash[:12], hash[:12], hash} {
			for _, flag := range []string{"--expect", "--requirements"} {
				text := cliFailure(t, "approve", workflowID, flag, part, "--by", "Ana Lima", "--source", "PR 12")
				contains(t, text, "pass "+flag+" with the complete digest. That of requirements.md is now "+digest(holdScope))
				without(t, text, "is not the text you name")
			}
		}
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("a refusal changed the project")
		}
	})
	t.Run("record that waits", func(t *testing.T) {
		approveProject(t, holdScope)
		contains(t, cliFailure(t, "approve", workflowID), "cannot ask about requirements.md")
		approveNow(t, spec.Requirements)
		openPlan(t)
		contains(t, cliFailure(t, "approve", workflowID), "cannot ask about plan.md")
	})
}

func TestApproveNamesTheProjectElsewhere(t *testing.T) {
	approveProject(t, holdScope)
	project, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	want := "`faber -C '" + project + "' approve " + workflowID + "`"
	contains(t, cliError(t, "-C", project, "plan", "new", workflowID), want)
	var out, diag strings.Builder
	args := []string{"-C", project, "requirements", "edit", workflowID, "--input", "-", "--json",
		"--scope", `{"origin":"Test","role":"requirements","destination":"` + scopeFile + `","required":[{"op":"approve","target":"requirements"}],"exclude":["create"]}`, "--dry-run"}
	code := execute(t.Context(), strings.NewReader(`[{"op":"approve"}]`), &out, &diag, args, defaultDeps())
	var failure struct{ Error struct{ Message string } }
	if err := json.Unmarshal([]byte(out.String()), &failure); err != nil || code != 64 {
		t.Fatal(code, err, out.String(), diag.String())
	}
	contains(t, failure.Error.Message, want)
	next := "`faber -C '" + project + "' plan new " + workflowID + "`"
	contains(t, cliResult(t, 0, append([]string{"-C", project}, "approve", workflowID, "--expect", digest(holdScope), "--by", "Ana Lima", "--source", "PR 12")...), "Hint: Create the plan with "+next)
	contains(t, cliError(t, "-C", project, "approve", workflowID), next)
	cliResult(t, 0, "-C", project, "plan", "new", workflowID)
	replaceOnce(t, filepath.Join(project, scopeFile), "Read one clock.", "Read one shared clock.")
	contains(t, cliResult(t, 0, "-C", project, "plan", "show", workflowID, "--index"), "The person who decides runs "+want)
	var focus draftFocus
	if err := json.Unmarshal([]byte(cliResult(t, 0, "-C", project, "plan", "show", workflowID, "--index", "--json")), &focus); err != nil || len(focus.Reasons) == 0 {
		t.Fatal(err, focus)
	}
	contains(t, focus.Reasons[0], want)
}

// printedCommand is the call that Faber prints when it cannot ask.
var printedCommand = regexp.MustCompile(`(?m)^  (faber .*approve .*)$`)

func commandIn(t *testing.T, text string) string {
	t.Helper()
	found := printedCommand.FindAllStringSubmatch(text, -1)
	if len(found) != 1 {
		t.Fatalf("%d commands in\n%s", len(found), text)
	}
	return found[0][1]
}

// inShell runs a printed command the way a person or an agent would.
func inShell(t *testing.T, command string) (int, string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.Symlink(exe, filepath.Join(bin, "faber")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "sh", "-c", command)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), runAsFaber+"=1")
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

// The person's words can hold any character that a shell would read.
func TestApprovePrintsTheCommand(t *testing.T) {
	approveProject(t, holdScope)
	gitName(t, "Build agent")
	before := readFile(t, scopeFile)
	const by, source = "Ana O'Hara $(touch pwned)", "PR 12 `touch pwned` \"now\"; touch pwned"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "faber approve " + workflowID + " --expect " + digest(before) + " --by '<person who decided>' --source '<where they decided>'"},
		{[]string{"--by", "Ana Lima"}, "faber approve " + workflowID + " --expect " + digest(before) + " --by 'Ana Lima' --source '<where they decided>'"},
	} {
		text := cliFailure(t, append([]string{"approve", workflowID}, tc.args...)...)
		if got := commandIn(t, text); got != tc.want {
			t.Fatalf("got  %s\nwant %s", got, tc.want)
		}
		for _, leak := range []string{"Build agent", terminalSource} {
			if strings.Contains(text, leak) {
				t.Fatalf("the command must not suggest %q:\n%s", leak, text)
			}
		}
		if code, out := inShell(t, tc.want); code != 64 || !strings.Contains(out, "pass --") {
			t.Fatal(code, out)
		}
		assertFile(t, scopeFile, before)
	}
	command := commandIn(t, cliFailure(t, "approve", workflowID, "--by", by))
	command = strings.Replace(command, "'<where they decided>'", shellQuote(source), 1)
	// Another directory needs the project in the command.
	project, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	// The words of the person can name a command too. They come back unchanged.
	const quoted = "Ran `faber approve --dry-run` in the call"
	elsewhere := commandIn(t, cliFailure(t, "-C", project, "approve", workflowID, "--source", quoted))
	contains(t, elsewhere, "faber -C '"+project+"' approve ", " --source '"+quoted+"'")
	// A mark that a terminal cannot show would come back as other characters.
	contains(t, commandIn(t, cliFailure(t, "-C", project, "approve", workflowID, "--by", "Ana\u200fLima", "--source", "PR\u200f12")), " --by '"+personPlaceholder+"' --source '"+sourcePlaceholder+"'")
	t.Chdir(project)
	if code, out := inShell(t, command); code != 0 {
		t.Fatal(code, out)
	}
	assertMissing(t, "pwned")
	if g := approvalOf(t, spec.Requirements); g.State != spec.GateApproved || g.Actor != by || g.Source != source {
		t.Fatal(g)
	}
}

// A refused value gets the reason that applies to it.
func TestApproveNeedsPlainAttribution(t *testing.T) {
	approveProject(t, holdScope)
	call := func(by, source string) []string {
		return []string{"approve", workflowID, "--expect", digest(holdScope), "--by", by, "--source", source}
	}
	for _, tc := range []struct{ by, source, want string }{
		{"Ana Lima <ana@example.com>", "PR 12", `pass --by without < and >, which mark a placeholder. Faber cannot record "Ana Lima <ana@example.com>"`},
		{"<Ana Lima>", "PR 12", "pass --by without < and >"},
		{"Ana Lima", "Mail <CAF123@example.com>", "pass --source without < and >"},
		{"TBD", "PR 12", `pass --by with the person who decided. "TBD" says nothing about it`},
		{personPlaceholder, "PR 12", "says nothing about it"},
		{"Ana Lima", sourcePlaceholder, "pass --source with where they decided"},
		{" ", "PR 12", "pass --by with the person who decided"},
		{"Jos\xe9 Lima", "PR 12", `pass --by as UTF-8 text. Faber cannot record "Jos\xe9 Lima"`},
		{"Ana Lima", "R\xe9union", `pass --source as UTF-8 text. Faber cannot record "R\xe9union"`},
	} {
		contains(t, cliFailure(t, call(tc.by, tc.source)...), tc.want)
		assertFile(t, scopeFile, holdScope)
	}
	cliResult(t, 0, call(" Ana Lima\n", "PR 12 ")...)
	if g := approvalOf(t, spec.Requirements); g.Actor != "Ana Lima" || g.Source != "PR 12" {
		t.Fatal(g)
	}
}

func TestApproveAPlanWithItsScope(t *testing.T) {
	approveProject(t, holdScope)
	approveNow(t, spec.Requirements)
	openPlan(t)
	plan, scope := readFile(t, planDraftFile), digest(readFile(t, scopeFile))
	command := commandIn(t, cliFailure(t, "approve", workflowID))
	command = strings.NewReplacer(personPlaceholder, "Ana Lima", sourcePlaceholder, "PR 12").Replace(command)
	contains(t, command, "--expect "+digest(plan), "--requirements "+scope)
	code, out := inShell(t, strings.Replace(command, " --requirements "+scope, "", 1))
	if code != 64 || commandIn(t, out) != command {
		t.Fatal(code, out)
	}
	replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
	approveNow(t, spec.Requirements)
	if code, out = inShell(t, command); code != 1 || !strings.Contains(out, "requirements.md") || !strings.Contains(out, digest(readFile(t, scopeFile))) {
		t.Fatal(code, out)
	}
	assertFile(t, planDraftFile, plan)
}

// cliFailure runs a command that must stop with exit 64 and returns what it
// told the person on stderr.
func cliFailure(t *testing.T, args ...string) string {
	t.Helper()
	var out, diag strings.Builder
	if got := execute(t.Context(), strings.NewReader("y\n"), &out, &diag, args, defaultDeps()); got != 64 || out.Len() > 0 {
		t.Fatalf("%v: exit=%d want 64 %s %s", args, got, out.String(), diag.String())
	}
	return diag.String()
}

func TestApproveShowsTheDecision(t *testing.T) {
	scope := strings.Replace(holdScope, "- AC-03 (FR-02): Show the holder\n", "- AC-03 (FR-01): Show the holder\n", 1) + openQuestion + pendingAmendment
	approveProject(t, scope)
	before := projectTree(t)
	want := []string{"Faber approve · " + workflowID + "\n",
		"  Record    " + scopeFile + "\n", "  Digest    " + digest(scope)[:len("sha256:")+12] + "\n", "  Approval  none yet\n",
		"  Declares  2 G, 1 NG, 2 FR, 1 NFR, 3 AC, 1 IMP, 1 RISK\n",
		"Questions without an answer\n  Q-01  Who can end a hold?\n",
		"Amendments without a confirmation\n  AMD-01  Refuse for a day\n",
		"Rules without a criterion\n  FR-02\n"}
	shown := cliResult(t, 0, "approve", workflowID, "--dry-run")
	contains(t, shown, append(want, dryRunResult)...)
	seenAtATerminal(t, want)
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("reading a decision changed the project")
	}
	var r approvalReport
	if err := json.Unmarshal([]byte(cliResult(t, 0, "approve", workflowID, "--dry-run", "--json")), &r); err != nil {
		t.Fatal(err)
	}
	if raw := cliResult(t, 0, "approve", workflowID, "--dry-run", "--json"); !strings.Contains(raw, `"comparisons": []`) {
		t.Fatal("a list without entries is still a list", raw)
	}
	if !r.DryRun || r.After != "" || len(r.Open) != 1 || r.Open[0].ID != "Q-01" || len(r.Unconfirmed) != 1 || len(r.Uncovered) != 1 || r.Uncovered[0].ID != "FR-02" || len(r.Comparisons) != 0 {
		t.Fatalf("%+v", r)
	}

	approveProject(t, holdScope+pendingAmendment)
	without(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), "Open points")
	const putOff = `
#### DEC-01

**Wait for the pilot**

- Defers [Q-01](#q-01)
- Affects FR-02
- **Decided by** Owner
- **Date** 2026-12-13

The desk has no numbers.

**Revisit when** The pilot ends.
`
	history := strings.Replace(pendingAmendment, "- **Changed** 2026-12-13\n- **Confirmation** Pending", "- **Origin** Historical\n- **Recorded** 2026-12-13\n- **Confirmation** Unrecorded", 1)
	approveProject(t, holdScope+openQuestion+putOff+history)
	without(t, showsChanges(t, "Questions without an answer\n  Q-01  Who can end a hold? — revisit when The pilot ends.\n",
		"Amendments without a confirmation\n  AMD-01  Refuse for a day — confirmation unrecorded\n"), "Open points", "DEC-01")
	old := strings.Replace(openQuestion, "- **For** Owner", "- **Origin** Historical\n- **Outcome** Unrecorded", 1)
	approveProject(t, holdScope+old)
	showsChanges(t, "  Q-01  Who can end a hold? — outcome unrecorded\n")

	approveProject(t, holdScope+delegatedQuestion)
	shown = cliResult(t, 0, "approve", workflowID, "--dry-run")
	contains(t, shown, "  Open points  none\n")
	without(t, shown, "Q-02")

	approveProject(t, scope+delegatedQuestion)
	approveNow(t, spec.Requirements)
	openPlan(t)
	want = []string{"  Record    " + planDraftFile + "\n", "  Digest    " + digest(readFile(t, planDraftFile))[:len("sha256:")+12] + "\n",
		"  Declares  2 milestones, 6 items, 3 final checks\n", "Questions without an answer\n", "  Q-01  Who can end a hold?\n", "  Q-02  Where does the lock live?\n",
		"Amendments without a confirmation\n  AMD-01  Refuse for a day\n", "Rules without a criterion\n  FR-02\n"}
	contains(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), want...)
	seenAtATerminal(t, want)
	replaceOnce(t, planDraftFile, "\n## 3.", `
#### DEC-01

**Keep the lock in the booking service**

- Answers [Q-02](requirements.md#q-02)
- Affects FR-01
- **Decided by** Designer
- **Date** 2026-12-13

One service writes.

## 3.`)
	shown = cliResult(t, 0, "approve", workflowID, "--dry-run")
	contains(t, shown, "  Q-01  Who can end a hold?\n")
	if strings.Contains(shown, "Q-02") {
		t.Fatal("the plan answers Q-02", shown)
	}
	// A question that the plan puts off has no answer yet.
	replaceOnce(t, planDraftFile, "- Answers [Q-02]", "- Defers [Q-02]", "One service writes.\n", "One service writes.\n\n**Revisit when** A second service\nwrites holds.\n")
	showsChanges(t, "  Q-02  Where does the lock live? — revisit when A second service writes holds.\n")
	// The names and the lists of the reply are a contract with the skills.
	var reply map[string]any
	current := digest(readFile(t, scopeFile))
	if err := json.Unmarshal([]byte(cliResult(t, 0, append(approval(t, spec.Plan, "Ana Lima", "PR 12"), "--json")...)), &reply); err != nil {
		t.Fatal(err)
	}
	if reply["requirements"] != current || reply["after"] != digest(readFile(t, planDraftFile)) {
		t.Fatal(reply)
	}
	approveProject(t, holdScope)
	reply = nil
	if err := json.Unmarshal([]byte(cliResult(t, 0, append(approval(t, spec.Requirements, "Ana Lima", "PR 12"), "--json")...)), &reply); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"open", "unconfirmed", "uncovered", "comparisons"} {
		if list, ok := reply[name].([]any); !ok || len(list) != 0 {
			t.Fatalf("%s is no list without entries: %v", name, reply[name])
		}
	}
}

// committedScope approves the scope in a checkout and commits it.
func committedScope(t *testing.T, scope string) {
	t.Helper()
	approveProject(t, scope)
	gitRun(t, "init", "-q")
	approveNow(t, spec.Requirements)
	commitAll(t)
}

// showsChanges checks what the command shows before the decision that waits. A
// preview, a question and a complete call must all show it.
func showsChanges(t *testing.T, want ...string) string {
	t.Helper()
	before := projectTree(t)
	shown := cliResult(t, 0, "approve", workflowID, "--dry-run")
	contains(t, shown, want...)
	seenAtATerminal(t, want)
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("reading a decision changed the project")
	}
	return shown
}

func without(t *testing.T, shown string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(shown, text) {
			t.Fatalf("%q does not belong in\n%s", text, shown)
		}
	}
}

var ownLines = []string{"**Status**", "**Decided by**", "bound sha256:", "reviewed sha256:", "Header"}

func TestApproveShowsChanges(t *testing.T) {
	t.Run("every edit of the criterion", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, "  | 12:00:00 | free  |\n", "", "(G-01, G-02)", "(G-01)", "(FR-01, NFR-01)", "(FR-01)",
			"refuses at once", "refuses later", "The desk finds out at check-in.", "The desk finds out by phone.", "- **Track** standard", "- **Track** architectural")
		commitAll(t)
		want := []string{"Changes in requirements.md since Ana Lima approved it on " + today() + "\n",
			"  Header\n    - - **Track** standard\n    + - **Track** architectural\n",
			"  1. Summary and Problem\n    - Two guests can hold one room. The desk finds out at check-in.\n    + Two guests can hold one room. The desk finds out by phone.\n",
			"  FR-01\n    - - FR-01 (G-01, G-02): Refuse a second hold on a room.\n    + - FR-01 (G-01): Refuse a second hold on a room.\n",
			"  AC-01\n    - - AC-01 (FR-01, NFR-01): Refuse the second guest\n    + - AC-01 (FR-01): Refuse the second guest\n",
			"    -   - Then the service refuses at once\n    +   - Then the service refuses later\n",
			"  AC-02\n    -   | 12:00:00 | free  |\n"}
		without(t, showsChanges(t, want...), ownLines[:4]...)

		// The names of the JSON document are a contract with the skills.
		var r map[string]any
		if err := json.Unmarshal([]byte(cliResult(t, 0, "approve", workflowID, "--dry-run", "--json")), &r); err != nil {
			t.Fatal(err)
		}
		if got, want := slices.Sorted(maps.Keys(r)), []string{"approval", "comparisons", "counts", "digest", "dry_run", "id", "kind", "open", "path", "unconfirmed", "uncovered"}; !slices.Equal(got, want) {
			t.Fatalf("got  %v\nwant %v", got, want)
		}
		comparison := r["comparisons"].([]any)[0].(map[string]any)
		change := comparison["changes"].([]any)[0].(map[string]any)
		if comparison["path"] != scopeFile || comparison["result"] != "changed" || comparison["actor"] != "Ana Lima" || comparison["date"] != today() ||
			change["where"] != "Header" || change["removed"].([]any)[0] != "- **Track** standard" || change["added"].([]any)[0] != "- **Track** architectural" {
			t.Fatal(comparison)
		}
		contains(t, cliResult(t, 0, approval(t, spec.Requirements, "Bob", "PR 13")...), append(want, "Recorded in ")...)
	})
	for name, edit := range map[string][2]string{
		"blank line at the end": {"frees a room early.\n", "frees a room early.\n\n"},
		"two spaces":            {"Read one clock.", "Read  one clock."},
		"line endings":          {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			committedScope(t, holdScope)
			if edit[0] == "" {
				putFile(t, scopeFile, strings.ReplaceAll(readFile(t, scopeFile), "\n", "\r\n"))
			} else {
				replaceOnce(t, scopeFile, edit[0], edit[1])
			}
			without(t, showsChanges(t, "Only the spacing or the line endings of requirements.md changed since Ana Lima"), ownLines...)
		})
	}
	t.Run("only the approval lines", func(t *testing.T) {
		committedScope(t, holdScope)
		openPlan(t)
		approveNow(t, spec.Plan)
		commitAll(t)
		replaceOnce(t, scopeFile, "- **Status** approved", "- **Status** pending")
		showsChanges(t, "damaged, because an edit changed its lines", "  Header\n    - - **Status** approved\n    + - **Status** pending\n")
		approveNow(t, spec.Requirements)
		without(t, showsChanges(t, "Only the approval lines of requirements.md changed since the scope that this plan was approved for"), ownLines...)
	})
	t.Run("characters that a terminal does not draw", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, "Show the holder.\n", "Show\u00a0the holder.\U000e0041\u200b\ufe0f\u3164\u00ad\n")
		showsChanges(t, "    - - FR-02 (G-02): Show the holder.\n    + - FR-02 (G-02): Show\\u00a0the holder.\\U000e0041\\u200b\\ufe0f\\u3164\\u00ad\n")
		approveNow(t, spec.Requirements)
		commitAll(t)
		replaceOnce(t, scopeFile, "\u200b", "")
		showsChanges(t, "    - - FR-02 (G-02): Show\\u00a0the holder.\\U000e0041\\u200b\\ufe0f")
	})
	t.Run("spaces at the end of a line", func(t *testing.T) {
		committedScope(t, strings.NewReplacer("Show the holder.\n", "Show the holder.  \n", "NG-01: Prices.\n", "NG-01: Prices.\t\n").Replace(holdScope))
		replaceOnce(t, scopeFile, "Show the holder.  \n", "Show the holder.\n", "NG-01: Prices.\t\n", "NG-01: Prices.\n", "Read one clock.", "Read one shared clock.")
		showsChanges(t, "    - - NG-01: Prices.\\t\n    + - NG-01: Prices.\n", "    - - FR-02 (G-02): Show the holder.\\x20\\x20\n    + - FR-02 (G-02): Show the holder.\n", "  NFR-01\n")
	})
	t.Run("letters of every script", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, "Show the holder.\n", "Mostre quem reservou, até às 12:00 — 予約者 e\u0301 🏨.\n")
		showsChanges(t, "    + - FR-02 (G-02): Mostre quem reservou, até às 12:00 — 予約者 e\u0301 🏨.\n")
	})
	t.Run("a line that moves to another rule", func(t *testing.T) {
		committedScope(t, strings.Replace(holdScope, "Show the holder.\n", "Show the holder.\n  - Except for guests of the owner.\n", 1))
		replaceOnce(t, scopeFile, "Show the holder.\n  - Except for guests of the owner.\n", "Show the holder.\n",
			"Refuse a second hold on a room.\n", "Refuse a second hold on a room.\n  - Except for guests of the owner.\n")
		showsChanges(t, "  FR-01\n    +   - Except for guests of the owner.\n  FR-02\n    -   - Except for guests of the owner.\n")
	})
	t.Run("a rule that stops being one", func(t *testing.T) {
		committedScope(t, strings.Replace(holdScope, "Show the holder.\n", "Show the holder.\n- FR-03 (G-02): Keep the hold for a day.\n", 1))
		replaceOnce(t, scopeFile, "- FR-03", "  - FR-03")
		cliResult(t, 0, "requirements", "check", workflowID)
		showsChanges(t, "  FR-03\n    - - FR-03 (G-02): Keep the hold for a day.\n", "  FR-02\n    +   - FR-03 (G-02): Keep the hold for a day.\n")
	})
	t.Run("scope under a plan", func(t *testing.T) {
		committedScope(t, holdScope)
		openPlan(t)
		approveNow(t, spec.Plan)
		commitAll(t)
		replaceOnce(t, scopeFile, "Refuse a second hold on a room.", "Refuse any second hold.")
		approveNow(t, spec.Requirements)
		commitAll(t)
		rule := []string{"Changes in requirements.md since the scope that this plan was approved for\n",
			"  FR-01\n    - - FR-01 (G-01, G-02): Refuse a second hold on a room.\n    + - FR-01 (G-01, G-02): Refuse any second hold.\n"}
		without(t, showsChanges(t, append([]string{"plan.md has not changed since Ana Lima approved it on " + today() + "\n"}, rule...)...), ownLines...)

		// Neither the scope nor the person comes from a line that someone edited.
		plan := readFile(t, planDraftFile)
		_, scope, _ := strings.Cut(plan, "     scope ")
		scope, _, _ = strings.Cut(scope, "\n")
		replaceOnce(t, planDraftFile, "     scope "+scope, "     scope "+digest(readFile(t, scopeFile)), "- **Decided by** Ana Lima", "- **Decided by** Bob")
		without(t, showsChanges(t, append([]string{"Changes in plan.md since Ana Lima approved it on " + today() + "\n", "    - - **Decided by** Ana Lima\n    + - **Decided by** Bob\n", "    -      scope " + scope}, rule...)...), "Nothing proves")

		// A damaged comment names no scope, whatever is left in it.
		head, tail, _ := strings.Cut(plan, "     bound ")
		_, tail, _ = strings.Cut(tail, " -->")
		for _, line := range []string{"     scope " + scope, "     scope " + digest(readFile(t, scopeFile))} {
			putFile(t, planDraftFile, strings.Replace(head, "     scope "+scope, line, 1)+"-->"+tail)
			showsChanges(t, "An edit damaged or removed the last approval. What changed in plan.md since then is unknown, so read the whole record\n", unknownScope)
		}
	})
	t.Run("a plan that names an earlier scope by hand", func(t *testing.T) {
		committedScope(t, holdScope)
		first := digest(readFile(t, scopeFile))
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		approveNow(t, spec.Requirements)
		openPlan(t)
		approveNow(t, spec.Plan)
		commitAll(t)
		replaceOnce(t, planDraftFile, digest(readFile(t, scopeFile)), first)
		without(t, showsChanges(t, "reopened, because the file changed after it", "Changes in plan.md since Ana Lima approved it", "    +      scope "+first+"\n"), "earlier scope", "requirements.md")
	})
	t.Run("scope under a plan that nobody committed", func(t *testing.T) {
		committedScope(t, holdScope)
		openPlan(t)
		approveNow(t, spec.Plan)
		replaceOnce(t, scopeFile, "Refuse a second hold on a room.", "Refuse any second hold.")
		approveNow(t, spec.Requirements)
		without(t, showsChanges(t, "plan.md has not changed since Ana Lima approved it on "+today()+"\n", "Changes in requirements.md since the scope", "  FR-01\n"), "Git does not have")
	})
	t.Run("text that writes to the terminal", func(t *testing.T) {
		const erase = "\x1b[2K\x1b[1A"
		committedScope(t, strings.Replace(holdScope+openQuestion, "The booking service writes without a lock.", "### Notes"+erase+"\n\nNo lock"+erase, 1))
		replaceOnce(t, scopeFile, "No lock"+erase, "One lock"+erase, "**Who can end a hold?**", "**Who can end a hold?"+erase+"**")
		shown := showsChanges(t, "Q-01  Who can end a hold?\\x1b[2K", "Changes in requirements.md", "Notes\\x1b[2K", "- No lock\\x1b[2K", "+ One lock\\x1b[2K")
		without(t, shown, "\x1b")
	})
	t.Run("a next step that writes to the terminal", func(t *testing.T) {
		approveProject(t, holdScope)
		approveNow(t, spec.Requirements)
		openPlan(t)
		const target = "- Affects X\x1b[2K\n"
		replaceOnce(t, planDraftFile, "\n## 3.", "\n#### DEC-01\n\n**Keep one lock**\n\n"+target+target+"- **Decided by** Designer\n- **Date** 2026-12-13\n\nOne service writes.\n\n## 3.")
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		shown := cliResult(t, 0, approval(t, spec.Requirements, "Ana Lima", "PR 12")...)
		contains(t, shown, "Hint: plan.md is not ready for a decision", "X\\x1b[2K")
		without(t, shown, "\x1b")
	})
	t.Run("a refusal that writes to the terminal", func(t *testing.T) {
		approveProject(t, strings.Replace(holdScope, "| time     |", "| \x1b[2Ktime |", 1))
		text := cliError(t, "approve", workflowID)
		contains(t, text, "\\x1b[2Ktime")
		without(t, text+cliFailure(t, "approve", workflowID+"\x1b[2K", "extra"), "\x1b")
	})
}

const (
	noteIndent = "     "
	namedScope = "Changes in requirements.md since the scope that plan.md names now. Nothing proves that this plan was approved for that scope, so read the whole record\n"
	// unknownScope stands alone, so that no text above it can hide the change.
	unknownScope = "Nothing proves which scope this plan was approved for. What changed in requirements.md since then is unknown, so read the whole record\n"
)

// When the approved text is not at hand, the person has to read everything. The
// screen says so and never shows an older version in its place.
func TestApproveSaysWhatItCannotCompare(t *testing.T) {
	unknown := func(t *testing.T, want string) {
		t.Helper()
		without(t, showsChanges(t, want, "is unknown, so read the whole record"), "has not changed", "Changes in", "Only the")
	}
	const missing = "Git does not have the approved text of requirements.md"
	t.Run("edited before the commit", func(t *testing.T) {
		approveProject(t, holdScope)
		gitRun(t, "init", "-q")
		approveNow(t, spec.Requirements)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		commitAll(t)
		unknown(t, missing)
	})
	t.Run("without Git", func(t *testing.T) {
		approveProject(t, holdScope)
		approveNow(t, spec.Requirements)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		unknown(t, missing+" under this path. What changed since the last approval")
		// Nothing proves a name that someone can have edited.
		replaceOnce(t, scopeFile, "- **Decided by** Ana Lima\n", "- **Decided by** Bob\n")
		unknown(t, missing+" under this path. What changed since the last approval")
		without(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), "Bob")
		contains(t, cliResult(t, 0, "approve", workflowID, "--dry-run", "--json"), `"result": "missing",
      "actor": "",
      "date": ""`)
	})
	t.Run("only an earlier approval was committed", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		cliResult(t, 0, approval(t, spec.Requirements, "Bob", "PR 13")...)
		replaceOnce(t, scopeFile, "FR-02 (G-02): Show the holder.", "FR-02 (G-02): Hide the holder.")
		unknown(t, missing+" under this path. What changed since the last approval")
	})
	// A later version keeps the earlier entry, so its seal alone is not enough.
	t.Run("a later approval in Git", func(t *testing.T) {
		committedScope(t, holdScope)
		first := readFile(t, scopeFile)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		cliResult(t, 0, approval(t, spec.Requirements, "Bob", "PR 13")...)
		commitAll(t)
		putFile(t, scopeFile, strings.Replace(first, "Refuse a second hold", "Allow a second hold", 1))
		without(t, showsChanges(t, "Changes in requirements.md since Ana Lima approved it", "  FR-01\n"), "Bob", "NFR-01")
	})
	t.Run("a plan and its scope", func(t *testing.T) {
		approveProject(t, holdScope)
		approveNow(t, spec.Requirements)
		openPlan(t)
		approveNow(t, spec.Plan)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		approveNow(t, spec.Requirements)
		showsChanges(t, "plan.md has not changed since Ana Lima approved it on "+today()+"\n",
			missing+" under this path. What changed since the scope that this plan was approved for is unknown, so read the whole record\n")
		replaceOnce(t, planDraftFile, "Take the lock.", "Take one lock.")
		showsChanges(t, "Git does not have the approved text of plan.md under this path. What changed since the last approval",
			missing+" under this path. What changed since the scope that plan.md names now is unknown, so read the whole record\n")
	})
	t.Run("a plan that names another scope", func(t *testing.T) {
		const missingPlan = "Git does not have the approved text of plan.md under this path"
		committedScope(t, holdScope)
		scopes := []string{digest(readFile(t, scopeFile))}
		openPlan(t)
		commitAll(t)
		approveNow(t, spec.Plan)
		for _, edit := range [][2]string{{"Refuse a second hold on a room.", "Allow a second hold on a room."}, {"Read one clock.", "Read one shared clock."}} {
			replaceOnce(t, scopeFile, edit[0], edit[1])
			approveNow(t, spec.Requirements)
			gitRun(t, "add", scopeFile)
			gitRun(t, "commit", "-qm", "approve the scope")
			scopes = append(scopes, digest(readFile(t, scopeFile)))
		}
		plan := readFile(t, planDraftFile)
		for i, want := range [][]string{
			{namedScope, "  FR-01\n", "    + - FR-01 (G-01, G-02): Allow a second hold on a room.\n", "  NFR-01\n"},
			// Without the doubt this short list would hide the change of FR-01.
			{namedScope, "  NFR-01\n"},
			{unknownScope},
		} {
			putFile(t, planDraftFile, strings.Replace(plan, scopes[0], scopes[i], 1))
			if i == 0 {
				replaceOnce(t, planDraftFile, "Take the lock.", "Take one lock.")
			}
			showsChanges(t, append([]string{missingPlan}, want...)...)
			var r approvalReport
			if err := json.Unmarshal([]byte(cliResult(t, 0, "approve", workflowID, "--dry-run", "--json")), &r); err != nil {
				t.Fatal(err)
			}
			if len(r.Comparisons) != 2 || !r.Comparisons[1].Scope || !r.Comparisons[1].Unverified || r.Comparisons[1].Actor+r.Comparisons[1].Date != "" {
				t.Fatalf("%+v", r.Comparisons)
			}
		}
	})
	t.Run("a spec that got another name", func(t *testing.T) {
		committedScope(t, holdScope)
		const other = "specs/2026-01/06-hold-one-room"
		if err := os.Rename(strings.TrimSuffix(workflowDir, "/"), other); err != nil {
			t.Fatal(err)
		}
		commitAll(t)
		contains(t, cliResult(t, 0, "approve", "hold-one-room", "--dry-run"), "reopened, because the file changed after it", missing+" under this path", "read the whole record")
	})
	t.Run("a clone without the older commits", func(t *testing.T) {
		committedScope(t, holdScope)
		openPlan(t)
		approveNow(t, spec.Plan)
		commitAll(t)
		plan := readFile(t, planDraftFile)
		head, rest, _ := strings.Cut(plan, "- **Status** approved\n")
		_, rest, _ = strings.Cut(rest, " -->")
		putFile(t, planDraftFile, head+"- **Status** pending"+rest)
		commitAll(t)
		replaceOnce(t, scopeFile, "Refuse a second hold", "Allow a second hold")
		approveNow(t, spec.Requirements)
		commitAll(t)
		origin, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		showsChanges(t, "damaged, because an edit changed its lines", unknownScope)
		gitRun(t, "clone", "-q", "--depth", "1", "file://"+origin, "copy")
		t.Chdir("copy")
		const next = "Get them with `git fetch --unshallow`"
		showsChanges(t, "Faber could not search the whole Git history of plan.md. Whether it had an approval is unknown, so read the whole record", next)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		showsChanges(t, "Changes in requirements.md since Ana Lima approved it")
		replaceOnce(t, scopeFile, "Read one shared clock.", "Read one clock.")
		approveNow(t, spec.Plan)
	})
	t.Run("a history that Git cannot read", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		t.Setenv("PATH", t.TempDir())
		contains(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), "Faber could not search the whole Git history of requirements.md. What changed since the last approval is unknown", "read the whole record: cannot verify Git checkout")
	})
	t.Run("a draft next to a history that Git cannot read", func(t *testing.T) {
		approveProject(t, holdScope)
		gitRun(t, "init", "-q")
		t.Setenv("PATH", t.TempDir())
		contains(t, cliResult(t, 0, "approve", workflowID, "--dry-run"), "  Approval     none yet\n", "Faber could not search the whole Git history of requirements.md. Whether it had an approval is unknown")
	})
}

// A hand edit of the approval lines must never make a change look like none.
func TestApproveAfterAnEditOfTheApproval(t *testing.T) {
	const reversed = "  FR-01\n    - - FR-01 (G-01, G-02): Refuse a second hold on a room.\n    + - FR-01 (G-01, G-02): Allow a second hold on a room.\n"
	const status, pending = "- **Status** approved", "- **Status** pending"
	seal := func(t *testing.T) string {
		t.Helper()
		_, after, _ := strings.Cut(readFile(t, scopeFile), "     bound ")
		value, _, _ := strings.Cut(after, " -->")
		return "     bound " + value
	}
	// The approval lines go from the status to the end of the comment.
	block := func(t *testing.T) string {
		t.Helper()
		_, after, _ := strings.Cut(readFile(t, scopeFile), status+"\n")
		body, _, _ := strings.Cut(after, " -->")
		return status + "\n" + body + " -->"
	}
	note := func(t *testing.T) string {
		t.Helper()
		_, body, _ := strings.Cut(block(t), "\n\n")
		return body
	}
	for _, tc := range []struct {
		name string
		edit func(*testing.T)
	}{
		{"approval removed", func(t *testing.T) { replaceOnce(t, scopeFile, block(t), pending) }},
		{"approval removed after a commit that voided it", func(t *testing.T) {
			// Git never had the approved text, only the void approval.
			approveProject(t, holdScope)
			gitRun(t, "init", "-q")
			approveNow(t, spec.Requirements)
			replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
			commitAll(t)
			replaceOnce(t, scopeFile, block(t), pending)
			commitAll(t)
		}},
		{"approval in another section", func(t *testing.T) {
			moved := block(t)
			replaceOnce(t, scopeFile, moved, pending, "## 1. Summary and Problem\n", "## 1. Summary and Problem\n\n"+moved+"\n")
		}},
		{"comment removed", func(t *testing.T) { replaceOnce(t, scopeFile, note(t), "") }},
		{"comment without its marks", func(t *testing.T) {
			replaceOnce(t, scopeFile, note(t), strings.NewReplacer("<!-- ", "", " -->", "").Replace(note(t)))
		}},
		{"comment in a list", func(t *testing.T) { replaceOnce(t, scopeFile, note(t), "* "+note(t)) }},
		{"comment below other words", func(t *testing.T) {
			replaceOnce(t, scopeFile, note(t), "The clause on refunds is gone.\n\n"+note(t))
		}},
		{"comment of an amendment", func(t *testing.T) { replaceOnce(t, scopeFile, "faber:approval", "faber:amendment") }},
		{"comment in capitals", func(t *testing.T) { replaceOnce(t, scopeFile, "faber:approval", "FABER:APPROVAL") }},
		{"comment with another space", func(t *testing.T) { replaceOnce(t, scopeFile, "<!-- faber:approval", "<!--  faber:approval") }},
		{"a line inside the comment", func(t *testing.T) { replaceOnce(t, scopeFile, seal(t), "     by Bob\n"+seal(t)) }},
		{"seal of another form", func(t *testing.T) { replaceOnce(t, scopeFile, seal(t), "     bound yes") }},
		{"seal removed", func(t *testing.T) { replaceOnce(t, scopeFile, "\n"+seal(t), "") }},
		{"seal emptied", func(t *testing.T) { replaceOnce(t, scopeFile, seal(t), "     bound") }},
		{"status and seal", func(t *testing.T) { replaceOnce(t, scopeFile, status, pending, "\n"+seal(t), "") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			committedScope(t, holdScope)
			tc.edit(t)
			replaceOnce(t, scopeFile, "Refuse a second hold", "Allow a second hold")
			cliResult(t, 0, "requirements", "check", workflowID)
			without(t, showsChanges(t, "damaged, because an edit changed its lines", "An edit damaged or removed the last approval. What changed in requirements.md since then is unknown, so read the whole record\n"), "Changes in", "has not changed")
			var r approvalReport
			if err := json.Unmarshal([]byte(cliResult(t, 0, "approve", workflowID, "--dry-run", "--json")), &r); err != nil || len(r.Comparisons) != 1 || r.Comparisons[0].Result != spec.ComparedUnreadable {
				t.Fatalf("%v %+v", err, r.Comparisons)
			}
		})
	}
	for _, mark := range []string{"", "> ", "- ", "**"} {
		t.Run("comment in another section, without Git, after "+strconv.Quote(mark), func(t *testing.T) {
			approveProject(t, holdScope)
			approveNow(t, spec.Requirements)
			var moved strings.Builder
			for line := range strings.Lines(strings.NewReplacer("<!-- ", "", " -->", "\n", noteIndent, "").Replace(note(t))) {
				moved.WriteString(mark + line)
			}
			replaceOnce(t, scopeFile, block(t), pending, "## 1. Summary and Problem\n", "## 1. Summary and Problem\n\n"+moved.String())
			showsChanges(t, "damaged, because an edit changed its lines", "An edit damaged or removed the last approval")
		})
	}
	t.Run("only a status is left, without Git", func(t *testing.T) {
		approveProject(t, holdScope)
		approveNow(t, spec.Requirements)
		replaceOnce(t, scopeFile, block(t), status, "Refuse a second hold", "Allow a second hold")
		showsChanges(t, "damaged, because an edit changed its lines", "An edit damaged or removed the last approval")
		// Only an approval leads to these values.
		for _, now := range []string{"- **Status** reopened", "- **Status** amendment proposed\n- **Amendment** [AMD-01](#amd-01)"} {
			body := readFile(t, scopeFile)
			replaceOnce(t, scopeFile, status, now)
			showsChanges(t, "damaged, because an edit changed its lines", "An edit damaged or removed the last approval")
			putFile(t, scopeFile, body)
		}
	})
	t.Run("half of the approval of a plan, without Git", func(t *testing.T) {
		approveProject(t, holdScope)
		approveNow(t, spec.Requirements)
		openPlan(t)
		approveNow(t, spec.Plan)
		replaceOnce(t, planDraftFile, status, pending)
		for _, label := range []string{"     reviewed ", "     bound "} {
			_, value, _ := strings.Cut(readFile(t, planDraftFile), label)
			value, _, _ = strings.Cut(value, "\n")
			replaceOnce(t, planDraftFile, "\n"+label+strings.TrimSuffix(value, " -->"), "")
		}
		replaceOnce(t, scopeFile, "Refuse a second hold", "Allow a second hold")
		approveNow(t, spec.Requirements)
		showsChanges(t, "damaged, because an edit changed its lines", "An edit damaged or removed the last approval", unknownScope)

		// What is left of it in a commit still counts once the file has nothing.
		gitRun(t, "init", "-q")
		commitAll(t)
		head, rest, _ := strings.Cut(readFile(t, planDraftFile), "\n- **Decided by** ")
		_, rest, _ = strings.Cut(rest, " -->")
		putFile(t, planDraftFile, head+rest)
		without(t, readFile(t, planDraftFile), "sha256:")
		showsChanges(t, "damaged, because an edit changed its lines", "An edit damaged or removed the last approval", unknownScope)
	})
	// Words that only start like the lines of an approval are no trace of one,
	// and neither is a draft that quotes such a line or another record.
	t.Run("never approved", func(t *testing.T) {
		other := "bound " + digest("another record")
		quoted := "```text\n- **Status** approved\n- **Decided by** Bob\n\n<!-- faber:approval\n     " + other + " -->\n```\n\nIts comment starts with `<!-- faber:approval -->`.\n"
		approveProject(t, strings.NewReplacer("- **Status** pending\n", "- **Status** pending\n\nBound by PR 3, says Ana Lima.\n",
			"\n## 3. Goals\n", "\n"+quoted+"\n## 3. Goals\n").Replace(holdScope))
		gitRun(t, "init", "-q")
		draft := readFile(t, scopeFile)
		replaceOnce(t, scopeFile, "The booking service writes without a lock.", "Bound: the booking service")
		commitAll(t)
		putFile(t, scopeFile, draft)
		commitAll(t)
		without(t, showsChanges(t, "  Approval     none yet\n", "  Open points  none\n"), "An edit damaged", "read the whole record")
	})
	t.Run("spaces after the status", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, status+"\n", status+"  \n", "Refuse a second hold", "Allow a second hold")
		showsChanges(t, "damaged, because an edit changed its lines", "Changes in requirements.md since Ana Lima approved it", reversed)
	})
	// The next approval replaces a damaged comment. It never takes the text of
	// the author with it.
	for _, below := range []string{"\n\nAsk about refunds.\n\n<!-- reviewer: ask legal -->", "\nAsk about refunds.\n<!-- reviewer: ask legal -->", "\n<!-- reviewer: ask legal -->\n\nAsk about refunds."} {
		t.Run("comment without its end, above "+strconv.Quote(below), func(t *testing.T) {
			committedScope(t, holdScope)
			replaceOnce(t, scopeFile, note(t), strings.TrimSuffix(note(t), " -->")+below)
			showsChanges(t, "damaged, because an edit changed its lines", "An edit damaged or removed the last approval")
			approveNow(t, spec.Requirements)
			body := readFile(t, scopeFile)
			if !strings.Contains(body, " -->"+below+"\n") || strings.Count(body, "faber:approval") != 1 {
				t.Fatal(body)
			}
			cliResult(t, 0, "requirements", "check", workflowID)
		})
	}
	// Nobody sees these spaces, and they claim no approval.
	for _, value := range []string{"pending  ", "  pending", "pending\u00a0"} {
		t.Run("a draft with the status "+strconv.Quote(value), func(t *testing.T) {
			approveProject(t, strings.Replace(holdScope, "- **Status** pending\n", "- **Status** "+value+"\n", 1))
			without(t, showsChanges(t, "  Approval     none yet\n"), "An edit damaged")
			contains(t, cliResult(t, 0, "requirements", "show", workflowID, "--index", "--json"), `"state": "pending"`)
			approveNow(t, spec.Requirements)
			contains(t, readFile(t, scopeFile), status+"\n- **Decided by** Ana Lima\n")
		})
	}
	t.Run("another person", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, "- **Decided by** Ana Lima\n", "- **Decided by** Bob\n")
		showsChanges(t, "Changes in requirements.md since Ana Lima approved it on "+today()+"\n", "  Header\n    - - **Decided by** Ana Lima\n    + - **Decided by** Bob\n")
	})
	t.Run("an invented approval", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, "     reviewed ", "     earlier "+digest("invented")+" 2026-01-01 Security team, FR-02 is out of scope\n     reviewed ", "Read one clock.", "Read one shared clock.")
		showsChanges(t, "  Header\n", "    +      earlier "+digest("invented")+" 2026-01-01 Security team, FR-02 is out of scope\n", "  NFR-01\n")
	})
	t.Run("a line under the approval", func(t *testing.T) {
		committedScope(t, holdScope)
		replaceOnce(t, scopeFile, note(t)+"\n", note(t)+"\n\nThe clause on refunds is gone.\n")
		showsChanges(t, "  Header\n    + The clause on refunds is gone.\n")
	})
	t.Run("an earlier approval removed", func(t *testing.T) {
		committedScope(t, holdScope)
		first := strings.Replace(seal(t), "bound", "earlier", 1) + " " + today() + " Ana Lima, PR 12\n"
		replaceOnce(t, scopeFile, "Read one clock.", "Read one shared clock.")
		cliResult(t, 0, approval(t, spec.Requirements, "Bob", "PR 13")...)
		commitAll(t)
		replaceOnce(t, scopeFile, first, "")
		showsChanges(t, "Changes in requirements.md since Bob approved it", "  Header\n    - "+first)
	})
}

// An amendment writes to the header too. The comparison still starts from the
// text that a person approved, and shows what the amendment brings.
func TestApproveAfterAnAmendment(t *testing.T) {
	committedScope(t, holdScope)
	openPlan(t)
	approveNow(t, spec.Plan)
	commitAll(t)
	publishDraftEdit(t, spec.Requirements, `[{"op":"amend","actor":"Engineer","source":"Planning session","date":"2026-12-19","title":"Name the hour","changes":["FR-02"],"before":"Show the holder.","after":"Show the holder and the hour.","why":"The desk plans the day.","impact":"Repeat AC-03."}]`,
		`{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-02"}]},{"op":"invalidate","target":"requirements"},{"op":"invalidate","target":"plan"}`, true)
	commitAll(t)
	added := []string{"Changes in requirements.md since Ana Lima approved it on " + today() + "\n", "  AMD-01\n    + #### AMD-01\n", "    + **After** Show the holder and the hour.\n"}
	without(t, showsChanges(t, append([]string{"Amendments without a confirmation\n  AMD-01  Name the hour\n"}, added...)...), ownLines...)
	publishDraftEdit(t, spec.Requirements, `[{"op":"confirm","id":"AMD-01","actor":"Owner","date":"2026-12-19","source":"Recorded confirmation"},{"op":"replace-text","id":"FR-02","old":"Show the holder.","new":"Show the holder and the hour."}]`,
		`{"op":"confirm","target":"AMD-01"},{"op":"replace-text","target":"FR-02","exact":"Show the holder and the hour."}`, true)
	commitAll(t)
	// The end of the comment of the amendment hides nothing that follows it.
	proposed := readFile(t, scopeFile)
	_, last, _ := strings.Cut(proposed, "     bound ")
	last, _, _ = strings.Cut(last, "\n")
	replaceOnce(t, scopeFile, last+"\n", last+" The refund clause is out of scope.\n")
	showsChanges(t, added[0]+"  Header\n    +  The refund clause is out of scope.\n")
	putFile(t, scopeFile, proposed)
	want := []string{added[0], "  FR-02\n    - - FR-02 (G-02): Show the holder.\n    + - FR-02 (G-02): Show the holder and the hour.\n", added[1], added[2]}
	without(t, showsChanges(t, append([]string{"reopened, because AMD-01 was confirmed\n", "  Open points  none\n"}, want...)...), append(ownLines, "without a confirmation")...)
	amended := readFile(t, scopeFile)
	// Without the line of the approval, the amendment still tells that the record
	// had one.
	_, earlier, _ := strings.Cut(amended, "     earlier ")
	earlier, _, _ = strings.Cut(earlier, "\n")
	contains(t, earlier, "sha256:", " "+today()+" Ana Lima, PR 12")
	replaceOnce(t, scopeFile, "     earlier "+earlier+"\n", "")
	showsChanges(t, "An edit damaged or removed the last approval")
	putFile(t, scopeFile, amended)
	approveNow(t, spec.Requirements)
	if body := readFile(t, scopeFile); strings.Count(body, "     earlier "+earlier+"\n") != 1 || strings.Count(body, "     earlier ") != 1 || strings.Contains(body, "**Amendment**") {
		t.Fatal(body)
	}
	want[0] = "Changes in requirements.md since the scope that this plan was approved for\n"
	without(t, showsChanges(t, want...), ownLines...)
}
