package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/opus-domini/faber/internal/portal"
)

const (
	installedADRArg   = "<adr>"
	installedADREdit  = "adr edit"
	installedADRIndex = "adr show <adr> --index --json"
	installedADRCheck = "adr check <adr> --json"
	installedDocsEdit = "docs edit"
	installedSidebar  = "docs/_sidebar.md"
	installedHandoff  = "challenge handoff <path> --field <field> --input - --json"
)

func (s *installedCommands) portal() {
	s.run("config show")
	s.run("docs init --dry-run --json")
	assertMissing(s.t, s.root+"/docs/index.html")
	s.run("docs init --json")
	first := s.newInstalledDecision("expiry-boundary", "Enforce expiry on read")
	s.installedChallenge(first)
	s.completeInstalledDecision(first)
	s.approveInstalledDecision(first)
	second := s.newInstalledDecision("expiry-check", "Check expiry against a shared clock")
	s.values["<adr-path>"], s.values["<catalog-path>"] = second.Path, second.Catalog
	s.previewSample("docs", installedADREdit, installedADRArg, 1)
	s.completeInstalledDecision(second)
	s.previewSample("docs", installedADREdit, installedADRArg, 3)
	s.installedRelations(second, first.ID)
	s.installedNavigation()
	s.run("docs check --json")
	s.installedMockup()
	s.serve("docs serve --port 0", "/")
	s.serve("ui <id> --port 0", "/specs/"+s.values["<id>"])
}

func (s *installedCommands) decisionIndex() portal.DecisionIndex {
	s.t.Helper()
	raw := s.run(installedADRIndex)
	s.cover("adr show", "adr", "index")
	var d portal.DecisionIndex
	if err := json.Unmarshal([]byte(raw), &d); err != nil || d.ID != s.values[installedADRArg] || d.Path == "" || !d.Matches {
		s.t.Fatal(err, raw)
	}
	return d
}

func (s *installedCommands) newInstalledDecision(slug, title string) portal.DecisionIndex {
	t := s.t
	s.values["<slug>"], s.values["<decision>"] = slug, title
	const create = `adr new <slug> --title "<decision>"`
	const submit = create + " --json"
	before := projectTree(t)
	var candidate artifact
	raw := s.run(create + " --dry-run --json")
	if err := json.Unmarshal([]byte(raw), &candidate); err != nil || candidate.ID == "" || candidate.Title != title || candidate.Status != "Proposed" || !maps.Equal(before, projectTree(t)) {
		t.Fatal(err, raw)
	}
	assertMissing(t, s.root+"/"+candidate.Path)
	s.run(submit)
	s.values[installedADRArg] = candidate.ID
	d := s.decisionIndex()
	if d.Path != candidate.Path || d.Title != title || !strings.Contains(s.run("adr list --json"), title) || !strings.Contains(s.run("adr show <adr>"), title) {
		t.Fatal("new ADR and catalog disagree", d)
	}
	before = projectTree(t)
	cliResult(t, 1, s.args(submit)...)
	cliResult(t, 1, s.args(installedADRCheck)...)
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("a duplicate slug or an incomplete check modified files")
	}
	s.cover("adr new", "adr", "create")
	return d
}

func (s *installedCommands) challengeCompact() {
	const request = `[{"op":"handoff","summary":"Tier 3. Make the cost of expiry visible to the owner."}]`
	tree := projectTree(s.t)
	file := "specs/" + s.values["<id>"] + "/requirements.md"
	s.values["<path>"], s.values["<field>"] = file, "impact-context"
	var h challengeHandoff
	raw := callEdit(s.t, 0, request, s.args(installedHandoff)...)
	if err := json.Unmarshal([]byte(raw), &h); err != nil || h.Owner != "requirements" || h.Field != "impact-context" || h.Digest != digest(readFile(s.t, s.root+"/"+file)) {
		s.t.Fatal(err, raw)
	}
	s.values["<field>"] = "risks"
	callEdit(s.t, 1, request, s.args(installedHandoff)...)
	if !maps.Equal(tree, projectTree(s.t)) {
		s.t.Fatal("the compact handoff changed the draft")
	}
}

