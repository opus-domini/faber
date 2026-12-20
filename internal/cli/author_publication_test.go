package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
)

func readAuthorOutcome(t *testing.T, p draftPreview, code int, extra ...string) authorReconciliation {
	t.Helper()
	before := projectTree(t)
	args := []string{"requirements", "reconcile", workflowID, "--from", "-", "--review", p.Review, "--json"}
	output := callEdit(t, code, p.Raw, append(args, extra...)...)
	var r authorReconciliation
	if err := json.Unmarshal([]byte(output), &r); err != nil || r.OK != (code == 0) || r.Review != p.Review || !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal(err, output)
	}
	return r
}

func TestAuthorPublication(t *testing.T) {
	if ref := os.Getenv("FABER_AUTHOR_WAITING_REVIEW"); ref != "" {
		ready := os.NewFile(3, "ready")
		in := &waitingInput{Reader: os.Stdin, ready: ready}
		os.Exit(execute(t.Context(), in, os.Stdout, os.Stderr, publishArgs(ref), defaultDeps()))
	}
	t.Run("competing writers in both orders", func(t *testing.T) {
		for _, first := range []int{0, 1} {
			draftProject(t, completeDraft)
			proposals := []draftPreview{
				previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant),
				previewDraft(t, completeDraft, "["+keyCell+"]", cellGrant),
			}
			winner, loser := proposals[first], proposals[1-first]
			raw := callEdit(t, 0, winner.Raw, publishArgs(winner.Review)...)
			callEdit(t, 1, loser.Raw, publishArgs(loser.Review)...)
			callEdit(t, 1, winner.Raw, publishArgs(winner.Review)...)
			assertFile(t, scopeFile, winner.Proposal.Files[0].After)
			r := readAuthorOutcome(t, winner, 0, "--writer-status", "0", "--receipt", raw)
			if r.Receipt != "matches" || r.MayStillWrite || r.Files[0].Digest != winner.After || !r.CheckOK {
				t.Fatal(r)
			}
			other := readAuthorOutcome(t, loser, 1, "--writer-status", "1", "--receipt", raw)
			if other.Receipt != "mismatch" || other.MayStillWrite || other.Files[0].MatchesReviewed {
				t.Fatal(other)
			}
		}
	})
	t.Run("absences and identity", testAuthorIdentity)
	t.Run("observable conflict", testAuthorConflictFields)
	t.Run("lost proposal in read-only workspace", func(t *testing.T) {
		draftProject(t, completeDraft)
		if err := os.Chmod(".work/tmp", 0500); err != nil {
			t.Fatal(err)
		}
		before := projectTree(t)
		p := previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant)
		callEdit(t, 0, p.Raw, publishArgs(p.Review)...)
		r := readAuthorOutcome(t, p, 1)
		if r.Receipt != "missing" || r.WriterStatus != "unknown" || !r.MayStillWrite || r.Effects[0].Status != "matches" || !r.Files[0].MatchesReviewed {
			t.Fatal(r)
		}
		p.Raw = ""
		lost := readAuthorOutcome(t, p, 1, "--writer-status", "0")
		requireEvidence(t, lost, "Receipt unverified", "structural check unknown", "Do not replay")
		if strings.Contains(lost.EvidenceLimit, "Structural check failed") {
			t.Fatal("an unavailable check is not a failed check", lost.EvidenceLimit)
		}
		if lost.Unavailable == "" || lost.Receipt != "unverified" || len(lost.Effects) != 0 || lost.MayStillWrite {
			t.Fatal(lost)
		}
		after := projectTree(t)
		delete(before, scopeFile)
		delete(after, scopeFile)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("archive-free review wrote another path")
		}
	})
	t.Run("suspended waiter then one surviving link", testAuthorWaiter)
	t.Run("exact limits", testAuthorLimits)
	t.Run("exact JSON recovery limit", func(t *testing.T) { testAuthorRecoveryBudget(t, true) })
	t.Run("exact text recovery limit", func(t *testing.T) { testAuthorRecoveryBudget(t, false) })
	t.Run("partial publication", testAuthorPartial)
}

