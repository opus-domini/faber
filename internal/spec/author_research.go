package spec

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

const (
	draftREF    = "REF"
	draftTASK   = "TASK"
	draftVAL    = "VAL"
	draftLink   = "link"
	draftUnlink = "unlink"
	draftRemove = "remove"
)

// DraftEdit selects a narrative or declaration in one research or plan record.
// The command checks exact field presence against its operation catalog.
type DraftEdit struct {
	Op         string   `json:"op"`
	Kind       string   `json:"kind,omitempty"`
	As         string   `json:"as,omitempty"`
	ID         string   `json:"id,omitempty"`
	Field      string   `json:"field,omitempty"`
	Name       string   `json:"name,omitempty"`
	Parent     string   `json:"parent,omitempty"`
	Old        string   `json:"old,omitempty"`
	New        string   `json:"new,omitempty"`
	Text       string   `json:"text,omitempty"`
	Target     string   `json:"target,omitempty"`
	Source     string   `json:"source,omitempty"`
	Revision   string   `json:"revision,omitempty"`
	Claim      string   `json:"claim,omitempty"`
	Limitation string   `json:"limitation,omitempty"`
	Impacts    []string `json:"impacts,omitempty"`
	Criteria   []string `json:"criteria,omitempty"`
}

// DraftEligibility checks the whole read set, including empty execution and
// review files. Approval and authority are separate publication conditions.
func (r Report) DraftEligibility(kind string) error {
	if err := r.checkDraftDependencies(kind); err != nil {
		return err
	}
	if kind == Plan {
		return r.allowPlanEdit()
	}
	return nil
}

func (r Report) checkDraftDependencies(kind string) error {
	if !slices.Contains([]string{Plan, Research}, kind) {
		return fmt.Errorf("unsupported draft %q", kind)
	}
	for _, name := range []string{Review, Execution, Research, Requirements, Plan} {
		d := r.Records[name]
		switch {
		case d == nil:
			return fmt.Errorf("unknown %s dependency", name)
		case d.State == markdown.Absent:
			if name == kind || kind == Plan && name == Requirements {
				return fmt.Errorf("missing %s.md", name)
			}
		case name == Review || kind == Plan && name == Execution:
			return fmt.Errorf("%s.md is protected because %s.md exists", kind, name)
		case !draftReadable(d):
			return fmt.Errorf("unknown %s.md dependencies (%s)", name, d.State)
		case kind == Plan && name == Requirements && !d.Valid():
			return fmt.Errorf("check requirements before editing a plan")
		}
	}
	return nil
}

func (r Report) allowPlanEdit() error {
	if err := r.requireApproval(Requirements); err != nil {
		return err
	}
	state := r.Approval(Plan).State
	if state != GatePending && state != GateReopened {
		return fmt.Errorf("the approval of plan.md is %s, so plan edit is closed. With an instruction from the owner, change the Markdown and decide again with `faber approve %s`", state, r.ID)
	}
	return nil
}

func draftReadable(d *Document) bool {
	return d != nil && inspectable(d) && utf8.Valid(d.source) && bytes.IndexByte(d.source, 0) < 0 && manifest.HashContent(d.source) == d.Digest
}

// PrepareDraft computes one exact edit without changing the supplied report.
// Like PrepareChoice, it returns a whole record and just the changed links.
func (r Report) PrepareDraft(kind string, op DraftEdit) (ChoiceChange, error) {
	if err := r.DraftEligibility(kind); err != nil {
		return ChoiceChange{}, err
	}
	fields, err := r.DraftFields(kind)
	if err != nil {
		return ChoiceChange{}, err
	}
	d := r.Records[kind]
	var result ChoiceChange
	switch op.Op {
	case sectionSet, sectionClear:
		if op.Op == sectionSet && op.New == "" || op.Op == sectionClear && op.New != "" {
			return ChoiceChange{}, fmt.Errorf("set-section requires a new value and clear-section takes none")
		}
		result.ID, result.Target = op.Field, op.Field
		result.Source, err = d.replaceNarrative(kind, op.Field, op.Old, op.New)
	case fieldSet, fieldClear:
		result, err = d.setDesignField(kind, op, fields)
	case "add":
		result, err = d.addDraftItem(kind, op)
	case "complete", "replace", draftRemove, draftLink, draftUnlink:
		result, err = d.changeDraftItem(kind, op, fieldByID(fields, op.ID))
	default:
		return ChoiceChange{}, fmt.Errorf("unsupported %s edit", kind)
	}
	if err != nil {
		return ChoiceChange{}, err
	}
	if result.Source == string(d.source) {
		return ChoiceChange{}, fmt.Errorf("expected a change to %s", result.ID)
	}
	return r.verifyDraft(kind, op, fields, result)
}

