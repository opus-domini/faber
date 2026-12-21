package cli

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	roundKey        = "round"
	addFinding      = "add-finding"
	withdrawFinding = "withdraw-finding"
)

const reviewEditHelp = `Edit one pending evaluation as the independent reviewer. Use review show
--index and review show --round EVAL-002 --item AC-01 to inspect fields.
Supply round in each operation and selector {"round":"EVAL-002"} in every
grant. Except for add-finding, set old to the exact value from show,
including "" for a template slot.

  set-field         target the field name. Set date, phase or revision,
                    or set or clear summary, verification, findings or next.
  set-result        target an AC id. Supply status PASS, FAIL, MISSING or
                    DEFERRED and evidence explaining the conclusion.
  set-decision      target an earlier open REV id. Supply status RESOLVED,
                    PARTIAL or OPEN and evidence.
  add-finding       target REV. Supply title, severity and evidence. No old.
  set-finding       supply the new finding's id, title, severity and evidence.
                    Preserve the title and severity if the heading is linked.
  withdraw-finding  target an unreferenced new finding. Authorize retire on the
                    same id to keep its number in the review preamble.
  complete          target the round. Give the explicit verdict APPROVED,
                    CHANGES_REQUESTED or BLOCKED. All sections must be ready.
                    An open BLOCKER requires BLOCKED. CHANGES_REQUESTED needs
                    an open MAJOR or at least two open structural MINOR findings.
                    APPROVED excludes open MAJOR findings and FAIL or MISSING results.

Cite events and prior evaluations through sources, an array of distinct EV
or earlier EVAL IDs. Keep their Markdown links out of evidence and prose.
Authorize Uncites for removed links, then Cites for each supplied ID.
Grant index once on the round for completion or changed index metadata.
With a current index, pending results, decisions and findings leave it
unchanged. Omit the index grant for those edits. A role declaration cannot
establish independence or supply a missing reviewer judgment.`

const reviewEditExamples = `  faber review show <id> --round EVAL-002 --item REV-001 --json

  Example input for a result
  [{"op":"set-result","round":"EVAL-002","id":"AC-01","old":"","status":"PASS","evidence":"The expired hold was released.","sources":["EV-003"]}]

  faber review edit <id> --input - --scope '<scope>' --dry-run --json
  faber review edit <id> --from - --review <reference> --json
  faber review reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json`

func reviewDomain() authorDomain {
	return authorDomain{Kind: spec.Review, Role: spec.Review, Help: reviewEditHelp, Example: reviewEditExamples, Prepare: prepareReview, Observe: observeReview}
}

func reviewCapabilities() []authorCapability {
	var ops []authorCapability
	add := func(subject, action string, fields ...string) {
		c := authorCapability{Role: spec.Review, Command: reviewEditCommand, Subject: subject, Action: action, Fields: append([]string{roundKey}, fields...), Selector: []string{roundKey}, Phase: "pending", Refusal: "Only the independent reviewer may change the last pending evaluation. Require the exact old value and authorize generated index and retirement changes."}
		c.Generated = []string{indexAction}
		switch {
		case action == addFinding:
			c.Refusal = "Only the independent reviewer may add a finding in the last pending evaluation. Omit old. Authorize each citation and any required index update."
			c.Relations = []string{citesRelation}
		case action == withdrawFinding:
			c.Generated = []string{draftRetire, indexAction}
			c.Relations = []string{uncitesRelation}
		case slices.Contains(fields, "sources?"):
			c.Relations = []string{uncitesRelation, citesRelation}
		}
		ops = append(ops, c)
	}
	for _, field := range []string{dateField, phaseField, revisionField} {
		add(field, "set-field", "field", "old", "text")
	}
	for _, field := range []string{"summary", "verification", "findings", "next"} {
		add(field, "set-field", "field", "old", "text", "sources?")
	}
	add("AC", "set-result", "id", "old", statusField, "evidence", "sources?")
	add(findingSubject, "set-decision", "id", "old", statusField, "evidence", "sources?")
	add(findingSubject, addFinding, "title", "severity", "evidence", "sources?")
	add(findingSubject, "set-finding", "id", "old", "title", "severity", "evidence", "sources?")
	add(findingSubject, withdrawFinding, "id", "old")
	add(evaluationSubject, "complete", "old", "verdict")
	return ops
}

