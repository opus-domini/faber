package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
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
}

func previewCitation(t *testing.T, kind, input, grants string) citationProposal {
	t.Helper()
	raw := inspectDraftEdit(t, kind, input, grants, 0)
	var v authorPreview
	if err := json.Unmarshal([]byte(raw), &v); err != nil || v.Review == "" || v.Proposal.Kind != kind || len(v.Proposal.Files) != 1 {
		t.Fatal(err, raw)
	}
	return citationProposal{raw: raw, review: v.Review, kind: kind, file: v.Proposal.Files[0]}
}

func (p citationProposal) args() []string {
	return []string{p.kind, "edit", workflowID, "--from", "-", "--review", p.review, "--json"}
}

// The proposal cites a source that someone removes while it waits.
func TestCitationRace(t *testing.T) {
	const cite = `[{"op":"set-section","field":"scope","old":"One clock.","new":"One clock [REF-01](research.md)."}]`
	const grant = `{"op":"set-section","target":"scope","links":[{"relation":"Cites","id":"REF-01"}]}`
	base := strings.Replace(completeDraft, "- G-01:", "One clock.\n\n- G-01:", 1)
	draftProject(t, base)
	cliResult(t, 0, "research", "new", workflowID)
	fillResearch(t)
	citation := previewCitation(t, "requirements", cite, grant)
	if citation.file.After != strings.Replace(base, "One clock.", "One clock [REF-01](research.md).", 1) {
		t.Fatal("the proposal must cite the source for the first time")
	}
	var changed string
	queueCitation(t, citation, researchDraftFile, func(t *testing.T) {
		changed = strings.ReplaceAll(readFile(t, researchDraftFile), "REF-01", "REF-02")
		putFile(t, researchDraftFile, changed)
	})
	assertFile(t, scopeFile, base)
	assertFile(t, researchDraftFile, changed)
	cliResult(t, 0, "requirements", "check", workflowID, "--json")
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