func testAuthorConflictFields(t *testing.T) {
	for _, tc := range []struct {
		name string
		want []string
	}{
		{"restore original timestamp", []string{"digest"}},
		{"touch", []string{"identity"}},
		{"rewrite", []string{"digest", "identity"}},
		{"mode", []string{"permissions"}},
		{"remove", []string{"presence"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draftProject(t, completeDraft)
			p := previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant)
			info, err := os.Stat(scopeFile)
			if err != nil {
				t.Fatal(err)
			}
			at := info.ModTime().Add(-2 * time.Second)
			switch tc.name {
			case "restore original timestamp", "rewrite":
				if err := os.WriteFile(scopeFile, []byte(completeDraft+"\n"), info.Mode()); err != nil {
					t.Fatal(err)
				}
				if tc.name == "restore original timestamp" {
					at = info.ModTime()
				}
				err = os.Chtimes(scopeFile, at, at)
			case "touch":
				err = os.Chtimes(scopeFile, at, at)
			case "mode":
				err = os.Chmod(scopeFile, info.Mode().Perm()^0040)
			case "remove":
				err = os.Remove(scopeFile)
			}
			if err != nil {
				t.Fatal(err)
			}
			e := refusedEdit(t, 1, publishStale, p.Raw, publishArgs(p.Review)...)
			if e.Field != scopeFile || !slices.Equal(e.Changed, tc.want) || !strings.Contains(e.Message, strings.Join(tc.want, ", ")) {
				t.Fatal(e.Field, e.Changed, e.Message)
			}
		})
	}
}

func testAuthorIdentity(t *testing.T) {
	for _, event := range []string{"absent", "manifest", "mode", "same-bytes", "readonly", "hardlink", "symlink", "ancestor"} {
		t.Run(event, func(t *testing.T) {
			draftProject(t, completeDraft)
			p := previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant)
			var err error
			switch event {
			case "absent":
				putFile(t, workflowDir+"research.md", "")
			case "manifest":
				f, readErr := os.ReadFile(".faber.json")
				if readErr != nil {
					t.Fatal(readErr)
				}
				putFile(t, ".faber.json", string(f)+"\n")
			case "mode":
				err = os.Chmod(scopeFile, 0640)
			case "same-bytes":
				if err := os.Rename(scopeFile, scopeFile+".old"); err != nil {
					t.Fatal(err)
				}
				err = os.WriteFile(scopeFile, []byte(completeDraft), 0600)
			case "readonly":
				err = os.Chmod(scopeFile, 0400)
			case "hardlink":
				err = os.Link(scopeFile, scopeFile+".alias")
			case "symlink":
				if err := os.Rename(scopeFile, scopeFile+".old"); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink("requirements.md.old", scopeFile)
			case "ancestor":
				if err := os.Rename("specs", "records"); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink("records", "specs")
			}
			if err != nil {
				t.Fatal(err)
			}
			before := projectTree(t)
			output := callEdit(t, 1, p.Raw, publishArgs(p.Review)...)
			if event == "absent" && !strings.Contains(output, "research.md") {
				t.Fatal(output)
			}
			if slices.Contains([]string{"hardlink", "symlink", "ancestor", "readonly"}, event) {
				callEdit(t, 1, "["+addGoal+"]", previewArgs(goalGrant, "--save", archiveFile)...)
			}
			if !reflect.DeepEqual(before, projectTree(t)) {
				t.Fatal(event, "changed the project")
			}
		})
	}
}

// Tell the parent when the subprocess has consumed the complete proposal
// and can contend for the project lock. Only the parent may release it.
type waitingInput struct {
	io.Reader
	ready *os.File
}

func (w *waitingInput) Read(p []byte) (int, error) {
	n, err := w.Reader.Read(p)
	if err == io.EOF {
		if _, e := w.ready.Write([]byte{1}); e != nil {
			return n, e
		}
	}
	return n, err
}

