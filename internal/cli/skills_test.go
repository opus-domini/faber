package cli

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

// Collect commands from the installed files. Only explicitly exercised examples
// can reach execute. No shell evaluates Markdown or substituted arguments.
type installedCommands struct {
	t        *testing.T
	root     string
	examples map[string][]string
	used     map[string]bool
	values   map[string]string
}

func TestInstalledSkillCommands(t *testing.T) {
	parent := t.TempDir()
	t.Chdir(parent)
	root := filepath.Join(parent, "adopted project")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "-C", root, "init", "--lang", "en")
	s := &installedCommands{t, root, map[string][]string{}, map[string]bool{}, map[string]string{"<root>": root}}
	s.load()
	if help := cliResult(t, 0, "status", "--help"); !strings.Contains(help, "faber version --json") {
		t.Fatalf("status help omits the capability check for guarded edits: %s", help)
	}
	version := s.run("version --json")
	if !strings.Contains(version, `"requirements edit"`) || !strings.Contains(version, `"requirements reconcile"`) {
		t.Fatal("missing editor or reconciliation capability")
	}
	s.workspace()
	s.draft()
	s.edit()
	s.plan()
	s.records()
	s.portal()
	for template := range s.examples {
		if !s.used[template] {
			t.Errorf("untested installed command: %s", template)
		}
	}
	t.Logf("exercised %d distinct examples from eight installed skills", len(s.used))
	assertMissing(t, "specs")
	assertMissing(t, ".work")
}

func (s *installedCommands) load() {
	command := regexp.MustCompile("(?m)(?:^|`)faber ([^`\\n]+)")
	// A reader may load only one skill. Check the calls it needs locally
	// before sharing a single execution of identical examples.
	const summary = "status <id> --summary --json"
	for skill, required := range map[string][]string{
		"requirements": {"status", "status <id>", "requirements list", "requirements show <id>", "research show <id>", "requirements check <id>", "spec new <slug> --json", "requirements edit --help", "version --json"},
		"research":     {"status", "status <id>", "spec new <slug> --json", "research list", "research show <id>", "research check <id>", "requirements check <id>", "plan check <id>"},
		"plan":         {summary, "requirements show <id>", "requirements check <id>", "research show <id>", "plan show <id>", "plan check <id> --json"},
		"execution":    {summary, "plan show <id>", "requirements show <id>", "plan check <id>", "execution show <id>", "execution check <id>", "review show <id>"},
		"review":       {summary, "execution check <id>", "review show <id>", "review check <id>", "review index <id> --expect <current-review> --json"},
		"docs":         {"config show", "docs check --json", "docs serve --port 0", "adr list --json", "adr show <adr>", "adr check <adr> --json"},
		"preview":      {"status", "requirements show <id>", "plan show <id>", "ui <id> --port 0", "preview check .work/tmp/previews/<slug>/<view>.html --json"},
		"challenge":    {"config show", "status <id>", "requirements show <id>", "research show <id>", "plan show <id>", "adr list --json", "adr show <adr>"},
	} {
		text := readFile(s.t, s.root+"/.agents/skills/faber-"+skill+"/SKILL.md")
		matches := command.FindAllStringSubmatch(text, -1)
		if skill == "requirements" && (len(matches) == 0 || matches[0][1] != "version --json") {
			s.t.Error("check guarded editor capabilities before issuing project commands")
		}
		local := map[string]bool{}
		for _, m := range matches {
			key, scoped := strings.CutPrefix(m[1], `-C "<root>" `)
			if !scoped && key != "version --json" {
				s.t.Fatalf("unscoped example in %s: %s", skill, key)
			}
			// Some installations offer edit and reconcile but lack status --summary.
			if skill == "requirements" && strings.HasPrefix(key, "status ") && strings.Contains(key, "--summary") {
				s.t.Errorf("guarded discovery needs plain status: %s", key)
			}
			local[key] = true
			s.examples[key] = strings.Fields(m[1])
		}
		for _, key := range required {
			if !local[key] {
				s.t.Errorf("faber-%s needs its own example of %s", skill, key)
			}
		}
		if skill != "docs" && skill != "plan" {
			check := strings.Index(text, `faber -C "<root>" check --json`)
			probe := strings.Index(text, `faber -C "<root>" work prepare --dry-run --json`)
			prepare := strings.Index(text, `faber -C "<root>" work prepare --json`)
			if check < 0 || probe <= check || prepare <= probe {
				s.t.Errorf("missing preparation sequence in %s", skill)
			}
		}
	}
}

func (s *installedCommands) args(key string) []string {
	s.t.Helper()
	args := slices.Clone(s.examples[key])
	if len(args) == 0 {
		s.t.Fatalf("missing installed example: %s", key)
	}
	s.used[key] = true
	for i, arg := range args {
		arg = strings.Trim(arg, `"`)
		for name, value := range s.values {
			arg = strings.ReplaceAll(arg, name, value)
		}
		if strings.Contains(arg, "<") {
			s.t.Fatalf("missing substitution: %s", arg)
		}
		args[i] = arg
	}
	return args
}

