package cli

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

const (
	authorUnknown        = "unknown"
	authorTerminated     = "terminated"
	authorMatches        = "matches"
	authorMismatch       = "mismatch"
	authorMissing        = "missing"
	authorPartial        = "partial"
	authorUnknownReceipt = "unverified"
	authorEvidenceLimit  = "The current bytes establish neither authorship nor writer termination. An outside editor can race publication. If termination is unconfirmed, wait for the original writer. Preserve surviving changes and ask for a decision before any repair or retry. Do not replay."
)

type authorReconciliation struct {
	Version       int                  `json:"version"`
	Review        string               `json:"review"`
	Kind          string               `json:"kind"`
	ID            string               `json:"id"`
	Origin        string               `json:"origin,omitempty"`
	WriterStatus  string               `json:"writer_status"`
	MayStillWrite bool                 `json:"may_still_write"`
	Receipt       string               `json:"receipt"`
	Files         []authorCurrent      `json:"files"`
	Changed       []string             `json:"changed_dependencies,omitempty"`
	Effects       []authorEffectResult `json:"effects"`
	Check         any                  `json:"check"`
	CheckOK       bool                 `json:"check_ok"`
	Unavailable   string               `json:"unavailable,omitempty"`
	EvidenceLimit string               `json:"evidence_limit"`
	OK            bool                 `json:"ok"`
}

type authorCurrent struct {
	Path             string `json:"path"`
	Digest           string `json:"digest"`
	Absent           bool   `json:"absent"`
	PermissionsMatch bool   `json:"permissions_match"`
	MatchesBase      bool   `json:"matches_base"`
	MatchesReviewed  bool   `json:"matches_reviewed_result"`
}

type authorEffectResult struct {
	Op       string             `json:"op"`
	Target   string             `json:"target"`
	ID       string             `json:"id,omitempty"`
	Path     string             `json:"path"`
	Selector map[string]string  `json:"selector,omitempty"`
	Status   string             `json:"status"`
	Links    []authorLinkResult `json:"links,omitempty"`
	Details  any                `json:"details,omitempty"`
}

type authorLinkResult struct {
	Relation string `json:"relation"`
	ID       string `json:"id"`
	Status   string `json:"status"`
}

func newAuthorReconcileCmd(d authorDomain) *cobra.Command {
	var a authorArgs
	var status, receipt string
	cmd := &cobra.Command{
		Use: "reconcile <id>", Short: "Inspect the writer evidence and current effects without writing",
		Long: "Resubmit the complete proposal and the independent reference. Pass an observed\n" +
			"exit code separately from the receipt. If this writer has demonstrably ended\n" +
			"but its exit code was lost, use terminated. Otherwise use unknown while\n" +
			"termination is uncertain. Neither value proves a successful publication.\n" +
			"A free lock or matching bytes cannot establish the writer's status.\n" +
			"Read each effect, link, check and path before deciding what remains.\n" +
			"Exit 0 requires a successful writer, consistent receipt, matching effects and\n" +
			"a passing structural check. Never replay after a lost reply.",
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			if d.Role == spec.Review && a.from != "" && a.from != "-" {
				return inputError("from", "Only stdin can supply a review proposal. Use --from -.")
			}
			if a.from == "" || a.review == "" {
				return inputError("from", "Without --from and --review the request and effects cannot be verified. Do not replay.")
			}
			if status != authorUnknown && status != authorTerminated {
				n, err := strconv.ParseUint(status, 10, 8)
				if err != nil || strconv.FormatUint(n, 10) != status {
					return inputError("writer-status", "Use the observed exit code from 0 to 255, terminated for a confirmed end without a code, or unknown.")
				}
			}
			if len(receipt) > authorReceiptLimit {
				return authorLimitError("receipt", authorReceiptLimit)
			}
			return reconcileAuthor(cmd, d, args[0], a, status, receipt)
		},
	}
	addReviewedFlags(cmd, &a, d.Role)
	cmd.Flags().StringVar(&status, "writer-status", authorUnknown, "Observed exit code, terminated without a known code, or unknown if the writer may still run")
	cmd.Flags().StringVar(&receipt, "receipt", "", "Complete JSON writer response with type receipt, if available")
	return cmd
}