func testAuthorWaiter(t *testing.T) {
	const request = `[{"op":"add","kind":"G","as":"limit","text":"Keep one cutoff."},{"op":"add","kind":"FR","text":"Use it everywhere.","goals":["G-01","@limit"]}]`
	const grant = goalGrant + `,{"op":"add","target":"FR","links":[{"relation":"Supports","id":"G-01"},{"relation":"Supports","id":"@limit"}]}`
	draftProject(t, completeDraft)
	p := previewDraft(t, completeDraft, request, grant)
	dir, err := os.OpenRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	lock, err := safefs.Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ready, signal, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer ready.Close()
	writer := exec.CommandContext(t.Context(), exe, "-test.run=^TestAuthorPublication$")
	writer.Env = append(os.Environ(), "FABER_AUTHOR_WAITING_REVIEW="+p.Review)
	writer.Stdin = strings.NewReader(p.Raw)
	writer.ExtraFiles = []*os.File{signal}
	var receipt bytes.Buffer
	writer.Stdout = &receipt
	if err := writer.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if writer.ProcessState == nil {
			writer.Process.Kill()
			writer.Wait()
		}
	}()
	signal.Close()
	if _, err := io.ReadFull(ready, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	var status syscall.WaitStatus
	if _, err := syscall.Wait4(writer.Process.Pid, &status, syscall.WUNTRACED, nil); err != nil || !status.Stopped() {
		t.Fatal(err, status)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	// Even with a free lock, this process might still publish.
	waiting := readAuthorOutcome(t, p, 1)
	if !waiting.MayStillWrite || !waiting.Files[0].MatchesBase || waiting.Receipt != "missing" {
		t.Fatal(waiting)
	}
	assertFile(t, scopeFile, completeDraft)
	if err := writer.Process.Signal(syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	if err := writer.Wait(); err != nil {
		t.Fatal(err, receipt.String())
	}
	assertFile(t, scopeFile, p.Proposal.Files[0].After)
	// The supervisor can report that this process exited even after losing
	// its output and exit code. Neither fact follows from matching bytes.
	stopped := readAuthorOutcome(t, p, 1, "--writer-status", "terminated")
	if stopped.MayStillWrite || stopped.WriterStatus != "terminated" || stopped.Receipt != "missing" || !stopped.Files[0].MatchesReviewed {
		t.Fatal(stopped)
	}
	noExit := readAuthorOutcome(t, p, 1, "--writer-status", "terminated", "--receipt", receipt.String())
	if noExit.MayStillWrite || noExit.Receipt != "matches" || noExit.WriterStatus != "terminated" {
		t.Fatal(noExit)
	}
	confirmed := readAuthorOutcome(t, p, 0, "--writer-status", "0", "--receipt", receipt.String())
	if confirmed.MayStillWrite || confirmed.Receipt != "matches" {
		t.Fatal(confirmed)
	}
	later := strings.Replace(p.Proposal.Files[0].After, "FR-04 (G-01, G-02)", "FR-04 (G-02)", 1)
	putFile(t, scopeFile, later)
	putFile(t, workflowDir+"plan.md", "a later plan")
	r := readAuthorOutcome(t, p, 1, "--writer-status", "0")
	if r.MayStillWrite || r.Receipt != "missing" || r.Files[0].Digest != digest(later) || r.Files[0].MatchesReviewed ||
		len(r.Effects) != 2 || r.Effects[0].Status != "matches" || len(r.Effects[1].Links) != 2 ||
		r.Effects[1].Links[0].Status != "missing" || r.Effects[1].Links[1].Status != "matches" ||
		!slices.Contains(r.Changed, workflowDir+"plan.md") || !strings.Contains(r.EvidenceLimit, "decision") {
		t.Fatal(r)
	}
}

func testAuthorLimits(t *testing.T) {
	request := "[" + addGoal + "]"
	t.Run("scope inside a proposal", testSubmittedScopeLimit)
	t.Run("input and scope", func(t *testing.T) {
		draftProject(t, completeDraft)
		input := request + strings.Repeat(" ", authorInputLimit-len(request))
		scope := goalScope + strings.Repeat(" ", authorScopeLimit-len(goalScope))
		raw := authorSubmit(t, input, scope, 0, "--dry-run")
		var v authorPreview
		if err := json.Unmarshal([]byte(raw), &v); err != nil || v.Proposal.Input != input {
			t.Fatal(err)
		}
		authorSubmit(t, input+" ", scope, 64, "--save", archiveFile)
		authorSubmit(t, input, scope+" ", 64, "--save", archiveFile)
		assertMissing(t, archiveFile)
		callEdit(t, 0, raw, publishArgs(v.Review)...)
		assertFile(t, scopeFile, v.Proposal.Files[0].After)
	})
	t.Run("receipt", func(t *testing.T) {
		draftProject(t, completeDraft)
		p := previewDraft(t, completeDraft, request, goalGrant)
		short, err := marshalAuthorReply(p.receipt(1), "receipt", authorReceiptLimit)
		if err != nil {
			t.Fatal(err)
		}
		pad := strings.Repeat("x", authorReceiptLimit-len(short))
		scope := strings.Replace(goalScope, "ticket 7", "ticket 7"+pad, 1)
		oversize := strings.Replace(scope, "ticket 7", "ticket 7x", 1)
		if len(oversize) > authorScopeLimit {
			t.Fatal("scope must still fit")
		}
		blocked := authorSubmit(t, request, oversize, 64, "--save", archiveFile)
		if !strings.Contains(blocked, "receipt") {
			t.Fatal(blocked)
		}
		assertMissing(t, archiveFile)
		raw := authorSubmit(t, request, scope, 0, "--dry-run")
		var v authorPreview
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			t.Fatal(err)
		}
		receipt := callEdit(t, 0, raw, publishArgs(v.Review)...)
		if len(receipt) != authorReceiptLimit {
			t.Fatal("receipt length", len(receipt))
		}
	})
	t.Run("proposal", func(t *testing.T) {
		draftProject(t, completeDraft)
		if err := os.Chmod(scopeFile, 0640); err != nil {
			t.Fatal(err)
		}
		p := previewDraft(t, completeDraft, request, goalGrant)
		// An unrelated byte occurs exactly once in each snapshot.
		missing := authorProposalLimit - len(p.Raw)
		long := strings.Replace(completeDraft, "Compare the clock.", "Compare the clock."+strings.Repeat("x", missing/2), 1)
		putFile(t, scopeFile, long)
		input := request + strings.Repeat(" ", missing%2)
		ok := previewDraft(t, long, input, goalGrant)
		if len(ok.Raw) != authorProposalLimit {
			t.Fatal(len(ok.Raw))
		}
		authorSubmit(t, input+" ", goalScope, 64, "--dry-run")
		callEdit(t, 64, ok.Raw+" ", publishArgs(ok.Review)...)
		assertFile(t, scopeFile, long)
		callEdit(t, 0, ok.Raw, publishArgs(ok.Review)...)
		assertFile(t, scopeFile, ok.Proposal.Files[0].After)
		info, err := os.Stat(scopeFile)
		if err != nil || info.Mode() != 0640 {
			t.Fatal(err, info)
		}
	})
}

func testSubmittedScopeLimit(t *testing.T) {
	draftProject(t, completeDraft)
	const extra = `,"permitted":[{"op":"replace-text","target":"FR-01","exact":"@"}]`
	scope := strings.Replace(goalScope, `,"exclude"`, extra+`,"exclude"`, 1)
	// The wire form escapes each ampersand. Count bytes in the input scope.
	scope = strings.Replace(scope, "@", strings.Repeat("&", authorScopeLimit-len(scope)+1), 1)
	raw := authorSubmit(t, "["+addGoal+"]", scope, 0, "--dry-run")
	var v authorPreview
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	original := v.Review
	*v.Proposal.Scope.Permitted[0].Exact += "x"
	review, err := v.reference()
	if err != nil {
		t.Fatal(err)
	}
	v.Review = review
	tooLarge, err := authorJSON(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		publishArgs(review),
		{"requirements", "reconcile", workflowID, "--from", "-", "--review", review, "--json"},
	} {
		if detail := refusedEdit(t, 64, "invalid_input", string(tooLarge), args...); detail.Field != "scope" {
			t.Fatal(detail)
		}
	}
	// The intact, exactly-at-limit proposal still publishes.
	callEdit(t, 0, raw, publishArgs(original)...)
	assertFile(t, scopeFile, v.Proposal.Files[0].After)
}

// Exercise a recovery diagnostic whose size is independent of the operation.
// Retain the real requirements parser, observer and writer throughout.
func testAuthorRecoveryBudget(t *testing.T, asJSON bool) {
	draftProject(t, completeDraft)
	input := "[" + addGoal + "]"
	p := previewDraft(t, completeDraft, input, goalGrant)
	d := requirementsDomain()
	inspect := d.Observe
	padding := ""
	d.Observe = func(s map[string]string, p authorProposal) (authorObservation, error) {
		current, err := inspect(s, p)
		if s[scopeFile] == completeDraft {
			current.Check = map[string]any{"record": current.Check, "diagnostic": padding}
		}
		return current, err
	}
	run := func(code int, body string, args ...string) string {
		t.Helper()
		cmd := newAuthorEditCmd(d)
		if args[0] == "reconcile" {
			cmd = newAuthorReconcileCmd(d)
		}
		cmd.PersistentFlags().String("dir", ".", "")
		cmd.PersistentFlags().Bool("json", asJSON, "")
		var out bytes.Buffer
		cmd.SetIn(strings.NewReader(body))
		cmd.SetOut(&out)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(args[1:])
		cmd.SilenceUsage = true
		err := cmd.ExecuteContext(t.Context())
		if ExitCode(err) != code {
			t.Fatalf("expected exit %d, got %v", code, err)
		}
		if code == 64 && !strings.Contains(err.Error(), "recovery") {
			t.Fatal(err)
		}
		return out.String()
	}
	observe := []string{"reconcile", workflowID, "--from", "-", "--review", p.Review, "--receipt", "{", "--writer-status", "unknown"}
	n := len(run(1, p.Raw, observe...))
	padding = strings.Repeat("x", authorRecoveryLimit-n+1)
	before := projectTree(t)
	run(64, input, "edit", workflowID, "--input", "-", "--scope", goalScope, "--save", archiveFile)
	run(64, p.Raw, "edit", workflowID, "--from", "-", "--review", p.Review)
	if !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal("oversized recovery changed the project")
	}
	padding = padding[1:]
	if n := len(run(1, p.Raw, observe...)); n != authorRecoveryLimit {
		t.Fatal("recovery size", n)
	}
	raw := run(0, input, "edit", workflowID, "--input", "-", "--scope", goalScope, "--dry-run")
	if !strings.HasSuffix(raw, p.Raw) {
		t.Fatal("recovery evidence changed the operation")
	}
	run(0, p.Raw, publishArgs(p.Review)[1:]...)
	assertFile(t, scopeFile, p.Proposal.Files[0].After)
}