func (s *installedCommands) installedChallenge(d portal.DecisionIndex) {
	request := s.sample("challenge", 1)
	t := s.t
	tree := projectTree(t)
	s.values["<path>"], s.values["<field>"] = d.Path, "alternatives"
	raw := callEdit(t, 0, request, s.args(installedHandoff)...)
	var h challengeHandoff
	if err := json.Unmarshal([]byte(raw), &h); err != nil || h.Path != d.Path || h.Owner != "docs" || h.Field != "alternatives" || h.Digest != d.Check.Digest || !strings.Contains(h.Summary, "background sweep") {
		t.Fatal(err, raw)
	}
	s.values["<field>"] = "status"
	callEdit(t, 64, request, s.args(installedHandoff)...)
	if !maps.Equal(tree, projectTree(t)) {
		t.Fatal("challenge must never publish")
	}
	s.cover("challenge handoff", "narrative", "handoff")
}

func (s *installedCommands) completeInstalledDecision(d portal.DecisionIndex) {
	const grants = `{"op":"set-field","target":"context"},{"op":"set-field","target":"decision"},{"op":"set-field","target":"alternatives"},{"op":"set-field","target":"consequences"}`
	const input = `[{"op":"set-field","field":"context","old":"","new":"A booking may expire between reads."},
{"op":"set-field","field":"decision","old":"","new":"Compare the booking deadline with the same trusted clock on every read."},
{"op":"set-field","field":"alternatives","old":"","new":"A background sweep alone can leave expired bookings visible."},
{"op":"set-field","field":"consequences","old":"","new":"Measure read latency and test the exact deadline."}]`
	s.exercise("docs", installedADREdit, installedADRArg, d.Path, grants, input)
	s.run(installedADRCheck)
	now := s.decisionIndex()
	if now.Row != d.Row || !now.Check.Valid() || len(now.Fields) < 4 {
		s.t.Fatal("a field edit changed catalog metadata or left a partial decision", now)
	}
	var edits []struct{ Field, New string }
	if err := json.Unmarshal([]byte(input), &edits); err != nil {
		s.t.Fatal(err)
	}
	for _, edit := range edits {
		if now.Fields[edit.Field].Text != edit.New {
			s.t.Fatal("wrong decision field", edit.Field, now.Fields[edit.Field])
		}
	}
}

func (s *installedCommands) approveInstalledDecision(d portal.DecisionIndex) {
	date := "2026-01-05"
	if d.Date == date {
		date = "2026-01-06"
	}
	grant := fmt.Sprintf(`{"op":"set-field","target":"title"},{"op":"set-field","target":"date"},{"op":"set-field","target":"status"},{"op":"catalog","target":%q,"path":%q}`, d.ID, d.Catalog)
	input := fmt.Sprintf(`[{"op":"set-field","field":"title","old":%q,"new":"Enforce the booking deadline"},
{"op":"set-field","field":"date","old":%q,"new":%q},
{"op":"set-field","field":"status","old":"Proposed","new":"Accepted","source":"Explicit decision of the example owner"},
{"op":"catalog","old":%q}]`, d.Title, d.Date, date, d.Row)
	p := s.exercise("docs", installedADREdit, installedADRArg, d.Path, grant, input)
	s.run(installedADRCheck)
	now := s.decisionIndex()
	if len(p.Proposal.Files) != 2 || p.Proposal.Files[1].Path != d.Catalog || now.Date != date || now.Title != "Enforce the booking deadline" || now.Status != "Accepted" || !now.Matches {
		s.t.Fatal("metadata was not published with the catalog", now)
	}
}

