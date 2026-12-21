package spec

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestDraftInventoryRejectsExistingTarget(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	opts := Options{Language: "en", Track: "standard"}
	draft, err := New(root, "expire-stale-reservations", "2026-12-12", opts)
	if err != nil {
		t.Fatal(err)
	}
	// Another writer wins after we selected the name but before rendering.
	// Its incomplete draft is the destination, never a prerequisite.
	if err := draft.Create(root, opts, false); err != nil {
		t.Fatal(err)
	}
	if body, _, err := draft.render(root, opts); !errors.Is(err, fs.ErrExist) || body != nil {
		t.Fatalf("rendered an occupied draft: body=%q err=%v", body, err)
	}
}
