package spec

import (
	"bytes"
	"slices"

	"github.com/opus-domini/faber/internal/markdown"
)

// RequirementsObservation describes one current inspection. Neither the
// document nor a receipt can establish who wrote it or whether a writer exited.
type RequirementsObservation struct {
	Record
	markdown.Report
	Before                string                 `json:"before"`
	After                 string                 `json:"after"`
	MatchesBase           bool                   `json:"matches_base"`
	MatchesReviewedResult bool                   `json:"matches_reviewed_result"`
	CheckOK               bool                   `json:"check_ok"`
	Effects               []RequirementEffect    `json:"effects"`
	Difference            *RequirementDifference `json:"difference,omitempty"`
}

// RequirementEffect compares a whole declaration at its reviewed ID. Missing
// from the index does not rule out a move or an equivalent change elsewhere.
type RequirementEffect struct {
	ID     string           `json:"id"`
	Op     string           `json:"op"`
	Status string           `json:"status"`
	Item   *RequirementItem `json:"item,omitempty"`
}

// RequirementDifference is the range between the first and last differing
// lines. Keep intervening lines and original endings, including a missing LF.
type RequirementDifference struct {
	Line     int    `json:"line"`
	Reviewed string `json:"reviewed"`
	Current  string `json:"current"`
}

// ReconcileRequirements rebuilds the original preview in memory. The caller
// must compare it with the saved preview before reporting any observations.
func (r Report) ReconcileRequirements(base []byte, ops []RequirementOperation) (RequirementsEdit, RequirementsObservation, error) {
	original := r.requirementsSnapshot(base)
	preview, err := original.PrepareRequirements(RequirementsRequest{
		ID: r.ID, Before: original.Records[Requirements].Digest, Preview: true, Operations: ops,
	})
	if err != nil {
		return RequirementsEdit{}, RequirementsObservation{}, err
	}
	current, err := r.draftIndex()
	if err != nil {
		return RequirementsEdit{}, RequirementsObservation{}, err
	}
	return preview, current.observe(preview, base), nil
}

func (current *draftIndex) observe(preview RequirementsEdit, base []byte) RequirementsObservation {
	d := current.doc
	result := RequirementsObservation{
		Record: preview.Record, Report: d.Report, Before: preview.Before, After: preview.After,
		MatchesBase: bytes.Equal(d.source, base), MatchesReviewedResult: bytes.Equal(d.source, preview.data),
		CheckOK: d.Valid(),
	}
	if !result.MatchesReviewedResult {
		result.Difference = requirementDifference(preview.data, d.source)
	}
	for _, c := range preview.Changes {
		e := RequirementEffect{ID: c.ID, Op: c.Op, Status: "unknown"}
		// Invalid structure can make an ID ambiguous or hide its links.
		if d.State == markdown.Recognized || d.State == markdown.Partial {
			e.Status = "missing_from_index"
			if item := current.byID[c.ID]; item != nil {
				e.Item = &item.RequirementItem
				e.Status = c.observedStatus(e.Item)
			}
		}
		result.Effects = append(result.Effects, e)
	}
	return result
}

func (c RequirementChange) observedStatus(item *RequirementItem) string {
	if !item.Complete || item.Links == nil {
		return "unknown"
	}
	// Unrelated insertions may move the declaration and its links together.
	sameLinks := slices.EqualFunc(c.Links, item.Links, func(a, b ChoiceLink) bool {
		return a.ID == b.ID && a.Relation == b.Relation
	})
	if item.Block == c.expected && sameLinks {
		return "matches"
	}
	return "different"
}

func requirementDifference(reviewed, current []byte) *RequirementDifference {
	i := 0
	for i < min(len(reviewed), len(current)) && reviewed[i] == current[i] {
		i++
	}
	start := bytes.LastIndexByte(reviewed[:i], '\n') + 1
	line := 1 + bytes.Count(reviewed[:start], []byte("\n"))
	a, b := reviewed[start:], current[start:]
	n := 0
	for n < min(len(a), len(b)) && a[len(a)-1-n] == b[len(b)-1-n] {
		n++
	}
	for n > 0 && (n < len(a) && a[len(a)-1-n] != '\n' || n < len(b) && b[len(b)-1-n] != '\n') {
		n--
	}
	return &RequirementDifference{Line: line, Reviewed: string(a[:len(a)-n]), Current: string(b[:len(b)-n])}
}
