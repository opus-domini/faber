package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
)

// The record command computes the change and inspects its effects. Only the
// transport may save an archive or publish a regenerated, reviewed proposal.
type authorDomain struct {
	Kind, Role, Help, Example string
	Paths                     func(root *os.Root, id string, input []byte) ([]string, error)
	Prepare                   func(snapshot map[string]string, id string, input []byte) (authorPlan, error)
	Observe                   func(snapshot map[string]string, proposal authorProposal) (authorObservation, error)
}

type authorPlan struct {
	Files   []authorFile
	Effects []authorEffect
	Check   any
}

type authorFile struct {
	Path         string `json:"path"`
	Permissions  string `json:"permissions"`
	Before       string `json:"before"`
	After        string `json:"after"`
	Create       bool   `json:"create,omitempty"`
	BeforeDigest string `json:"before_digest"`
	AfterDigest  string `json:"after_digest"`
}

type authorEffect struct {
	Op       string            `json:"op"`
	Target   string            `json:"target"`
	ID       string            `json:"id,omitempty"`
	As       string            `json:"as,omitempty"`
	Path     string            `json:"path"`
	Selector map[string]string `json:"selector,omitempty"`
	Links    []authorLink      `json:"links,omitempty"`
	Details  any               `json:"details,omitempty"`
}

type authorLink struct {
	Relation string `json:"relation"`
	ID       string `json:"id"`
}

type authorObservation struct {
	Check   any                    `json:"check"`
	OK      bool                   `json:"ok"`
	Effects []authorObservedEffect `json:"effects"`
}

type authorObservedEffect struct {
	Status  string   `json:"status"`
	Links   []string `json:"links,omitempty"`
	Details any      `json:"details,omitempty"`
}

type authorProposal struct {
	Version      int                `json:"version"`
	Project      string             `json:"project"`
	Directory    string             `json:"directory"`
	ID           string             `json:"id"`
	Kind         string             `json:"kind"`
	Scope        authorScope        `json:"scope"`
	Input        string             `json:"input"`
	Files        []authorFile       `json:"files"`
	Effects      []authorEffect     `json:"effects"`
	Check        any                `json:"check"`
	Dependencies []authorDependency `json:"dependencies"`
}

type authorScope struct {
	Origin      string             `json:"origin"`
	Role        string             `json:"role"`
	Destination string             `json:"destination"`
	Required    []authorPermission `json:"required"`
	Permitted   []authorPermission `json:"permitted,omitempty"`
	Exclude     []string           `json:"exclude"`
}

type authorPermission struct {
	Op       string            `json:"op"`
	Target   string            `json:"target"`
	Exact    *string           `json:"exact,omitzero"`
	Path     string            `json:"path,omitempty"`
	Selector map[string]string `json:"selector,omitempty"`
	Links    []authorLink      `json:"links,omitempty"`
}

type authorDependency struct {
	Path        string `json:"path"`
	Identity    string `json:"identity,omitempty"`
	Permissions string `json:"permissions,omitempty"`
	Digest      string `json:"digest,omitempty"`
	Absent      bool   `json:"absent,omitempty"`
}

type authorPreview struct {
	Review   string         `json:"review"`
	Archive  string         `json:"archive,omitempty"`
	Proposal authorProposal `json:"proposal"`
}

// A snapshot includes absent paths. A missing key in source is distinct from
// a present, empty file. The same snapshot feeds inspection and all edits.
type authorSnapshot struct {
	directory string
	deps      []authorDependency
	source    map[string]string
}

func (d authorDomain) paths(root *os.Root, id string, input []byte) ([]string, error) {
	var paths []string
	if d.Paths == nil {
		paths = spec.RecordPaths(id)
	} else {
		var err error
		paths, err = d.Paths(root, id, input)
		if err != nil {
			return nil, err
		}
	}
	paths = append(paths, manifest.FileName)
	slices.Sort(paths)
	return slices.Compact(paths), nil
}

