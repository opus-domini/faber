package cli

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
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

func printReconciliation(out *bytes.Buffer, r authorReconciliation) {
	printTitle(out, r.Kind+" reconcile", terminalText(r.ID))
	printRows(out, rowIndent, [][]string{{"Writer status", r.WriterStatus}, {"Receipt", r.Receipt}, {"Structural check", fmt.Sprint(r.CheckOK)}})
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
	if r.MayStillWrite {
		out.WriteString("The original writer may still publish.\n")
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
