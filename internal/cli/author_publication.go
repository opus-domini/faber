package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

type authorReceipt struct {
	Type    string         `json:"type"`
	Version int            `json:"version"`
	Review  string         `json:"review"`
	Origin  string         `json:"origin"`
	ID      string         `json:"id"`
	Kind    string         `json:"kind"`
	Files   []authorResult `json:"files"`
	OK      bool           `json:"ok"`
}

type authorResult struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

const (
	authorSaved   = "saved"
	authorFailed  = "failed"
	authorStale   = "stale"
	authorPending = "pending"

	// Keep failure reports bounded, including when a filesystem error
	// quotes a long path. Reserve the longest alternative before writing.
	publishFailed     = "could_not_publish_destination"
	publishPermission = "permission_check_failed"
	publishStale      = "stale_dependency"
	publishPrefix     = "saved_file_changed"
)

func (v authorPreview) receipt(saved int) authorReceipt {
	p := v.Proposal
	receipt := authorReceipt{Type: "receipt", Version: p.Version, Review: v.Review, Origin: p.Scope.Origin, ID: p.ID, Kind: p.Kind, OK: saved == len(p.Files)}
	for i, f := range p.Files {
		result := authorResult{Path: f.Path, Before: f.BeforeDigest, After: f.AfterDigest, Status: authorPending}
		switch {
		case i < saved:
			result.Status = authorSaved
		case i == saved:
			result.Status, result.Reason = authorFailed, publishFailed
		}
		receipt.Files = append(receipt.Files, result)
	}
	return receipt
}

func (a authorArgs) readInput(cmd *cobra.Command) ([]byte, authorScope, error) {
	var scope authorScope
	if a.from == "-" {
		body, err := readAuthorStdin(cmd.InOrStdin(), "proposal", authorProposalLimit)
		return body, scope, err
	}
	if a.from != "" {
		return nil, scope, nil
	}
	scope, err := parseAuthorScope(a.scope)
	if err != nil {
		return nil, scope, err
	}
	body, err := readAuthorStdin(cmd.InOrStdin(), "input", authorInputLimit)
	return body, scope, err
}

// Finish consuming stdin before acquiring the project lock. Never hold the
// lock while delivering output or try a second write after a lost reply.
func runAuthorEdit(cmd *cobra.Command, d authorDomain, id string, a authorArgs) error {
	body, scope, err := a.readInput(cmd)
	if err != nil {
		return err
	}
	var reply []byte
	var failed bool
	err = withWriter(cmd, a.dryRun, func(root *os.Root) error {
		var archive authorDependency
		var submitted authorPreview
		if a.from != "" {
			var err error
			submitted, archive, err = a.load(root, body)
			if err != nil {
				return err
			}
			p := submitted.Proposal
			if err := p.address(root, id, d); err != nil {
				return err
			}
			scope, body, a.save = p.Scope, []byte(p.Input), submitted.Archive
		}
		v, guard, err := d.inspectAuthor(root, id, body, scope, a.save, submitted)
		if err != nil {
			return err
		}
		guard.archive = archive
		text := !asJSON(cmd)
		var wire []byte
		wire, err = d.preflight(v, guard.snapshot, text)
		if err != nil {
			return err
		}
		reply, err = formatAuthorReply(v, wire, text, "proposal", authorProposalLimit)
		if err != nil {
			return err
		}
		if err := guard.verify(); err != nil {
			return err
		}
		if a.from != "" {
			reply, failed, err = guard.publish(v, text)
			return err
		}
		if a.save != "" {
			return saveAuthorArchive(root, a.save, wire, guard.verify)
		}
		return nil
	})
	if errors.Is(err, safefs.ErrWriterBusy) {
		return &spec.RequirementError{Reason: "draft_locked", Detail: "Another writer is active. Wait for termination and reconcile before deciding what remains."}
	}
	if err != nil {
		return err
	}
	if err := deliverRequirements(cmd.OutOrStdout(), reply); err != nil {
		return err
	}
	if failed {
		return faber.ErrCheckFailed
	}
	return nil
}

func (p authorProposal) address(root *os.Root, id string, d authorDomain) error {
	if p.Project != root.Name() || p.ID != id || p.Kind != d.Kind {
		return inputError("from", "Use the reviewed project, command and destination.")
	}
	return d.checkScope(id, p.Scope)
}

type authorGuard struct {
	root     *os.Root
	domain   authorDomain
	id       string
	input    []byte
	snapshot authorSnapshot
	archive  authorDependency
}