// Change the catalog only after the first file is visible. The post-stage
// check must preserve both that intervention and the already published ADR.
func testAuthorPartial(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	const decision = "docs/internals/adr/0018-first.md"
	const catalog = "docs/internals/adr/README.md"
	const sidebar = "docs/_sidebar.md"
	putFile(t, catalog, "team prose\n")
	putFile(t, sidebar, "[other](other.md)\n")
	root, err := os.OpenRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	d := authorDomain{Kind: "adr", Role: "docs"}
	d.Paths = func(root *os.Root, _ string, _ []byte) ([]string, error) {
		if _, err := root.Stat(decision); err == nil {
			putFile(t, catalog, "team prose\npeer link\n")
		}
		return []string{decision, catalog, sidebar}, nil
	}
	paths, err := d.paths(root, "0018", nil)
	if err != nil {
		t.Fatal(err)
	}
	base, err := captureAuthorSnapshot(root, paths)
	if err != nil {
		t.Fatal(err)
	}
	p := authorProposal{Version: 1, Kind: "adr", ID: "0018", Scope: authorScope{Origin: "catalog request", Destination: decision},
		Files: []authorFile{
			{Path: decision, Create: true, After: "# 0018 First\n", AfterDigest: digest("# 0018 First\n")},
			{Path: catalog, Before: base.source[catalog], After: "team prose\nfirst link\n"},
			{Path: sidebar, Before: base.source[sidebar], After: "[other](other.md)\n[first](0018.md)\n"},
		},
	}
	if err := base.validateFiles(root, d, p); err != nil {
		t.Fatal(err)
	}
	v := authorPreview{Proposal: p}
	v.Review, err = v.reference()
	if err != nil {
		t.Fatal(err)
	}
	guard := authorGuard{root: root, domain: d, id: "0018", snapshot: base}
	raw, failed, err := guard.publish(v, false)
	if !failed || err != nil || v.compareReceipt(string(raw)) != "partial" {
		t.Fatal(failed, err, string(raw))
	}
	var receipt authorReceipt
	if err := json.Unmarshal(raw, &receipt); err != nil || receipt.OK || len(receipt.Files) != 3 || receipt.Files[0].Status != "saved" || receipt.Files[1].Status != "stale" || receipt.Files[2].Status != "pending" {
		t.Fatal(err, string(raw))
	}
	if receipt.Files[1].Reason != publishStale || v.compareReceipt(strings.Replace(string(raw), publishStale, "injected", 1)) != authorMismatch {
		t.Fatal("a partial receipt must account for the first unsaved destination", string(raw))
	}
	assertFile(t, decision, "# 0018 First\n")
	assertFile(t, catalog, "team prose\npeer link\n")
	assertFile(t, sidebar, "[other](other.md)\n")
}
