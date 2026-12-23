package spec

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
)

// ChoiceEdit records a sourced question, decision or amendment. Only
// supersession and confirmation select a predecessor by ID.
type ChoiceEdit struct {
	Op          string   `json:"op"`
	ID          string   `json:"id,omitempty"`
	Actor       string   `json:"actor"`
	Date        string   `json:"date"`
	Source      string   `json:"source"`
	Title       string   `json:"title,omitempty"`
	For         string   `json:"for,omitempty"`
	DelegatedTo string   `json:"delegated_to,omitempty"`
	Impact      string   `json:"impact,omitempty"`
	Suggested   string   `json:"suggested,omitempty"`
	Affects     []string `json:"affects,omitempty"`
	Scope       string   `json:"scope,omitempty"`
	Answers     []string `json:"answers,omitempty"`
	Defers      []string `json:"defers,omitempty"`
	RevisitWhen string   `json:"revisit_when,omitempty"`
	Changes     []string `json:"changes,omitempty"`
	Before      string   `json:"before,omitempty"`
	After       string   `json:"after,omitempty"`
	Why         string   `json:"why,omitempty"`
	Alternative string   `json:"alternative,omitempty"`
}

// ChoiceChange is an in-memory proposal for one record. Links contains
// only new outgoing declarations. The caller controls approval and writing.
type ChoiceChange struct {
	Source   string
	ID       string
	Target   string
	Links    []ChoiceLink
	Selector map[string]string
}

const (
	askChoice       = "ask"
	answerChoice    = "answer"
	deferChoice     = "defer"
	supersedeChoice = "supersede"
	amendChoice     = "amend"
	confirmChoice   = "confirm"
	amendmentKind   = "AMD"
)

func (op ChoiceEdit) family() string {
	switch op.Op {
	case askChoice:
		return "Q"
	case "decide", answerChoice, deferChoice, supersedeChoice:
		return decisionKind
	case amendChoice, confirmChoice:
		return amendmentKind
	}
	return ""
}

func (op ChoiceEdit) validate(kind string) error {
	family := op.family()
	if family == "" || kind != Requirements && (kind != Plan || family != decisionKind) {
		return fmt.Errorf("unsupported choice operation for %s", kind)
	}
	if op.Actor == "" || op.Source == "" || !choiceDate(op.Date, "") {
		return fmt.Errorf("supply actor, date (YYYY-MM-DD) and source")
	}
	if err := op.checkValues(); err != nil {
		return err
	}
	if err := op.checkFields(family); err != nil {
		return err
	}
	return op.checkSubject(family)
}

func (op ChoiceEdit) checkSubject(family string) error {
	if op.Op == confirmChoice || op.Op == supersedeChoice {
		if !strings.HasPrefix(op.ID, family+"-") || !retiredIDs[Requirements].MatchString(op.ID) {
			return fmt.Errorf("select a %s entry by its exact ID", family)
		}
	} else if op.ID != "" {
		return fmt.Errorf("omit id when adding a new entry")
	}
	return op.checkOperation(family)
}

func (op ChoiceEdit) checkOperation(family string) error {
	switch family {
	case "Q":
		if (op.For == "") == (op.DelegatedTo == "") || op.DelegatedTo != "" && op.DelegatedTo != "Plan" {
			return fmt.Errorf("name who should answer or delegate to Plan")
		}
	case decisionKind:
		return op.checkDecision()
	case amendmentKind:
		if op.Op == amendChoice && (len(op.Changes) == 0 || op.Before == "" || op.After == "" || op.Before == op.After) {
			return fmt.Errorf("an amendment needs changed IDs and distinct before and after statements")
		}
	}
	return nil
}

func (op ChoiceEdit) checkValues() error {
	for _, value := range []string{op.Actor, op.Source, op.Title, op.For, op.Impact, op.Suggested,
		op.Scope, op.RevisitWhen, op.Before, op.After, op.Why, op.Alternative} {
		if value != "" && (!singleLine(value) || !utf8.ValidString(value) || markdown.HasComment(value)) {
			return fmt.Errorf("use one visible line per choice field, without comments or placeholders")
		}
	}
	for _, ids := range [][]string{op.Answers, op.Defers, op.Changes, op.Affects} {
		if ids != nil && len(ids) == 0 {
			return fmt.Errorf("omit unused relations or supply at least one ID")
		}
		for _, id := range ids {
			if !retiredIDs[Requirements].MatchString(id) {
				return fmt.Errorf("supply each relationship as a separate, exact ID")
			}
		}
	}
	return nil
}

