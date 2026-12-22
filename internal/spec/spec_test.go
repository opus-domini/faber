package spec_test

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

func TestConcurrentCreation(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	const slug = "expire-stale-reservations"
	draft, err := spec.New(root, slug, "2026-12-12", spec.Options{Track: "standard"})
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 8)
	for range cap(results) {
		go func() {
			results <- draft.Create(root, spec.Options{Language: "en", Track: "standard"}, false)
		}()
	}
	wins := 0
	for range cap(results) {
		if err := <-results; err == nil {
			wins++
		} else if !errors.Is(err, fs.ErrExist) {
			t.Error(err)
		}
	}
	id, body, err := spec.Show(root, spec.Requirements, slug)
	if err != nil || wins != 1 || id != "2026-12/12-"+slug || strings.Count(string(body), "\n## ") != 10 {
		t.Fatalf("wins=%d, id=%s, body=%q err=%v", wins, id, body, err)
	}
	entries, err := fs.ReadDir(root.FS(), "specs/"+id)
	if err != nil || len(entries) != 1 || entries[0].Name() != "requirements.md" {
		t.Fatalf("unexpected entries %v %v", entries, err)
	}
}

func FuzzDraftPath(f *testing.F) {
	for _, s := range []string{"a-b-c", "bad/../path", "d-e-f-g-h-i-j", "bad--slug", "a-ב-c"} {
		f.Add(s)
	}
	root, err := os.OpenRoot(f.TempDir())
	if err != nil {
		f.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	f.Fuzz(func(t *testing.T, slug string) {
		draft, err := spec.New(root, slug, "2024-02-29", spec.Options{Track: "standard"})
		if err != nil {
			if !errors.Is(err, faber.ErrUsage) {
				t.Fatalf("unexpected error %v", err)
			}
			return
		}
		path := draft.Path()
		if !fs.ValidPath(path) || strings.Count(path, "/") != 3 || strings.ContainsAny(path, "\\\n") || path != "specs/2024-02/29-"+slug+"/requirements.md" {
			t.Fatalf("unsafe path %q", path)
		}
	})
}

// A decision rests on the research that its record cites, and on no other. A
// plan also rests on what its requirements cite.
func TestApproveRereadsCitedResearch(t *testing.T) {
	for _, tc := range []struct {
		name, kind, cites string
	}{
		{"requirements that cite it", spec.Requirements, spec.Requirements},
		{"plan that cites it", spec.Plan, spec.Plan},
		{"plan of a scope that cites it", spec.Plan, spec.Requirements},
		{"requirements without a source", spec.Requirements, ""},
		{"plan without a source", spec.Plan, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newProject(t)
			for _, kind := range []string{spec.Requirements, spec.Research, spec.Plan} {
				if kind == spec.Plan && tc.kind != spec.Plan {
					continue
				}
				body := p.draft(kind)
				if kind == tc.cites {
					p.write(kind, strings.Replace(body, "Use a fake clock.", "Use a fake clock, as in [REF-01](research.md).", 1))
				}
			}
			r := p.inspect()
			g := spec.Approval{Actor: "Owner", Source: "Recorded decision", Date: "2026-12-19", Digest: r.Records[tc.kind].Digest}
			if tc.kind == spec.Plan {
				g.Requirements = r.Records[spec.Requirements].Digest
			}
			if err := r.CheckApproval(p.root, tc.kind, g); err != nil {
				t.Fatal(err)
			}
			before := p.read(tc.kind)
			p.write(spec.Research, p.read(spec.Research)+"\nA later note.\n")
			_, err := r.Approve(p.root, tc.kind, g)
			if refused := err != nil && strings.Contains(err.Error(), "research.md"); refused != (tc.cites != "") || refused != (p.read(tc.kind) == before) {
				t.Fatal(err)
			}
		})
	}
}
