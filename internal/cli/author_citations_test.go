package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/opus-domini/faber/internal/safefs"
)

type citationProposal struct {
	raw    string
	review string
	kind   string
	file   authorFile
	deps   []authorDependency
}

func previewCitation(t *testing.T, kind, input, grants string) citationProposal {
	t.Helper()
	raw := inspectDraftEdit(t, kind, input, grants, 0)
	var v authorPreview
	if err := json.Unmarshal([]byte(raw), &v); err != nil || v.Review == "" || v.Proposal.Kind != kind || len(v.Proposal.Files) != 1 {
		t.Fatal(err, raw)
	}
	return citationProposal{raw: raw, review: v.Review, kind: kind, file: v.Proposal.Files[0], deps: v.Proposal.Dependencies}
}

func (p citationProposal) args() []string {
	return []string{p.kind, "edit", workflowID, "--from", "-", "--review", p.review, "--json"}
}

func authorCitationRace(t *testing.T) {
	t.Run("first citation wins", func(t *testing.T) { competingCitation(t, true) })
	t.Run("source retirement wins", func(t *testing.T) { competingCitation(t, false) })
	t.Run("absent dependency created", newCitationDependency)
}

func competingCitation(t *testing.T, citeFirst bool) {
	const cite = `[{"op":"set-section","field":"scope","old":"One clock.","new":"One clock [REF-01](research.md)."}]`
	const grant = `{"op":"set-section","target":"scope","links":[{"relation":"Cites","id":"REF-01"}]}`
	base := strings.Replace(completeDraft, "- G-01:", "One clock.\n\n- G-01:", 1)
	draftProject(t, base)
	cliResult(t, 0, "research", "new", workflowID)
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
	research := readFile(t, researchDraftFile)
	citation := previewCitation(t, "requirements", cite, grant)
	retirement := previewCitation(t, "research", removeSource, removeSourceGrant)
	if citation.file.After != strings.Replace(base, "One clock.", "One clock [REF-01](research.md).", 1) ||
		!strings.Contains(retirement.file.After, "- Retired: REF-01") || strings.Contains(retirement.file.After, "- REF-01:") {
		t.Fatal("the proposals must create the first citation and retire its only source")
	}
	winner, waiting := citation, retirement
	if !citeFirst {
		winner, waiting = retirement, citation
	}
	queueCitation(t, waiting, winner.file.Path, func(t *testing.T) {
		receipt := callEdit(t, 0, winner.raw, winner.args()...)
		var saved authorReceipt
		if err := json.Unmarshal([]byte(receipt), &saved); err != nil || !saved.OK || saved.Review != winner.review {
			t.Fatal(err, receipt)
		}
	})
	assertFile(t, winner.file.Path, winner.file.After)
	assertFile(t, waiting.file.Path, waiting.file.Before)
	if citeFirst {
		assertFile(t, researchDraftFile, research)
		if incoming := readDraftFocus(t, "research", "--item", "REF-01").Item.Incoming; len(incoming) != 1 || incoming[0].ID != scopeFile {
			t.Fatal(incoming)
		}
	} else {
		assertFile(t, scopeFile, base)
		if !readDraftFocus(t, "research", "--item", "REF-01").Item.Retired {
			t.Fatal("retired source is still active")
		}
	}
	cliResult(t, 0, "requirements", "check", workflowID, "--json")
}

func newCitationDependency(t *testing.T) {
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	if err := os.Remove(scopeFile); err != nil {
		t.Fatal(err)
	}
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
	retirement := previewCitation(t, "research", removeSource, removeSourceGrant)
	if !slices.ContainsFunc(retirement.deps, func(d authorDependency) bool { return d.Path == scopeFile && d.Absent }) {
		t.Fatal("removal did not bind the missing dependent record", retirement.deps)
	}
	var created string
	queueCitation(t, retirement, scopeFile, func(t *testing.T) {
		cliResult(t, 0, "requirements", "new", workflowID, "--json")
		created = readFile(t, scopeFile)
	})
	assertFile(t, scopeFile, created)
	assertFile(t, researchDraftFile, retirement.file.Before)
}

// Hold the real directory lock until the queued invocation has consumed
// its whole proposal and is sleeping in Lock. The virtual clock cannot
// advance to its next retry while the foreground writer is running.
func queueCitation(t *testing.T, waiting citationProposal, changed string, publish func(*testing.T)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		root, err := os.OpenRoot(".")
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		lock, err := safefs.Lock(root)
		if err != nil {
			t.Fatal(err)
		}
		var out, diag bytes.Buffer
		in := strings.NewReader(waiting.raw)
		done := make(chan int, 1)
		go func() {
			done <- execute(t.Context(), in, &out, &diag, waiting.args(), defaultDeps())
		}()
		synctest.Wait()
		if err := lock.Close(); err != nil {
			t.Fatal(err)
		}
		if in.Len() != 0 || len(done) != 0 {
			t.Fatalf("expected a waiting %s writer, got %s %s", waiting.kind, out.String(), diag.String())
		}
		publish(t)
		before := projectTree(t)
		code := <-done
		if code != 1 || diag.Len() != 0 || !json.Valid(out.Bytes()) || !strings.Contains(out.String(), "stale_dependency") ||
			!strings.Contains(out.String(), changed) || !maps.Equal(before, projectTree(t)) {
			t.Fatalf("expected stale dependency %s without further writes, got %d %s %s", changed, code, out.String(), diag.String())
		}
	})
}
