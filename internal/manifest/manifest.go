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
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

// FileName is the canonical repository manifest filename at repo root.
const FileName = ".faber.json"

// CurrentSchemaVersion is the highest .faber.json schema understood by this faber build.
const CurrentSchemaVersion = 1

// ErrUnsupportedSchema marks a .faber.json whose schema_version is newer than
// CurrentSchemaVersion. Recovery is upgrading faber, never regenerating the file.
var ErrUnsupportedSchema = errors.New("unsupported " + FileName + " schema_version")

var sha256DigestRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// ProjectInfo records the project metadata and enabled capabilities captured at creation or adoption.
type ProjectInfo struct {
	Name         string   `json:"name"`
	Module       string   `json:"module"`
	Author       string   `json:"author"`
	DocsLang     string   `json:"docs_lang"`
	SpecsLang    string   `json:"specs_lang"`
	Capabilities []string `json:"capabilities"`

	// LegacyGoVersion is retained with omitempty solely so older schema v1
	// manifests containing "go_version" still decode under DisallowUnknownFields.
	// Go version truth lives in go.mod and mise.toml; Marshal never emits it.
	LegacyGoVersion string `json:"go_version,omitempty"`
}

// Manifest tracks the faber schema, tool version, project capabilities, and SHA-256 baselines
// of all managed harness files so `faber update` can evolve repositories without clobbering
// local team customizations.
type Manifest struct {
	SchemaVersion int               `json:"schema_version"`
	FaberVersion  string            `json:"faber_version"`
	Project       ProjectInfo       `json:"project"`
	ManagedFiles  map[string]string `json:"managed_files"`
}

// ManagedEntry pairs a slash-separated relative path with its raw file contents.
type ManagedEntry struct {
	Path    string
	Content []byte
}

