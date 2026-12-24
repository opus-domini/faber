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

// installedSkills holds the commands and the JSON that the installed skills
// show. A test runs each one as it stands there, with the values that an agent
// fills in. No shell reads the Markdown.
type installedSkills struct {
	t        *testing.T
	root     string
	commands map[string][]string
	inputs   map[string][]string
	used     map[string]bool
	values   map[string]string
	drafts   map[string]string
}

var (
	skillCommand     = regexp.MustCompile("(?m)(?:^|`)faber ([^`\\n]+)")
	skillInput       = regexp.MustCompile("(?ms)^```json\\n(.*?)\\n```$")
	skillPlaceholder = regexp.MustCompile(`<[^>]+>`)
)

const inRoot = `-C "<root>" `

func installSkills(t *testing.T) *installedSkills {
	t.Helper()
	drafts := map[string]string{
		spec.Requirements: guideRecord(t, "guides/first-feature", "## 1."),
		spec.Plan:         guideRecord(t, "guides/plan-a-feature", "## 1."),
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(parent)
	// Every example has to survive a directory with a space in its name.
	root := filepath.Join(parent, "adopted project")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "-C", root, "init", "--lang", "en")
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil {
		t.Fatal(err)
	}
	s := &installedSkills{t: t, root: root, commands: map[string][]string{}, inputs: map[string][]string{}, used: map[string]bool{}, values: map[string]string{"<root>": root}, drafts: drafts}
	for _, skill := range []string{"challenge", "docs", "execution", "plan", "preview", "requirements", "research", "review"} {
		text := readFile(t, root+"/.agents/skills/faber-"+skill+"/SKILL.md")
		for _, m := range skillInput.FindAllStringSubmatch(text, -1) {
			if !json.Valid([]byte(m[1])) {
				t.Fatalf("faber-%s shows JSON that does not parse: %s", skill, m[1])
			}
			s.inputs[skill] = append(s.inputs[skill], m[1])
		}
		for _, m := range skillCommand.FindAllStringSubmatch(text, -1) {
			command, scoped := strings.CutPrefix(m[1], inRoot)
			// Prose can name a command. One with arguments has to say where it runs.
			if !scoped && !strings.HasSuffix(command, " --help") {
				if slices.Contains(v.Capabilities, command) {
					continue
				}
				t.Errorf("faber-%s runs %q without a project directory", skill, m[1])
			}
			s.commands[command] = strings.Fields(m[1])
		}
	}
	return s
}

func (s *installedSkills) args(command string) []string {
	s.t.Helper()
	args := slices.Clone(s.commands[command])
	if len(args) == 0 {
		s.t.Fatalf("no installed skill shows %q", command)
	}
	s.used[command] = true
	for i, arg := range args {
		args[i] = skillPlaceholder.ReplaceAllStringFunc(strings.Trim(arg, `"`), func(name string) string {
			value, ok := s.values[name]
			if !ok {
				s.t.Fatalf("%q has no value for %s", command, name)
			}
			return value
		})
	}
	return args
}

// run gives one installed command its input and returns what it printed. A
// command that only reads leaves the project alone.
func (s *installedSkills) run(command string, input ...string) string {
	s.t.Helper()
	before := projectTree(s.t)
	out := callEdit(s.t, 0, strings.Join(input, ""), s.args(command)...)
	reads := strings.Contains(command, " show ") || strings.Contains(command, " check ") || strings.Contains(command, "--dry-run") || strings.HasPrefix(command, "status")
	if reads && !maps.Equal(before, projectTree(s.t)) {
		s.t.Fatalf("%q changed the project", command)
	}
	return out
}

// input returns the JSON that a skill shows, in the order of the page.
func (s *installedSkills) input(skill string, position int) string {
	s.t.Helper()
	if position > len(s.inputs[skill]) {
		s.t.Fatalf("faber-%s shows %d inputs", skill, len(s.inputs[skill]))
	}
	input := s.inputs[skill][position-1]
	s.used[input] = true
	return strings.ReplaceAll(input, "<id>", s.values["<id>"])
}

func (s *installedSkills) decode(raw string, into any) {
	s.t.Helper()
	if err := json.Unmarshal([]byte(raw), into); err != nil {
		s.t.Fatal(err, raw)
	}
}

func (s *installedSkills) record(kind string) string {
	return s.root + "/specs/" + s.values["<id>"] + "/" + kind + ".md"
}

func (s *installedSkills) commit() {
	gitRun(s.t, "-C", s.root, "add", "-A")
	gitRun(s.t, "-C", s.root, "commit", "-q", "-m", "Save")
}

