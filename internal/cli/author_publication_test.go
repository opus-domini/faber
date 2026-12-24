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

func TestAuthorPublication(t *testing.T) {
	if ref := os.Getenv("FABER_AUTHOR_WAITING_REVIEW"); ref != "" {
		ready := os.NewFile(3, "ready")
		in := &waitingInput{Reader: os.Stdin, ready: ready}
		os.Exit(execute(t.Context(), in, os.Stdout, os.Stderr, publishArgs(ref), defaultDeps()))
	}
	t.Run("competing writers in both orders", func(t *testing.T) {
		for _, first := range []int{0, 1} {
			guideProject(t)
			proposals := []portalProposal{previewGuide(t), previewLink(t, clockInput, clockGrant)}
			winner, loser := proposals[first], proposals[1-first]
			raw := callEdit(t, 0, winner.raw, publishArgs(winner.Review)...)
			callEdit(t, 1, loser.raw, publishArgs(loser.Review)...)
			callEdit(t, 1, winner.raw, publishArgs(winner.Review)...)
			assertFile(t, testSidebar, winner.Proposal.Files[0].After)
			r := winner.outcome(t, 0, "--writer-status", "0", "--receipt", raw)
			if r.Receipt != "matches" || r.MayStillWrite || r.Files[0].Digest != winner.Proposal.Files[0].AfterDigest || !r.CheckOK {
				t.Fatal(r)
			}
			other := loser.outcome(t, 1, "--writer-status", "1", "--receipt", raw)
			if other.Receipt != "mismatch" || other.MayStillWrite || other.Files[0].MatchesReviewed {
				t.Fatal(other)
			}
		}
	})
	t.Run("absences and identity", testAuthorIdentity)
	t.Run("observable conflict", testAuthorConflictFields)
	t.Run("lost proposal in read-only workspace", func(t *testing.T) {
		guideProject(t)
		if err := os.Chmod(".work/tmp", 0500); err != nil {
			t.Fatal(err)
		}
		before := projectTree(t)
		p := previewGuide(t)
		callEdit(t, 0, p.raw, publishArgs(p.Review)...)
		r := p.outcome(t, 1)
		if r.Receipt != "missing" || r.WriterStatus != "unknown" || !r.MayStillWrite || r.Effects[0].Status != "matches" || !r.Files[0].MatchesReviewed {
			t.Fatal(r)
		}
		p.raw = ""
		lost := p.outcome(t, 1, "--writer-status", "0")
		requireEvidence(t, lost, "Receipt unverified", "structural check unknown", "Do not replay")
		if strings.Contains(lost.EvidenceLimit, "Structural check failed") {
			t.Fatal("an unavailable check is not a failed check", lost.EvidenceLimit)
		}
		if lost.Unavailable == "" || lost.Receipt != "unverified" || len(lost.Effects) != 0 || lost.MayStillWrite {
			t.Fatal(lost)
		}
		after := projectTree(t)
		delete(before, testSidebar)
		delete(after, testSidebar)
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
			original := guideProject(t)
			p := previewGuide(t)
			info, err := os.Stat(testSidebar)
			if err != nil {
				t.Fatal(err)
			}
			at := info.ModTime().Add(-2 * time.Second)
			switch tc.name {
			case "restore original timestamp", "rewrite":
				if err := os.WriteFile(testSidebar, []byte(original+"\n"), info.Mode()); err != nil {
					t.Fatal(err)
				}
				if tc.name == "restore original timestamp" {
					at = info.ModTime()
				}
				err = os.Chtimes(testSidebar, at, at)
			case "touch":
				err = os.Chtimes(testSidebar, at, at)
			case "mode":
				err = os.Chmod(testSidebar, info.Mode().Perm()^0040)
			case "remove":
				err = os.Remove(testSidebar)
			}
			if err != nil {
				t.Fatal(err)
			}
			e := refusedEdit(t, 1, publishStale, p.raw, publishArgs(p.Review)...)
			if e.Field != testSidebar || !slices.Equal(e.Changed, tc.want) || !strings.Contains(e.Message, strings.Join(tc.want, ", ")) {
				t.Fatal(e.Field, e.Changed, e.Message)
			}
		})
	}
}