// Validate presence separately from decoding. Empty old is a deliberate
// assertion about a draft slot and must not be implied by an omitted key.
func decodeReviewInput(input []byte) ([]spec.ReviewOperation, error) {
	var raw []map[string]jsontext.Value
	var ops []spec.ReviewOperation
	if err := json.Unmarshal(input, &ops, json.RejectUnknownMembers(true)); err != nil {
		return nil, inputError("input", "Supply only the named review fields with their declared types.")
	}
	if err := json.Unmarshal(input, &raw); err != nil {
		return nil, inputError("input", "Supply review operations.")
	}
	capabilities := reviewCapabilities()
	for i, op := range ops {
		c := slices.IndexFunc(capabilities, func(c authorCapability) bool {
			return op.Op == c.Action && (op.Op != "set-field" || c.Subject == op.Field)
		})
		if c < 0 {
			return nil, inputError("op", "Choose an operation and a field listed by review edit --help.")
		}
		delete(raw[i], "op")
		for _, field := range capabilities[c].Fields {
			name, optional := strings.CutSuffix(field, "?")
			if _, ok := raw[i][name]; !ok && !optional {
				problem := inputError(name, "Supply every required field, including an explicit old value for a replacement.")
				problem.Index = &i
				return nil, problem
			}
			delete(raw[i], name)
		}
		if len(raw[i]) > 0 || !authorLabel(op.Round) || slices.Contains(capabilities[c].Fields, "id") && !authorLabel(op.ID) {
			return nil, inputError("input", "Name the evaluation and supply only the fields for this operation.")
		}
	}
	return ops, nil
}

func prepareReview(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	ops, err := decodeReviewInput(input)
	if err != nil {
		return authorPlan{}, err
	}
	before := spec.InspectSnapshot(id, snapshot)
	d := before.Records[spec.Review]
	result, changes, err := before.PrepareReview(ops)
	if err != nil {
		return authorPlan{}, err
	}
	file := authorFile{Path: d.Path, Before: snapshot[d.Path], After: result}
	next := maps.Clone(snapshot)
	next[d.Path] = result
	after := spec.InspectSnapshot(id, next)
	if before.Records[spec.Execution].State != after.Records[spec.Execution].State {
		return authorPlan{}, inputError("review", "A finding must not change the validity of existing execution evidence.")
	}
	plan := authorPlan{Files: []authorFile{file}, Check: map[string]any{"before": d.Report, "after": after.Records[spec.Review].Report}}
	for _, change := range changes {
		e := authorEffect{Op: change.Op, Target: change.Target, ID: change.ID, Path: d.Path, Selector: map[string]string{roundKey: change.Round}, Details: change}
		for _, link := range change.Links {
			e.Links = append(e.Links, authorLink{Relation: link.Relation, ID: link.ID})
		}
		plan.Effects = append(plan.Effects, e)
	}
	return plan, nil
}

func observeReview(snapshot map[string]string, p authorProposal) (authorObservation, error) {
	if len(p.Files) != 1 || len(p.Effects) == 0 {
		return authorObservation{}, inputError("proposal", "Expected one reviewed file and its effects.")
	}
	round := p.Effects[0].Selector[roundKey]
	d := spec.InspectSnapshot(p.ID, snapshot).Records[spec.Review]
	out := authorObservation{Check: d.Report, OK: d.Valid(), Effects: make([]authorObservedEffect, len(p.Effects))}
	current, err := d.ReviewValues(round)
	if err != nil {
		// The check is available even when the fields are ambiguous.
		return out, nil
	}
	expected := maps.Clone(snapshot)
	expected[d.Path] = p.Files[0].After
	want, err := spec.InspectSnapshot(p.ID, expected).Records[spec.Review].ReviewValues(round)
	if err != nil {
		return out, nil
	}
	present := slices.ContainsFunc(d.Evaluations, func(e spec.Evaluation) bool { return e.ID == round })
	for i, e := range p.Effects {
		if d.ConflictingID(e.ID) {
			continue
		}
		f, ok := current[e.ID]
		value := authorObservedEffect{Status: reviewEffectStatus(e.Op, f, want[e.ID], ok, present)}
		for _, link := range e.Links {
			status := reviewLinkStatus(f, link, present && (ok || e.Op == withdrawFinding))
			value.Links = append(value.Links, status)
		}
		out.Effects[i] = value
	}
	return out, nil
}

func reviewLinkStatus(f spec.ReviewField, link authorLink, canVerifyRemoval bool) string {
	present, exact := f.Citation(link.ID)
	if link.Relation == uncitesRelation {
		if !canVerifyRemoval {
			return authorUnknown
		}
		if !present {
			return authorMatches
		}
		return authorMismatch
	}
	if !present {
		return authorMissing
	}
	if !exact {
		return authorMismatch
	}
	return authorMatches
}

// A reservation survives independently of the evaluation. Without that
// evaluation it cannot establish withdrawal of the selected finding.
func reviewEffectStatus(op string, f, want spec.ReviewField, found, round bool) string {
	switch {
	case op == withdrawFinding && !round:
		return authorUnknown
	case op == withdrawFinding && (!found || f.Kind == "reservation"):
		return authorMatches
	case !found:
		return authorMissing
	case op == "complete" && !f.Complete:
		return authorPartial
	case f.Kind == want.Kind && f.Source == want.Source && f.Hidden == want.Hidden:
		return authorMatches
	default:
		return authorMismatch
	}
}