func (r Report) verifyDraft(kind string, op DraftEdit, before []DraftField, result ChoiceChange) (ChoiceChange, error) {
	files := map[string]string{}
	for _, d := range r.Records {
		if d.State != markdown.Absent {
			files[d.Path] = d.Source()
		}
	}
	files[r.Records[kind].Path] = result.Source
	next := InspectSnapshot(r.ID, files)
	if err := next.DraftEligibility(kind); err != nil {
		for _, name := range []string{kind, Requirements, Plan} {
			if d := next.Records[name]; !inspectable(d) && len(d.Issues) > 0 {
				return ChoiceChange{}, fmt.Errorf("%s L%d: %s", name, d.Issues[0].Line, d.Issues[0].Message)
			}
		}
		return ChoiceChange{}, err
	}
	after, err := next.DraftFields(kind)
	if err != nil {
		return ChoiceChange{}, err
	}
	selected, err := editedField(after, result.ID, op)
	if err != nil {
		return ChoiceChange{}, err
	}
	if err := verifyDraftFields(before, after, *selected, op); err != nil {
		return ChoiceChange{}, err
	}
	old := fieldByID(before, result.ID)
	if old == nil {
		old = &DraftField{}
	}
	result.Links = changedDraftLinks(old.Links, selected.Links)
	if !r.Records[kind].citationsMatch(next.Records[kind], result.Links, false) {
		return ChoiceChange{}, fmt.Errorf("the edit would change other research citations")
	}
	return result, nil
}

// editedField finds what an edit left behind. A cleared field leaves nothing,
// so only its removal is verified.
func editedField(after []DraftField, id string, op DraftEdit) (*DraftField, error) {
	f := fieldByID(after, id)
	switch {
	case op.Op == fieldClear && f == nil:
		return &DraftField{ID: id}, nil
	case op.Op == fieldClear:
		return nil, fmt.Errorf("could not clear %s", id)
	case f == nil || f.Retired != (op.Op == draftRemove):
		return nil, fmt.Errorf("could not locate the edited %s", id)
	}
	return f, nil
}

func verifyDraftFields(before, after []DraftField, selected DraftField, op DraftEdit) error {
	expected := len(before)
	for _, f := range before {
		if f.ID == selected.ID {
			continue
		}
		if other := fieldByID(after, f.ID); other == nil || other.Parent != f.Parent || other.Block != f.Block || other.Kind != f.Kind {
			return fmt.Errorf("edit would also change %s", f.ID)
		}
	}
	switch {
	case op.Op == fieldClear:
		expected--
	case fieldByID(before, selected.ID) == nil:
		expected++
	}
	if len(after) != expected {
		return fmt.Errorf("edit would change the number of declarations unexpectedly")
	}
	return verifyDraftValue(selected, op)
}

func verifyDraftValue(selected DraftField, op DraftEdit) error {
	if selected.Hidden {
		return fmt.Errorf("the edited %s is not visible in the document", selected.ID)
	}
	switch op.Op {
	case sectionSet, sectionClear:
		if strings.ReplaceAll(selected.Text, "\r\n", "\n") != op.New {
			return fmt.Errorf("the new section was not read back exactly")
		}
	case draftLink, draftUnlink:
		if hasDraftTarget(selected.Links, op.Target) != (op.Op == draftLink) {
			return fmt.Errorf("could not verify link to %s", op.Target)
		}
	case fieldSet:
		if selected.Text != op.New {
			return fmt.Errorf("the new value of %s was not read back exactly", selected.ID)
		}
	case fieldClear, draftRemove:
		// The absence or the reservation was checked above.
	default:
		text, err := op.draftText(selected.Kind)
		if err != nil || selected.Text != text || op.Op == "add" && (selected.Kind != op.Kind || selected.Parent != op.Parent) {
			return fmt.Errorf("could not verify the edited declaration %s", selected.ID)
		}
	}
	return nil
}

func hasDraftTarget(links []ChoiceLink, id string) bool {
	return slices.ContainsFunc(links, func(l ChoiceLink) bool { return l.ID == id })
}

func changedDraftLinks(before, after []ChoiceLink) []ChoiceLink {
	var changes []ChoiceLink
	for _, edge := range slices.Concat(before, after) {
		if edge.Relation != citesReference && hasDraftTarget(before, edge.ID) != hasDraftTarget(after, edge.ID) && !hasDraftTarget(changes, edge.ID) {
			changes = append(changes, edge)
		}
	}
	return append(changes, changedCitations(before, after)...)
}

func (op DraftEdit) draftText(family string) (string, error) {
	if family == draftREF {
		for _, value := range []string{op.Source, op.Revision, op.Claim, op.Limitation} {
			if !visibleLine(value) {
				return "", fmt.Errorf("supply a source, revision or date, claim and limitation, each on one visible line")
			}
		}
		return "**Source** " + op.Source + " · **Revision** " + op.Revision + " · **Claim** " + op.Claim + " · **Limitation** " + op.Limitation, nil
	}
	if !visibleLine(op.Text) {
		return "", fmt.Errorf("supply one visible line for %s", family)
	}
	return op.Text, nil
}

func (d *Document) draftID(prefix string) (string, error) {
	var high uint64
	for key := range d.identities {
		part, ok := strings.CutPrefix(key, numericID(prefix))
		if !ok || strings.Contains(part, ".") {
			continue
		}
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil || n == math.MaxUint64 {
			return "", fmt.Errorf("no larger %s ID available", prefix)
		}
		high = max(high, n)
	}
	return fmt.Sprintf("%s%02d", prefix, high+1), nil
}

func insertDraftBlock(source []byte, at int, body string) string {
	text := gap(source[:at]) + body
	if at != len(source) {
		text += "\n\n"
	} else if bytes.HasSuffix(source, []byte("\n")) {
		text += "\n"
	}
	return string(source[:at]) + ending(source, text) + string(source[at:])
}