func reconcileAuthor(cmd *cobra.Command, d authorDomain, id string, a authorArgs, status, receipt string) error {
	data, _, err := a.readInput(cmd)
	if err != nil {
		return err
	}
	var report authorReconciliation
	err = readProject(cmd, func(root *os.Root) error {
		v, _, err := a.load(root, data)
		if errors.Is(err, errMissingProposal) {
			report = newAuthorReport(id, d.Kind, a.review, status, authorUnknownReceipt)
			report.Unavailable = err.Error()
			return nil
		}
		if err != nil {
			return err
		}
		p := v.Proposal
		if err := p.address(root, id, d); err != nil {
			return err
		}
		report = newAuthorReport(id, d.Kind, a.review, status, v.compareReceipt(receipt))
		s, err := d.recoverySnapshot(root, p)
		if err != nil {
			report.unavailable(p)
			return nil
		}
		if s.directory != p.Directory {
			return authorConflict("project root")
		}
		report.inspect(d, p, s)
		return nil
	})
	if err != nil {
		return err
	}
	reply, err := boundedAuthorReply(report, !asJSON(cmd), "recovery", authorRecoveryLimit)
	if err != nil {
		return err
	}
	if err := deliverRequirements(cmd.OutOrStdout(), reply); err != nil {
		return err
	}
	if !report.OK {
		return faber.ErrCheckFailed
	}
	return nil
}

func (d authorDomain) recoverySnapshot(root *os.Root, p authorProposal) (authorSnapshot, error) {
	paths, err := d.recoveryPaths(root, p)
	if err != nil {
		return authorSnapshot{}, err
	}
	s, err := captureAuthorSnapshot(root, paths)
	if err != nil {
		return authorSnapshot{}, err
	}
	if d.Paths != nil {
		current, err := d.recoveryPaths(root, p)
		if err != nil || !slices.Equal(paths, current) {
			return authorSnapshot{}, authorConflict("dependency list")
		}
	}
	return s, s.verify(root)
}

// Discovery alone cannot establish absence. An ADR can still be on disk
// after a rename or a change to the marked catalog in the sidebar.
func (d authorDomain) recoveryPaths(root *os.Root, p authorProposal) ([]string, error) {
	paths, err := d.paths(root, p.ID, []byte(p.Input))
	if err != nil {
		return nil, err
	}
	for _, f := range p.Files {
		if slices.Contains(paths, f.Path) {
			continue
		}
		if d.Kind != adrKind || !portal.IsDecisionTarget(p.ID, f.Path) ||
			!slices.ContainsFunc(p.Dependencies, func(dep authorDependency) bool { return dep.Path == f.Path }) {
			return nil, inputError("path", "Cannot check an unrecognized destination.")
		}
		paths = append(paths, f.Path)
	}
	slices.Sort(paths)
	return paths, nil
}

func (v authorPreview) compareReceipt(raw string) string {
	if raw == "" {
		return authorMissing
	}
	var receipt authorReceipt
	if err := json.Unmarshal([]byte(raw), &receipt, json.RejectUnknownMembers(true)); err != nil {
		return authorMismatch
	}
	saved := 0
	for _, f := range receipt.Files {
		if f.Status == authorSaved {
			saved++
		}
	}
	expected := v.receipt(saved)
	if saved < len(expected.Files) && saved < len(receipt.Files) {
		f := receipt.Files[saved]
		switch f.Reason {
		case publishPrefix:
			if saved == 0 {
				return authorMismatch
			}
			expected.Files[saved].Reason = f.Reason
		case publishStale:
			if f.Status == authorStale {
				expected.Files[saved].Status = authorStale
			}
			expected.Files[saved].Reason = f.Reason
		case publishPermission:
			expected.Files[saved].Reason = f.Reason
		}
	}
	if !exactAuthorJSON([]byte(raw), expected) {
		return authorMismatch
	}
	if saved != len(v.Proposal.Files) {
		return authorPartial
	}
	return authorMatches
}

func newAuthorReport(id, kind, review, status, receipt string) authorReconciliation {
	return authorReconciliation{Version: authorVersion, Review: review, ID: id, Kind: kind, WriterStatus: status,
		MayStillWrite: status == authorUnknown, Receipt: receipt, EvidenceLimit: authorEvidenceLimit}
}

func (r *authorReconciliation) inspect(d authorDomain, p authorProposal, s authorSnapshot) {
	r.Origin = p.Scope.Origin
	all := r.comparePaths(p, s)
	observation, err := d.Observe(s.source, p)
	if err != nil || len(observation.Effects) != len(p.Effects) {
		r.unavailable(p)
		if errors.Is(err, errMovedDecision) {
			r.Unavailable = "Inspect the original files and the sidebar before repair because " + err.Error() + "."
		}
		return
	}
	r.Check, r.CheckOK = observation.Check, observation.OK
	effects := r.compareEffects(p, observation.Effects)
	r.OK = all && effects && len(r.Changed) == 0 && r.CheckOK && r.WriterStatus == "0" && r.Receipt == authorMatches
}