func (s *installedCommands) run(key string) string {
	s.t.Helper()
	return cliResult(s.t, 0, s.args(key)...)
}

func (s *installedCommands) workspace() {
	t := s.t
	// A clone keeps the ignore rule but has no local workspace.
	if err := os.RemoveAll(s.root + "/.work"); err != nil {
		t.Fatal(err)
	}
	s.run("check --json")
	const dry = "work prepare --dry-run --json"
	if out := s.run(dry); !strings.Contains(out, ".work/.faber-tmp") {
		t.Fatal(out)
	}
	assertMissing(t, s.root+"/.work")
	s.run("work prepare --json")
	if out := s.run(dry); !strings.Contains(out, `"prepared": []`) {
		t.Fatal(out)
	}
	// Even an authorized preparation cannot claim another user's scratch files.
	if err := os.Remove(s.root + "/.work/.faber-tmp"); err != nil {
		t.Fatal(err)
	}
	peer := s.root + "/.work/tmp/peer"
	putFile(t, peer, "in progress")
	cliResult(t, 1, s.args(dry)...)
	cliResult(t, 1, s.args("work prepare --json")...)
	assertFile(t, peer, "in progress")
	assertMissing(t, s.root+"/.work/.faber-tmp")
	if err := os.Remove(peer); err != nil {
		t.Fatal(err)
	}
	s.run("work prepare --json")
}

func (s *installedCommands) draft() {
	t := s.t
	for _, tc := range []struct{ slug, command, track string }{
		{"compare-expiry-policies", "spec new <slug> --track architectural --json", "architectural"},
		{"explain-expiry-time", "spec new <slug> --compact --json", "standard (compact)"},
		{workflowSlug, "spec new <slug> --json", "standard"},
	} {
		s.values["<slug>"] = tc.slug
		var draft artifactID
		out := s.run(tc.command)
		if err := json.Unmarshal([]byte(out), &draft); err != nil || !strings.HasSuffix(draft.ID, tc.slug) {
			t.Fatal(out)
		}
		s.values["<id>"] = draft.ID
		if got := s.run("requirements show <id>"); !strings.Contains(got, "> Track: "+tc.track+"\n") {
			t.Fatal(got)
		}
		if tc.track == "standard (compact)" {
			s.goalOnly()
		}
	}
	id := s.values["<id>"]
	if !strings.Contains(s.run("status"), id) || !strings.Contains(s.run("requirements list"), id) || strings.Contains(s.run("research list"), id) {
		t.Fatal("catalog confused missing research with missing spec")
	}
	s.run("research new <id> --json")
	putFile(t, s.record("research"), filled(s.run("research show <id>")))
	s.run("research check <id>")
	if err := os.Remove(s.record("requirements")); err != nil {
		t.Fatal(err)
	}
	s.run("requirements new <id> --json")
	putFile(t, s.record("requirements"), completeScope(s.run("requirements show <id>"), false))
	s.run("requirements check <id>")
}

// A bounded edit may leave a new draft incomplete. Only its requested
// declaration can change, including when another spec already exists.
func (s *installedCommands) goalOnly() {
	t := s.t
	const request = `[{"op":"add","kind":"G","text":"Explain the deadline."}]`
	base := s.run("requirements show <id>")
	s.values["<base>"] = digest(base)
	before := projectTree(t)
	var preview spec.RequirementsEdit
	raw := callEdit(t, 0, request, s.args("requirements edit <id> --input - --expect <base> --dry-run --json")...)
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || len(preview.Changes) != 1 || preview.Changes[0].ID != "G-01" || preview.State != "partial" {
		t.Fatal(raw)
	}
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("preview changed the project")
	}
	s.values["<reviewed>"] = preview.After
	callEdit(t, 0, request, s.args("requirements edit <id> --input - --expect <base> --expect-after <reviewed> --json")...)
	want := strings.Replace(base, "\n## 2.", "\n- G-01: Explain the deadline.\n\n## 2.", 1)
	assertFile(t, s.record("requirements"), want)
	path := filepath.Join(filepath.Base(s.root), "specs", s.values["<id>"], "requirements.md")
	before[path] = strings.TrimSuffix(before[path], digest(base)) + digest(want)
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("the edit changed more than the intended draft")
	}
}

func (s *installedCommands) record(kind string) string {
	return s.root + "/specs/" + s.values["<id>"] + "/" + kind + ".md"
}

