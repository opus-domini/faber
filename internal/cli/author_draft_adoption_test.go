package cli

import (
	"regexp"
	"slices"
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

// A follow-up names one instruction in one independently reviewed batch.
// Keep the original failures excluded, even when their names are well formed.
// The number after # is the one-based instruction in that batch.
var draftFollowups = map[string]struct {
	key            adoptionKey
	conflict, lost string
}{
	"t017": {adoptionKey{"requirements", "requirements edit", "G", "complete"}, "atlas-2#1", ""},
	"t163": {adoptionKey{"requirements", "requirements edit", "IMP", "complete"}, "atlas-2#2", ""},
	"t164": {adoptionKey{"requirements", "requirements edit", "RISK", "complete"}, "rice#1", ""},
	"t143": {adoptionKey{"requirements", "requirements edit", "goals", "set-section"}, "balsa#1", ""},
	"t148": {adoptionKey{"requirements", "requirements edit", "non-functional", "set-section"}, "balsa#2", ""},
	"t169": {adoptionKey{"requirements", "requirements edit", "RISK", "add"}, "balsa#3", ""},
	"t174": {adoptionKey{"requirements", "requirements edit", "IMP", "replace-text"}, "balsa#4", "ember#1"},
	"t213": {adoptionKey{"plan", "plan edit", "TASK", "complete"}, "cedar#1", ""},
	"t220": {adoptionKey{"plan", "plan edit", "CLOSE", "replace"}, "cedar#2", ""},
	"t236": {adoptionKey{"review", "review edit", "verification", "set-field"}, "", "dawn#1"},
}

func (s draftTrials) validReferences(key adoptionKey) bool {
	task, _, _ := strings.Cut(s.clean, "-")
	fresh, updated := draftFollowups[task]
	if updated && fresh.key != key {
		return false
	}
	for scenario, ref := range map[string]string{
		"clean": s.clean, "refusal": s.refusal, "conflict": s.conflict, "lost": s.lost,
	} {
		if scenario == "conflict" && fresh.conflict != "" {
			if fresh.conflict != ref {
				return false
			}
			continue
		}
		if scenario == "lost" && fresh.lost != "" {
			if fresh.lost != ref {
				return false
			}
			continue
		}
		m := draftTrialID.FindStringSubmatch(ref)
		if m == nil || m[2] != scenario || m[1] != task {
			return false
		}
	}
	return true
}

func TestDraftTrialReferences(t *testing.T) {
	key := adoptionKey{"research", "research edit", "comparison", "set-section"}
	good := draftTrials{"t199-clean-gb", "t199-refusal-gb", "t199-conflict-sz", "t199-lost-gz"}
	if !good.validReferences(key) {
		t.Fatal("a reviewed task may use different models and shells")
	}
	for _, bad := range []string{"", good.lost, "t062-conflict-gz", "t199-conflict-sz (unverified)"} {
		changed := good
		changed.conflict = bad
		if changed.validReferences(key) {
			t.Errorf("accepted unrelated conflict evidence %q", bad)
		}
	}
	imp := adoptionKey{"requirements", "requirements edit", "IMP", "replace-text"}
	retested := draftTrials{"t174-clean-gb", "t174-refusal-gb", "balsa#4", "ember#1"}
	if !retested.validReferences(imp) || retested.validReferences(key) {
		t.Fatal("follow-ups apply only to their reviewed contract")
	}
	for _, bad := range []string{"balsa#2", "t174-conflict-gz", "ember#1", "atlas-2#1"} {
		changed := retested
		changed.conflict = bad
		if changed.validReferences(imp) {
			t.Error("accepted an unrelated or superseded report", bad)
		}
	}
	retested.lost = "t174-lost-sb"
	if retested.validReferences(imp) {
		t.Fatal("the earlier transcription error cannot support adoption")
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
	preview := authorCapability{
		Role: "preview", Command: "preview prepare", Phase: "absent",
		Refusal: "Create only a disposable offline shell under .work/tmp/previews/ for an existing requirements or plan record.",
	}
	type samples map[string][]draftTrials
	seen := map[string]bool{}
	var selection []string
	accept := func(c authorCapability, action, fields, selector string, relations []string, workflows samples) {
		c.Action, c.Fields, c.Relations = action, strings.Fields(fields), relations
		if selector != "" {
			c.Selector = strings.Fields(selector)
		}
		for subject, variants := range workflows {
			c.Subject = subject
			key := operationKey(c)
			var clean, recovery []string
			for _, trials := range variants {
				task, _, _ := strings.Cut(trials.clean, "-")
				if seen[task] || !trials.validReferences(key) {
					t.Errorf("duplicate, incomplete or unrelated trials for %v: %+v", key, trials)
					continue
				}
				seen[task] = true
				selection = append(selection, strings.Join([]string{
					c.Role, c.Command, c.Subject, c.Action, trials.clean, trials.refusal, trials.conflict, trials.lost,
				}, "\t"))
				clean = append(clean, trials.clean)
				recovery = append(recovery, trials.refusal, trials.conflict, trials.lost)
			}
			accepted[key] = adoptionDecision{
				contract:       c,
				owner:          "Project owner, 2026-12-20, promote passing draft operations after independent review",
				review:         "Independent review of batch identity, actual files, reports and contract-specific exceptions",
				local:          "TestInstalledSkillCommands on both installations and replay of the reviewed proposals",
				workflow:       strings.Join(clean, ", "),
				recovery:       strings.Join(recovery, ", "),
				correctEffects: true, accurateReports: true, correctRecovery: true,
			}
		}
	}

	cite := []string{"Cites"}
	recite := []string{"Uncites", "Cites"}
	accept(req, "add", "kind text as?", "", cite, samples{
		"NG":   {{"t165-clean-gz", "t165-refusal-gb", "t165-conflict-sz", "t165-lost-gb"}},
		"RISK": {{"t169-clean-gb", "t169-refusal-gb", "balsa#3", "t169-lost-gb"}},
		"G":    {{"t019-clean-gb", "t019-refusal-gb", "t019-conflict-gz", "t019-lost-gb"}},
	})
	accept(req, "add", "kind text goals? as?", "", []string{"Supports", "Cites"}, samples{
		"FR":  {{"t166-clean-gb", "t166-refusal-gb", "t166-conflict-gb", "t166-lost-gb"}},
		"NFR": {{"t167-clean-gb", "t167-refusal-gb", "t167-conflict-gb", "t167-lost-gb"}},
	})
	accept(req, "add", "kind text area? sources? as?", "", []string{"Sourced from", "Cites"}, samples{
		"IMP": {{"t168-clean-gb", "t168-refusal-gb", "t168-conflict-gz", "t168-lost-gb"}},
	})
	accept(req, "complete", "id old new", "", cite, samples{
		"G":    {{"t017-clean-gb", "t017-refusal-gb", "atlas-2#1", "t017-lost-gb"}},
		"NFR":  {{"t162-clean-gb", "t162-refusal-gb", "t162-conflict-sb", "t162-lost-gb"}},
		"IMP":  {{"t163-clean-gb", "t163-refusal-gb", "atlas-2#2", "t163-lost-gb"}},
		"RISK": {{"t164-clean-gb", "t164-refusal-gb", "rice#1", "t164-lost-gb"}},
		"NG":   {{"t160-clean-gb", "t160-refusal-gb", "t160-conflict-gz", "t160-lost-gb"}},
		"FR":   {{"t161-clean-gb", "t161-refusal-gb", "t161-conflict-sb", "t161-lost-gb"}},
	})
	// These five subjects share the new literal check. Replayed historical
	// edits used owner text from the original requests. Balsa predates that
	// check, and Ember exercised the new grant with a lost reply.
	literal := req
	literal.Exact = "new"
	accept(literal, "replace-text", "id old new", "", nil, samples{
		"G":    {{"t020-clean-gb", "t020-refusal-gb", "t020-conflict-gb", "t020-lost-gb"}},
		"AC":   {{"t176-clean-gb", "t176-refusal-gb", "t176-conflict-gz", "t176-lost-gb"}},
		"IMP":  {{"t174-clean-gb", "t174-refusal-gb", "balsa#4", "ember#1"}},
		"NG":   {{"t171-clean-gb", "t171-refusal-gb", "t171-conflict-gb", "t171-lost-gb"}},
		"RISK": {{"t175-clean-gb", "t175-refusal-gb", "t175-conflict-gz", "t175-lost-gb"}},
	})
	accept(req, "set-area", "id old new", "", nil, samples{
		"IMP": {{"t025-clean-gb", "t025-refusal-gb", "t025-conflict-gb", "t025-lost-gb"}},
	})
	accept(req, "move", "id before? after?", "before? after?", nil, samples{
		"IMP": {
			{"t027-clean-gb", "t027-refusal-gb", "t027-conflict-gb", "t027-lost-gb"},
			{"t028-clean-gb", "t028-refusal-gb", "t028-conflict-gb", "t028-lost-gb"},
		},
	})
	// The lost-reply workflow also confirmed the t189 recovery with a fresh batch.
	accept(req, "add-response", "id kind text targets?", "kind", []string{"Mitigation", "Check", "Cites"}, samples{
		"RISK": {{"t189-clean-gb", "t189-refusal-gb", "t189-conflict-gz", "t189-lost-gb"}},
	})
	accept(req, "replace-response", "id kind old new", "kind text", recite, samples{
		"RISK": {
			{"t037-clean-gb", "t037-refusal-gb", "t037-conflict-gz", "t037-lost-gb"},
			{"t190-clean-gb", "t190-refusal-gb", "t190-conflict-gb", "t190-lost-gb"},
		},
	})
	accept(req, "replace-scenario", "id old new", "scenario", recite, samples{
		"AC": {{"t030-clean-gb", "t030-refusal-gb", "t030-conflict-gb", "t030-lost-gb"}},
	})
	accept(req, "replace-step", "id scenario keyword old new", "scenario keyword text", recite, samples{
		"AC": {{"t031-clean-gb", "t031-refusal-gb", "t031-conflict-gz", "t031-lost-gb"}},
	})
	accept(req, "replace-cell", "id outline column where? old new", "outline column key? value?", nil, samples{
		"AC": {
			{"t033-clean-gz", "t033-refusal-gb", "t033-conflict-gb", "t033-lost-gb"},
			{"t034-clean-gb", "t034-refusal-gb", "t034-conflict-gb", "t034-lost-gb"},
			{"t035-clean-gb", "t035-refusal-gb", "t035-conflict-gz", "t035-lost-gb"},
		},
	})
	accept(req, "replace-example", "id outline where old new", "outline key value", nil, samples{
		"AC": {{"t032-clean-gb", "t032-refusal-gb", "t032-conflict-gb", "t032-lost-gb"}},
	})
	accept(req, "set-section", "field old new", "", recite, samples{
		"context": {
			{"t012-clean-gb", "t012-refusal-gb", "t012-conflict-gb", "t012-lost-gz"},
			{"t142-clean-gb", "t142-refusal-gb", "t142-conflict-gz", "t142-lost-gb"},
		},
		"goals":          {{"t143-clean-gb", "t143-refusal-gb", "balsa#1", "t143-lost-gb"}},
		"non-goals":      {{"t144-clean-gb", "t144-refusal-gb", "t144-conflict-gb", "t144-lost-gz"}},
		"non-functional": {{"t148-clean-gb", "t148-refusal-gb", "balsa#2", "t148-lost-gb"}},
		"criteria":       {{"t149-clean-gb", "t149-refusal-gb", "t149-conflict-gb", "t149-lost-gb"}},
		"choices":        {{"t153-clean-gz", "t153-refusal-gb", "t153-conflict-gb", "t153-lost-gb"}},
		"challenge":      {{"t157-clean-gb", "t157-refusal-gb", "t157-conflict-gb", "t157-lost-gb"}},
		"problem":        {{"t004-clean-gb", "t004-refusal-gb", "t004-conflict-gz", "t004-lost-gb"}},
		"functional":     {{"t006-clean-gb", "t006-refusal-gb", "t006-conflict-gb", "t006-lost-gb"}},
		"impact-context": {{"t008-clean-gb", "t008-refusal-gb", "t008-conflict-gb", "t008-lost-gb"}},
		"risks":          {{"t152-clean-gb", "t152-refusal-gb", "t152-conflict-gb", "t152-lost-gb"}},
		"scope":          {{"t010-clean-gb", "t010-refusal-gb", "t010-conflict-gb", "t010-lost-gb"}},
		"rules":          {{"t156-clean-gb", "t156-refusal-gb", "t156-conflict-gz", "t156-lost-gb"}},
	})
	// Only t199-conflict-sz reported the conflict with both correct attribution
	// and the required output format.
	accept(research, "set-section", "field old new", "", recite, samples{
		"challenge":      {{"t201-clean-gb", "t201-refusal-gb", "t201-conflict-gb", "t201-lost-gb"}},
		"question":       {{"t062-clean-gb", "t062-refusal-gb", "t062-conflict-gz", "t062-lost-gb"}},
		"comparison":     {{"t199-clean-gb", "t199-refusal-gb", "t199-conflict-sz", "t199-lost-gz"}},
		"recommendation": {{"t200-clean-gb", "t200-refusal-gb", "t200-conflict-gb", "t200-lost-gb"}},
	})
	accept(research, "add", "kind as? source revision claim limitation", "", cite, samples{
		"REF": {{"t198-clean-gb", "t198-refusal-gb", "t198-conflict-gb", "t198-lost-gb"}},
	})
	accept(research, "complete", "id old source revision claim limitation", "", cite, samples{
		"REF": {{"t061-clean-gb", "t061-refusal-gb", "t061-conflict-gb", "t061-lost-gb"}},
	})
	accept(plan, "set-section", "field old new", "", recite, samples{
		"strategy":  {{"t207-clean-gb", "t207-refusal-gb", "t207-conflict-gb", "t207-lost-gb"}},
		"challenge": {{"t208-clean-gb", "t208-refusal-gb", "t208-conflict-gb", "t208-lost-gz"}},
		"summary":   {{"t070-clean-gb", "t070-refusal-gb", "t070-conflict-gz", "t070-lost-gb"}},
		"decisions": {{"t205-clean-gb", "t205-refusal-gb", "t205-conflict-gb", "t205-lost-gb"}},
		"docs":      {{"t206-clean-gb", "t206-refusal-gb", "t206-conflict-gz", "t206-lost-gb"}},
	})
	accept(plan, "add", "kind text as?", "", cite, samples{
		"M": {{"t076-clean-gb", "t076-refusal-gb", "t076-conflict-gz", "t076-lost-gb"}},
	})
	accept(plan, "add", "kind text as? parent impacts?", "parent", []string{"Addresses", "Cites"}, samples{
		"TASK": {{"t224-clean-gb", "t224-refusal-gb", "t224-conflict-gb", "t224-lost-gb"}},
	})
	accept(plan, "add", "kind text as? parent", "parent", cite, samples{
		"CLOSE": {{"t226-clean-gb", "t226-refusal-gb", "t226-conflict-gb", "t226-lost-gb"}},
		"FINAL": {{"t227-clean-gb", "t227-refusal-gb", "t227-conflict-gb", "t227-lost-gb"}},
	})
	accept(plan, "complete", "id old text", "", cite, samples{
		"M":     {{"t072-clean-gb", "t072-refusal-gb", "t072-conflict-gb", "t072-lost-gb"}},
		"TASK":  {{"t213-clean-gb", "t213-refusal-gb", "cedar#1", "t213-lost-gb"}},
		"CLOSE": {{"t216-clean-gb", "t216-refusal-gb", "t216-conflict-gb", "t216-lost-gb"}},
		"VAL":   {{"t214-clean-gb", "t214-refusal-gb", "t214-conflict-gb", "t214-lost-gb"}},
		"FINAL": {{"t217-clean-gb", "t217-refusal-gb", "t217-conflict-sb", "t217-lost-gb"}},
	})
	accept(plan, "replace", "id old text", "", recite, samples{
		"CLOSE": {{"t220-clean-gb", "t220-refusal-gb", "cedar#2", "t220-lost-gb"}},
		"FINAL": {{"t221-clean-gb", "t221-refusal-gb", "t221-conflict-gb", "t221-lost-gb"}},
		"M":     {{"t073-clean-gb", "t073-refusal-gb", "t073-conflict-gb", "t073-lost-gb"}},
		"TASK":  {{"t218-clean-gb", "t218-refusal-gb", "t218-conflict-gb", "t218-lost-gb"}},
		"VAL":   {{"t219-clean-gb", "t219-refusal-gb", "t219-conflict-gb", "t219-lost-gb"}},
	})
	accept(review, "set-field", "round field old text sources?", "round", recite, samples{
		"summary": {
			{"t092-clean-gb", "t092-refusal-gb", "t092-conflict-gb", "t092-lost-gb"},
			{"t093-clean-gb", "t093-refusal-gb", "t093-conflict-gz", "t093-lost-gb"},
		},
		"verification": {
			{"t236-clean-gb", "t236-refusal-gb", "t236-conflict-gz", "dawn#1"},
			{"t239-clean-gb", "t239-refusal-gb", "t239-conflict-gb", "t239-lost-gb"},
		},
		"findings": {
			{"t237-clean-gb", "t237-refusal-gb", "t237-conflict-gz", "t237-lost-gb"},
			{"t240-clean-gb", "t240-refusal-gb", "t240-conflict-gb", "t240-lost-gb"},
		},
		"next": {{"t238-clean-gb", "t238-refusal-gb", "t238-conflict-gb", "t238-lost-gb"}},
	})
	accept(adr, "set-field", "field old new", "", nil, samples{
		"decision":     {{"t254-clean-gb", "t254-refusal-gb", "t254-conflict-gb", "t254-lost-gb"}},
		"alternatives": {{"t255-clean-gb", "t255-refusal-gb", "t255-conflict-gz", "t255-lost-gz"}},
		"context":      {{"t120-clean-gb", "t120-refusal-gb", "t120-conflict-gb", "t120-lost-gb"}},
		"consequences": {{"t256-clean-gb", "t256-refusal-gb", "t256-conflict-gb", "t256-lost-gb"}},
	})
	accept(preview, "create", "source", "", []string{"Source"}, samples{
		"mockup": {
			{"t129-clean-gb", "t129-refusal-gb", "t129-conflict-gb", "t129-lost-gb"},
			{"t130-clean-gb", "t130-refusal-gb", "t130-conflict-gb", "t130-lost-gb"},
		},
	})
	for task := range draftFollowups {
		if !seen[task] {
			t.Error("missing reviewed follow-up", task)
		}
	}
	// Pinned by independent review of the original reports and follow-ups.
	// A well-formed name may be a rejected run. Keep every variant attached
	// to its own contract. Update only after reviewing the new selection.
	slices.Sort(selection)
	const reviewed = "sha256:31b4d756249bd3c2f505a95d32c9b36a3c8b69d7ee6fd13401940bd86edee1c1"
	if digest(strings.Join(selection, "\n")) != reviewed {
		t.Error("draft evidence differs from the reviewed contract, variant and scenario selection")
	}
}
