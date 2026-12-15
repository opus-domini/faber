package preview

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

func TestSnapshot(t *testing.T) {
	const id = "2026-12/12-read-the-records"
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	const folder = "specs/" + id + "/"
	if err = root.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	const body = `<!-- faber:requirements v1 -->
# Example

> Track: standard (compact)

## 1. Scope

- **AC-01**: This is an example.

> Read this

| First | Second |
| --- | --- |
| A | B |

~~~mermaid
graph LR
 A --> B
~~~

<script>fetch('https://example.invalid/')</script>

Literal </template> <b>text</b> <https://example.invalid> ![remote](https://example.invalid/image) [local](file:///tmp/test)

## 2. Rules

- FR-01: Show this.
- NFR-01: Offline.

## 3. Check

- AC-01: Read this offline.

## 4. Impact

Read only.
`
	if err = root.WriteFile(folder+"requirements.md", []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	const legacy = "Old plan, caf\xe9\r\n"
	if err = root.WriteFile(folder+"research.md", []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	entry, err := spec.Resolve(root, id, "")
	if err != nil {
		t.Fatal(err)
	}
	observed, err := spec.Inspect(root, entry)
	if err != nil {
		t.Fatal(err)
	}
	if err = root.WriteFile(folder+"requirements.md", []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 1, 3, 4, 5, 0, time.UTC)
	page, err := snapshot(observed, "pt-BR", now)
	if err != nil {
		t.Fatal(err)
	}
	later, err := snapshot(observed, "pt-BR", now.Add(time.Hour))
	if err != nil || !bytes.Equal(later, bytes.ReplaceAll(page, []byte("03:04:05Z"), []byte("04:04:05Z"))) {
		t.Fatalf("non-deterministic output: %v", err)
	}
	if !bytes.Contains(page, []byte(`lang="pt-BR"`)) || bytes.Contains(page, []byte("example.invalid")) || bytes.Contains(page, []byte("fetch(")) {
		t.Fatal("data leaked into the executable document")
	}
	_, tail, _ := strings.Cut(string(page), `<template id="records">`)
	encoded, _, _ := strings.Cut(tail, "</template>")
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]record
	if err = json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	req := data[spec.Requirements]
	if string(req.Source) != body || req.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(body))) || req.Path != folder+"requirements.md" || len(req.Criteria) != 1 {
		t.Fatalf("mismatched inspection: %v", req.Report)
	}
	if req.Title != "Example" || data[spec.Research].Title != "" || data[spec.Plan].Title != "" {
		t.Errorf("titles: %q, %q, %q", req.Title, data[spec.Research].Title, data[spec.Plan].Title)
	}
	old := data[spec.Research]
	if data[spec.Plan].State != markdown.Absent || string(old.Source) != legacy || len(old.Issues) != 1 || !old.InvalidUTF8 || req.InvalidUTF8 || old.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256(old.Source)) {
		t.Errorf("lost missing or unrecognized record: %q, %s", old.Source, old.Digest)
	}
	if strings.Count(req.HTML, "data-criterion=") != 1 || !strings.Contains(req.HTML, `<li data-criterion="AC-01">AC-01: Read this offline.`) {
		t.Errorf("trace target does not match the declaration: %s", req.HTML)
	}
	for _, token := range []string{"<table>", "<blockquote>", "language-mermaid", "&lt;script&gt;", "&lt;b&gt;", "https://example.invalid/image", "file:///tmp/test"} {
		if !strings.Contains(req.HTML, token) {
			t.Errorf("missing %q in %s", token, req.HTML)
		}
	}
	for _, token := range []string{"<script", "<a ", "<img", "</template>", "<b>"} {
		if strings.Contains(req.HTML, token) {
			t.Errorf("active content %q in %s", token, req.HTML)
		}
	}
}

func TestUnreliableSnapshotLinks(t *testing.T) {
	for _, state := range []string{markdown.Invalid, markdown.Partial, markdown.Unrecognized} {
		doc := &spec.Document{Report: markdown.Report{State: state}, Items: []spec.Item{{ID: "M01.VAL01"}}, Milestones: []spec.Passage{{ID: "M01"}}, Evidence: []spec.Event{{Line: 10}},
			Evaluations: []spec.Evaluation{{Line: 2, Open: []string{"REV-001"}}}, Findings: []spec.Finding{{Passage: spec.Passage{ID: "REV-001", Line: 9}, Severity: "MAJOR"}}}
		got, err := describe(doc)
		if err != nil || len(got.Items)+len(got.Milestones)+len(got.Events) > 0 || got.State != state {
			t.Fatalf("ambiguous plan: %+v %v", got, err)
		}
		// A draft at the end of a review keeps the earlier evaluations, so it keeps what they left open.
		if kept := state == markdown.Partial; (len(got.Reviews) == 1) != kept || (len(got.Findings) == 1) != kept {
			t.Fatalf("%s review: %d evaluations, %d findings", state, len(got.Reviews), len(got.Findings))
		}
	}
}
