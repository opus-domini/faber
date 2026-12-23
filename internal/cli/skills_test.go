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
	inputs   map[string][]string
	used     map[string]bool
	values   map[string]string
}

func TestInstalledSkillCommands(t *testing.T) {
	for _, installation := range []string{"fresh", "upgraded"} {
		t.Run(installation, func(t *testing.T) { exerciseInstallation(t, installation == "upgraded") })
	}
}

func exerciseInstallation(t *testing.T, upgrade bool) {
	parent := t.TempDir()
	t.Chdir(parent)
	root := filepath.Join(parent, "adopted project")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "-C", root, "init", "--lang", "en")
	if upgrade {
		updateInstalledSkills(t, root)
	}
	s := &installedCommands{t: t, root: root, used: map[string]bool{}, values: map[string]string{"<root>": root}}
	s.load()
	catalog := s.support()
	s.workspace()
	s.draft()
	s.requirementsDraft()
	s.edit()
	s.plan()
	s.records()
	s.portal()
	// Incomplete numbered slots exist only in earlier hand-written records.
	// Keep those fixtures in a separate project from the empty-project journey.
	s.earlierProject(upgrade)
	for template := range s.examples {
		if !s.used[template] {
			t.Errorf("untested installed command: %s", template)
		}
	}
	samples := 0
	for skill, examples := range s.inputs {
		samples += len(examples)
		for i, example := range examples {
			if !s.used["json "+skill+" "+example] {
				t.Errorf("untested JSON example %d in %s", i+1, skill)
			}
		}
	}
	t.Logf("verified %d literal JSON inputs from the installed skills", samples)
	s.checkCoverage(catalog)
	assertMissing(t, "specs")
	assertMissing(t, ".work")
}

func (s *installedCommands) earlierProject(upgrade bool) {
	t := s.t
	// Keep both projects inside the tree compared around every command.
	root := filepath.Join(filepath.Dir(s.root), "project with pending records")
	putFile(t, root+"/specs/"+partialID+"/requirements.md", pendingItems)
	putFile(t, root+"/specs/"+partialPlanID+"/requirements.md", completeDraft)
	putFile(t, root+"/specs/"+partialPlanID+"/plan.md", partialChecks)
	cliResult(t, 0, "-C", root, "init", "--lang", "en")
	if upgrade {
		updateInstalledSkills(t, root)
	}
	earlier := &installedCommands{t: t, root: root, used: s.used, values: map[string]string{"<root>": root}}
	earlier.load()
	earlier.support()
	earlier.incompleteRecords()
}