func testAuthorIdentity(t *testing.T) {
	for _, event := range []string{"absent", "manifest", "mode", "same-bytes", "readonly", "hardlink", "symlink", "ancestor"} {
		t.Run(event, func(t *testing.T) {
			original := guideProject(t)
			p := previewGuide(t)
			var err error
			switch event {
			case "absent":
				putFile(t, "docs/other/README.md", "# Other\n")
			case "manifest":
				f, readErr := os.ReadFile(".faber.json")
				if readErr != nil {
					t.Fatal(readErr)
				}
				putFile(t, ".faber.json", string(f)+"\n")
			case "mode":
				err = os.Chmod(testSidebar, 0640)
			case "same-bytes":
				if err := os.Rename(testSidebar, testSidebar+".old"); err != nil {
					t.Fatal(err)
				}
				err = os.WriteFile(testSidebar, []byte(original), 0600)
			case "readonly":
				err = os.Chmod(testSidebar, 0400)
			case "hardlink":
				err = os.Link(testSidebar, testSidebar+".alias")
			case "symlink":
				if err := os.Rename(testSidebar, testSidebar+".old"); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink("_sidebar.md.old", testSidebar)
			case "ancestor":
				if err := os.Rename("docs", "pages"); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink("pages", "docs")
			}
			if err != nil {
				t.Fatal(err)
			}
			before := projectTree(t)
			callEdit(t, 1, p.raw, publishArgs(p.Review)...)
			if slices.Contains([]string{"hardlink", "symlink", "ancestor", "readonly"}, event) {
				callEdit(t, 1, guideInput, previewArgs("--save", archiveFile)...)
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
	request := strings.TrimSuffix(guideInput, "]") + "," + strings.TrimPrefix(clockInput, "[")
	original := guideProject(t)
	p := previewLink(t, request, guideGrant+","+clockGrant)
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
	writer.Stdin = strings.NewReader(p.raw)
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
	waiting := p.outcome(t, 1)
	if !waiting.MayStillWrite || !waiting.Files[0].MatchesBase || waiting.Receipt != "missing" {
		t.Fatal(waiting)
	}
	assertFile(t, testSidebar, original)
	if err := writer.Process.Signal(syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	if err := writer.Wait(); err != nil {
		t.Fatal(err, receipt.String())
	}
	assertFile(t, testSidebar, p.Proposal.Files[0].After)
	// The supervisor can report that this process exited even after losing
	// its output and exit code. Neither fact follows from matching bytes.
	stopped := p.outcome(t, 1, "--writer-status", "terminated")
	if stopped.MayStillWrite || stopped.WriterStatus != "terminated" || stopped.Receipt != "missing" || !stopped.Files[0].MatchesReviewed {
		t.Fatal(stopped)
	}
	noExit := p.outcome(t, 1, "--writer-status", "terminated", "--receipt", receipt.String())
	if noExit.MayStillWrite || noExit.Receipt != "matches" || noExit.WriterStatus != "terminated" {
		t.Fatal(noExit)
	}
	confirmed := p.outcome(t, 0, "--writer-status", "0", "--receipt", receipt.String())
	if confirmed.MayStillWrite || confirmed.Receipt != "matches" {
		t.Fatal(confirmed)
	}
	later := strings.Replace(p.Proposal.Files[0].After, "[Clock](/guide.md)", "[Clock](/README.md)", 1)
	putFile(t, testSidebar, later)
	putFile(t, "docs/other.md", "# Added later\n")
	r := p.outcome(t, 1, "--writer-status", "0")
	if r.MayStillWrite || r.Receipt != "missing" || r.Files[0].Digest != digest(later) || r.Files[0].MatchesReviewed ||
		len(r.Effects) != 2 || r.Effects[0].Status != "matches" || r.Effects[1].Status != "mismatch" ||
		!strings.Contains(r.EvidenceLimit, "decision") {
		t.Fatal(r)
	}
}

func submitGuide(t *testing.T, input, scope string, code int, flags ...string) string {
	t.Helper()
	return callEdit(t, code, input, append([]string{"docs", "edit", testSidebar, "--input", "-", "--scope", scope, "--json"}, flags...)...)
}

func testAuthorLimits(t *testing.T) {
	request, wanted := guideInput, portalScope("docs", testSidebar, guideGrant)
	t.Run("scope inside a proposal", testSubmittedScopeLimit)
	t.Run("input and scope", func(t *testing.T) {
		guideProject(t)
		input := request + strings.Repeat(" ", authorInputLimit-len(request))
		scope := wanted + strings.Repeat(" ", authorScopeLimit-len(wanted))
		raw := submitGuide(t, input, scope, 0, "--dry-run")
		var v authorPreview
		if err := json.Unmarshal([]byte(raw), &v); err != nil || v.Proposal.Input != input {
			t.Fatal(err)
		}
		submitGuide(t, input+" ", scope, 64, "--save", archiveFile)
		submitGuide(t, input, scope+" ", 64, "--save", archiveFile)
		assertMissing(t, archiveFile)
		callEdit(t, 0, raw, publishArgs(v.Review)...)
		assertFile(t, testSidebar, v.Proposal.Files[0].After)
	})
	t.Run("receipt", func(t *testing.T) {
		guideProject(t)
		p := previewGuide(t)
		short, err := marshalAuthorReply(p.receipt(1), "receipt", authorReceiptLimit)
		if err != nil {
			t.Fatal(err)
		}
		pad := strings.Repeat("x", authorReceiptLimit-len(short))
		scope := strings.Replace(wanted, "team request", "team request"+pad, 1)
		oversize := strings.Replace(scope, "team request", "team requestx", 1)
		if len(oversize) > authorScopeLimit {
			t.Fatal("scope must still fit")
		}
		blocked := submitGuide(t, request, oversize, 64, "--save", archiveFile)
		if !strings.Contains(blocked, "receipt") {
			t.Fatal(blocked)
		}
		assertMissing(t, archiveFile)
		raw := submitGuide(t, request, scope, 0, "--dry-run")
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
		original := guideProject(t) + "\nMARK\n"
		putFile(t, testSidebar, original)
		if err := os.Chmod(testSidebar, 0640); err != nil {
			t.Fatal(err)
		}
		// An unrelated byte occurs exactly once in each snapshot.
		missing := authorProposalLimit - len(previewGuide(t).raw)
		long := strings.Replace(original, "MARK", "MARK"+strings.Repeat("x", missing/2), 1)
		putFile(t, testSidebar, long)
		ok := previewLink(t, request+strings.Repeat(" ", missing%2), guideGrant)
		if len(ok.raw) != authorProposalLimit {
			t.Fatal(len(ok.raw))
		}
		submitGuide(t, ok.Proposal.Input+" ", wanted, 64, "--dry-run")
		callEdit(t, 64, ok.raw+" ", publishArgs(ok.Review)...)
		assertFile(t, testSidebar, long)
		callEdit(t, 0, ok.raw, publishArgs(ok.Review)...)
		assertFile(t, testSidebar, ok.Proposal.Files[0].After)
		info, err := os.Stat(testSidebar)
		if err != nil || info.Mode() != 0640 {
			t.Fatal(err, info)
		}
	})
}

func testSubmittedScopeLimit(t *testing.T) {
	guideProject(t)
	const extra = `,"permitted":[{"op":"set-link","target":"@"}]`
	scope := strings.Replace(portalScope("docs", testSidebar, guideGrant), `,"exclude"`, extra+`,"exclude"`, 1)
	// The wire form escapes each ampersand. Count bytes in the input scope.
	scope = strings.Replace(scope, "@", strings.Repeat("&", authorScopeLimit-len(scope)+1), 1)
	raw := submitGuide(t, guideInput, scope, 0, "--dry-run")
	var v authorPreview
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	original := v.Review
	v.Proposal.Scope.Permitted[0].Target += "x"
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
		{"docs", "reconcile", testSidebar, "--from", "-", "--review", review, "--json"},
	} {
		if detail := refusedEdit(t, 64, "invalid_input", string(tooLarge), args...); detail.Field != "scope" {
			t.Fatal(detail)
		}
	}
	// The intact, exactly-at-limit proposal still publishes.
	callEdit(t, 0, raw, publishArgs(original)...)
	assertFile(t, testSidebar, v.Proposal.Files[0].After)
}

// Exercise a recovery diagnostic whose size is independent of the operation.
// Retain the real sidebar parser, observer and writer throughout.
func testAuthorRecoveryBudget(t *testing.T, asJSON bool) {
	original := guideProject(t)
	input, scope := guideInput, portalScope("docs", testSidebar, guideGrant)
	p := previewGuide(t)
	d := sidebarDomain()
	inspect := d.Observe
	padding := ""
	d.Observe = func(s map[string]string, p authorProposal) (authorObservation, error) {
		current, err := inspect(s, p)
		if s[testSidebar] == original {
			current.Check = map[string]any{"navigation": current.Check, "diagnostic": padding}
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
	observe := []string{"reconcile", testSidebar, "--from", "-", "--review", p.Review, "--receipt", "{", "--writer-status", "unknown"}
	n := len(run(1, p.raw, observe...))
	padding = strings.Repeat("x", authorRecoveryLimit-n+1)
	before := projectTree(t)
	run(64, input, "edit", testSidebar, "--input", "-", "--scope", scope, "--save", archiveFile)
	run(64, p.raw, "edit", testSidebar, "--from", "-", "--review", p.Review)
	if !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal("oversized recovery changed the project")
	}
	padding = padding[1:]
	if n := len(run(1, p.raw, observe...)); n != authorRecoveryLimit {
		t.Fatal("recovery size", n)
	}
	raw := run(0, input, "edit", testSidebar, "--input", "-", "--scope", scope, "--dry-run")
	if !strings.HasSuffix(raw, p.raw) {
		t.Fatal("recovery evidence changed the operation")
	}
	run(0, p.raw, publishArgs(p.Review)[1:]...)
	assertFile(t, testSidebar, p.Proposal.Files[0].After)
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
	if err := base.validateFiles(root, p); err != nil {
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
