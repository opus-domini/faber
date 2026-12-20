package cli

import (
	"slices"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	amendmentSubject        = "AMD"
	referenceSubject        = "REF"
	findingSubject          = "REV"
	phaseField              = "phase"
	statusField             = "status"
	taskSubject             = "TASK"
	adrEditCommand          = "adr edit"
	reviewEditCommand       = "review edit"
	researchEditCommand     = "research edit"
	planEditCommand         = "plan edit"
	requirementsEditCommand = "requirements edit"
	riskSubject             = "RISK"
	closureSubject          = "CLOSE"
	summaryField            = "summary"
	alternativesField       = "alternatives"
	contextField            = "context"
	impactSubject           = "IMP"
	finalSubject            = "FINAL"
	validationSubject       = "VAL"
	consequencesField       = "consequences"
	createRecordAction      = "new"
	absentPhase             = "absent"
	indexAction             = "index"
	dateField               = "date"
	revisionField           = "revision"
	uncitesRelation         = "Uncites"
	beforeCheck             = "before"
	afterCheck              = "after"
	decideOp                = "decide"
	supersedeOp             = "supersede"
	deferOp                 = "defer"
	answerOp                = "answer"
	oldField                = "old"
	citesRelation           = "Cites"
)

// The command list establishes availability. These entries distinguish what
// a particular version can do within the same command, without project I/O.
type authorCatalog struct {
	Limits     authorBounds       `json:"limits"`
	Operations []authorCapability `json:"operations"`
}

type authorCapability struct {
	Role      string   `json:"role"`
	Command   string   `json:"command"`
	Subject   string   `json:"subject"`
	Action    string   `json:"action"`
	Phase     string   `json:"phase"`
	Fields    []string `json:"fields,omitempty"`
	Exact     string   `json:"exact,omitempty"`
	Selector  []string `json:"selector,omitempty"`
	Relations []string `json:"relations,omitempty"`
	Refusal   string   `json:"refusal"`
	Generated []string `json:"generated,omitempty"`
	Default   bool     `json:"default"`
}

type draftAction struct {
	role, command, action string
}

// These recommendations affect discovery only. The editor still requires
// an independent grant for each effect, including links and generated work.
var draftDefaults = map[draftAction][]string{
	{spec.Requirements, requirementsEditCommand, addDraftItem}:       {"G", "NG", "FR", nonFunctional, impactSubject, riskSubject},
	{spec.Requirements, requirementsEditCommand, completeDraftItem}:  {"G", "NG", "FR", nonFunctional, impactSubject, riskSubject},
	{spec.Requirements, requirementsEditCommand, textOperation}:      {"G", "NG", "AC", impactSubject, riskSubject},
	{spec.Requirements, requirementsEditCommand, "set-area"}:         {impactSubject},
	{spec.Requirements, requirementsEditCommand, moveOp}:             {impactSubject},
	{spec.Requirements, requirementsEditCommand, addResponseOp}:      {riskSubject},
	{spec.Requirements, requirementsEditCommand, replaceResponseOp}:  {riskSubject},
	{spec.Requirements, requirementsEditCommand, "replace-scenario"}: {"AC"},
	{spec.Requirements, requirementsEditCommand, "replace-step"}:     {"AC"},
	{spec.Requirements, requirementsEditCommand, cellOperation}:      {"AC"},
	{spec.Requirements, requirementsEditCommand, "replace-example"}:  {"AC"},
	{spec.Requirements, requirementsEditCommand, setDraftSection}: {
		"problem", contextField, "goals", "non-goals", "functional", "non-functional", "criteria",
		"impact-context", "risks", "choices", "challenge", "scope", "rules",
	},
	{spec.Research, "research edit", setDraftSection}:   {"question", "comparison", "recommendation", "challenge"},
	{spec.Research, "research edit", addDraftItem}:      {"REF"},
	{spec.Research, "research edit", completeDraftItem}: {"REF"},
	{spec.Plan, planEditCommand, setDraftSection}:       {summaryField, "strategy", "decisions", "docs", "challenge"},
	{spec.Plan, planEditCommand, addDraftItem}:          {"M", taskSubject, closureSubject, finalSubject},
	{spec.Plan, planEditCommand, completeDraftItem}:     {"M", taskSubject, validationSubject, closureSubject, finalSubject},
	{spec.Plan, planEditCommand, replaceDraftItem}:      {"M", taskSubject, validationSubject, closureSubject, finalSubject},
	{spec.Review, "review edit", "set-field"}:           {summaryField, "verification", "findings", "next"},
	{docsRole, "adr edit", setADRField}:                 {contextField, "decision", alternativesField, consequencesField},
	{previewRole, "preview prepare", createOp}:          {mockupTarget},
}

