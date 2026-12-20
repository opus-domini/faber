package cli

import (
	"os"

	"github.com/opus-domini/faber/internal/portal"
)

const (
	linksRelation   = "Links"
	unlinksRelation = "Unlinks"
)

func sidebarDomain() authorDomain {
	return authorDomain{
		Kind: docsRole, Role: docsRole, Paths: func(root *os.Root, id string, input []byte) ([]string, error) {
			changes, err := sidebarChanges(input)
			if err != nil {
				return nil, err
			}
			return portal.SidebarPaths(root, id, changes, authorProposalLimit)
		},
		Prepare: prepareSidebar, Observe: observeSidebar,
		Help: `Name docs/_sidebar.md. Use set-link with name, old and new to
change one local Markdown link per label. Use an empty old to append,
or an empty new to remove a link without nested content. Preserve the
marked ADR directory. The grant targets the exact label. Include
Unlinks to old before Links to new when both are present.`,
		Example: `  faber docs edit docs/_sidebar.md --input - --dry-run --json --scope '{"origin":"request","role":"docs","destination":"docs/_sidebar.md","required":[{"op":"set-link","target":"Guide","links":[{"relation":"Links","id":"/guide.md"}]}],"exclude":[]}'`,
	}
}

func sidebarChanges(input []byte) ([]portal.SidebarChange, error) {
	ops, err := portalInput(input)
	if err != nil {
		return nil, err
	}
	var changes []portal.SidebarChange
	for _, op := range ops {
		if op["op"] != sidebarOp || !portalKeys(op, "name", portalOldKey, portalNewKey) {
			return nil, inputError("input", "Use set-link with name, old and new.")
		}
		changes = append(changes, portal.SidebarChange{Name: op["name"], Old: op[portalOldKey], New: op[portalNewKey]})
	}
	return changes, nil
}

func prepareSidebar(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	var plan authorPlan
	changes, err := sidebarChanges(input)
	if err != nil {
		return plan, err
	}
	for _, change := range changes {
		e := authorEffect{Op: sidebarOp, Path: id, Target: change.Name, Details: change}
		if change.Old != "" {
			e.Links = append(e.Links, authorLink{Relation: unlinksRelation, ID: change.Old})
		}
		if change.New != "" {
			e.Links = append(e.Links, authorLink{Relation: linksRelation, ID: change.New})
		}
		plan.Effects = append(plan.Effects, e)
	}
	body, check, err := portal.EditSidebar(snapshot, changes)
	if err != nil {
		return plan, err
	}
	plan.Files = []authorFile{{Path: id, Before: snapshot[id], After: body}}
	plan.Check = check
	return plan, nil
}

func observeSidebar(snapshot map[string]string, p authorProposal) (authorObservation, error) {
	check, err := portal.InspectNavigation(snapshot)
	if err != nil {
		return authorObservation{}, err
	}
	out := authorObservation{Check: check, OK: len(check.Broken)+len(check.Orphans) == 0}
	for _, e := range p.Effects {
		actual, _, err := portal.SidebarTarget(snapshot[p.ID], e.Target)
		if err != nil {
			out.Effects = append(out.Effects, authorObservedEffect{Status: authorUnknown})
			continue
		}
		item := authorObservedEffect{Status: authorMatches, Details: actual}
		want := ""
		for _, link := range e.Links {
			if link.Relation == linksRelation {
				want = link.ID
			}
			status := authorMatches
			if link.Relation == linksRelation && actual == "" {
				status = authorMissing
			} else if (link.Relation == linksRelation) != (actual == link.ID) {
				status = authorMismatch
			}
			item.Links = append(item.Links, status)
		}
		if actual == "" && want != "" {
			item.Status = authorMissing
		} else if actual != want {
			item.Status = authorMismatch
		}
		out.Effects = append(out.Effects, item)
	}
	return out, nil
}
