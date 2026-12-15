package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const snapshotPath = ".work/tmp/previews/" + workflowID + "/index.html"

func TestPreviewRender(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a space #1")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	cliResult(t, 0, "init")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
	assertMissing(t, "docs/index.html")
	const source = workflowDir + "requirements.md"
	original := readFile(t, source)
	putFile(t, source, original+"\n\x60fetch()\x60 </script><script src='https://example.invalid'></script>\n")
	if got := cliResult(t, 0, "preview", "render", workflowID, "--dry-run"); got != snapshotPath+"\n" {
		t.Fatal(got)
	}
	predicted := cliResult(t, 0, "preview", "render", workflowSlug, "--dry-run", "--json")
	if strings.Contains(predicted, "url") || !strings.Contains(predicted, `"dry_run": true`) {
		t.Fatal(predicted)
	}
	assertMissing(t, ".work/tmp/previews")
	t.Chdir("specs")
	url := strings.TrimSpace(cliResult(t, 0, "preview", "render", workflowSlug))
	got := cliResult(t, 0, "-C", dir, "preview", "render", workflowID, "--json")
	t.Chdir(dir)
	var result struct {
		ID, Path, URL string
		Dry           bool `json:"dry_run"`
	}
	if err := json.Unmarshal([]byte(got), &result); err != nil || result.ID != workflowID || result.Path != snapshotPath || result.URL != url || result.Dry || !strings.Contains(url, "a%20space%20%231/"+snapshotPath) {
		t.Fatal(got, url, err)
	}
	if got = cliResult(t, 0, "preview", "check", snapshotPath); got != url+"\n" {
		t.Fatal(got)
	}
	prior := readFile(t, snapshotPath)
	putFile(t, source, original)
	cliResult(t, 0, "preview", "render", workflowSlug, "--dry-run")
	assertFile(t, snapshotPath, prior)
	cliResult(t, 0, "preview", "render", workflowID)
	if readFile(t, snapshotPath) == prior {
		t.Fatal("stale snapshot")
	}
	testPreviewRefusals(t)
	assertFile(t, source, original)
	before := cliResult(t, 0, "status", workflowID, "--json")
	cliResult(t, 0, "work", "clean")
	assertMissing(t, snapshotPath)
	if cliResult(t, 0, "status", workflowID, "--json") != before {
		t.Fatal("cleanup changed the records")
	}
	if err := os.RemoveAll(".work"); err != nil {
		t.Fatal(err)
	}
	if msg := cliError(t, "preview", "render", workflowID); !strings.Contains(msg, "faber work prepare") {
		t.Fatal(msg)
	}
	cliResult(t, 0, "work", "prepare")
	cliResult(t, 0, "preview", "render", workflowID)
	testPreviewSelectors(t)
}

func testPreviewSelectors(t *testing.T) {
	t.Helper()
	const other = "2026-01/06-" + workflowSlug
	putFile(t, "specs/"+other+"/research.md", "Different record")
	old := readFile(t, snapshotPath)
	for _, test := range []struct {
		code  int
		query string
	}{
		{64, ""}, {64, "../" + workflowSlug}, {1, "missing"}, {1, workflowSlug},
	} {
		args := []string{"preview", "render", "--json"}
		if test.query != "" {
			args = append(args, test.query)
		}
		doc := cliResult(t, test.code, args...)
		if !strings.Contains(doc, `"error":`) || strings.Contains(doc, `"url":`) {
			t.Fatal(doc)
		}
		if test.query == workflowSlug && (!strings.Contains(doc, workflowID) || !strings.Contains(doc, other)) {
			t.Fatal(doc)
		}
	}
	assertFile(t, snapshotPath, old)
	assertMissing(t, ".work/tmp/previews/"+other)
	cliResult(t, 0, "preview", "render", other)
	if strings.Contains(readFile(t, ".work/tmp/previews/"+other+"/index.html"), workflowID) {
		t.Fatal("mixed dated specs")
	}
	assertFile(t, snapshotPath, old)
}

func testPreviewRefusals(t *testing.T) {
	t.Helper()
	old := readFile(t, snapshotPath)
	refuse := func() {
		t.Helper()
		cliResult(t, 1, "preview", "render", workflowSlug, "--dry-run", "--json")
		cliResult(t, 1, "preview", "render", workflowSlug, "--json")
	}
	for _, file := range []string{workflowDir + "requirements.md", ".work/tmp/previews", snapshotPath} {
		if err := os.Rename(file, file+".orig"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Base(file)+".orig", file); err != nil {
			t.Fatal(err)
		}
		refuse()
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(file+".orig", file); err != nil {
			t.Fatal(err)
		}
		assertFile(t, snapshotPath, old)
	}
	policy := readFile(t, ".gitignore")
	putFile(t, ".gitignore", "")
	refuse()
	putFile(t, ".gitignore", policy)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-f", snapshotPath}, {"rm", "-q", "--cached", snapshotPath}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
		if args[0] == "add" {
			refuse()
		}
	}
	assertFile(t, snapshotPath, old)
}