func (s *installedCommands) installedRelations(d portal.DecisionIndex, earlier string) {
	for _, name := range []string{"Extends", "Amends", "Supersedes"} {
		for _, op := range []string{"link", "unlink"} {
			grant := fmt.Sprintf(`{"op":%q,"target":%q,"links":[{"relation":%q,"id":%q}]}`, op, d.ID, name, earlier)
			input := fmt.Sprintf(`[{"op":%q,"relation":%q,"id":%q}]`, op, name, earlier)
			p := s.exercise("docs", installedADREdit, installedADRArg, d.Catalog, grant, input)
			current := s.decisionIndex()
			if len(p.Proposal.Files) != 1 || p.Proposal.Files[0].Path != d.Catalog || strings.Contains(current.Row, name+" ["+earlier+"](") != (op == "link") || op == "unlink" && current.Row != d.Row {
				s.t.Fatal("incorrect catalog relationship", op, current.Row)
			}
		}
	}
}

func (s *installedCommands) installedNavigation() {
	s.previewSample("docs", installedDocsEdit, installedSidebar, 5)
	const label = "Read this first"
	const add = `{"op":"set-link","target":"Read this first","links":[{"relation":"Links","id":"/README.md"}]}`
	const input = `[{"op":"set-link","name":"Read this first","old":"","new":"/README.md"}]`
	path := s.root + "/" + installedSidebar
	original := readFile(s.t, path)
	s.exercise("docs", installedDocsEdit, installedSidebar, installedSidebar, add, input)
	assertFile(s.t, path, original+"- ["+label+"](/README.md)\n")
	const change = `{"op":"set-link","target":"Read this first","links":[{"relation":"Unlinks","id":"/README.md"},{"relation":"Links","id":"/_404.md"}]}`
	s.exercise("docs", installedDocsEdit, installedSidebar, installedSidebar, change, `[{"op":"set-link","name":"Read this first","old":"/README.md","new":"/_404.md"}]`)
	assertFile(s.t, path, original+"- ["+label+"](/_404.md)\n")
	const remove = `{"op":"set-link","target":"Read this first","links":[{"relation":"Unlinks","id":"/_404.md"}]}`
	s.exercise("docs", installedDocsEdit, installedSidebar, installedSidebar, remove, `[{"op":"set-link","name":"Read this first","old":"/_404.md","new":""}]`)
	assertFile(s.t, path, original)
}

func (s *installedCommands) installedMockup() {
	t := s.t
	s.values["<slug>"], s.values["<view>"] = "expiry-boundary", "timeline"
	const arg = ".work/tmp/previews/<slug>/<view>.html"
	const view = ".work/tmp/previews/expiry-boundary/timeline.html"
	const check = "preview check " + arg + " --json"
	source := "specs/" + s.values["<id>"] + "/plan.md"
	before := projectTree(t)
	cliResult(t, 1, s.args(check)...)
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("checking an absent mockup wrote a file")
	}
	grant := fmt.Sprintf(`{"op":"create","target":"mockup","links":[{"relation":"Source","id":%q}]}`, source)
	input := fmt.Sprintf(`[{"op":"create","source":%q}]`, source)
	s.previewSample("preview", "preview prepare", arg, 1)
	p := s.exercise("preview", "preview prepare", arg, view, grant, input)
	if len(p.Proposal.Files) != 1 || !p.Proposal.Files[0].Create || !strings.Contains(readFile(t, s.root+"/"+view), "<code>"+source+"</code>") {
		t.Fatal("wrong mockup or source")
	}
	var observed struct {
		OK        bool
		Path, URL string
	}
	out := s.run(check)
	expect := url.URL{Scheme: "file", Path: s.root + "/" + view}
	if err := json.Unmarshal([]byte(out), &observed); err != nil || !observed.OK || observed.Path != view || observed.URL != expect.String() {
		t.Fatal("wrong disposable location", err, out)
	}
	s.cover("preview check", "mockup", "check")
}
