package cli

import (
	"os"
	"path"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/spec"
)

const (
	mockupTarget   = "mockup"
	sourceRelation = "Source"
	createOp       = "create"
)

func newPreparePreviewCmd() *cobra.Command {
	cmd := newAuthorEditCmd(previewDomain())
	cmd.Use = "prepare <path>"
	cmd.Short = "Propose or prepare a disposable mockup with a named source"
	return cmd
}

func previewDomain() authorDomain {
	return authorDomain{
		Kind: previewRole, Role: previewRole, Paths: previewPaths, Prepare: preparePreview, Observe: observePreview,
		Help: `Create a new .work/tmp/previews/<slug>/<view>.html from the
offline shell in a prepared workspace. Supply only create with source,
the exact path of an existing requirements or plan record. Target
mockup and include the Source link in scope. No record text goes into
the HTML. After publication, run preview reconcile. Only customize
the disposable copy after exit 0 and ok=true. Then run preview check.`,
		Example: `  faber preview prepare .work/tmp/previews/time/view.html --input - --dry-run --json --scope '{"origin":"request","role":"preview","destination":".work/tmp/previews/time/view.html","required":[{"op":"create","target":"mockup","links":[{"relation":"Source","id":"specs/2026-01/01-name-the-clock/plan.md"}]}],"exclude":[]}'`,
	}
}

func namedRecord(name string) (spec.Record, error) {
	dir, file := path.Split(name)
	r := spec.Record{ID: strings.TrimSuffix(strings.TrimPrefix(dir, "specs/"), "/"), Kind: strings.TrimSuffix(file, ".md")}
	if !r.Valid() || r.Path() != name {
		return spec.Record{}, inputError(portalPathKey, "Name the exact dated record path.")
	}
	return r, nil
}

func previewSourceRecord(input []byte) (spec.Record, error) {
	source, err := singlePortalOp(input, createOp, portalSourceKey)
	if err != nil {
		return spec.Record{}, err
	}
	return namedRecord(source)
}

func previewPaths(root *os.Root, id string, input []byte) ([]string, error) {
	source, err := previewSourceRecord(input)
	if err != nil {
		return nil, err
	}
	if err := authorWorkspace(root); err != nil {
		return nil, err
	}
	if err := portal.CheckPreviewShell(root, id, source); err != nil {
		return nil, err
	}
	return append(spec.RecordPaths(source.ID), id), nil
}

func preparePreview(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	var plan authorPlan
	source, err := previewSourceRecord(input)
	if err != nil {
		return plan, err
	}
	shell, err := portal.PreviewShell(id, source)
	if err != nil {
		return plan, err
	}
	current := spec.InspectSnapshot(source.ID, snapshot).Records[source.Kind]
	if !current.Valid() && current.State != markdown.Partial {
		return plan, inputError(portalSourceKey, "Choose an existing recognized or partial source record.")
	}
	if _, exists := snapshot[id]; exists {
		return plan, inputError(portalPathKey, "Choose a fresh preview name. Keep existing mockups intact.")
	}
	plan.Files = []authorFile{{Path: id, After: shell, Create: true}}
	plan.Effects = []authorEffect{{Op: createOp, Path: id, Target: mockupTarget, Links: []authorLink{{Relation: sourceRelation, ID: source.Path()}}}}
	plan.Check = map[string]any{portalSourceKey: source.Path(), "non_authoritative": true, "offline": true}
	return plan, nil
}

func observePreview(snapshot map[string]string, p authorProposal) (authorObservation, error) {
	source, err := previewSourceRecord([]byte(p.Input))
	if err != nil {
		return authorObservation{}, err
	}
	if len(p.Files) != 1 || p.Files[0].Path != p.ID || !p.Files[0].Create {
		return authorObservation{}, inputError("from", "Expected one reviewed preview destination.")
	}
	record := spec.InspectSnapshot(source.ID, snapshot).Records[source.Kind]
	status, link := authorMissing, authorMissing
	if body, exists := snapshot[p.ID]; exists {
		status = authorMismatch
		if body == p.Files[0].After {
			status = authorMatches
		}
		if record.State != markdown.Absent {
			link = observedPreviewSource(p.ID, body, source.Path())
		}
	}
	return authorObservation{
		OK:      status == authorMatches && link == authorMatches && (record.Valid() || record.State == markdown.Partial),
		Check:   map[string]any{portalSourceKey: source.Path(), "source_state": record.State, "matches_checked_shell": status == authorMatches},
		Effects: []authorObservedEffect{{Status: status, Links: []string{link}}},
	}, nil
}

func observedPreviewSource(name, body, expected string) string {
	current, err := portal.PreviewSource(name, body)
	if err != nil {
		return authorUnknown
	}
	if current != expected {
		return authorMismatch
	}
	return authorMatches
}
