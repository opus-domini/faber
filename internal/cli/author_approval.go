package cli

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"

	"github.com/opus-domini/faber/internal/spec"
)

const invalidateOp = "invalidate"
const approveOp = "approve"
const scopeGateHelp = `

Approval is a standalone operation. Supply digest, actor, date and source
for an explicit decision on these exact requirements. Grant approve on
requirements. Inspect the result before publishing. A check is not approval.

To amend an approved FR or NFR, submit one sourced amend with one Changes
target and its full before and after values. Explicitly grant invalidate
for requirements and any approved plan. Confirm the resulting AMD with
the owner's source and the matching replace-text in a single request.
Renew scope approval, review the plan and obtain approval again before
execution. Once execution starts use a new spec.`

func gateCapabilities() []authorCapability {
	scope := requirementCapability(spec.Requirements, approveOp, "digest", "actor", dateField, "source")
	scope.Phase = "pending or awaiting renewal"
	scope.Refusal = "Requires one complete revision and a distinct sourced approval before execution."
	plan := scope
	plan.Role, plan.Command, plan.Subject, plan.Phase = spec.Plan, "plan edit", spec.Plan, "pending or superseded scope"
	plan.Fields = append(plan.Fields, "requirements")
	return []authorCapability{scope, plan}
}

func submittedApproval(input []byte) bool {
	var heads []struct {
		Op string `json:"op"`
	}
	return json.Unmarshal(input, &heads) == nil && len(heads) == 1 && heads[0].Op == approveOp
}

func prepareApproval(snapshot map[string]string, id, kind string, input []byte) (authorPlan, error) {
	var requests []map[string]jsontext.Value
	if err := json.Unmarshal(input, &requests); err != nil || len(requests) != 1 {
		return authorPlan{}, inputError("input", "Submit one approval by itself.")
	}
	fields := requests[0]
	for _, capability := range gateCapabilities() {
		if capability.Subject == kind {
			if err := checkDraftFields(maps.Clone(fields), capability); err != nil {
				return authorPlan{}, err
			}
		}
	}
	var g spec.Approval
	for k, p := range map[string]*string{"digest": &g.Digest, "actor": &g.Actor, dateField: &g.Date, "source": &g.Source, "requirements": &g.Requirements} {
		if v, ok := fields[k]; ok && json.Unmarshal(v, p) != nil {
			return authorPlan{}, inputError(k, "Supply a string.")
		}
	}
	current := spec.InspectSnapshot(id, snapshot)
	source, err := current.PrepareApproval(kind, g)
	if err != nil {
		return authorPlan{}, &spec.RequirementError{Reason: "refused", Detail: err.Error()}
	}
	path := current.Records[kind].Path
	after := maps.Clone(snapshot)
	after[path] = source
	result := spec.InspectSnapshot(id, after)
	gate := result.Approval(kind)
	return authorPlan{Files: []authorFile{{Path: path, Before: snapshot[path], After: source}},
		Effects: []authorEffect{{Op: approveOp, Target: kind, ID: kind, Path: path, Details: gate}},
		Check:   map[string]any{beforeCheck: current.Records[kind].Report, afterCheck: result.Records[kind].Report, "approval": gate}}, nil
}

func observeApproval(snapshot map[string]string, p authorProposal) authorObservation {
	r := spec.InspectSnapshot(p.ID, snapshot)
	d := r.Records[p.Kind]
	g := r.Approval(p.Kind)
	status := authorUnknown
	if d.Valid() {
		status = draftDifferent
		if len(p.Files) == 1 && d.Digest == p.Files[0].AfterDigest && g.State == "approved" {
			status = authorMatches
		}
	}
	return authorObservation{OK: d.Valid() && g.State == "approved", Check: d.Report, Effects: []authorObservedEffect{{Status: status, Details: g}}}
}