func (s *installedCommands) edit() {
	t := s.t
	if !strings.Contains(s.run("requirements edit --help"), "--expect-after") {
		t.Fatal("missing editor or publication guard")
	}
	base := s.run("requirements show <id>")
	s.values["<item-id>"] = "FR-01"
	for _, key := range []string{"requirements show <id> --index --json", "requirements show <id> --item <item-id> --json"} {
		var focus spec.RequirementsFocus
		out := s.run(key)
		if err := json.Unmarshal([]byte(out), &focus); err != nil || !focus.Eligible || focus.Digest != digest(base) {
			t.Fatal(out)
		}
		s.values["<base>"] = focus.Digest
	}
	s.values["<proposal>"] = "saved-edit"
	dir := s.root + "/" + editDir + "/"
	putFile(t, dir+"base.md", base)
	putFile(t, dir+"request.json", linkedEdit)
	raw := callEdit(t, 0, linkedEdit, s.args("requirements edit <id> --input - --expect <base> --dry-run --json")...)
	var preview spec.RequirementsEdit
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || !preview.DryRun || len(preview.Changes) != 2 {
		t.Fatal(raw)
	}
	putFile(t, dir+"preview.json", raw)
	s.values["<reviewed>"] = preview.After
	publish := s.args("requirements edit <id> --input - --expect <base> --expect-after <reviewed> --json")
	for _, guard := range []string{"--expect", "--expect-after"} {
		i := slices.Index(publish, guard)
		callEdit(t, 64, linkedEdit, slices.Delete(slices.Clone(publish), i, i+2)...)
		assertFile(t, s.record("requirements"), base)
	}
	receipt := callEdit(t, 0, linkedEdit, publish...)
	const reconcile = "requirements reconcile <id> --from .work/tmp/<proposal> --json"
	var observed reconciliation
	raw = cliResult(t, 1, s.args(reconcile)...)
	if err := json.Unmarshal([]byte(raw), &observed); err != nil || observed.Receipt != "missing" || !observed.MatchesReviewedResult || observed.Digest != preview.After {
		t.Fatal(raw)
	}
	putFile(t, dir+"receipt.json", receipt)
	raw = s.run(reconcile)
	if err := json.Unmarshal([]byte(raw), &observed); err != nil || !observed.CheckOK || observed.Receipt != "matches" || digest(s.run("requirements show <id>")) != preview.After {
		t.Fatal(raw)
	}
	s.run("requirements check <id>")
}

func (s *installedCommands) summary() sessionReport {
	s.t.Helper()
	var state sessionReport
	out := s.run("status <id> --summary --json")
	if err := json.Unmarshal([]byte(out), &state); err != nil || state.ID != s.values["<id>"] {
		s.t.Fatal(out)
	}
	return state
}

func (s *installedCommands) plan() {
	t := s.t
	s.run("status <id>")
	s.run("plan list")
	if state := s.summary(); len(state.UncoveredRules) != 1 || state.UncoveredRules[0].ID != "FR-02" {
		t.Fatal(state)
	}
	s.run("plan new <id> --json")
	putFile(t, s.record("plan"), filled(s.run("plan show <id>")))
	s.run("plan check <id>")
	var check struct{ Record spec.Document }
	raw := s.run("plan check <id> --json")
	if err := json.Unmarshal([]byte(raw), &check); err != nil || !slices.ContainsFunc(check.Record.Items, func(i spec.Item) bool { return i.ID == "M01.VAL01" && slices.Equal(i.Criteria, []string{"AC-01"}) }) {
		t.Fatal(raw)
	}
	s.run("execution list")
	s.run("execution new <id> --json")
}

func (s *installedCommands) event(action, result string) {
	t := s.t
	s.values["<exec>"] = s.summary().Records[spec.Execution].Digest
	s.values["<result>"] = result
	before := s.run("execution show <id>")
	cmd := "execution record <id> " + action + ` --expect <exec> --phase <phase> --revision "<snapshot>" --evidence "<result>"`
	s.run(cmd + " --dry-run --json")
	assertFile(t, s.record("execution"), before)
	s.run(cmd + " --json")
	s.run("execution check <id>")
	after := s.run("execution show <id>")
	if !strings.Contains(after, result) || strings.Contains(before, result) {
		t.Fatal(after)
	}
	cliResult(t, 1, s.args(cmd+" --json")...)
	assertFile(t, s.record("execution"), after)
}

