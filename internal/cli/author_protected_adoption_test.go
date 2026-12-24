package cli

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Each row identifies an instruction, including its position inside a batch.
// Historical IDs name the task, outcome scenario, client and shell. A local
// name followed by # selects one effect in a separately reviewed assignment.
// Indigo also exercised both exact replacement grants after a lost reply.
//
//go:embed testdata/protected_trials.tsv
var protectedTrials string

// Keep the two decisions independent of the builders. The first digest pins
// the reviewed selection, including variants and excluded runs' replacements.
// The second covers every advertised field of the reviewed contracts, with
// only the recommendation bit cleared. A new selector, link, refusal or
// generated effect needs review even if its key stays the same. The review
// covered 88 contracts. The two approvals left when faber approve replaced
// them. Ten more left with the plan format of ADR 0021, which dropped two
// sections and gave the decisions two fields. Nine left with the review format
// of ADR 0023, which records a whole evaluation at once. Six left with the
// research format of ADR 0024, because no command edits a research anymore. The
// other 61 stayed.
func acceptProtectedDefaults(t *testing.T, accepted map[adoptionKey]adoptionDecision, ops []authorCapability) {
	t.Helper()
	const trials = "sha256:1ed6b1f9f6b50081f1f5fa2f154c5b748351a7592b6ab77ee349a524f32e19f9"
	const contracts = "sha256:73e7d3b6a69ae020ce7c84e8e3c7208b005204b50b7badb597c7e4b7c22ed13c"
	if digest(protectedTrials) != trials {
		t.Fatal("protected trial selection differs from the independent review")
	}
	type evidence struct{ workflow, recovery []string }
	selected := make(map[adoptionKey]evidence)
	seen := make(map[string]bool)
	_, rows, _ := strings.Cut(protectedTrials, "\n")
	for line := range strings.SplitSeq(strings.TrimSuffix(rows, "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 12 || slices.Contains(fields, "") {
			t.Fatal("incomplete protected trial", line)
		}
		key := adoptionKey{fields[0], fields[1], fields[2], fields[3]}
		task, step := fields[4], fields[5]
		id := task + "/" + step
		if seen[id] {
			t.Fatal("instruction assigned twice", id)
		}
		seen[id] = true
		e := selected[key]
		e.workflow = append(e.workflow, fields[7]+"/"+step)
		for _, ref := range fields[8:12] {
			if ref == "-" {
				continue
			}
			if !strings.Contains(ref, "#") {
				ref += "/" + step
			}
			e.recovery = append(e.recovery, ref)
		}
		selected[key] = e
	}

	var signatures []string
	for _, c := range ops {
		key := operationKey(c)
		e, ok := selected[key]
		if !ok {
			continue
		}
		if _, exists := accepted[key]; exists || operationRisk(c) != protectedChange {
			t.Fatal("overlapping adoption decisions", key)
		}
		c.Default = false
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		signatures = append(signatures, string(raw))
		accepted[key] = adoptionDecision{
			contract:       c,
			owner:          "Project owner, 2026-12-20, adopt passing protected operations after independent review",
			review:         "Independent review of authority, effects, recovery, observed reports and the retained sample",
			local:          "TestInstalledSkillCommands on fresh and upgraded projects, plus isolated replay of each workflow",
			workflow:       strings.Join(e.workflow, ", "),
			recovery:       strings.Join(e.recovery, ", "),
			correctEffects: true, accurateReports: true, correctRecovery: true,
		}
		delete(selected, key)
	}
	if len(selected) > 0 {
		t.Fatal("reviewed protected operations missing from the catalog", selected)
	}
	slices.Sort(signatures)
	if digest(strings.Join(signatures, "\n")) != contracts {
		t.Fatal("protected contracts differ from the reviewed capabilities")
	}
}