func (s *installedCommands) load() {
	s.examples = make(map[string][]string)
	s.inputs = make(map[string][]string)
	block := regexp.MustCompile("(?ms)^```json\\n(.*?)\\n```$")
	command := regexp.MustCompile("(?m)(?:^|`)faber ([^`\\n]+)")
	// A reader may load only one skill. Check the calls it needs locally
	// before sharing a single execution of identical examples.
	const summary = "status <id> --summary --json"
	for skill, required := range map[string][]string{
		"requirements": {"status", "status <id>", "requirements list", "requirements show <id>", "research show <id>", "requirements check <id>", "spec new <slug> --json", "requirements edit --help", "version --json"},
		"research":     {"status", "status <id>", "spec new <slug> --json", "research list", "research show <id>", "research check <id>", "requirements check <id>", "plan check <id>"},
		"plan":         {summary, "requirements show <id>", "requirements show <id> --index --json", "requirements check <id>", "research show <id>", "plan show <id>", "plan check <id> --json"},
		"execution":    {summary, "plan show <id>", "requirements show <id>", "requirements show <id> --index --json", "plan show <id> --index --json", "plan check <id>", "execution show <id>", "execution check <id>", "review show <id>"},
		"review":       {summary, "execution check <id>", "review show <id>", reviewIndexRead, reviewRoundRead, reviewItemRead, "review check <id>", "review index <id> --expect <current-review> --json"},
		"docs":         {"config show", "docs check --json", "docs serve --port 0", "adr list --json", "adr show <adr>", installedADRIndex, installedADRCheck},
		"preview":      {"status", "requirements show <id>", "plan show <id>", "ui <id> --port 0", "preview check .work/tmp/previews/<slug>/<view>.html --json"},
		"challenge":    {"config show", "status <id>", "requirements show <id>", "research show <id>", "plan show <id>", "adr list --json", "adr show <adr>", installedADRIndex, installedHandoff},
	} {
		text := readFile(s.t, s.root+"/.agents/skills/faber-"+skill+"/SKILL.md")
		for _, match := range block.FindAllStringSubmatch(text, -1) {
			if !json.Valid([]byte(match[1])) {
				s.t.Fatalf("invalid JSON in %s: %s", skill, match[1])
			}
			s.inputs[skill] = append(s.inputs[skill], match[1])
		}
		matches := command.FindAllStringSubmatch(text, -1)
		if len(matches) == 0 || matches[0][1] != "version --json" || !strings.Contains(text, "authoring.operations") || !strings.Contains(text, "authoring.limits.version") {
			s.t.Error("check guarded editor capabilities before issuing project commands")
		}
		switch skill {
		case "requirements", "research", "plan", "review", "docs", "preview":
			discovery, _, _ := strings.Cut(text, "faber -C")
			if !strings.Contains(discovery, "default: true") || !strings.Contains(discovery, "default: false") {
				s.t.Errorf("faber-%s must distinguish default and opt-in edits before project access", skill)
			}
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
		switch skill {
		case "requirements", "research", "plan":
			for _, selector := range []string{"--index", "--item <item-id>", "--section <field>"} {
				required = append(required, skill+" show <id> "+selector+" --json")
			}
		}
		for _, key := range required {
			if !local[key] {
				s.t.Errorf("faber-%s needs its own example of %s", skill, key)
			}
		}
		if skill != "docs" && skill != "plan" && skill != "challenge" {
			check := strings.Index(text, `faber -C "<root>" check --json`)
			probe := strings.Index(text, `faber -C "<root>" work prepare --dry-run --json`)
			prepare := strings.Index(text, `faber -C "<root>" work prepare --json`)
			if check < 0 || probe <= check || prepare <= probe {
				s.t.Errorf("missing preparation sequence in %s", skill)
			}
		}
	}
}

var placeholder = regexp.MustCompile(`<[^>]+>`)

func (s *installedCommands) args(key string) []string {
	s.t.Helper()
	args := slices.Clone(s.examples[key])
	if len(args) == 0 {
		s.t.Fatalf("missing installed example: %s", key)
	}
	s.used[key] = true
	replacements := make([]string, 0, len(s.values)*2)
	for k, v := range s.values {
		replacements = append(replacements, k, v)
	}
	replacer := strings.NewReplacer(replacements...)
	for i, arg := range args {
		arg = strings.Trim(arg, `"`)
		for _, name := range placeholder.FindAllString(arg, -1) {
			if _, ok := s.values[name]; !ok {
				s.t.Fatalf("missing substitution: %s", arg)
			}
		}
		args[i] = replacer.Replace(arg)
	}
	return args
}

func (s *installedCommands) run(key string) string {
	s.t.Helper()
	if !strings.Contains(key, " show ") {
		return cliResult(s.t, 0, s.args(key)...)
	}
	before := projectTree(s.t)
	reply := cliResult(s.t, 0, s.args(key)...)
	if !maps.Equal(before, projectTree(s.t)) {
		s.t.Fatalf("%s changed the project during inspection", key)
	}
	return reply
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
		s.cover("spec new", "spec", "new")
		if got := s.run("requirements show <id>"); !strings.Contains(got, "- **Track** "+tc.track+"\n") {
			t.Fatal(got)
		}
		if tc.track == "standard (compact)" {
			s.goalOnly()
			s.challengeCompact()
			s.narrative([]string{"scope", "rules"})
		}
	}
	id := s.values["<id>"]
	if !strings.Contains(s.run("status"), id) || !strings.Contains(s.run("requirements list"), id) || strings.Contains(s.run("research list"), id) {
		t.Fatal("catalog confused missing research with missing spec")
	}
	s.run("research new <id> --json")
	s.cover("research new", "research", "new")
	s.researchDraft()
	s.run("research check <id>")
	if err := os.Remove(s.record("requirements")); err != nil {
		t.Fatal(err)
	}
	s.run("requirements new <id> --json")
	s.cover("requirements new", "requirements", "new")
}