func (s *installedSkills) summary() sessionReport {
	s.t.Helper()
	var state sessionReport
	s.decode(s.run("status <id> --summary --json"), &state)
	return state
}

func TestInstalledSkillCommands(t *testing.T) {
	s := installSkills(t)
	gitRun(t, "-C", s.root, "init", "-q")
	s.run("config show")
	s.run("work prepare")
	s.start()
	s.research()
	s.scope()
	s.approve(spec.Requirements)
	s.plan()
	s.approve(spec.Plan)
	s.evidence()
	s.evaluations()
	s.documentation()
	s.mockup()
	for _, help := range []string{"adr edit --help", "docs edit --help"} {
		contains(t, s.run(help), "Fix the scope before preparing input.")
	}
	for command := range s.commands {
		if !s.used[command] {
			t.Errorf("no test runs %q, which an installed skill shows", command)
		}
	}
	for skill, inputs := range s.inputs {
		for i, input := range inputs {
			if !s.used[input] {
				t.Errorf("no test sends input %d of faber-%s", i+1, skill)
			}
		}
	}
}

// start creates one spec for each track. The last one is the spec of the guides.
func (s *installedSkills) start() {
	t := s.t
	for _, step := range []struct{ slug, command, track string }{
		{"name-the-clock", "spec new <slug> --track architectural", "architectural"},
		{"count-in-utc", "spec new <slug>", "standard"},
		{workflowSlug, "spec new <slug> --compact", "standard (compact)"},
	} {
		s.values["<slug>"] = step.slug
		s.values["<id>"] = strings.TrimSpace(s.run(step.command))
		contains(t, s.run("requirements show <id>"), "- **Track** "+step.track+"\n")
	}
	contains(t, s.run("status"), s.values["<id>"])
}

// scope writes the requirements of a spec that has only its research.
func (s *installedSkills) scope() {
	t := s.t
	header, _, _ := strings.Cut(readFile(t, s.record(spec.Requirements)), "## 1.")
	if err := os.Remove(s.record(spec.Requirements)); err != nil {
		t.Fatal(err)
	}
	s.run("requirements new <id>")
	putFile(t, s.record(spec.Requirements), header+s.drafts[spec.Requirements])
	s.run("requirements check <id>")
	contains(t, s.run("requirements show <id> --index"), "  AC-02  ")
	s.values["<item-id>"] = "FR-01"
	contains(t, s.run("requirements show <id> --item <item-id>"), "Named by  AC-01")
}

func (s *installedSkills) research() {
	t := s.t
	s.run("research new <id>")
	cliResult(t, 1, s.args("research check <id>")...)
	_, example, _ := strings.Cut(readFile(t, s.root+"/specs/README.md"), "```markdown\n<!-- faber:research")
	example, _, _ = strings.Cut(example, "\n```\n")
	putFile(t, s.record(spec.Research), "<!-- faber:research"+example+"\n")
	s.run("research check <id>")
	s.run("research show <id>")
	s.values["<item-id>"] = "REC-01"
	contains(t, s.run("research show <id> --item <item-id>"), "REC-01")
}

// approve takes the decision of the owner. An agent sees what waits, and no
// command answers in the place of the person.
func (s *installedSkills) approve(kind string) {
	t := s.t
	s.commit()
	before := readFile(t, s.record(kind))
	cliFailure(t, s.args("approve <id>")...)
	var waiting approvalReport
	s.decode(s.run("approve <id> --dry-run --json"), &waiting)
	if waiting.Kind != kind || waiting.Digest != digest(before) {
		t.Fatal(waiting)
	}
	s.values["<owner>"], s.values["<instruction>"] = "Project owner", "Planning session"
	s.values["<draft-digest>"], s.values["<plan-digest>"], s.values["<requirements-digest>"] = waiting.Digest, waiting.Digest, waiting.Requirements
	call := `approve <id> --expect <draft-digest> --by "<owner>" --source "<instruction>" --json`
	if kind == spec.Plan {
		call = `approve <id> --expect <plan-digest> --requirements <requirements-digest> --by "<owner>" --source "<instruction>" --json`
	}
	s.run(call)
	contains(t, readFile(t, s.record(kind)), "- **Status** approved\n- **Decided by** Project owner\n", digest(before))
	s.commit()
}

func (s *installedSkills) plan() {
	t := s.t
	s.run("plan new <id>")
	header, _, _ := strings.Cut(s.run("plan show <id>"), "## 1.")
	putFile(t, s.record(spec.Plan), header+s.drafts[spec.Plan])
	s.run("plan check <id>")
	contains(t, s.run("plan show <id> --index"), "  M01.VAL02  ")
	s.values["<item-id>"] = "M01.VAL02"
	contains(t, s.run("plan show <id> --item <item-id>"), "AC-02")
}

