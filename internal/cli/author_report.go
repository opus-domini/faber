package cli

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// The final line of a text preview or receipt is also a complete submission.
// Escape terminal controls inside JSON strings without changing their values.
func authorWire(raw []byte) []byte {
	untrusted := func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control) }
	if bytes.IndexFunc(raw, untrusted) == -1 {
		return raw
	}
	var out bytes.Buffer
	for _, r := range string(raw) {
		if untrusted(r) {
			_, _ = fmt.Fprintf(&out, "\\u%04x", r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.Bytes()
}

func authorAction(kind string) string {
	if kind == previewRole {
		return "preview prepare"
	}
	return kind + " edit"
}

func formatAuthorReply(v any, wire []byte, text bool, field string, limit int) ([]byte, error) {
	if !text {
		return wire, nil
	}
	var out bytes.Buffer
	switch r := v.(type) {
	case authorPreview:
		p := r.Proposal
		printTitle(&out, authorAction(p.Kind), terminalText(p.ID))
		printRows(&out, rowIndent, [][]string{{"Origin", terminalText(p.Scope.Origin)}, {"Role", p.Scope.Role}, {"Destination", p.Scope.Destination}, {"Review", r.Review}})
		for _, e := range p.Effects {
			_, _ = fmt.Fprintf(&out, "  %s %s  %s", e.Op, terminalText(e.Target), terminalText(e.ID))
			if len(e.Selector) > 0 {
				_, _ = fmt.Fprintf(&out, "  %q", e.Selector)
			}
			out.WriteByte('\n')
		}
		if r.Archive != "" {
			_, _ = fmt.Fprintln(&out, "Private proposal saved at", r.Archive)
		} else {
			_, _ = fmt.Fprintln(&out, dryRunResult)
		}
		out.WriteString("Review all changed text and links. Retain the reference separately and submit the complete JSON line.\n")
	case authorReceipt:
		printTitle(&out, authorAction(r.Kind), terminalText(r.ID))
		for _, f := range r.Files {
			_, _ = fmt.Fprintf(&out, "  %s  %s\n", f.Status, f.Path)
			if f.Reason != "" {
				_, _ = fmt.Fprintln(&out, "    Reason", f.Reason)
			}
		}
		out.WriteString("Record the writer exit separately and reconcile with this receipt.\n")
	case authorReconciliation:
		printReconciliation(&out, r)
	}
	if out.Len()+len(wire) > limit {
		return nil, authorLimitError(field, limit)
	}
	out.Write(wire)
	return out.Bytes(), nil
}

func (r authorReconciliation) reply(text bool) ([]byte, error) {
	r.EvidenceLimit = r.explain()
	return boundedAuthorReply(r, text, "recovery", authorRecoveryLimit)
}

func (r authorReconciliation) writerEvidence() string {
	var writer string
	switch r.WriterStatus {
	case authorUnknown:
		writer = "Writer termination unknown. The writer may still publish. Wait for confirmed termination. "
	case authorTerminated:
		writer = "Caller confirmed writer termination, exit code unknown. "
	default:
		writer = "Caller reported writer exit " + r.WriterStatus + ". "
	}
	switch r.Receipt {
	case authorMatches:
		return writer + "Receipt matches. "
	case authorMissing:
		return writer + "No receipt supplied. "
	case authorPartial:
		return writer + "Partial receipt. Check each file. "
	case authorMismatch:
		return writer + "Receipt does not match the reviewed proposal. "
	default:
		return writer + "Receipt unverified. "
	}
}

// A failed check can describe an incomplete draft even when every reviewed
// effect is visible. Only compare the current files with the proposal.
func (r authorReconciliation) explain() string {
	var out strings.Builder
	out.WriteString(r.writerEvidence())
	files, effects := r.filesMatch(), r.allEffectsMatch()
	if r.Unavailable != "" {
		out.WriteString("Current effects and structural check unknown. ")
	} else {
		switch {
		case files:
			out.WriteString("Files and permissions match the reviewed result. ")
		case !slices.ContainsFunc(r.Files, func(f authorCurrent) bool { return !f.MatchesBase }):
			out.WriteString("Files match the base. ")
		default:
			out.WriteString("Files or permissions differ from the reviewed result. ")
		}
		if effects {
			out.WriteString("All reviewed effects and links match. ")
		} else {
			out.WriteString("Some effects or links remain unconfirmed. ")
		}
		out.WriteString(r.checkEvidence())
	}
	if len(r.Changed) > 0 {
		out.WriteString("Dependencies changed. ")
	}
	if !files || !effects || len(r.Changed) > 0 || r.Receipt == authorPartial || r.Receipt == authorMismatch {
		out.WriteString("Preserve current work and ask for a decision before any repair. ")
	}
	out.WriteString("Current files cannot prove authorship or termination. Do not replay.")
	return out.String()
}

// A recognized record can still lack approval or disagree with its catalog.
func (r authorReconciliation) checkEvidence() string {
	check, record := r.Check.(markdown.Report)
	switch {
	case !record:
		if r.CheckOK {
			return "Operation check passed. "
		}
		return "Operation check failed. "
	case check.State == markdown.Partial:
		return "Structural check failed because the record is partial. "
	case !check.Valid():
		return "Structural check failed. "
	case r.CheckOK:
		return "Structural check passed. "
	case r.Kind == adrKind:
		return "Structural check passed. The catalog row is missing or differs from the ADR. "
	}
	if len(r.Effects) == 1 && r.Effects[0].Op == approveOp {
		if gate, ok := r.Effects[0].Details.(spec.Approval); ok {
			return "Structural check passed. The current approval is " + gate.State + ". "
		}
	}
	return "Structural check passed. Operation check failed. "
}

func printReconciliation(out *bytes.Buffer, r authorReconciliation) {
	printTitle(out, r.Kind+" reconcile", terminalText(r.ID))
	check := fmt.Sprint(r.CheckOK)
	if r.Unavailable != "" {
		check = authorUnknown
	}
	printRows(out, rowIndent, [][]string{{"Writer status (caller)", r.WriterStatus}, {"Receipt", r.Receipt}, {"Operation check", check}})
	if r.Unavailable != "" {
		_, _ = fmt.Fprintln(out, terminalText(r.Unavailable))
	}
	for _, f := range r.Files {
		if !f.Absent && !f.PermissionsMatch {
			_, _ = fmt.Fprintln(out, "  Owner, group or mode differs at", terminalText(f.Path))
		}
	}
	for _, e := range r.Effects {
		_, _ = fmt.Fprintf(out, "  %s %s  %s\n", e.Op, terminalText(strings.TrimSpace(e.Target+" "+e.ID)), e.Status)
		for _, l := range e.Links {
			_, _ = fmt.Fprintf(out, "    %s %s  %s\n", terminalText(l.Relation), terminalText(l.ID), l.Status)
		}
	}
	_, _ = fmt.Fprintln(out, r.EvidenceLimit)
}

func boundedAuthorReply(v any, text bool, field string, limit int) ([]byte, error) {
	body, err := marshalAuthorReply(v, field, limit)
	if err != nil {
		return nil, err
	}
	return formatAuthorReply(v, body, text, field, limit)
}