// A bounded edit may leave a new draft incomplete. Only its requested
// declaration can change, including when another spec already exists.
func (s *installedCommands) goalOnly() {
	t := s.t
	request := s.sample("requirements", 2)
	base := s.run("requirements show <id>")
	s.values["<scope>"] = s.sample("requirements", 1)
	before := projectTree(t)
	var preview authorPreview
	raw := callEdit(t, 0, request, s.args(`requirements edit <id> --input - --scope "<scope>" --dry-run --json`)...)
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || len(preview.Proposal.Effects) != 1 || preview.Proposal.Effects[0].ID != "G-01" || !strings.Contains(raw, `"partial"`) {
		t.Fatal(raw)
	}
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("preview changed the project")
	}
	s.values["<reference>"] = preview.Review
	callEdit(t, 0, raw, s.args("requirements edit <id> --from - --review <reference> --json")...)
	s.values["<exit>"] = "unknown"
	lost := callEdit(t, 1, raw, s.args("requirements reconcile <id> --from - --review <reference> --writer-status <exit> --json")...)
	var receipt authorReconciliation
	if err := json.Unmarshal([]byte(lost), &receipt); err != nil || !receipt.MayStillWrite || receipt.CheckOK || !receipt.Files[0].MatchesReviewed || receipt.Receipt != "missing" {
		t.Fatal(lost, err)
	}
	want := strings.Replace(base, "\n## 2.", "\n- G-01: Keep the deadline visible.\n\n## 2.", 1)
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
	if !strings.Contains(s.run("requirements edit --help"), "--review") {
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
	}
	s.cover("requirements show", "requirements", "index")
	s.cover("requirements show", "requirements", "item")
	s.values["<proposal>"] = "saved-edit"
	s.values["<scope>"] = strings.NewReplacer(scopeFile, "specs/"+s.values["<id>"]+"/requirements.md", goalGrant, linkedGrant).Replace(goalScope)
	raw := callEdit(t, 0, linkedEdit, s.args(`requirements edit <id> --input - --scope "<scope>" --save .work/tmp/<proposal>/proposal.json --json`)...)
	var preview authorPreview
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || len(preview.Proposal.Effects) != 2 || preview.Archive != archiveFile {
		t.Fatal(raw, err)
	}
	assertFile(t, s.root+"/"+archiveFile, raw)
	s.values["<reference>"] = preview.Review
	publish := s.args("requirements edit <id> --from .work/tmp/<proposal>/proposal.json --review <reference> --json")
	for _, guard := range []string{"--from", "--review"} {
		i := slices.Index(publish, guard)
		callEdit(t, 64, "", slices.Delete(slices.Clone(publish), i, i+2)...)
		assertFile(t, s.record("requirements"), base)
	}
	s.values["<exit>"] = "0"
	s.values["<receipt>"] = cliResult(t, 0, publish...)
	raw = s.run(`requirements reconcile <id> --from .work/tmp/<proposal>/proposal.json --review <reference> --writer-status <exit> --receipt "<receipt>" --json`)
	var observed authorReconciliation
	if err := json.Unmarshal([]byte(raw), &observed); err != nil || !observed.CheckOK || observed.Receipt != "matches" || digest(s.run("requirements show <id>")) != preview.Proposal.Files[0].AfterDigest {
		t.Fatal(raw, err)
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
	if state := s.summary(); len(state.UncoveredRules) != 1 || state.UncoveredRules[0].ID != "FR-03" {
		t.Fatal(state)
	}
	cliResult(t, 1, s.args("plan new <id> --json")...)
	assertMissing(t, s.record("plan"))
	s.approve("requirements")
	s.run("plan new <id> --json")
	s.cover("plan new", "plan", "new")
	s.planDraft()
	s.run("plan check <id>")
	s.run("execution list")
	cliResult(t, 1, s.args("execution new <id> --json")...)
	assertMissing(t, s.record("execution"))
	s.approve("plan")
	s.request(renewRuleGrant, amendRuleInput, "AMD-01")
	cliResult(t, 1, s.args("execution new <id> --json")...)
	assertMissing(t, s.record("execution"))
	s.request(confirmRuleGrant, "["+confirmRule+","+ruleChange+"]")
	s.approve("requirements")
	s.approve("plan")
	s.run("execution new <id> --json")
	s.cover("execution new", "execution", "new")
}