func (r *authorReconciliation) comparePaths(p authorProposal, s authorSnapshot) bool {
	all := true
	for _, f := range p.Files {
		body, exists := s.source[f.Path]
		current := authorCurrent{Path: f.Path, Absent: !exists, MatchesBase: !exists && f.Create}
		if exists {
			current.Digest = manifest.HashContent([]byte(body))
			current.PermissionsMatch = slices.ContainsFunc(s.deps, func(dep authorDependency) bool {
				return dep.Path == f.Path && dep.Permissions != "" && dep.Permissions == f.Permissions
			})
			current.MatchesBase = !f.Create && current.PermissionsMatch && body == f.Before
			current.MatchesReviewed = current.PermissionsMatch && body == f.After
		}
		r.Files = append(r.Files, current)
		all = all && current.MatchesReviewed
	}
	for _, dep := range p.Dependencies {
		if !slices.ContainsFunc(p.Files, func(f authorFile) bool { return f.Path == dep.Path }) && !slices.Contains(s.deps, dep) {
			r.Changed = append(r.Changed, dep.Path)
		}
	}
	// Catalog membership can grow without changing any previously known file.
	for _, dep := range s.deps {
		if !slices.ContainsFunc(p.Dependencies, func(prior authorDependency) bool { return prior.Path == dep.Path }) {
			r.Changed = append(r.Changed, dep.Path)
		}
	}
	return all
}

func (r *authorReconciliation) unavailable(p authorProposal) {
	r.Unavailable = "Unable to inspect one consistent revision. Effects and structural check are unknown."
	r.compareEffects(p, make([]authorObservedEffect, len(p.Effects)))
}

func (r *authorReconciliation) compareEffects(p authorProposal, observed []authorObservedEffect) bool {
	match := true
	for i, e := range p.Effects {
		o := observed[i]
		if o.Status == "" {
			o.Status = authorUnknown
		}
		item := authorEffectResult{Op: e.Op, Target: e.Target, ID: e.ID, Path: e.Path, Selector: e.Selector, Status: o.Status, Details: o.Details}
		match = match && o.Status == authorMatches && len(o.Links) == len(e.Links)
		for j, l := range e.Links {
			status := authorUnknown
			if j < len(o.Links) && o.Links[j] != "" {
				status = o.Links[j]
			}
			item.Links = append(item.Links, authorLinkResult{Relation: l.Relation, ID: l.ID, Status: status})
			match = match && status == authorMatches
		}
		r.Effects = append(r.Effects, item)
	}
	return match
}

// Inspect the actual base, each published prefix and the final projection
// before attempting the first write. A later outside edit can enlarge a
// report, but no reviewed state may be too large to recover.
func (d authorDomain) preflight(v authorPreview, s authorSnapshot, text bool) ([]byte, error) {
	reply, err := marshalAuthorReply(v, "proposal", authorProposalLimit)
	if err != nil {
		return nil, err
	}
	// A single failed write returns an error. For multiple files a failure on
	// the first path has the longest receipt (all other paths pending).
	saved := 0
	if len(v.Proposal.Files) == 1 {
		saved = 1
	}
	if _, err := boundedAuthorReply(v.receipt(saved), text, "receipt", authorReceiptLimit); err != nil {
		return nil, err
	}
	s.source = maps.Clone(s.source)
	s.deps = slices.Clone(s.deps)
	// The longest JSON status is terminated. Text also prints a warning
	// about pending publication when termination is unknown.
	status := authorTerminated
	if text {
		status = authorUnknown
	}
	p := v.Proposal
	for i := 0; i <= len(p.Files); i++ {
		if i > 0 {
			f := p.Files[i-1]
			s.source[f.Path] = f.After
			if f.Create {
				for j := range s.deps {
					if s.deps[j].Path == f.Path {
						s.deps[j].Permissions = f.Permissions
					}
				}
			}
		}
		report := newAuthorReport(p.ID, p.Kind, v.Review, status, authorMismatch)
		report.inspect(d, p, s)
		if _, err := boundedAuthorReply(report, text, "recovery", authorRecoveryLimit); err != nil {
			return nil, err
		}
		if i == len(p.Files) && !report.allEffectsMatch() {
			return nil, fmt.Errorf("cannot reconcile every projected effect and link. Inspect the requested change")
		}
	}
	return reply, nil
}

func (r authorReconciliation) allEffectsMatch() bool {
	for _, e := range r.Effects {
		if e.Status != authorMatches {
			return false
		}
		for _, l := range e.Links {
			if l.Status != authorMatches {
				return false
			}
		}
	}
	return r.Unavailable == ""
}
