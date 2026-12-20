package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/workspace"
)

func validateArchiveName(name string) error {
	dir := path.Dir(name)
	if !authorPath(name) || path.Dir(dir) != ".work/tmp" || path.Base(name) != "proposal.json" ||
		strings.HasPrefix(path.Base(dir), ".") || path.Base(dir) == "previews" {
		return inputError("archive", "Choose .work/tmp/<fresh-name>/proposal.json, outside previews.")
	}
	return nil
}

func authorWorkspace(root *os.Root) error {
	pending, err := workspace.Prepare(root, true)
	if err != nil {
		return err
	}
	if len(pending) > 0 {
		return errors.New("private storage unavailable: inspect faber work prepare --dry-run before saving")
	}
	return nil
}

func saveAuthorArchive(root *os.Root, name string, data []byte, verify func() error) error {
	if err := validateArchiveName(name); err != nil {
		return err
	}
	if err := authorWorkspace(root); err != nil {
		return err
	}
	dir := path.Dir(name)
	if err := root.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("choose a fresh private directory: %w", err)
	}
	if err := safefs.CheckPrivateDir(root, dir); err != nil {
		return err
	}
	return safefs.CreateFileModeIf(root, name, data, 0o600, func() error {
		if err := authorWorkspace(root); err != nil {
			return err
		}
		if err := safefs.CheckPrivateDir(root, dir); err != nil {
			return err
		}
		return verify()
	})
}

func readAuthorArchive(root *os.Root, name string) ([]byte, authorDependency, error) {
	var dep authorDependency
	if err := validateArchiveName(name); err != nil {
		return nil, dep, err
	}
	if err := workspace.RequireProtection(root); err != nil {
		return nil, dep, err
	}
	if err := safefs.CheckPrivateDir(root, path.Dir(name)); err != nil {
		return nil, dep, err
	}
	body, info, err := safefs.ReadSnapshot(root, name, authorProposalLimit)
	if err != nil {
		return nil, dep, err
	}
	checked, err := safefs.StatForReplacement(root, name)
	if err != nil {
		return nil, dep, err
	}
	if info.Mode() != 0o600 || !safefs.SameFileMetadata(checked, info) {
		return nil, dep, errors.New("expected an unchanged private proposal with mode 0600")
	}
	dep = authorDependency{Path: name, Digest: manifest.HashContent(body)}
	dep.Identity, dep.Permissions = safefs.FileIdentity(info)
	return body, dep, nil
}

func (a authorArgs) load(root *os.Root, stdin []byte) (authorPreview, authorDependency, error) {
	var archive authorDependency
	data := stdin
	if a.from != "-" {
		var err error
		data, archive, err = readAuthorArchive(root, a.from)
		if errors.Is(err, fs.ErrNotExist) {
			return authorPreview{}, archive, errMissingProposal
		}
		if err != nil {
			return authorPreview{}, archive, err
		}
	}
	v, err := decodeAuthorPreview(data, a.review)
	if err == nil && a.from != "-" && v.Archive != a.from {
		return v, archive, inputError("from", "This proposal was saved at a different destination.")
	}
	return v, archive, err
}
