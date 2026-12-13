package initiative_test

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/initiative"
	"github.com/opus-domini/faber/pkg/faber"
)

func TestConcurrentCreation(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	const slug = "expire-stale-reservations"
	draft, err := initiative.NewDraft(initiative.Spec, "2026-12-12", slug)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 8)
	for range cap(results) {
		go func() {
			results <- draft.Create(root, initiative.Options{Language: "en", Track: "standard"}, false)
		}()
	}
	wins := 0
	for range cap(results) {
		if err := <-results; err == nil {
			wins++
		} else if !errors.Is(err, fs.ErrExist) {
			t.Fatal(err)
		}
	}
	id, body, err := initiative.Show(root, initiative.Spec, slug)
	if err != nil || wins != 1 || id != "2026-12/12-"+slug || strings.Count(string(body), "\n## ") != 10 {
		t.Fatalf("wins=%d, id=%s, body=%q err=%v", wins, id, body, err)
	}
	entries, err := fs.ReadDir(root.FS(), "specs/"+id)
	if err != nil || len(entries) != 1 || entries[0].Name() != "spec.md" {
		t.Fatalf("unexpected entries %v %v", entries, err)
	}
}

func FuzzDraftPath(f *testing.F) {
	for _, s := range []string{"a-b-c", "bad/../path", "d-e-f-g-h-i-j", "bad--slug", "a-ב-c"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, slug string) {
		draft, err := initiative.NewDraft(initiative.Spec, "2024-02-29", slug)
		if err != nil {
			if !errors.Is(err, faber.ErrUsage) {
				t.Fatalf("unexpected error %v", err)
			}
			return
		}
		path := draft.Path()
		if !fs.ValidPath(path) || strings.Count(path, "/") != 3 || strings.ContainsAny(path, "\\\n") || path != "specs/2024-02/29-"+slug+"/spec.md" {
			t.Fatalf("unsafe path %q", path)
		}
	})
}
