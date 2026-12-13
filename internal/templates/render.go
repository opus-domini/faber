// Package templates embeds the shared skills, records guide and optional portal.
package templates

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed all:assets
var assetsFS embed.FS

// File is a single path relative to the repository.
type File struct {
	Path       string
	Content    []byte
	Executable bool
}

const skillsRoot = "assets/harness/skills"

// CanonicalSkillNames returns names in deterministic directory order.
func CanonicalSkillNames() []string {
	entries, _ := assetsFS.ReadDir(skillsRoot)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names
}

// CanonicalHarnessFiles returns only files maintained by the updater.
func CanonicalHarnessFiles() ([]File, error) {
	var files []File
	err := fs.WalkDir(assetsFS, skillsRoot, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := assetsFS.ReadFile(name)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(name, skillsRoot+"/")
		files = append(files, File{Path: ".agents/skills/" + rel, Content: data, Executable: strings.Contains(rel, "/scripts/")})
		return nil
	})
	if err != nil {
		return nil, err
	}
	contract, err := assetsFS.ReadFile("assets/harness/specs/README.md")
	if err != nil {
		return nil, err
	}
	return append(files, File{Path: "specs/README.md", Content: contract}), nil
}

// PreviewGuard returns the exact guard shipped with this binary.
func PreviewGuard() ([]byte, error) {
	return assetsFS.ReadFile(skillsRoot + "/faber-preview/scripts/check-preview.sh")
}
