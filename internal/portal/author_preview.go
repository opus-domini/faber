package portal

import (
	"errors"
	"os"
	"regexp"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
)

var mockupPath = regexp.MustCompile(`^\.work/tmp/previews/[a-z0-9]+(-[a-z0-9]+)*/[a-z0-9]+(-[a-z0-9]+)*\.html$`)

// PreviewShell is the shipped disposable shell. Only the record address
// enters the mockup, never untrusted HTML or prose from that record.
func PreviewShell(name string, source spec.Record) (string, error) {
	if !mockupPath.MatchString(name) {
		return "", errors.New("use .work/tmp/previews/<slug>/<view>.html with lowercase kebab-case names")
	}
	if !source.Valid() || source.Kind != spec.Requirements && source.Kind != spec.Plan {
		return "", errors.New("name a dated requirements or plan record as the preview source")
	}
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

// CheckPreviewShell applies the normal offline and notice checks before
// staging. The authoring snapshot separately verifies the source record.
func CheckPreviewShell(root *os.Root, name string, source spec.Record) error {
	shell, err := PreviewShell(name, source)
	if err != nil {
		return err
	}
	link, err := checkPreviewBytes(root, name, []byte(shell))
	if err != nil {
		return err
	}
	if link != source.Path() {
		return errors.New("the generated notice does not identify the selected source")
	}
	return nil
}
