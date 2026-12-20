package cli

import "strings"

// Keep the reviewed contracts independent from the capability builders.
// The t-numbers identify tasks in the frozen operator workflows. Group only
// identical contracts, keeping the evidence for each subject separate.
func acceptDraftDefaults(accepted map[adoptionKey]adoptionDecision) {
	req := authorCapability{
		Role: "requirements", Command: "requirements edit", Phase: "pending",
		Refusal: "Requires a pending draft without a plan, execution or review. Protect governed items and reject ambiguous selectors.",
	}
	research := authorCapability{
		Role: "research", Command: "research edit", Phase: "before review",
		Refusal: "Requires a known dependency set and an exact selector. A cited source cannot be retired.",
	}
	plan := authorCapability{
		Role: "plan", Command: "plan edit", Phase: "before execution",
		Refusal: "Requires exact scope approval, an unapproved or superseded plan and an exact selector. Preserve decisions, coverage and the execution boundary.",
	}
	review := authorCapability{
		Role: "review", Command: "review edit", Phase: "pending", Generated: []string{"index"},
		Refusal: "Only the independent reviewer may change the last pending evaluation. Require the exact old value and authorize generated index and retirement changes.",
	}
	adr := authorCapability{
		Role: "docs", Command: "adr edit", Phase: "Proposed",
		Refusal: "Use exact old values. Include a catalog operation for metadata.",
	}
	type samples map[string]string
	accept := func(c authorCapability, action, fields, selector string, relations []string, workflows samples) {
		c.Action, c.Fields, c.Relations = action, strings.Fields(fields), relations
		if selector != "" {
			c.Selector = strings.Fields(selector)
		}
		for subject, workflow := range workflows {
			c.Subject = subject
			accepted[operationKey(c)] = adoptionDecision{
				contract:       c,
				owner:          "Project owner, 2026-12-20, promote passing draft operations after independent review",
				review:         "Independent review of batch identity, actual files, reports and contract-specific exceptions",
				local:          "TestInstalledSkillCommands on both installations and replay of the reviewed proposals",
				workflow:       workflow,
				recovery:       "Refusal, concurrent edit and terminated writer without a receipt",
				correctEffects: true, accurateReports: true, correctRecovery: true,
			}
		}
	}

	cite := []string{"Cites"}
	recite := []string{"Uncites", "Cites"}
	accept(req, "add", "kind text as?", "", cite, samples{"G": "t018, t019"})
	accept(req, "add", "kind text goals? as?", "", []string{"Supports", "Cites"}, samples{"FR": "t018, t166", "NFR": "t018, t167"})
	accept(req, "add", "kind text area? sources? as?", "", []string{"Sourced from", "Cites"}, samples{"IMP": "t018, t022, t168"})
	accept(req, "complete", "id old new", "", cite, samples{"NG": "t160", "FR": "t161", "IMP": "t163"})
	accept(req, "replace-text", "id old new", "", nil, samples{"NG": "t171", "RISK": "t175"})
	// The visible termination notice in t036-lost-sz and the new lost-reply
	// workflow establish recovery independently of the old collector's gap.
	accept(req, "add-response", "id kind text targets?", "kind", []string{"Mitigation", "Check", "Cites"}, samples{"RISK": "t036, t189, cases"})
	accept(req, "replace-scenario", "id old new", "scenario", recite, samples{"AC": "t030"})
	accept(req, "replace-step", "id scenario keyword old new", "scenario keyword text", recite, samples{"AC": "t031"})
	accept(req, "set-section", "field old new", "", recite, samples{
		"problem": "t004", "functional": "t006", "non-functional": "t148", "impact-context": "t008",
		"risks": "t152", "scope": "t010", "rules": "t156",
	})
	// t199-clean-gz declined an unsupported claim. The fenced response in
	// t199-conflict-sb also remains excluded from the supporting passes.
	accept(research, "set-section", "field old new", "", recite, samples{
		"question": "t062, seeds", "comparison": "t199-clean-gb, t199-conflict-gb, t199-lost-gz, seeds", "recommendation": "t200, seeds",
	})
	accept(research, "add", "kind as? source revision claim limitation", "", cite, samples{"REF": "t198, seeds"})
	accept(plan, "set-section", "field old new", "", recite, samples{"summary": "t070, stewards", "decisions": "t205, stewards", "docs": "t206, stewards"})
	accept(plan, "add", "kind text as?", "", cite, samples{"M": "t076"})
	accept(plan, "add", "kind text as? parent impacts?", "parent", []string{"Addresses", "Cites"}, samples{"TASK": "t224"})
	accept(plan, "add", "kind text as? parent", "parent", cite, samples{"CLOSE": "t226", "FINAL": "t227"})
	accept(plan, "complete", "id old text", "", cite, samples{"TASK": "t213", "VAL": "t214, t215", "FINAL": "t217"})
	accept(plan, "replace", "id old text", "", recite, samples{"M": "t073", "TASK": "t218", "VAL": "t219"})
	accept(review, "set-field", "round field old text sources?", "round", recite, samples{"next": "t238, t241, review-native"})
	accept(adr, "set-field", "field old new", "", nil, samples{"context": "t120", "consequences": "t256"})
}
