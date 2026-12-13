package cli

import (
	"os"
	"strings"
	"testing"
)

// Read example Markdown as data. Never execute commands taken from a guide.
func guideRecord(t *testing.T, page, start string) string {
	t.Helper()
	data, err := os.ReadFile("../../docs/" + page + ".md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, ok := strings.Cut(string(data), "```markdown\n"+start)
	if !ok {
		t.Fatalf("missing %q example in %s", start, page)
	}
	body, _, ok := strings.Cut(block, "\n```")
	if !ok {
		t.Fatalf("unterminated example in %s", page)
	}
	return start + body + "\n"
}

func TestDocumentedWorkflow(t *testing.T) {
	spec := guideRecord(t, "guides/first-feature", "## 1.")
	plan := guideRecord(t, "guides/plan-a-feature", "## 1.")
	blocked := guideRecord(t, "workflow/review", "> Phase:")
	approved := guideRecord(t, "workflow/review", "> Verdict: APPROVED")

	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	id := strings.TrimSpace(cliResult(t, 0, "spec", "new", "expire-stale-reservations", "--compact"))
	dir := "specs/" + id + "/"
	if got := cliResult(t, 1, "spec", "check", id); !strings.Contains(got, "partial") {
		t.Fatal(got)
	}
	header, _, _ := strings.Cut(cliResult(t, 0, "spec", "show", id), "## 1.")
	spec = header + spec
	putFile(t, dir+"spec.md", strings.Replace(spec, "AC-02:", "AC-01:", 1))
	if got := cliResult(t, 1, "spec", "check", id); !strings.Contains(got, "duplicate") {
		t.Fatal(got)
	}
	cliResult(t, 0, "check")
	putFile(t, dir+"spec.md", spec)
	cliResult(t, 0, "spec", "check", id)

	cliResult(t, 0, "plan", "new", id)
	header, tasks, _ := strings.Cut(cliResult(t, 0, "plan", "show", id), "## 1.")
	if !strings.Contains(tasks, "M01.VAL02 (AC-02)") {
		t.Fatal(tasks)
	}
	plan = header + plan
	putFile(t, dir+"plan.md", strings.Replace(plan, "(AC-02)", "(AC-03)", 1))
	if got := cliResult(t, 1, "plan", "check", id); !strings.Contains(got, "unknown_ac") {
		t.Fatal(got)
	}
	putFile(t, dir+"plan.md", plan)
	cliResult(t, 0, "plan", "check", id)
	cliResult(t, 0, "plan", "record", id, "--done", "M01.TASK01,M01.VAL01", "--expect", digest(plan),
		"--phase", "local", "--revision", "lab script", "--evidence", "Example isolated check")
	status := cliResult(t, 0, "status", id)
	if strings.Contains(status, "M01.VAL01") || !strings.Contains(status, "[ ]  M01.TASK02 ") ||
		!strings.Contains(status, "[ ]  M01.VAL02 ") || !strings.Contains(status, "[ ]  M01.CLOSE01 ") {
		t.Fatal(status)
	}

	// The guide switches to an illustrative service review after the lab.
	cliResult(t, 0, "review", "new", id)
	header, _, _ = strings.Cut(cliResult(t, 0, "review", "show", id), "> Phase:")
	first := header + blocked
	putFile(t, dir+"review.md", first)
	if got := cliResult(t, 0, "review", "check", id); !strings.Contains(got, "BLOCKED  open: REV-001") {
		t.Fatal(got)
	}
	cliResult(t, 0, "review", "reassess", id, "--expect", digest(first), "--phase", "local", "--revision", "service diff B")
	pending := cliResult(t, 0, "review", "show", id)
	if !strings.HasPrefix(pending, first) || !strings.Contains(pending, "> Verdict: PENDING") {
		t.Fatal(pending)
	}
	cliResult(t, 1, "review", "check", id)
	header, _, _ = strings.Cut(pending, "> Verdict: PENDING")
	putFile(t, dir+"review.md", header+approved)
	if got := cliResult(t, 0, "review", "check", id); !strings.Contains(got, "APPROVED  no open findings") {
		t.Fatal(got)
	}
}
