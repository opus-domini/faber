package spec_test

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

func TestPreviewFacts(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	req, plan := p.read(spec.Requirements), p.read(spec.Plan)
	p.record(append(entry("The deadline holds", "done", "", "M01.TASK01"), spec.EntryEdit{Op: "pass", IDs: []string{"M01.VAL01"}, Text: "Mentions M01.CLOSE01 and `<b>`."})...)
	p.record(entry("The deadline drifts", "reopen", "Try again.", "M01.VAL01")...)
	p.record(entry("The deadline holds again", "pass", "Last run.", "M01.VAL01")...)
	execution := p.read(spec.Execution)
	r := p.inspect()
	d := r.Records[spec.Plan]
	p.write(spec.Plan, strings.Replace(plan, "M01.VAL01 (", "M01.TASK01 (", 1))
	if d.Source() != plan || d.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(plan))) {
		t.Fatal("inspection did not retain original source")
	}
	history := r.Records[spec.Execution]
	events := history.Evidence
	if !d.Valid() || !history.Valid() || len(events) != 3 || !slices.Equal(events[0].Outcomes[0].IDs, []string{"M01.TASK01"}) || events[1].Outcomes[0].Word != "Reopened" || events[2].Outcomes[0].Text != "Last run." || events[0].Outcomes[1].Text != "Mentions M01.CLOSE01 and `<b>`." {
		t.Fatalf("%+v %v", events, issues(history))
	}
	line := func(s string, n int) string { return strings.Split(s, "\n")[n-1] }
	if !strings.Contains(line(execution, events[1].Line), "EV-002") || !strings.HasPrefix(line(plan, d.Milestones[0].Line), "### M01:") || !strings.Contains(line(req, r.Records[spec.Requirements].Declarations[0].Line), "AC-01 (") {
		t.Fatal("wrong source lines")
	}
	if bad := p.document(spec.Execution); bad.State != markdown.Invalid || len(bad.Evidence) != 0 {
		t.Fatal("linked history to an invalid plan")
	}
}

func TestRecordTitle(t *testing.T) {
	for _, tc := range []struct{ kind, body, want string }{
		{spec.Requirements, "<!-- faber:requirements v7 en -->\n# Requirements — latest stable versions\n", "latest stable versions"},
		{spec.Requirements, "# Requisitos — CI da main sob carga\n", "CI da main sob carga"},
		{spec.Research, "# Pesquisa — fila de builds\n", "fila de builds"},
		{spec.Plan, "# Implementation plan — Teach a portable workflow\n", "Teach a portable workflow"},
		{spec.Plan, "# Plano de implementação — fila\n", "fila"},
		{spec.Execution, "# Execution — expire stale reservations\n", "expire stale reservations"},
		{spec.Execution, "# Execução — fila\n", "fila"},
		{spec.Review, "# Independent review — one word per record\n", "one word per record"},
		{spec.Review, "# Revisão técnica — fila\n", "fila"},
		// A heading the team wrote is the title as it stands.
		{spec.Requirements, "# CI da main sob carga\n\n## Contexto\n", "CI da main sob carga"},
		{spec.Requirements, "# Notes — not a form name\n", "Notes — not a form name"},
		{spec.Requirements, "# Requirements: no separator\n", "Requirements: no separator"},
		// The marks of a heading are no part of its text, and its letters stay as written.
		{spec.Requirements, "# Requirements — macOS runners ##\n", "macOS runners"},
		{spec.Requirements, "# Requisitos — eBPF nos nós #\n", "eBPF nos nós"},
		{spec.Requirements, "   # npm cache for CI\n", "npm cache for CI"},
		{spec.Requirements, "# Notes on F# ##\n", "Notes on F#"},
		{spec.Requirements, "# Notes on C#\n", "Notes on C#"},
		{spec.Requirements, "#\tTabbed title\n", "Tabbed title"},
		{spec.Requirements, "# Closed after a tab\t##\n", "Closed after a tab"},
		{spec.Requirements, "# #\n\nText.\n", ""},
		{spec.Requirements, "Fila de pedidos\n===\n", "Fila de pedidos"},
		{spec.Requirements, "#1 priority\n===\n", "#1 priority"},
		// Only a first-level heading of the record itself counts.
		{spec.Requirements, "~~~\n# In an example\n~~~\n\n## Second level\n\n# Real title\n", "Real title"},
		{spec.Requirements, "Text without a heading.\n\n## Second level only\n", ""},
	} {
		p := newProject(t)
		if err := p.root.MkdirAll("specs/"+id, 0o700); err != nil {
			t.Fatal(err)
		}
		p.write(tc.kind, tc.body)
		if got := p.document(tc.kind).Title(); got != tc.want {
			t.Errorf("%q: title %q, want %q", tc.body, got, tc.want)
		}
	}
}