func (s *installedCommands) records() {
	t := s.t
	s.values["<phase>"] = "local"
	s.values["<snapshot>"] = "diff A"
	s.values["<items>"] = "M01.TASK01,M01.VAL01,M01.CLOSE01"
	s.event("--done <items>", "The clock test passed.")
	s.values["<items>"] = "FINAL01,FINAL02"
	s.event("--done <items>", "The integration test passed.")
	s.run("review list")
	s.run("review new <id> --json")
	body := s.run("review show <id>")
	body = filled(strings.NewReplacer("Phase: ...", "Phase: local", "Revision: ...", "Revision: diff A", "Verdict: PENDING", "Verdict: BLOCKED", "PENDING — ...", "PASS — clock test").Replace(body))
	body = strings.Replace(body, "### 5.", "#### REV-001: Inclusive cutoff [BLOCKER]\n\nNoon is still accepted.\n\n### 5.", 1)
	putFile(t, s.record("review"), body)
	s.values["<current-review>"] = s.summary().Records[spec.Review].Digest
	s.run("review index <id> --expect <current-review> --json")
	s.run("review check <id>")
	state := s.summary()
	if state.Latest == nil || state.Latest.Verdict != "BLOCKED" || state.Pending != nil || !slices.Equal(state.Latest.Open, []string{"REV-001"}) {
		t.Fatal(state)
	}
	const reassess = `review reassess <id> --expect <review> --phase <phase> --revision "<snapshot>"`
	s.values["<review>"] = state.Records[spec.Review].Digest
	cliResult(t, 1, s.args(reassess+" --json")...)
	s.values["<findings>"] = "REV-001"
	s.values["<reopen>"] = "M01.VAL01,M01.CLOSE01"
	s.event("--reopen <reopen> --finding <findings>", "The cutoff test missed noon.")
	if ids := s.summary().OpenItems; !slices.Equal(ids, []string{"M01.VAL01", "M01.CLOSE01"}) {
		t.Fatal(ids)
	}
	s.values["<snapshot>"] = "diff B"
	s.values["<repaired>"] = "M01.VAL01,M01.CLOSE01"
	s.event("--done <repaired> --finding <findings>", "The repaired check rejects noon.")
	s.values["<group>"] = "M01"
	s.event("--observe <group>", "The local clock was UTC.")
	s.values["<event-id>"] = "EV-005"
	s.event("--correct <event-id>", "The simulated clock was UTC.")
	if ids := s.summary().OpenItems; ids == nil || len(ids) != 0 {
		t.Fatal(ids)
	}
	before := s.run("review show <id>")
	s.run(reassess + " --dry-run --json")
	assertFile(t, s.record("review"), before)
	s.run(reassess + " --json")
	state = s.summary()
	if state.Latest == nil || state.Latest.Verdict != "BLOCKED" || state.Pending == nil || state.Pending.Revision != "diff B" {
		t.Fatal(state)
	}
	s.values["<review>"] = state.Records[spec.Review].Digest
	s.values["<snapshot>"] = "diff C"
	cliResult(t, 1, s.args(reassess+" --json")...)
	if s.summary().Records[spec.Review].Digest != s.values["<review>"] {
		t.Fatal("pending review was overwritten")
	}
}

func (s *installedCommands) portal() {
	t := s.t
	s.run("config show")
	s.run("docs init --dry-run --json")
	assertMissing(t, s.root+"/docs/index.html")
	s.run("docs init --json")
	s.values["<slug>"] = "expiry-boundary"
	s.values["<decision>"] = "Enforce expiry on read"
	const create = `adr new <slug> --title "<decision>"`
	const adr = "/docs/internals/adr/0001-expiry-boundary.md"
	s.run(create + " --dry-run --json")
	assertMissing(t, s.root+adr)
	s.run(create + " --json")
	if !strings.Contains(s.run("adr list --json"), "Enforce expiry on read") {
		t.Fatal("missing decision")
	}
	s.values["<adr>"] = "0001"
	putFile(t, s.root+adr, filled(s.run("adr show <adr>")))
	s.run("adr check <adr> --json")
	s.run("docs check --json")

	s.values["<view>"] = "timeline"
	template := readFile(t, s.root+"/.agents/skills/faber-preview/assets/preview-shell.html")
	const view = "/.work/tmp/previews/expiry-boundary/timeline.html"
	putFile(t, s.root+view, strings.Replace(template, "specs/{YYYY-MM}/{DD}-{slug}/plan.md", "specs/"+s.values["<id>"]+"/plan.md", 1))
	if out := s.run("preview check .work/tmp/previews/<slug>/<view>.html --json"); !strings.Contains(out, "adopted%20project"+view) {
		t.Fatal(out)
	}
	s.serve("docs serve --port 0", "/")
	s.serve("ui <id> --port 0", "/specs/"+s.values["<id>"])
}

func (s *installedCommands) serve(key, suffix string) {
	t := s.t
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	address, done := serving(t, ctx, withBundle(onePage), s.args(key)...)
	if !strings.HasPrefix(address, "http://127.0.0.1:") || !strings.HasSuffix(address, suffix) {
		t.Fatalf("%s: %s", key, address)
	}
	res := fetch(t, address)
	_ = res.Body.Close()
	cancel()
	if code := <-done; code != exitOK || res.StatusCode != http.StatusOK {
		t.Fatalf("%s: %s, exit %d", key, res.Status, code)
	}
}