func authorRead(root *os.Root, name string) (authorDependency, string, error) {
	dep := authorDependency{Path: name}
	if !authorPath(name) {
		return dep, "", inputError("path", "Expected a canonical project-relative dependency.")
	}
	// Navigation checks only the presence of local resources. Bind their
	// identity and permissions without reading or hashing binary assets.
	resource := strings.HasPrefix(name, "docs/") && !strings.HasSuffix(name, ".md")
	var body []byte
	var info os.FileInfo
	var err error
	if resource {
		info, err = safefs.StatSingleLink(root, name)
	} else {
		body, info, err = safefs.ReadSnapshot(root, name, authorProposalLimit)
	}
	if errors.Is(err, fs.ErrNotExist) {
		dep.Absent = true
		return dep, "", nil
	}
	if err != nil {
		return dep, "", err
	}
	dep.Identity, dep.Permissions = safefs.FileIdentity(info)
	if !resource {
		dep.Digest = manifest.HashContent(body)
	}
	return dep, string(body), nil
}

func captureAuthorSnapshot(root *os.Root, paths []string) (authorSnapshot, error) {
	s := authorSnapshot{source: map[string]string{}}
	identity, err := safefs.ProjectIdentity(root)
	if err != nil {
		return s, err
	}
	s.directory = identity
	for _, name := range paths {
		dep, source, err := authorRead(root, name)
		if err != nil {
			return s, err
		}
		s.deps = append(s.deps, dep)
		if !dep.Absent {
			s.source[name] = source
		}
	}
	return s, nil
}

func authorConflict(name string, changed ...string) error {
	detail := "The dependency could not be confirmed."
	if len(changed) > 0 {
		detail = "Observed differences in " + strings.Join(changed, ", ") + "."
	}
	return &spec.RequirementError{
		Reason: publishStale, Field: name, Changed: changed,
		Detail: detail + " Inspect the current project and reconcile before any new proposal.",
	}
}

// Compare the two observations that stopped publication. Reading again could
// attribute a later edit to this conflict.
func (prior authorDependency) compare(current authorDependency) error {
	if prior == current {
		return nil
	}
	if prior.Path != current.Path {
		return authorConflict("dependency list")
	}
	if prior.Absent != current.Absent {
		return authorConflict(current.Path, "presence")
	}
	var changed []string
	if prior.Digest != current.Digest {
		changed = append(changed, "digest")
	}
	if prior.Identity != current.Identity {
		changed = append(changed, "identity")
	}
	if prior.Permissions != current.Permissions {
		changed = append(changed, "permissions")
	}
	return authorConflict(current.Path, changed...)
}

func (s authorSnapshot) verify(root *os.Root) error {
	identity, err := safefs.ProjectIdentity(root)
	if err != nil || identity != s.directory {
		return authorConflict("project root")
	}
	for _, original := range s.deps {
		current, _, err := authorRead(root, original.Path)
		if err != nil {
			return err
		}
		if err := original.compare(current); err != nil {
			return err
		}
	}
	return nil
}

func (s authorSnapshot) validateFiles(root *os.Root, d authorDomain, p authorProposal) error {
	if len(p.Files) == 0 || len(p.Files) > authorOperations {
		return inputError("path", "Expected between one and 128 changed files.")
	}
	seen := map[string]bool{}
	for i, file := range p.Files {
		if seen[file.Path] || file.Path == manifest.FileName || !slices.ContainsFunc(s.deps, func(v authorDependency) bool { return v.Path == file.Path }) {
			return inputError("path", "Change only distinct, inspected destinations.")
		}
		if d.Paths == nil && (file.Create || file.Path != p.Scope.Destination) {
			return inputError("path", "Edit only the existing dated record. Creation is a separate command.")
		}
		seen[file.Path] = true
		if err := s.checkCandidate(root, &p.Files[i]); err != nil {
			return err
		}
	}
	return nil
}

// A focused read and a dry run must agree about the ability to stage a
// replacement. File ownership alone says nothing about its directory.
// A focused read can still expose the text of a protected draft. Only
// offer edits when the complete set of inputs can be captured unchanged.
func checkDraftAccess(root *os.Root, r spec.Report, target string) error {
	for _, kind := range slices.Sorted(maps.Keys(r.Records)) {
		d := r.Records[kind]
		dep, _, err := authorRead(root, d.Path)
		if err != nil {
			return err
		}
		if dep.Digest != d.Digest {
			return authorConflict(d.Path)
		}
	}
	_, err := statAuthorTarget(root, target)
	return err
}

