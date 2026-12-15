package workspace_test

import (
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/workspace"
)

func TestPreparedWorkspace(t *testing.T) {
	root := openRoot(t, t.TempDir())
	write(t, root, ".gitignore", ".work/\n")
	if err := workspace.RequirePrepared(root); err == nil || !strings.Contains(err.Error(), "faber work prepare") {
		t.Fatalf("missing marker: %v", err)
	}
	if _, err := workspace.Prepare(root, false); err != nil {
		t.Fatal(err)
	}
	if ok, err := workspace.Clean(root, false); err != nil || !ok {
		t.Fatalf("clean: %v %v", ok, err)
	}
	if err := workspace.RequirePrepared(root); err != nil {
		t.Fatal(err)
	}
	write(t, root, ".work/.faber-tmp", "other")
	if err := workspace.RequirePrepared(root); err == nil {
		t.Fatal("accepted replaced marker")
	}
}
