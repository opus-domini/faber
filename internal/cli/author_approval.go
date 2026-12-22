package cli

import (
	"encoding/json/v2"
	"slices"
)

const invalidateOp = "invalidate"
const amendmentHelp = `

A person approves the scope with faber approve. A passing check is not
approval.

To amend an approved FR or NFR, submit one sourced amend with one Changes
target and its full before and after values. Explicitly grant invalidate
for requirements and any approved plan. Confirm the resulting AMD with
the owner's source and the matching replace-text in a single request.
Renew scope approval, review the plan and obtain approval again before
execution. Once execution starts use a new spec.`

// refuseApproval stops a request that carries a decision. A person takes it
// with a command of its own, and no batch of edits can include it.
func refuseApproval(id string, input []byte) error {
	type operation struct {
		Op string `json:"op"`
	}
	var ops []operation
	// The editors explain input that is not an array of operations.
	if json.Unmarshal(input, &ops) == nil && slices.Contains(ops, operation{"approve"}) {
		return inputError("op", "No edit can approve a record. The person who decides runs `faber approve "+id+"`.")
	}
	return nil
}
