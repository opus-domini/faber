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

type editorAction struct {
	role, command, action string
}

// Each group is an explicit set of reviewed subjects. New actions and
// subjects stay opt-in. Recommendations never grant permission to write.
var (
	requirementItems    = []string{"G", "NG", "FR", nonFunctional, "AC", impactSubject, riskSubject}
	requirementLinks    = []string{"FR", nonFunctional, "AC", impactSubject}
	requirementSections = []string{
		"problem", contextField, "goals", "non-goals", "functional", "non-functional", "criteria",
		"impact-context", "risks", "choices", "challenge", "scope", "rules",
	}
	researchSections = []string{"question", "comparison", "recommendation", "challenge"}
	planSections     = []string{summaryField, "strategy", "decisions", "docs", "challenge"}
	planItems        = []string{"M", taskSubject, validationSubject, closureSubject, finalSubject}
)

var editorDefaults = map[editorAction][]string{
	{spec.Requirements, requirementsEditCommand, addDraftItem}:       requirementItems,
	{spec.Requirements, requirementsEditCommand, completeDraftItem}:  {"G", "NG", "FR", nonFunctional, impactSubject, riskSubject},
	{spec.Requirements, requirementsEditCommand, textOperation}:      requirementItems,
	{spec.Requirements, requirementsEditCommand, removeDraftItem}:    requirementItems,
	{spec.Requirements, requirementsEditCommand, linkDraftItem}:      requirementLinks,
	{spec.Requirements, requirementsEditCommand, unlinkDraftItem}:    requirementLinks,
	{spec.Requirements, requirementsEditCommand, "set-area"}:         {impactSubject},
	{spec.Requirements, requirementsEditCommand, "clear-area"}:       {impactSubject},
	{spec.Requirements, requirementsEditCommand, moveOp}:             {impactSubject},
	{spec.Requirements, requirementsEditCommand, addResponseOp}:      {riskSubject},
	{spec.Requirements, requirementsEditCommand, replaceResponseOp}:  {riskSubject},
	{spec.Requirements, requirementsEditCommand, removeResponseOp}:   {riskSubject},
	{spec.Requirements, requirementsEditCommand, "link-response"}:    {riskSubject},
	{spec.Requirements, requirementsEditCommand, "unlink-response"}:  {riskSubject},
	{spec.Requirements, requirementsEditCommand, "replace-scenario"}: {"AC"},
	{spec.Requirements, requirementsEditCommand, "replace-step"}:     {"AC"},
	{spec.Requirements, requirementsEditCommand, cellOperation}:      {"AC"},
	{spec.Requirements, requirementsEditCommand, "replace-example"}:  {"AC"},
	{spec.Requirements, requirementsEditCommand, setDraftSection}:    requirementSections,
	{spec.Requirements, requirementsEditCommand, clearDraftSection}:  requirementSections,
	{spec.Requirements, requirementsEditCommand, "set-track"}:        {"track"},
	{spec.Requirements, requirementsEditCommand, "set-no-impacts"}:   {"no-impacts"},
	{spec.Requirements, requirementsEditCommand, "clear-no-impacts"}: {"no-impacts"},
	{spec.Requirements, requirementsEditCommand, askOp}:              {"Q"},
	{spec.Requirements, requirementsEditCommand, decideOp}:           {draftDecision},
	{spec.Requirements, requirementsEditCommand, answerOp}:           {draftDecision},
	{spec.Requirements, requirementsEditCommand, deferOp}:            {draftDecision},
	{spec.Requirements, requirementsEditCommand, supersedeOp}:        {draftDecision},
	{spec.Requirements, requirementsEditCommand, amendOp}:            {amendmentSubject},
	{spec.Requirements, requirementsEditCommand, confirmOp}:          {amendmentSubject},
	{spec.Requirements, requirementsEditCommand, approveOp}:          {spec.Requirements},

	{spec.Research, researchEditCommand, setDraftSection}:   researchSections,
	{spec.Research, researchEditCommand, clearDraftSection}: researchSections,
	{spec.Research, researchEditCommand, addDraftItem}:      {referenceSubject},
	{spec.Research, researchEditCommand, completeDraftItem}: {referenceSubject},
	{spec.Research, researchEditCommand, replaceDraftItem}:  {referenceSubject},
	{spec.Research, researchEditCommand, removeDraftItem}:   {referenceSubject},

	{spec.Plan, planEditCommand, setDraftSection}:   planSections,
	{spec.Plan, planEditCommand, clearDraftSection}: planSections,
	{spec.Plan, planEditCommand, addDraftItem}:      planItems,
	{spec.Plan, planEditCommand, completeDraftItem}: planItems,
	{spec.Plan, planEditCommand, replaceDraftItem}:  planItems,
	{spec.Plan, planEditCommand, removeDraftItem}:   planItems,
	{spec.Plan, planEditCommand, linkDraftItem}:     {taskSubject, validationSubject},
	{spec.Plan, planEditCommand, unlinkDraftItem}:   {taskSubject, validationSubject},
	{spec.Plan, planEditCommand, decideOp}:          {draftDecision},
	{spec.Plan, planEditCommand, answerOp}:          {draftDecision},
	{spec.Plan, planEditCommand, deferOp}:           {draftDecision},
	{spec.Plan, planEditCommand, supersedeOp}:       {draftDecision},
	{spec.Plan, planEditCommand, approveOp}:         {spec.Plan},

	{spec.Review, reviewEditCommand, "set-field"}:       {dateField, phaseField, revisionField, summaryField, "verification", "findings", "next"},
	{spec.Review, reviewEditCommand, "set-result"}:      {"AC"},
	{spec.Review, reviewEditCommand, "set-decision"}:    {findingSubject},
	{spec.Review, reviewEditCommand, addFinding}:        {findingSubject},
	{spec.Review, reviewEditCommand, "set-finding"}:     {findingSubject},
	{spec.Review, reviewEditCommand, withdrawFinding}:   {findingSubject},
	{spec.Review, reviewEditCommand, completeDraftItem}: {evaluationSubject},

	{docsRole, adrEditCommand, setADRField}:    {portalTitleKey, dateField, statusField, contextField, "decision", alternativesField, consequencesField},
	{docsRole, adrEditCommand, catalogOp}:      {adrKind},
	{docsRole, adrEditCommand, linkOp}:         {adrKind},
	{docsRole, adrEditCommand, unlinkOp}:       {adrKind},
	{docsRole, "docs edit", sidebarOp}:         {"docs/_sidebar.md"},
	{previewRole, "preview prepare", createOp}: {mockupTarget},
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
		if slices.Contains(editorDefaults[editorAction{op.Role, op.Command, op.Action}], op.Subject) {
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
			rule += " Restore the original if a plan, execution or review exists."
		case spec.Research:
			rule += " Create only before review."
		case spec.Plan:
			rule += " Requires exact scope approval, known research dependencies and no execution or review."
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
