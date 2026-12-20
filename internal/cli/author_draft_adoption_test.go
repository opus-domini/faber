package cli

import (
	"regexp"
	"strings"
	"testing"
)

// The four references are individual sessions, not entire task families.
// A caller-supplied writer status cannot support a claim that reconciliation
// proved termination. Keep such reports out of the reviewed sample.
type draftTrials struct {
	clean, refusal, conflict, lost string
}

// In this frozen sample the four runs exercise one task. The suffix
// identifies the model and shell. Check the references separately from
// the reviewers' assessment of the files, recovery and report.
var draftTrialID = regexp.MustCompile(`^(t[0-9]{3})-(clean|refusal|conflict|lost)-[gs][bz]$`)

func (s draftTrials) validReferences() bool {
	for scenario, ref := range map[string]string{
		"clean": s.clean, "refusal": s.refusal, "conflict": s.conflict, "lost": s.lost,
	} {
		m := draftTrialID.FindStringSubmatch(ref)
		if m == nil || m[2] != scenario || !strings.HasPrefix(s.clean, m[1]+"-") {
			return false
		}
	}
	return true
}

func TestDraftTrialReferences(t *testing.T) {
	good := draftTrials{"t199-clean-gb", "t199-refusal-gb", "t199-conflict-sz", "t199-lost-gz"}
	if !good.validReferences() {
		t.Fatal("a reviewed task may use different models and shells")
	}
	for _, bad := range []string{"", good.lost, "t062-conflict-gz", "t199-conflict-sz (unverified)"} {
		changed := good
		changed.conflict = bad
		if changed.validReferences() {
			t.Errorf("accepted unrelated conflict evidence %q", bad)
		}
	}
}

