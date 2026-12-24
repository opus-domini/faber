package portal

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/pkg/faber"
)

var mockupPath = regexp.MustCompile(`^\.work/tmp/previews/[a-z0-9]+(-[a-z0-9]+)*/[a-z0-9]+(-[a-z0-9]+)*\.html$`)

// NewPreview copies the shipped offline shell to a new path and returns its
// address. Only the path of the record enters the mockup, never text from it.
func NewPreview(root *os.Root, name, source string, preview bool) (string, error) {
	if !mockupPath.MatchString(name) {
		return "", fmt.Errorf("%w: use .work/tmp/previews/<slug>/<view>.html with lowercase kebab-case names", faber.ErrUsage)
	}
	dir, file := path.Split(source)
	record := spec.Record{ID: strings.TrimSuffix(strings.TrimPrefix(dir, "specs/"), "/"), Kind: strings.TrimSuffix(file, ".md")}
	if !record.Valid() || record.Path() != source || record.Kind != spec.Requirements && record.Kind != spec.Plan {
		return "", fmt.Errorf("%w: name the requirements or the plan of a spec as the source, as in specs/2026-12/13-expire-stale-reservations/plan.md", faber.ErrUsage)
	}
	entry, err := spec.Resolve(root, record.ID, "")
	if err != nil {
		return "", err
	}
	report, err := spec.Inspect(root, entry)
	if err != nil {
		return "", err
	}
	if d := report.Records[record.Kind]; !d.Valid() && d.State != markdown.Partial {
		return "", fmt.Errorf("%s is %s. Choose a source that Faber can read", source, d.State)
	}
	shell, err := previewShell(record)
	if err != nil {
		return "", err
	}
	if err := errors.Join(safefs.RejectAncestorSymlinks(root, filepath.FromSlash(name)), safefs.CheckWritable(root, name)); err != nil {
		return "", err
	}
	if _, err := root.Lstat(name); err == nil {
		return "", errors.New(name + " exists. Choose another name")
	}
	if !preview {
		if err := safefs.CreateFile(root, name, []byte(shell)); err != nil {
			return "", err
		}
	}
	u := url.URL{Scheme: "file", Path: filepath.Join(root.Name(), name)}
	return u.String(), nil
}

func previewShell(source spec.Record) (string, error) {
	files, err := templates.CanonicalHarnessFiles()
	if err != nil {
		return "", err
	}
	for _, file := range files {
		if file.Path == ".agents/skills/faber-preview/assets/preview-shell.html" {
			shell := strings.Replace(string(file.Content), "specs/{YYYY-MM}/{DD}-{slug}/plan.md", source.Path(), 1)
			return strings.Replace(shell, "Replace With Spec Title", source.ID, 1), nil
		}
	}
	return "", errors.New("missing embedded preview shell")
}
