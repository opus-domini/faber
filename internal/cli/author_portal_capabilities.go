package cli

func portalCapabilities() []authorCapability {
	const draft = "Proposed"
	const catalogRule = "Use the marked catalog, exact old row and an existing four-digit ADR. Only add a missing row or correct differing metadata. Reconcile before repair."
	operations := []authorCapability{
		{Role: docsRole, Command: "adr new", Default: true, Subject: adrKind, Action: createOp, Fields: []string{"slug", "title?"}, Phase: "absent", Refusal: "Refuse duplicate slugs and unlisted decisions. Recover a pending catalog entry first."},
		{Role: docsRole, Command: adrEditCommand, Subject: statusField, Action: setADRField, Fields: []string{portalFieldKey, portalOldKey, portalNewKey, portalSourceKey}, Phase: draft, Refusal: "Require a complete ADR, a decision source and Accepted or Rejected. Include catalog only for missing or differing row metadata. Reconcile separately authorized relationships first."},
		{Role: docsRole, Command: adrEditCommand, Subject: adrKind, Action: catalogOp, Fields: []string{portalOldKey}, Phase: "changed or missing row", Refusal: catalogRule},
		{Role: docsRole, Command: "docs edit", Subject: "docs/_sidebar.md", Action: sidebarOp, Fields: []string{"name", portalOldKey, portalNewKey}, Relations: []string{unlinksRelation, linksRelation}, Phase: "existing sidebar", Refusal: "Name a unique standalone link. Remove only links without nested content and keep previously linked pages reachable."},
		{Role: previewRole, Command: "preview prepare", Subject: mockupTarget, Action: createOp, Fields: []string{portalSourceKey}, Relations: []string{sourceRelation}, Phase: "absent", Refusal: "Create only a disposable offline shell under .work/tmp/previews/ for an existing requirements or plan record."},
		{Role: previewRole, Command: "preview check", Default: true, Subject: mockupTarget, Action: "check", Fields: []string{portalPathKey}, Phase: "existing mockup", Refusal: "Require an offline mockup with a visible notice and an existing record."},
		{Role: challengeRole, Command: "challenge handoff", Subject: "narrative", Action: handoffOp, Fields: []string{portalPathKey, portalFieldKey, "summary"}, Phase: "existing record", Refusal: "Require an existing narrative field or alternatives or consequences of a matching listed Proposed ADR. No write or permission.", Default: true},
	}
	for _, field := range []string{portalTitleKey, dateField, "context", "decision", "alternatives", "consequences"} {
		rule := "Use exact old values. Include a catalog operation for metadata."
		if field == portalTitleKey || field == dateField {
			rule = "Use exact old values. Include catalog only for missing or differing row metadata."
		}
		operations = append(operations, authorCapability{Role: docsRole, Command: adrEditCommand, Subject: field, Action: setADRField, Fields: []string{portalFieldKey, portalOldKey, portalNewKey}, Phase: draft, Refusal: rule})
	}
	for _, op := range []string{linkOp, unlinkOp} {
		operations = append(operations, authorCapability{Role: docsRole, Command: adrEditCommand, Subject: adrKind, Action: op, Fields: []string{"relation", "id"}, Relations: []string{"Extends", "Amends", "Supersedes"}, Phase: draft, Refusal: "Name an earlier listed four-digit ADR and a complete relationship. Change each relationship once per batch. Reconcile before a separately authorized status change."})
	}
	return operations
}
