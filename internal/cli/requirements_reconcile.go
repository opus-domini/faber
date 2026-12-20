package cli

import (
	"encoding/json/v2"
	"maps"
	"slices"

	"github.com/opus-domini/faber/internal/spec"
)

// Compare addressed objects against the reviewed result. Replaying an edit
// here would hide surviving effects after approval, reordering or a new plan.
func observeRequirements(snapshot map[string]string, proposal authorProposal) (authorObservation, error) {
	if len(proposal.Effects) == 1 && proposal.Effects[0].Op == approveOp {
		return observeApproval(snapshot, proposal), nil
	}
	current := spec.InspectSnapshot(proposal.ID, snapshot)
	expected := maps.Clone(snapshot)
	for _, file := range proposal.Files {
		expected[file.Path] = file.After
	}
	want := spec.InspectSnapshot(proposal.ID, expected)
	check := current.Records[spec.Requirements]
	out := authorObservation{OK: check.Valid(), Check: check.Report}
	changes, err := reviewedRequirements(proposal.Effects)
	if err != nil {
		return out, err
	}
	for i, found := range current.ObserveRequirements(want, changes) {
		effect := proposal.Effects[i]
		entry := authorObservedEffect{Status: found.Status, Links: found.Links}
		if found.Field != nil {
			entry.Details = found.Field
		} else if found.Item != nil {
			entry.Details = found.Item
		}
		if effect.Op == invalidateOp {
			entry = observeInvalidation(current, want, effect.ID, proposal.Dependencies)
		}
		out.Effects = append(out.Effects, entry)
	}
	return out, nil
}

func observeInvalidation(current, want spec.Report, id string, deps []authorDependency) authorObservedEffect {
	now := current.Approval(id)
	entry := authorObservedEffect{Status: draftDifferent, Details: now}
	if id == spec.Requirements && now.State == "proposed" && now == want.Approval(spec.Requirements) {
		entry.Status = authorMatches
	}
	// The amendment only writes requirements. A different plan can
	// also be stale, so compare the exact reviewed dependency.
	plan := current.Records[spec.Plan]
	if id == spec.Plan && now.State == "stale" && slices.ContainsFunc(deps, func(dep authorDependency) bool {
		return dep.Path == plan.Path && dep.Digest == plan.Digest && !dep.Absent
	}) {
		entry.Status = authorMatches
	}
	return entry
}

// Details travel through JSON as an open value. Recover the resolved changes
// including response text and example rows, without decoding the input again.
func reviewedRequirements(effects []authorEffect) ([]spec.RequirementChange, error) {
	changes := make([]spec.RequirementChange, len(effects))
	for i, e := range effects {
		c := &changes[i]
		if e.Op != draftRetire && e.Op != invalidateOp {
			body, err := json.Marshal(e.Details)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(body, c); err != nil {
				return nil, err
			}
		}
		c.ID, c.Op, c.Selector = e.ID, e.Op, e.Selector
	}
	return changes, nil
}

func observeLink(links []spec.ChoiceLink, want authorLink) string {
	if slices.ContainsFunc(links, func(l spec.ChoiceLink) bool {
		return l.ID == want.ID && l.Relation == want.Relation
	}) {
		return authorMatches
	}
	return authorMissing
}
