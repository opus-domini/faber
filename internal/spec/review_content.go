package spec

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/opus-domini/faber/internal/markdown"
)

func (op ReviewOperation) render(f ReviewField) (string, string) {
	switch op.Op {
	case completeReview:
		if !slices.Contains([]string{approvedReview, "CHANGES_REQUESTED", "BLOCKED"}, op.Verdict) {
			return "", "Supply APPROVED, CHANGES_REQUESTED or BLOCKED explicitly."
		}
		return "- **Verdict** " + op.Verdict, ""
	case "set-field":
		return op.renderField(f)
	case "set-result", "set-decision":
		return op.renderClaim(f)
	case "add-finding", "set-finding":
		if f.Kind != reviewFinding || !singleLine(op.Title) || !singleLine(op.Severity) {
			return "", "Supply the title and severity of a pending finding."
		}
		head := fmt.Sprintf("#### %s: %s [%s]", f.ID, op.Title, op.Severity)
		if m := finding.FindStringSubmatch(head); m == nil || m[2] != op.Title || m[3] != op.Severity || !reviewProse(op.Title) {
			return "", "Use a visible title and BLOCKER, MAJOR, MINOR or SUGGESTION."
		}
		text, why := op.withEvidence(op.Evidence)
		if why != "" {
			return "", why
		}
		return head + "\n\n" + text, ""
	}
	return "", "Choose a supported review operation."
}

func (op ReviewOperation) renderClaim(f ReviewField) (string, string) {
	if op.Op == "set-result" && f.Kind != "result" || op.Op == "set-decision" && f.Kind != reviewDecision {
		return "", "Address an AC result or a previous finding decision in this evaluation."
	}
	if !singleLine(op.Evidence) {
		return "", "Give a single-line explanation of the evidence."
	}
	text, why := op.withEvidence(op.Evidence)
	if why != "" {
		return "", why
	}
	line := "- " + f.ID + ": " + op.Status + " — " + text
	re := result
	if f.Kind == reviewDecision {
		re = decision
	}
	if m := re.FindStringSubmatch(line); m == nil || m[2] != op.Status || m[3] != text {
		return "", "Choose a valid outcome for this subject."
	}
	return line, ""
}

func (op ReviewOperation) renderField(f ReviewField) (string, string) {
	switch f.Kind {
	case "metadata":
		if f.ID == reviewVerdict || len(op.Sources) > 0 {
			return "", "Only complete can record a verdict. Metadata cannot contain evidence links."
		}
		if !singleLine(op.Text) || f.ID == "date" && op.Text == unrecorded {
			return "", "Supply a date, phase or revision on one line."
		}
		label := strings.ToUpper(f.ID[:1]) + f.ID[1:]
		return "- **" + label + "** " + literal(op.Text), ""
	case sectionField:
		if op.Text == "" && len(op.Sources) == 0 {
			return "", ""
		}
		return op.withEvidence(op.Text)
	}
	return "", "Choose a named section or metadata field."
}

// Authors supply the reason. The record owns the shape of each citation,
// checked in context against the evaluation date and the execution history.
func (op ReviewOperation) withEvidence(text string) (string, string) {
	if !reviewProse(text) {
		return "", "Supply visible prose without headings, claims, generated markers or embedded proof links."
	}
	var out strings.Builder
	out.WriteString(text)
	for i, id := range op.Sources {
		if !proofID.MatchString(id) || slices.Contains(op.Sources[:i], id) {
			return "", "Cite each event or earlier evaluation at most once."
		}
		fmt.Fprintf(&out, " [%s](%s)", id, proofDestination(id))
	}
	return out.String(), ""
}

func reviewProse(text string) bool {
	if markdown.Empty(text) || strings.TrimSpace(text) != text || strings.Contains(text, "<!--") || brokenCitation.MatchString(text) {
		return false
	}
	if strings.ContainsFunc(text, func(r rune) bool {
		return r != '\n' && r != '\t' && unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control, unicode.Zl, unicode.Zp)
	}) {
		return false
	}
	lines, closed := markdown.ParseFragment(text)
	if !closed {
		return false
	}
	visible := false
	for _, l := range lines {
		if reviewStructure(l) {
			return false
		}
		for _, link := range l.Links {
			if proofID.MatchString(link.Label) {
				return false
			}
		}
		visible = visible || reviewContent(l)
	}
	return visible
}

func reviewStructure(l markdown.Line) bool {
	return l.Level != 0 || reviewField.MatchString(l.Raw) || resultStart.MatchString(l.Raw) || decisionStart.MatchString(l.Raw) || retiredStart.MatchString(l.Raw) || isImpact(l)
}
