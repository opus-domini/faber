package cli

import (
	"encoding/json"
	"maps"
	"os"
	"path"
	"strings"
	"testing"
)

func savedArgs(file, review string) []string {
	return []string{"docs", "edit", testSidebar, "--from", file, "--review", review, "--json"}
}

func saveGuide(t *testing.T) authorPreview {
	t.Helper()
	body := callEdit(t, 0, guideInput, previewArgs("--save", archiveFile)...)
	var v authorPreview
	if err := json.Unmarshal([]byte(body), &v); err != nil || v.Archive != archiveFile || v.Review == "" {
		t.Fatal(err, body)
	}
	assertFile(t, archiveFile, body)
	for name, mode := range map[string]os.FileMode{archiveFile: 0o600, path.Dir(archiveFile): 0o700} {
		info, err := os.Lstat(name)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatal(name, info, err)
		}
	}
	return v
}

func TestAuthorArchive(t *testing.T) {
	t.Run("private and unchanged", testPrivateArchive)
	t.Run("no mixed evidence", testMixedArchive)
}

func testPrivateArchive(t *testing.T) {
	original := guideProject(t)
	for _, name := range []string{"proposal.json", ".work/tmp/proposal.json", "../proposal.json", ".work/notes/slot/proposal.json", ".work/tmp/previews/proposal.json", ".work/tmp/slot/../proposal.json"} {
		callEdit(t, 64, guideInput, previewArgs("--save", name)...)
	}
	saved := saveGuide(t)
	callEdit(t, 1, guideInput, previewArgs("--save", archiveFile)...)
	data := []byte(readFile(t, archiveFile))
	apply := savedArgs(archiveFile, saved.Review)
	for _, mutation := range []func(*authorPreview){
		func(v *authorPreview) { v.Proposal.Input = " " + v.Proposal.Input },
		func(v *authorPreview) { v.Proposal.Project += "-other" },
		func(v *authorPreview) { v.Proposal.ID += "-other" },
		func(v *authorPreview) { v.Proposal.Files[0].After += "\n" },
		func(v *authorPreview) { v.Proposal.Scope.Origin = "different" },
		func(v *authorPreview) { v.Proposal.Check = nil },
	} {
		var altered authorPreview
		if err := json.Unmarshal(data, &altered); err != nil {
			t.Fatal(err)
		}
		mutation(&altered)
		raw, err := json.Marshal(altered)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(archiveFile, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		callEdit(t, 64, "", apply...)
	}
	if err := os.WriteFile(archiveFile, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, modes := range map[string][2]os.FileMode{archiveFile: {0o644, 0o600}, path.Dir(archiveFile): {0o755, 0o700}} {
		if err := os.Chmod(name, modes[0]); err != nil {
			t.Fatal(err)
		}
		callEdit(t, 1, "", apply...)
		if err := os.Chmod(name, modes[1]); err != nil {
			t.Fatal(err)
		}
	}
	assertFile(t, testSidebar, original)
	callEdit(t, 0, "", apply...)
	assertFile(t, testSidebar, saved.Proposal.Files[0].After)
}

func testMixedArchive(t *testing.T) {
	original := guideProject(t)
	e := saveGuide(t)
	raw := readFile(t, archiveFile)
	// A shell status printed after the JSON must never be treated as part of a proposal.
	mixed := refusedEdit(t, 64, badInput, raw+"exit=0\n", publishArgs(e.Review)...)
	if mixed.Field != "from" || !strings.Contains(mixed.Message, "exit codes") || !strings.Contains(mixed.Message, "did not publish") {
		t.Error("missing guidance on separating the proposal from the shell status", mixed)
	}
	callEdit(t, 64, raw, publishArgs(e.Review[:len(e.Review)-1])...)
	for _, bad := range []string{
		strings.Replace(raw, "Guide", "Other", 1),
		strings.Replace(raw, e.Proposal.Files[0].BeforeDigest, e.Proposal.Files[0].AfterDigest, 1),
		strings.Replace(raw, "{", `{"review":"other",`, 1),
		raw + "{}", strings.Repeat("x", authorProposalLimit+1),
	} {
		if bad == raw {
			t.Fatal("bad fixture")
		}
		putFile(t, archiveFile, bad)
		code := 64
		if len(bad) > authorProposalLimit {
			code = 1
		}
		for _, cmd := range []string{"edit", "reconcile"} {
			before := projectTree(t)
			out := cliResult(t, code, "docs", cmd, testSidebar, "--from", archiveFile, "--review", e.Review, "--json")
			if !maps.Equal(before, projectTree(t)) || strings.Contains(out, "/guide.md") {
				t.Fatal(out)
			}
		}
	}
	if err := os.Rename(archiveFile, archiveFile+".peer"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("proposal.json.peer", archiveFile); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 1, savedArgs(archiveFile, e.Review)...)
	assertFile(t, testSidebar, original)
}