func (d authorDomain) inspectAuthor(root *os.Root, id string, input []byte, scope authorScope, save string, submitted authorPreview) (authorPreview, authorGuard, error) {
	var empty authorPreview
	g := authorGuard{root: root, domain: d, id: id, input: input}
	if err := d.checkScope(id, scope); err != nil {
		return empty, g, err
	}
	if len(input) > authorInputLimit {
		return empty, g, authorLimitError("input", authorInputLimit)
	}
	if err := validateAuthorJSON(input, "input", '['); err != nil {
		return empty, g, err
	}
	paths, err := d.paths(root, id, input)
	if err != nil {
		return empty, g, err
	}
	g.snapshot, err = captureAuthorSnapshot(root, paths)
	if err != nil {
		return empty, g, err
	}
	if submitted.Review != "" {
		if err := g.snapshot.compare(submitted.Proposal); err != nil {
			return empty, g, err
		}
	}
	if _, err := manifest.Parse([]byte(g.snapshot.source[manifest.FileName])); err != nil {
		return empty, g, err
	}
	v, err := d.prepare(root, g.snapshot, id, input, scope, save)
	if err != nil {
		return empty, g, err
	}
	if submitted.Review != "" && v.Review != submitted.Review {
		return empty, g, inputError("from", "The regenerated effects differ. Review the current project before proceeding.")
	}
	return v, g, nil
}

func (s authorSnapshot) compare(p authorProposal) error {
	if s.directory != p.Directory {
		return authorConflict("project root")
	}
	if len(s.deps) != len(p.Dependencies) {
		return authorConflict("dependency list")
	}
	for i, dep := range s.deps {
		if err := p.Dependencies[i].compare(dep); err != nil {
			return err
		}
	}
	return nil
}

func (g authorGuard) verify() error {
	if g.archive.Path != "" {
		_, now, err := readAuthorArchive(g.root, g.archive.Path)
		if err != nil || now != g.archive {
			return authorConflict(g.archive.Path)
		}
	}
	if g.domain.Paths != nil {
		paths, err := g.domain.paths(g.root, g.id, g.input)
		if err != nil {
			return err
		}
		if !slices.EqualFunc(paths, g.snapshot.deps, func(path string, dep authorDependency) bool { return path == dep.Path }) {
			return authorConflict("dependency list")
		}
	}
	return g.snapshot.verify(g.root)
}

// Publication is atomic per file. After the first confirmed destination,
// preserve each successful prefix and report what remains without replay.
func (g authorGuard) publish(v authorPreview, text bool) ([]byte, bool, error) {
	files := v.Proposal.Files
	saved := 0
	failure, reason := authorFailed, publishFailed
	for _, f := range files {
		if err := g.write(f); err != nil {
			if len(files) == 1 {
				return nil, true, err
			}
			var problem *spec.RequirementError
			switch {
			case errors.As(err, &problem) && problem.Reason == publishStale:
				reason = publishStale
				if problem.Field == f.Path {
					failure = authorStale
				}
			case errors.Is(err, errDestinationPermissions), errors.Is(err, os.ErrPermission):
				reason = publishPermission
			}
			break
		}
		saved++
		if saved < len(files) {
			dep, _, err := authorRead(g.root, f.Path)
			if err != nil || dep.Digest != f.AfterDigest || dep.Permissions != f.Permissions {
				reason = publishPrefix
				break
			}
			for i, prior := range g.snapshot.deps {
				if prior.Path == f.Path {
					g.snapshot.deps[i] = dep
				}
			}
		}
	}
	receipt := v.receipt(saved)
	if !receipt.OK {
		receipt.Files[saved].Status, receipt.Files[saved].Reason = failure, reason
	}
	reply, err := boundedAuthorReply(receipt, text, "receipt", authorReceiptLimit)
	return reply, saved != len(files), err
}

var errDestinationPermissions = errors.New("cannot preserve destination permissions")

func (g authorGuard) write(f authorFile) error {
	if f.Create {
		return safefs.CreateFileIf(g.root, f.Path, []byte(f.After), func() error {
			permissions, err := safefs.CreationPermissions(g.root, f.Path, 0o644)
			if err != nil {
				return fmt.Errorf("%w: %w", errDestinationPermissions, err)
			}
			if permissions != f.Permissions {
				return authorConflict(f.Path, "permissions")
			}
			return g.verify()
		})
	}
	info, err := statAuthorTarget(g.root, f.Path)
	if err != nil {
		return fmt.Errorf("%w: %w", errDestinationPermissions, err)
	}
	if _, permissions := safefs.FileIdentity(info); permissions != f.Permissions {
		return authorConflict(f.Path, "permissions")
	}
	if err := safefs.WriteFileAtomicIf(g.root, f.Path, []byte(f.After), info.Mode().Perm(), g.verify); err != nil {
		return fmt.Errorf("publish %s: %w", f.Path, err)
	}
	return nil
}