func authorCapabilities() authorCatalog {
	a := authorCatalog{Limits: authorLimits(), Operations: recordCapabilities()}
	a.Operations = append(a.Operations, requirementsCapabilities()...)
	a.Operations = append(a.Operations, researchCapabilities()...)
	a.Operations = append(a.Operations, planCapabilities()...)
	a.Operations = append(a.Operations, gateCapabilities()...)
	a.Operations = append(a.Operations, executionCapabilities()...)
	a.Operations = append(a.Operations, reviewTransitions()...)
	a.Operations = append(a.Operations, reviewCapabilities()...)
	a.Operations = append(a.Operations, portalCapabilities()...)
	for i, op := range a.Operations {
		if slices.Contains(draftDefaults[draftAction{op.Role, op.Command, op.Action}], op.Subject) {
			a.Operations[i].Default = true
		}
	}
	return a
}

func requirementCapability(subject, action string, fields ...string) authorCapability {
	return authorCapability{Role: spec.Requirements, Command: requirementsEditCommand, Subject: subject, Action: action, Fields: fields, Phase: "pending", Refusal: "Requires a pending draft without a plan, execution or review. Protect governed items and reject ambiguous selectors."}
}

// Reads and existing creation commands are part of the installed workflow too.
// Listing a verb in capabilities cannot tell a reader which selector it accepts.
func recordCapabilities() []authorCapability {
	var ops []authorCapability
	for _, kind := range []string{spec.Requirements, spec.Research, spec.Plan, spec.Execution} {
		var fields []string
		rule := "Requires explicit creation authority, an existing dated spec and an absent record."
		switch kind {
		case spec.Requirements:
			fields = []string{"compact?", "track?"}
		case spec.Plan:
			rule += " Requires approval of the exact requirements."
		case spec.Execution:
			rule += " Requires approval of both exact baselines."
		}
		ops = append(ops, authorCapability{Role: kind, Command: kind + " new", Subject: kind, Action: createRecordAction, Fields: fields, Phase: absentPhase, Refusal: rule, Default: true})
		if kind == spec.Execution {
			continue
		}
		for _, action := range []string{indexAction, "item", "section"} {
			rule := "Require one recognized or partial record and an unambiguous selector."
			if kind == spec.Requirements && action != "section" {
				rule = "Require readable requirements and an unambiguous selection. Invalid records allow diagnosis only. Missing links and sections are unknown."
			}
			ops = append(ops, authorCapability{Role: kind, Command: kind + " show", Subject: kind, Action: action, Selector: []string{action}, Phase: "inspection", Refusal: rule, Default: true})
		}
	}
	return append(ops, authorCapability{Role: spec.Requirements, Command: "spec new", Subject: "spec", Action: createRecordAction, Phase: absentPhase, Fields: []string{"slug", "date?", "compact?", "track?"}, Refusal: "Requires a new topic, explicit creation authority and one template shape.", Default: true},
		authorCapability{Role: docsRole, Command: "adr show", Subject: adrKind, Action: indexAction, Selector: []string{indexAction}, Phase: "inspection", Refusal: "Require one existing decision and a readable catalog.", Default: true})
}