func (s *installedCommands) approve(kind string) {
	before := s.run(kind + " show <id>")
	// Outside a terminal the command for the owner asks nothing and records nothing.
	cliResult(s.t, 64, s.args("approve <id>")...)
	tree := projectTree(s.t)
	var waiting approvalReport
	if err := json.Unmarshal([]byte(s.run("approve <id> --dry-run --json")), &waiting); err != nil || waiting.Kind != kind || waiting.Digest != digest(before) || !maps.Equal(tree, projectTree(s.t)) {
		s.t.Fatal(err, waiting)
	}
	s.values["<owner>"], s.values["<instruction>"] = "Project owner", "Planning session"
	s.values["<draft-digest>"], s.values["<plan-digest>"], s.values["<requirements-digest>"] = waiting.Digest, waiting.Digest, waiting.Requirements
	if kind == spec.Plan {
		s.run(`approve <id> --expect <plan-digest> --requirements <requirements-digest> --by "<owner>" --source "<instruction>" --json`)
	} else {
		s.run(`approve <id> --expect <draft-digest> --by "<owner>" --source "<instruction>" --json`)
	}
	after := s.run(kind + " show <id>")
	if !strings.Contains(after, "- **Status** approved") || !strings.Contains(after, digest(before)) {
		s.t.Fatal("approval did not identify the requested draft", after)
	}
	var index struct {
		Approval spec.Approval `json:"approval"`
		Digest   string        `json:"digest"`
	}
	raw := s.run(kind + " show <id> --index --json")
	if err := json.Unmarshal([]byte(raw), &index); err != nil || index.Approval.State != "approved" ||
		index.Approval.Digest != digest(before) || index.Digest != digest(after) {
		s.t.Fatal("expected the reviewed draft and the approved record separately", err, raw)
	}
	if kind == spec.Plan && index.Approval.Requirements != digest(s.run("requirements show <id>")) {
		s.t.Fatal("plan approval lost its approved scope", raw)
	}
}

// event records an entry with the two calls that the skill shows.
func (s *installedCommands) event(input string) {
	t := s.t
	s.values["<exec>"] = s.summary().Records[spec.Execution].Digest
	before := s.run("execution show <id>")
	const cmd = "execution record <id> --expect <exec> --input -"
	callEdit(t, 0, input, s.args(cmd+" --dry-run --json")...)
	assertFile(t, s.record("execution"), before)
	callEdit(t, 0, input, s.args(cmd+" --json")...)
	s.run("execution check <id>")
	after := s.run("execution show <id>")
	_, entries, _ := strings.Cut(before, "## 2. Evidence")
	if !strings.Contains(after, entries) || strings.Count(after, "\n### EV-") != strings.Count(before, "\n### EV-")+1 {
		t.Fatal(after)
	}
	callEdit(t, 1, input, s.args(cmd+" --json")...)
	assertFile(t, s.record("execution"), after)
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
