package cli

import (
	"maps"

	"github.com/opus-domini/faber/internal/spec"
)

// Compare the selected values and links at the current revision. Replaying
// would hide surviving edits once the plan acquires an execution record.
func observeDraft(snapshot map[string]string, proposal authorProposal) (authorObservation, error) {
	now := spec.InspectSnapshot(proposal.ID, snapshot)
	after := maps.Clone(snapshot)
	for _, file := range proposal.Files {
		after[file.Path] = file.After
	}
	want := spec.InspectSnapshot(proposal.ID, after)
	check := now.Records[proposal.Kind]
	observation := authorObservation{OK: check.Valid(), Check: check.Report}
	current, err := now.DraftFields(proposal.Kind)
	expected, wantErr := want.DraftFields(proposal.Kind)
	for _, effect := range proposal.Effects {
		entry := authorObservedEffect{Status: authorUnknown}
		if err == nil && wantErr == nil && !check.ConflictingID(effect.ID) {
			entry = inspectDraftEffect(effect, draftByID(current, effect.ID), draftByID(expected, effect.ID))
		}
		observation.Effects = append(observation.Effects, entry)
	}
	return observation, nil
}

func draftByID(fields []spec.DraftField, id string) *spec.DraftField {
	for i := range fields {
		if fields[i].ID == id {
			return &fields[i]
		}
	}
	return nil
}

func inspectDraftEffect(effect authorEffect, actual, expected *spec.DraftField) authorObservedEffect {
	entry := authorObservedEffect{Status: inspectDraftValue(effect, actual, expected), Details: actual}
	if entry.Status == authorMatches && actual == nil {
		for range effect.Links {
			entry.Links = append(entry.Links, authorMatches)
		}
		return entry
	}
	citations := observedCitationChanges(effect, actual, expected)
	for _, link := range effect.Links {
		status := inspectDraftLink(link, actual, expected, citations)
		entry.Links = append(entry.Links, status)
		if status != authorMatches && (effect.Op == linkDraftItem || effect.Op == unlinkDraftItem) {
			entry.Status = status
		}
	}
	return entry
}

func inspectDraftValue(effect authorEffect, actual, expected *spec.DraftField) string {
	if actual == nil || expected == nil {
		return inspectAbsentValue(effect, actual, expected)
	}
	switch {
	case actual.Kind != expected.Kind || actual.Parent != expected.Parent || actual.Hidden != expected.Hidden:
		return draftDifferent
	case effect.Op == linkDraftItem || effect.Op == unlinkDraftItem:
		return authorMatches
	case actual.Text != expected.Text:
		return draftDifferent
	case (effect.Op == addDraftItem || actual.Kind == draftDecision) && actual.Block != expected.Block:
		return draftDifferent
	default:
		return authorMatches
	}
}

// inspectAbsentValue reads an effect whose value the file or the reviewed
// result does not hold.
func inspectAbsentValue(effect authorEffect, actual, expected *spec.DraftField) string {
	cleared := effect.Op == clearDraftField && expected == nil
	switch {
	case cleared && actual == nil:
		return authorMatches
	case cleared:
		return draftDifferent
	case expected == nil:
		return authorUnknown
	// Absence of the declaration and presence of the reservation
	// are independent effects. Report a lost reservation separately.
	case effect.Op == removeDraftItem && expected.Retired:
		return authorMatches
	default:
		return authorMissing
	}
}

// Recover the prior counts from the reviewed result and its declared
// changes. An existing occurrence cannot prove an additional citation.
func observedCitationChanges(effect authorEffect, actual, expected *spec.DraftField) map[string]int {
	if actual == nil || expected == nil {
		return nil
	}
	counts := map[string]int{}
	// Declaration edits select the opening line only. A sibling note can
	// cite the same source, and each revision has its own line numbers.
	declaration := effect.Op == addDraftItem || effect.Op == completeDraftItem || effect.Op == replaceDraftItem
	count := func(field *spec.DraftField, delta int) {
		for _, l := range field.Links {
			if l.Relation == citesRelation && (!declaration || l.Line == field.Line) {
				counts[l.ID] += delta
			}
		}
	}
	count(actual, 1)
	count(expected, -1)
	for _, l := range effect.Links {
		switch l.Relation {
		case citesRelation:
			counts[l.ID]++
		case uncitesRelation:
			counts[l.ID]--
		}
	}
	return counts
}

func inspectDraftLink(link authorLink, actual, expected *spec.DraftField, citations map[string]int) string {
	if expected == nil {
		return authorUnknown
	}
	if actual == nil {
		return authorMissing
	}
	switch link.Relation {
	case citesRelation:
		if citations[link.ID] <= 0 {
			return authorMissing
		}
		citations[link.ID]--
		return authorMatches
	case uncitesRelation:
		if citations[link.ID] >= 0 {
			return draftDifferent
		}
		citations[link.ID]++
		return authorMatches
	}
	found := observeLink(actual.Links, link)
	if observeLink(expected.Links, link) == authorMatches {
		return found
	}
	if found == authorMissing {
		return authorMatches
	}
	return draftDifferent
}
