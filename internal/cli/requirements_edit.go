package cli

import (
	"errors"
	"io"
	"maps"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
)

var errResponseDelivery = errors.New("response delivery failed")

const requirementsEditHelp = `Inspect the dated requirements with requirements show --index, --item ID or
--section NAME. Read version --json for every operation and selector.
Supply one JSON array on stdin even for one operation. Use the requirements
role and specs/<id>/requirements.md as the scope destination. Compare the
resolved selectors and effects with the original instruction.

  add           G or NG with text, FR or NFR with text and optional goals,
                RISK with text, IMP with text and optional area and sources,
                AC with title, covers and a relative Markdown body. Start steps
                at column one. Faber adds the two spaces under the assigned ID.
                Grant the family in scope. Use optional as (lowercase name) and
                refer to @name. Declare Supports, Covers or Sourced from links.
  replace-text  id, old, new. Match one unique literal in editable prose.
                Set exact in the scope grant to the authorized replacement.
                Its decoded UTF-8 bytes must match new, including punctuation.
  replace-cell  AC id, outline, column, old, new. For a named row include
                where with one other column and its exact value. In scope
                use selector outline, column, key and value. Omit the key
                only for a unique whole value without a named row.

  set-section, clear-section, set-track, set-no-impacts, clear-no-impacts
                Select a named field and supply old (empty for initial content).
  complete, set-area, clear-area, move, link, unlink, remove
                Preserve IDs. Removing a declaration requires a retire grant.
  add-response, replace-response, remove-response, link-response, unlink-response
                Address one Mitigation or Check under its risk.
  replace-scenario, replace-step, replace-example
                Name the scenario and exact prior content. Keep example keys.
  ask, decide, answer, defer, supersede, amend, confirm
                Record only explicitly sourced decisions with actor and date.

The original request must authorize the actual content. A matching scope
cannot establish that an author understood the request or holds a role.`

const requirementsExamples = `  faber requirements show <id> --index --json
  faber requirements show <id> --item FR-01 --json
  faber requirements show <id>

  Choose one request for stdin and verify its targets.
  [{"op":"add","kind":"G","text":"Use one deadline."}]
  [{"op":"add","kind":"FR","as":"expiry","goals":["G-01"],"text":"Reject expired bookings."},{"op":"add","kind":"AC","covers":["@expiry"],"title":"Deadline","body":"- When I pay after expiry\n- Then payment is refused"}]
  [{"op":"replace-text","id":"FR-03","old":"behavior checks","new":"behavioral checks"}]
  [{"op":"replace-cell","id":"AC-10","outline":"Reject an invalid edit","column":"reason","where":{"edit":"NG-1"},"old":"malformed ID","new":"malformed identifier"}]
  [{"op":"replace-cell","id":"AC-01","outline":"Check the example before and after an error","column":"error","old":"an unknown reference","new":"an unknown criterion reference"}]

  faber requirements edit <id> --input - --scope '<scope>' --dry-run --json
  faber requirements edit <id> --from - --review <reference> --json
  faber requirements reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json`

func requirementsDomain() authorDomain {
	return authorDomain{Kind: spec.Requirements, Role: spec.Requirements,
		Help: requirementsEditHelp + scopeGateHelp, Example: requirementsExamples,
		Prepare: prepareRequirements, Observe: observeRequirements}
}

func newRequirementsEditCmd() *cobra.Command {
	return newAuthorEditCmd(requirementsDomain())
}

func newRequirementsReconcileCmd() *cobra.Command {
	return newAuthorReconcileCmd(requirementsDomain())
}

func prepareRequirements(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	if submittedApproval(input) {
		return prepareApproval(snapshot, id, spec.Requirements, input)
	}
	ops, err := decodeRequirementsInput(input)
	if err != nil {
		return authorPlan{}, err
	}
	r := spec.InspectSnapshot(id, snapshot)
	edit, err := r.PrepareRequirements(ops)
	if err != nil {
		return authorPlan{}, err
	}
	file := authorFile{Path: edit.Path, Before: snapshot[edit.Path], After: edit.Result()}
	check := r.Records[spec.Requirements].Report
	next := maps.Clone(snapshot)
	next[edit.Path] = file.After
	result := spec.InspectSnapshot(id, next).Records[spec.Requirements].Report
	plan := authorPlan{Files: []authorFile{file}, Check: map[string]any{beforeCheck: check, afterCheck: result}}
	for _, c := range edit.Changes {
		e := authorEffect{Op: c.Op, Target: c.ID, ID: c.ID, As: c.As, Path: edit.Path, Details: c, Selector: c.Selector}
		if c.Op == "add" {
			e.Target = c.Kind
		} else if c.Target != "" {
			e.Target = c.Target
		}
		for _, link := range c.Effects {
			e.Links = append(e.Links, authorLink{Relation: link.Relation, ID: link.ID})
		}
		if c.Cell != nil {
			e.Selector = map[string]string{"outline": c.Cell.Outline, "column": c.Cell.Column}
			for k, v := range c.Cell.Where {
				e.Selector["key"], e.Selector["value"] = k, v
			}
		}
		plan.Effects = append(plan.Effects, e)
		if c.Op == "remove" {
			plan.Effects = append(plan.Effects, authorEffect{Op: "retire", ID: c.ID, Target: c.ID, Path: edit.Path})
		}
	}
	if len(ops) > 0 && ops[0].Op == amendOp {
		for _, subject := range []string{spec.Requirements, spec.Plan} {
			if prior := r.Approval(subject); prior.State == "approved" {
				plan.Effects = append(plan.Effects, authorEffect{Op: invalidateOp, Target: subject, ID: subject, Path: edit.Path, Details: prior})
			}
		}
	}
	return plan, nil
}

// No second envelope can repair a damaged stream. The write may already
// have succeeded when the process learns the reader has disappeared.
func deliverRequirements(w io.Writer, data []byte) error {
	n, err := w.Write(data)
	if err != nil || n != len(data) {
		return errResponseDelivery
	}
	return nil
}
