// Package manifest models, hashes, parses, and persists the versioned .faber.json
// repository manifest used for safe harness evolution and context-aware auditing.
package manifest

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/safefs"
)

// FileName is the canonical repository manifest filename at repo root.
const FileName = ".faber.json"

// CurrentSchemaVersion is the .faber.json schema this faber build writes. Schema 4 has
// the fields of schema 3 and may record the documentation portal. The number rose so
// that a binary from before the portal asks for an upgrade instead of a repair.
const CurrentSchemaVersion = 4

// oldestSchemaVersion is the earliest schema this build reads, so that an update from a
// release that wrote it still works.
const oldestSchemaVersion = 3

// portalDir holds the files of the documentation portal that Faber owns.
const portalDir = "docs/assets/faber/"

// ErrMissing identifies an operation requiring an adopted project.
var ErrMissing = errors.New("missing .faber.json")

// ErrUnsupportedSchema marks a .faber.json whose schema_version is newer than
// CurrentSchemaVersion. Recovery is upgrading faber, never regenerating the file.
var ErrUnsupportedSchema = errors.New("unsupported " + FileName + " schema_version")

var sha256DigestRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// ProjectInfo records the team's language choices.
type ProjectInfo struct {
	DocsLang  string `json:"docs_lang"`
	SpecsLang string `json:"specs_lang"`
}

// Manifest records the installed harness and the baseline used for conflict detection.
type Manifest struct {
	SchemaVersion int               `json:"schema_version"`
	FaberVersion  string            `json:"faber_version"`
	Project       ProjectInfo       `json:"project"`
	ManagedFiles  map[string]string `json:"managed_files"`
}