// recorded sends one input with the two calls that a skill shows. Sending it
// again changes nothing, which is what the skill says about a lost reply.
func (s *installedSkills) recorded(kind, call, input string) {
	t := s.t
	t.Helper()
	s.run(call+" --dry-run --json", input)
	s.run(call+" --json", input)
	saved := readFile(t, s.record(kind))
	callEdit(t, 1, input, s.args(call+" --json")...)
	assertFile(t, s.record(kind), saved)
	s.run(kind + " check <id>")
	s.run(kind + " show <id>")
	s.commit()
}

func (s *installedSkills) entry(input string) {
	s.t.Helper()
	s.values["<exec>"] = s.summary().Records[spec.Execution].Digest
	s.recorded(spec.Execution, "execution record <id> --expect <exec> --input -", input)
}

func (s *installedSkills) evaluation(input string) {
	s.t.Helper()
	state := s.summary()
	s.values["<review>"], s.values["<project>"] = state.Records[spec.Review].Digest, state.Project
	s.recorded(spec.Review, `review record <id> --expect <review> --read "<project>" --input -`, input)
}

func (s *installedSkills) evidence() {
	s.run("execution new <id>")
	s.entry(s.input("execution", 1))
	contains(s.t, s.run("status <id>"), "2 of 7, 1 limit")
	s.entry(`[{"op":"title","text":"Both callers ask the rule"},{"op":"done","ids":["M01.TASK02"]},{"op":"pass","ids":["M01.VAL02"],"text":"6 requests."}]`)
}

// evaluations follows the example of the skill: a finding, its repair, and the
// evaluation of the repair.
func (s *installedSkills) evaluations() {
	s.run("review new <id>")
	s.evaluation(s.input("review", 1))
	s.entry(`[{"op":"title","text":"Noon was accepted"},{"op":"reopen","ids":["M01.VAL01"],"findings":["REV-001"],"text":"no case at noon."}]`)
	s.entry(`[{"op":"title","text":"Noon is refused"},{"op":"pass","ids":["M01.VAL01"],"findings":["REV-001"],"text":"4 passed."}]`)
	s.evaluation(s.input("review", 2))
	if state := s.summary(); state.NextFinding != "REV-003" {
		s.t.Fatal(state)
	}
}

func (s *installedSkills) documentation() {
	t := s.t
	s.run("docs init --dry-run --json")
	assertMissing(t, s.root+"/docs/index.html")
	s.run("docs init --json")
	s.values["<slug>"], s.values["<decision>"], s.values["<adr>"] = "expiry-boundary", "Enforce expiry on read", "0001"
	s.run(`adr new <slug> --title "<decision>" --dry-run --json`)
	s.run(`adr new <slug> --title "<decision>" --json`)
	callEdit(t, 1, "", s.args("adr check <adr> --json")...)
	page := s.root + "/docs/internals/adr/0001-expiry-boundary.md"
	putFile(t, page, filledDecision(readFile(t, page)))
	s.run("adr check <adr> --json")
	contains(t, s.run("adr list --json"), "Enforce expiry on read")
	contains(t, s.run("adr show <adr>"), "Enforce expiry on read")
	s.run("docs check --json")
	s.serve("docs serve --port 0", "/")
	s.serve("ui <id> --port 0", "/specs/"+s.values["<id>"])
}

func (s *installedSkills) mockup() {
	t := s.t
	const file = ".work/tmp/previews/expiry-boundary/timeline.html"
	const arg = ".work/tmp/previews/<slug>/<view>.html"
	s.values["<view>"] = "timeline"
	callEdit(t, 1, "", s.args("preview check "+arg+" --json")...)
	contains(t, s.run("preview new "+arg+" --source specs/<id>/plan.md"), "file://")
	contains(t, readFile(t, s.root+"/"+file), "<code>specs/"+s.values["<id>"]+"/plan.md</code>")
	s.run("preview check " + arg + " --json")
}

func (s *installedSkills) serve(command, suffix string) {
	t := s.t
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	address, done := serving(t, ctx, withBundle(onePage), s.args(command)...)
	if !strings.HasPrefix(address, "http://127.0.0.1:") || !strings.HasSuffix(address, suffix) {
		t.Fatalf("%s: %s", command, address)
	}
	res := fetch(t, address)
	_ = res.Body.Close()
	cancel()
	if code := <-done; code != exitOK || res.StatusCode != http.StatusOK {
		t.Fatalf("%s: %s, exit %d", command, res.Status, code)
	}
}