func statAuthorTarget(root *os.Root, path string) (os.FileInfo, error) {
	if err := safefs.CheckWritable(root, path); err != nil {
		return nil, err
	}
	return safefs.StatForReplacement(root, path)
}

func (s authorSnapshot) checkCandidate(root *os.Root, file *authorFile) error {
	body, exists := s.source[file.Path]
	if exists == file.Create || file.Before != body || !file.Create && file.Before == file.After {
		return authorConflict(file.Path)
	}
	if !utf8.ValidString(file.Before) || !utf8.ValidString(file.After) || strings.IndexByte(file.After, 0) >= 0 {
		return inputError("path", "Author only valid UTF-8 text without NUL bytes.")
	}
	if file.Create {
		permissions, err := safefs.CreationPermissions(root, file.Path, 0o644)
		file.Permissions = permissions
		return err
	}
	info, err := statAuthorTarget(root, file.Path)
	if err != nil {
		return err
	}
	_, file.Permissions = safefs.FileIdentity(info)
	return nil
}

func (d authorDomain) prepare(root *os.Root, s authorSnapshot, id string, input []byte, scope authorScope, save string) (authorPreview, error) {
	var out authorPreview
	plan, err := d.Prepare(s.source, id, input)
	if err != nil {
		return out, err
	}
	p := authorProposal{
		Version: authorVersion, Project: root.Name(), Directory: s.directory,
		ID: id, Kind: d.Kind, Scope: scope, Input: string(input),
		Files: plan.Files, Effects: plan.Effects, Check: plan.Check, Dependencies: slices.Clone(s.deps),
	}
	if err := s.validateFiles(root, d, p); err != nil {
		return out, err
	}
	if err := scope.authorize(p.Files, p.Effects); err != nil {
		return out, err
	}
	for i, file := range p.Files {
		if !file.Create {
			p.Files[i].BeforeDigest = manifest.HashContent([]byte(file.Before))
		}
		p.Files[i].AfterDigest = manifest.HashContent([]byte(file.After))
	}
	out.Proposal, out.Archive = p, save
	out.Review, err = out.reference()
	return out, err
}

// Canonicalize member order even inside typed domain output. After JSON
// transport those objects are maps. Input itself is an exact UTF-8 string,
// so even a selector change that leaves the resulting bytes intact is bound.
func authorJSON(v any) (jsontext.Value, error) {
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	raw := jsontext.Value(body)
	err = raw.Format(jsontext.ReorderRawObjects(true), jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	return raw, err
}

func (v authorPreview) reference() (string, error) {
	v.Review = ""
	body, err := authorJSON(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return "v1-" + base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func marshalAuthorReply(value any, field string, limit int) ([]byte, error) {
	body, err := authorJSON(value)
	if err != nil {
		return nil, err
	}
	body = authorWire(body)
	if len(body) >= limit {
		return nil, authorLimitError(field, limit)
	}
	return append(body, '\n'), nil
}

func exactAuthorJSON(data jsontext.Value, value any) bool {
	expected, err := authorJSON(value)
	return err == nil && data.Format(jsontext.ReorderRawObjects(true), jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true)) == nil && bytes.Equal(data, expected)
}

var errMissingProposal = errors.New("missing proposal: the reviewed effects and receipt cannot be verified. Preserve current work and do not replay")

func decodeAuthorPreview(data []byte, review string) (authorPreview, error) {
	var v authorPreview
	if len(data) == 0 {
		return v, errMissingProposal
	}
	if err := json.Unmarshal(data, &v, json.RejectUnknownMembers(true)); err != nil || !exactAuthorJSON(data, v) {
		return v, inputError("from", "Supply only the complete, unchanged proposal JSON. Keep exit codes and logs separate. This call did not publish.")
	}
	ref, err := v.reference()
	if err != nil || v.Proposal.Version != authorVersion || v.Review != ref || review != ref {
		return v, inputError("review", "The proposal does not match the independent review reference. Preserve the evidence and inspect the original request.")
	}
	// An embedded scope must fit the same limit as --scope. The wire format
	// escapes HTML characters and can be larger than the original JSON.
	scope, err := json.Marshal(v.Proposal.Scope)
	if err != nil {
		return v, err
	}
	if len(scope) > authorScopeLimit {
		return v, authorLimitError("scope", authorScopeLimit)
	}
	return v, nil
}