// HashContent computes the canonical sha256 digest string for content.
func HashContent(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Marshal serializes m into deterministic, 2-space-indented JSON with a trailing newline.
func Marshal(m Manifest) ([]byte, error) {
	if m.Project.DocsLang == "" {
		m.Project.DocsLang = lang.Default
	}
	if m.Project.SpecsLang == "" {
		m.Project.SpecsLang = lang.Default
	}
	if m.ManagedFiles == nil {
		m.ManagedFiles = map[string]string{}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal %s: %w", FileName, err)
	}
	return append(data, '\n'), nil
}

// Parse strictly decodes and validates .faber.json bytes.
func Parse(data []byte) (Manifest, error) {
	m, err := decode(data)
	if err != nil {
		return Manifest{}, err
	}
	if err := validateManifest(&m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// decode reads the fields of a manifest and leaves their values unchecked.
func decode(data []byte) (Manifest, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Manifest{}, fmt.Errorf("invalid %s: expected JSON object", FileName)
	}

	// A newer schema may add fields unknown to this decoder. Report the
	// version first so users never mistake an upgrade for corruption.
	var header struct {
		Schema int `json:"schema_version"`
	}
	if err := json.Unmarshal(trimmed, &header); err != nil {
		return Manifest{}, fmt.Errorf("parse %s: %w", FileName, err)
	}
	if header.Schema > CurrentSchemaVersion {
		return Manifest{}, fmt.Errorf("%w %d (this faber supports up to %d, upgrade faber first)", ErrUnsupportedSchema, header.Schema, CurrentSchemaVersion)
	}

	if header.Schema < oldestSchemaVersion {
		return Manifest{}, fmt.Errorf("unsupported %s schema_version %d: this build reads schema %d to %d", FileName, header.Schema, oldestSchemaVersion, CurrentSchemaVersion)
	}
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("parse %s: %w", FileName, err)
	}
	return m, nil
}

func validateManifest(m *Manifest) error {
	if err := ValidateVersion(m.FaberVersion); err != nil {
		return err
	}
	if err := normalizeAndValidateManifestLang("docs_lang", &m.Project.DocsLang); err != nil {
		return err
	}
	if err := normalizeAndValidateManifestLang("specs_lang", &m.Project.SpecsLang); err != nil {
		return err
	}
	if m.ManagedFiles == nil {
		m.ManagedFiles = map[string]string{}
	}
	for k, digest := range m.ManagedFiles {
		if err := validateManagedKey(k); err != nil {
			return err
		}
		if !sha256DigestRe.MatchString(digest) {
			return fmt.Errorf("invalid %s: managed_files[%q] must be sha256:<64 hex chars>, got %q", FileName, k, digest)
		}
	}
	return nil
}

func normalizeAndValidateManifestLang(field string, val *string) error {
	if *val == "" {
		*val = lang.Default
		return nil
	}
	norm := lang.Normalize(*val)
	if err := lang.Validate(norm); err != nil {
		return fmt.Errorf("invalid %s: project.%s must be a valid language tag", FileName, field)
	}
	*val = norm
	return nil
}

func validateManagedKey(k string) error {
	if k == "" || strings.HasPrefix(k, "/") || strings.Contains(k, `\`) {
		return fmt.Errorf("invalid %s: unsafe managed_files path %q", FileName, k)
	}
	cleaned := path.Clean(k)
	if cleaned != k || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("invalid %s: unsafe managed_files path %q", FileName, k)
	}
	if !Managed(k) {
		return fmt.Errorf("invalid %s: managed_files path %q is outside the files Faber installs", FileName, k)
	}
	return nil
}

// Managed reports whether Faber may own a path: a file of one of its own skills, the
// records guide, or a portal file. The manifest can record nothing else, so an update
// can never replace or remove a file of the project.
func Managed(name string) bool {
	if name == "specs/README.md" || PortalFile(name) {
		return true
	}
	skill, file, inside := strings.Cut(strings.TrimPrefix(name, ".agents/skills/faber-"), "/")
	return strings.HasPrefix(name, ".agents/skills/faber-") && inside && skill != "" && file != ""
}

// PortalFile reports whether a path is a file of the documentation portal that Faber
// owns: one directly inside docs/assets/faber/. Every other path under docs/ belongs to
// the team, a directory below that one included.
func PortalFile(name string) bool {
	file, inside := strings.CutPrefix(name, portalDir)
	return inside && file != "" && !strings.Contains(file, "/")
}

// RecordsPortal reports whether the project handed its documentation portal to Faber.
// faber docs init records the portal files and faber docs eject stops recording them.
func (m Manifest) RecordsPortal() bool {
	for name := range m.ManagedFiles {
		if PortalFile(name) {
			return true
		}
	}
	return false
}

// ReadFromRoot reads and validates .faber.json inside a confined os.Root.
// It returns (Manifest{}, false, nil) when the manifest does not exist yet.
func ReadFromRoot(root *os.Root) (Manifest, bool, error) {
	data, found, err := stored(root)
	if err != nil || !found {
		return Manifest{}, false, err
	}
	m, err := Parse(data)
	if err != nil {
		return Manifest{}, false, err
	}
	return m, true, nil
}

// stored returns the bytes of .faber.json, and false when the project has none yet.
func stored(root *os.Root) ([]byte, bool, error) {
	info, err := root.Lstat(FileName)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("cannot read %s: %w", FileName, safefs.Cause(err))
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, false, fmt.Errorf("refusing to read symlink at %s", FileName)
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("%s must be a regular file", FileName)
	}
	data, err := root.ReadFile(FileName)
	if err != nil {
		return nil, false, fmt.Errorf("cannot read %s: %w", FileName, safefs.Cause(err))
	}
	return data, true, nil
}

// SetLanguages stores new content languages in the manifest of an adopted project. An
// empty value keeps the stored one, and a tag is stored in its canonical case. It returns
// the settings before and after, and writes only when they differ and preview is false.
// Nothing else in the manifest changes. The new values replace the stored ones before the
// manifest is validated, so the command also repairs a tag that was broken by hand.
func SetLanguages(root *os.Root, docs, specs string, preview bool) (before, after ProjectInfo, err error) {
	data, found, err := stored(root)
	if err != nil {
		return ProjectInfo{}, ProjectInfo{}, err
	}
	if !found {
		return ProjectInfo{}, ProjectInfo{}, ErrMissing
	}
	m, err := decode(data)
	if err != nil {
		return ProjectInfo{}, ProjectInfo{}, err
	}
	before = m.Project
	if docs != "" {
		m.Project.DocsLang = docs
	}
	if specs != "" {
		m.Project.SpecsLang = specs
	}
	if err = validateManifest(&m); err != nil {
		return before, before, err
	}
	if preview || m.Project == before {
		return before, m.Project, nil
	}
	return before, m.Project, WriteToRoot(root, m)
}

// WriteToRoot writes m atomically to .faber.json inside a confined os.Root via
// unique temporary file creation and atomic rename.
func WriteToRoot(root *os.Root, m Manifest) error {
	data, err := Marshal(m)
	if err != nil {
		return err
	}
	return safefs.WriteFileAtomic(root, FileName, data, 0o644)
}