func (op ChoiceEdit) checkFields(family string) error {
	switch {
	case (op.Op == confirmChoice) != (op.Title == ""):
		return fmt.Errorf("supply a title only when adding an entry")
	case (op.Op == askChoice || op.Op == amendChoice) != (op.Impact != ""):
		return fmt.Errorf("supply impact only for questions and amendments")
	case (family == decisionKind || op.Op == amendChoice) != (op.Why != ""):
		return fmt.Errorf("supply why only for decisions and amendments")
	case op.Op != askChoice && (op.For != "" || op.DelegatedTo != "" || op.Suggested != ""):
		return fmt.Errorf("only questions have an assignment or suggestion")
	}
	return op.checkExtraFields(family)
}

func (op ChoiceEdit) checkExtraFields(family string) error {
	switch {
	case family == amendmentKind && op.Affects != nil:
		return fmt.Errorf("amendments use changes")
	case op.Op != amendChoice && (op.Changes != nil || op.Before != "" || op.After != ""):
		return fmt.Errorf("only a new amendment can declare a change")
	case family != decisionKind && (op.Scope != "" || op.Answers != nil || op.Defers != nil || op.RevisitWhen != "" || op.Alternative != ""):
		return fmt.Errorf("only decisions can set scope, weigh an alternative or resolve a question")
	}
	return nil
}

func (op ChoiceEdit) checkDecision() error {
	if op.Scope == "" && len(op.Affects) == 0 {
		return fmt.Errorf("name the scope or affected declarations")
	}
	if op.Op != supersedeChoice && ((op.Op == answerChoice) != (len(op.Answers) != 0) || (op.Op == deferChoice) != (len(op.Defers) != 0)) {
		return fmt.Errorf("provide answers for answer and defers for defer")
	}
	if len(op.Defers) != 0 && (len(op.Answers) != 0 || op.RevisitWhen == "") {
		return fmt.Errorf("keep answers and deferrals separate and include revisit_when with deferrals")
	}
	return nil
}

// The existing reader resolves only local decision links and delegated
// questions in a plan. Never copy the outcome back to the requirements.
func (op ChoiceEdit) declaration(kind, id string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "#### %s\n\n**%s**\n\n", id, op.Title)
	field := func(label, value string) {
		if value != "" {
			fmt.Fprintf(&b, "- **%s** %s\n", label, value)
		}
	}
	paragraph := func(label, value string) {
		if value != "" {
			fmt.Fprintf(&b, "\n**%s** %s\n", label, value)
		}
	}
	switch op.family() {
	case "Q":
		field("For", op.For)
		field(delegated, op.DelegatedTo)
		writeChoiceLinks(&b, kind, affects, op.Affects)
		field(askedBy, op.Actor)
		field(choiceDateField, op.Date)
		field(sourceField, op.Source)
		paragraph("Impact", op.Impact)
		paragraph("Suggested", op.Suggested)
	case decisionKind:
		if op.Op == supersedeChoice {
			writeChoiceLinks(&b, kind, replaces, []string{op.ID})
		}
		writeChoiceLinks(&b, kind, answers, op.Answers)
		writeChoiceLinks(&b, kind, defers, op.Defers)
		writeChoiceLinks(&b, kind, affects, op.Affects)
		field("Scope", op.Scope)
		field("Decided by", op.Actor)
		field(choiceDateField, op.Date)
		field(sourceField, op.Source)
		paragraph("Why", op.Why)
		paragraph(alternative, op.Alternative)
		paragraph(revisit, op.RevisitWhen)
	case amendmentKind:
		writeChoiceLinks(&b, kind, changes, op.Changes)
		field(proposedBy, op.Actor)
		field("Changed", op.Date)
		field(proposalSource, op.Source)
		field(confirmation, "Pending")
		paragraph("Before", op.Before)
		paragraph("After", op.After)
		paragraph("Why", op.Why)
		paragraph("Impact", op.Impact)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func writeChoiceLinks(b *strings.Builder, kind, relation string, ids []string) {
	if len(ids) == 0 {
		return
	}
	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = id
		if choiceStart.MatchString(id) {
			path := ""
			if kind == Plan && strings.HasPrefix(id, "Q-") {
				path = "requirements.md"
			}
			targets[i] = "[" + id + "](" + path + "#" + strings.ToLower(id) + ")"
		}
	}
	fmt.Fprintf(b, "- %s %s\n", relation, strings.Join(targets, ", "))
}