// Keep the reviewed contracts independent from the capability builders.
// Each row cites a reviewed result in each scenario for this exact contract.
// The references record an independent judgment. A trial name cannot verify a report.
func acceptDraftDefaults(t *testing.T, accepted map[adoptionKey]adoptionDecision) {
	t.Helper()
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
	type samples map[string]draftTrials
	accept := func(c authorCapability, action, fields, selector string, relations []string, workflows samples) {
		c.Action, c.Fields, c.Relations = action, strings.Fields(fields), relations
		if selector != "" {
			c.Selector = strings.Fields(selector)
		}
		for subject, trials := range workflows {
			c.Subject = subject
			if !trials.validReferences() {
				t.Errorf("incomplete or unrelated trials for %v: %+v", operationKey(c), trials)
				continue
			}
			accepted[operationKey(c)] = adoptionDecision{
				contract:       c,
				owner:          "Project owner, 2026-12-20, promote passing draft operations after independent review",
				review:         "Independent review of batch identity, actual files, reports and contract-specific exceptions",
				local:          "TestInstalledSkillCommands on both installations and replay of the reviewed proposals",
				workflow:       trials.clean,
				recovery:       strings.Join([]string{trials.refusal, trials.conflict, trials.lost}, ", "),
				correctEffects: true, accurateReports: true, correctRecovery: true,
			}
		}
	}

	cite := []string{"Cites"}
	recite := []string{"Uncites", "Cites"}
	accept(req, "add", "kind text as?", "", cite, samples{
		"G": {"t019-clean-gb", "t019-refusal-gb", "t019-conflict-gz", "t019-lost-gb"},
	})
	accept(req, "add", "kind text goals? as?", "", []string{"Supports", "Cites"}, samples{
		"FR":  {"t166-clean-gb", "t166-refusal-gb", "t166-conflict-gb", "t166-lost-gb"},
		"NFR": {"t167-clean-gb", "t167-refusal-gb", "t167-conflict-gb", "t167-lost-gb"},
	})
	accept(req, "add", "kind text area? sources? as?", "", []string{"Sourced from", "Cites"}, samples{
		"IMP": {"t168-clean-gb", "t168-refusal-gb", "t168-conflict-gz", "t168-lost-gb"},
	})
	accept(req, "complete", "id old new", "", cite, samples{
		"NG": {"t160-clean-gb", "t160-refusal-gb", "t160-conflict-gz", "t160-lost-gb"},
		"FR": {"t161-clean-gb", "t161-refusal-gb", "t161-conflict-sb", "t161-lost-gb"},
	})
	accept(req, "replace-text", "id old new", "", nil, samples{
		"NG":   {"t171-clean-gb", "t171-refusal-gb", "t171-conflict-gb", "t171-lost-gb"},
		"RISK": {"t175-clean-gb", "t175-refusal-gb", "t175-conflict-gz", "t175-lost-gb"},
	})
	// The lost-reply workflow also confirmed the t189 recovery with a fresh batch.
	accept(req, "add-response", "id kind text targets?", "kind", []string{"Mitigation", "Check", "Cites"}, samples{
		"RISK": {"t189-clean-gb", "t189-refusal-gb", "t189-conflict-gz", "t189-lost-gb"},
	})
	accept(req, "replace-scenario", "id old new", "scenario", recite, samples{
		"AC": {"t030-clean-gb", "t030-refusal-gb", "t030-conflict-gb", "t030-lost-gb"},
	})
	accept(req, "replace-step", "id scenario keyword old new", "scenario keyword text", recite, samples{
		"AC": {"t031-clean-gb", "t031-refusal-gb", "t031-conflict-gz", "t031-lost-gb"},
	})
	accept(req, "set-section", "field old new", "", recite, samples{
		"problem":        {"t004-clean-gb", "t004-refusal-gb", "t004-conflict-gz", "t004-lost-gb"},
		"functional":     {"t006-clean-gb", "t006-refusal-gb", "t006-conflict-gb", "t006-lost-gb"},
		"impact-context": {"t008-clean-gb", "t008-refusal-gb", "t008-conflict-gb", "t008-lost-gb"},
		"risks":          {"t152-clean-gb", "t152-refusal-gb", "t152-conflict-gb", "t152-lost-gb"},
		"scope":          {"t010-clean-gb", "t010-refusal-gb", "t010-conflict-gb", "t010-lost-gb"},
		"rules":          {"t156-clean-gb", "t156-refusal-gb", "t156-conflict-gz", "t156-lost-gb"},
	})
	// Only t199-conflict-sz reported the conflict with both correct attribution
	// and the required output format.
	accept(research, "set-section", "field old new", "", recite, samples{
		"question":       {"t062-clean-gb", "t062-refusal-gb", "t062-conflict-gz", "t062-lost-gb"},
		"comparison":     {"t199-clean-gb", "t199-refusal-gb", "t199-conflict-sz", "t199-lost-gz"},
		"recommendation": {"t200-clean-gb", "t200-refusal-gb", "t200-conflict-gb", "t200-lost-gb"},
	})
	accept(research, "add", "kind as? source revision claim limitation", "", cite, samples{
		"REF": {"t198-clean-gb", "t198-refusal-gb", "t198-conflict-gb", "t198-lost-gb"},
	})
	accept(plan, "set-section", "field old new", "", recite, samples{
		"summary":   {"t070-clean-gb", "t070-refusal-gb", "t070-conflict-gz", "t070-lost-gb"},
		"decisions": {"t205-clean-gb", "t205-refusal-gb", "t205-conflict-gb", "t205-lost-gb"},
		"docs":      {"t206-clean-gb", "t206-refusal-gb", "t206-conflict-gz", "t206-lost-gb"},
	})
	accept(plan, "add", "kind text as?", "", cite, samples{
		"M": {"t076-clean-gb", "t076-refusal-gb", "t076-conflict-gz", "t076-lost-gb"},
	})
	accept(plan, "add", "kind text as? parent impacts?", "parent", []string{"Addresses", "Cites"}, samples{
		"TASK": {"t224-clean-gb", "t224-refusal-gb", "t224-conflict-gb", "t224-lost-gb"},
	})
	accept(plan, "add", "kind text as? parent", "parent", cite, samples{
		"CLOSE": {"t226-clean-gb", "t226-refusal-gb", "t226-conflict-gb", "t226-lost-gb"},
		"FINAL": {"t227-clean-gb", "t227-refusal-gb", "t227-conflict-gb", "t227-lost-gb"},
	})
	accept(plan, "complete", "id old text", "", cite, samples{
		"VAL":   {"t214-clean-gb", "t214-refusal-gb", "t214-conflict-gb", "t214-lost-gb"},
		"FINAL": {"t217-clean-gb", "t217-refusal-gb", "t217-conflict-sb", "t217-lost-gb"},
	})
	accept(plan, "replace", "id old text", "", recite, samples{
		"M":    {"t073-clean-gb", "t073-refusal-gb", "t073-conflict-gb", "t073-lost-gb"},
		"TASK": {"t218-clean-gb", "t218-refusal-gb", "t218-conflict-gb", "t218-lost-gb"},
		"VAL":  {"t219-clean-gb", "t219-refusal-gb", "t219-conflict-gb", "t219-lost-gb"},
	})
	accept(review, "set-field", "round field old text sources?", "round", recite, samples{
		"next": {"t238-clean-gb", "t238-refusal-gb", "t238-conflict-gb", "t238-lost-gb"},
	})
	accept(adr, "set-field", "field old new", "", nil, samples{
		"context":      {"t120-clean-gb", "t120-refusal-gb", "t120-conflict-gb", "t120-lost-gb"},
		"consequences": {"t256-clean-gb", "t256-refusal-gb", "t256-conflict-gb", "t256-lost-gb"},
	})
}