// HashContent computes the canonical sha256 digest string for content.
func HashContent(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// New constructs a deterministic Manifest from cfg and the managed harness files.
func New(cfg spec.ProjectConfig, faberVersion string, managed []ManagedEntry) Manifest {
	cfg.Normalize()
	if strings.TrimSpace(faberVersion) == "" {
		faberVersion = faber.Version()
	}
	caps := cfg.Capabilities()
	if caps == nil {
		caps = []string{}
	}
	hashes := make(map[string]string, len(managed))
	for _, entry := range managed {
		hashes[filepath.ToSlash(entry.Path)] = HashContent(entry.Content)
	}
	return Manifest{
		SchemaVersion: CurrentSchemaVersion,
		FaberVersion:  faberVersion,
		Project: ProjectInfo{
			Name:         cfg.Name,
			Module:       cfg.Module,
			Author:       cfg.Author,
			DocsLang:     cfg.DocsLang,
			SpecsLang:    cfg.SpecsLang,
			Capabilities: caps,
		},
		ManagedFiles: hashes,
	}
}

// Marshal serializes m into deterministic, 2-space-indented JSON with a trailing newline.
func Marshal(m Manifest) ([]byte, error) {
	m.Project.LegacyGoVersion = ""
	if m.Project.DocsLang == "" {
		m.Project.DocsLang = spec.DefaultLang
	}
	if m.Project.SpecsLang == "" {
		m.Project.SpecsLang = spec.DefaultLang
	}
	if m.Project.Capabilities == nil {
		m.Project.Capabilities = []string{}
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

	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("parse %s: %w", FileName, err)
	}
	if err := validateManifest(&m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func validateManifest(m *Manifest) error {
	if m.SchemaVersion < 1 {
		return fmt.Errorf("invalid %s: schema_version must be >= 1, got %d", FileName, m.SchemaVersion)
	}
	if err := ValidateVersion(m.FaberVersion); err != nil {
		return err
	}
	if err := validateCapabilities(m.Project.Capabilities); err != nil {
		return err
	}
	if strings.TrimSpace(m.Project.Name) == "" {
		return fmt.Errorf("invalid %s: project.name is required", FileName)
	}
	if strings.TrimSpace(m.Project.Module) == "" {
		return fmt.Errorf("invalid %s: project.module is required", FileName)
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
	if m.Project.Capabilities == nil {
		m.Project.Capabilities = []string{}
	}
	m.Project.LegacyGoVersion = ""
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

func validateCapabilities(caps []string) error {
	seen := make(map[string]bool, len(caps))
	for _, c := range caps {
		if seen[c] {
			return fmt.Errorf("invalid %s: duplicate capability %q", FileName, c)
		}
		seen[c] = true
		switch c {
		case "api", "cli", "daemon", "omarchy", "web":
			continue
		}
		engine, ok := strings.CutPrefix(c, "storage:")
		kind, err := spec.ParseStorage(engine)
		if !ok || err != nil || kind == spec.StorageNone || string(kind) != engine {
			return fmt.Errorf("invalid %s: unknown capability %q", FileName, c)
		}
	}
	return nil
}

func normalizeAndValidateManifestLang(field string, val *string) error {
	if *val == "" {
		*val = spec.DefaultLang
		return nil
	}
	norm := spec.NormalizeLang(*val)
	if err := spec.ValidateLang(norm); err != nil {
		return fmt.Errorf("invalid %s: project.%s: %w", FileName, field, err)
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
	return nil
}

// ReadFromRoot reads and validates .faber.json inside a confined os.Root.
// It returns (Manifest{}, false, nil) when the manifest does not exist yet.
func ReadFromRoot(root *os.Root) (Manifest, bool, error) {
	info, err := root.Lstat(FileName)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Manifest{}, false, nil
		}
		return Manifest{}, false, fmt.Errorf("stat %s: %w", FileName, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return Manifest{}, false, fmt.Errorf("refusing to read symlink at %s", FileName)
	}
	if info.IsDir() {
		return Manifest{}, false, fmt.Errorf("%s is a directory", FileName)
	}
	data, err := root.ReadFile(FileName)
	if err != nil {
		return Manifest{}, false, fmt.Errorf("read %s: %w", FileName, err)
	}
	m, err := Parse(data)
	if err != nil {
		return Manifest{}, false, err
	}
	return m, true, nil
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

// HasCapability reports whether m declares capName in Project.Capabilities.
func (m Manifest) HasCapability(capName string) bool {
	for _, c := range m.Project.Capabilities {
		if c == capName {
			return true
		}
	}
	return false
}

// InferFromRepo builds a best-effort Manifest for an existing brownfield repository
// lacking .faber.json by inspecting go.mod and known capability directories.
func InferFromRepo(root *os.Root, absDir string) Manifest {
	name := filepath.Base(absDir)
	modulePath := spec.DefaultModulePrefix + "/" + name
	var goModContent string

	if data, err := safefs.ReadRegularNoSymlink(root, "go.mod"); err == nil {
		goModContent = string(data)
		if parsedMod := parseGoModModule(goModContent); parsedMod != "" {
			modulePath = parsedMod
		}
	}

	return Manifest{
		SchemaVersion: CurrentSchemaVersion,
		FaberVersion:  faber.Version(),
		Project: ProjectInfo{
			Name:         name,
			Module:       modulePath,
			Author:       spec.DefaultAuthor,
			DocsLang:     spec.DefaultLang,
			SpecsLang:    spec.DefaultLang,
			Capabilities: inferCapabilities(root, goModContent),
		},
		ManagedFiles: map[string]string{},
	}
}

func inferCapabilities(root *os.Root, goModContent string) []string {
	var caps []string
	if dirExists(root, "internal/cli") {
		caps = append(caps, "cli")
	}
	if dirExists(root, "internal/api") {
		caps = append(caps, "api")
	}
	caps = append(caps, inferStorageCapabilities(root, goModContent)...)
	if dirExists(root, "internal/ui") && (dirExists(root, "web") || dirExists(root, "frontend")) {
		caps = append(caps, "web")
	}
	if dirExists(root, "internal/daemon") {
		caps = append(caps, "daemon")
	}
	if dirExists(root, "internal/omarchy/plugin") || dirExists(root, "packaging/omarchy") {
		caps = append(caps, "omarchy")
	}
	if caps == nil {
		return []string{}
	}
	return caps
}

func inferStorageCapabilities(root *os.Root, goModContent string) []string {
	var storages []string
	for _, engine := range []string{"sqlite", "postgres", "mysql", "mariadb"} {
		if dirExists(root, "internal/storage/"+engine) {
			storages = append(storages, "storage:"+engine)
		}
	}
	if len(storages) == 0 && goModContent != "" {
		if engine := inferStorageFromGoMod(goModContent); engine != "" {
			storages = append(storages, "storage:"+engine)
		}
	}
	return storages
}

func inferStorageFromGoMod(content string) string {
	direct := parseGoModDirectRequires(content)
	switch {
	case direct["modernc.org/sqlite"]:
		return "sqlite"
	case direct["github.com/jackc/pgx/v5"]:
		return "postgres"
	case direct["github.com/go-sql-driver/mysql"]:
		return "mysql"
	default:
		return ""
	}
}

func parseGoModDirectRequires(content string) map[string]bool {
	direct := make(map[string]bool)
	inRequire := false
	for rawLine := range strings.SplitSeq(content, "\n") {
		line, comment, hasComment := strings.Cut(rawLine, "//")
		if hasComment && strings.Contains(comment, "indirect") {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if inRequire {
			if trimmed == ")" {
				inRequire = false
				continue
			}
			fields := strings.Fields(trimmed)
			if len(fields) >= 2 {
				direct[unquoteGoModToken(fields[0])] = true
			}
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) == 0 || fields[0] != "require" {
			continue
		}
		if len(fields) == 2 && fields[1] == "(" {
			inRequire = true
			continue
		}
		if len(fields) >= 3 && fields[1] != "(" {
			direct[unquoteGoModToken(fields[1])] = true
		}
	}
	return direct
}

func unquoteGoModToken(tok string) string {
	if unquoted, err := strconv.Unquote(tok); err == nil {
		return unquoted
	}
	return tok
}

func parseGoModModule(content string) string {
	for line := range strings.SplitSeq(content, "\n") {
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = line[:idx]
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "module" {
			continue
		}
		if unquoted, err := strconv.Unquote(fields[1]); err == nil {
			return unquoted
		}
		return fields[1]
	}
	return ""
}

func dirExists(root *os.Root, rel string) bool {
	info, err := root.Lstat(filepath.FromSlash(rel))
	return err == nil && info.IsDir()
}
