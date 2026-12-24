package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
)

// draftFocus describes part of a plan or of a research. Only a plan has a
// command that edits it, so only a plan says whether that command accepts one.
type draftFocus struct {
	Approval *spec.Approval `json:"approval,omitempty"`
	spec.Record
	Path         string           `json:"path"`
	State        string           `json:"state"`
	Digest       string           `json:"digest"`
	Eligible     *bool            `json:"eligible,omitempty"`
	Restrictions []string         `json:"restrictions,omitempty"`
	Reasons      []string         `json:"reasons,omitempty"`
	Items        *[]draftSummary  `json:"items,omitempty"`
	Item         *spec.DraftField `json:"item,omitempty"`
}

type draftSummary struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Parent   string `json:"parent,omitempty"`
	Line     int    `json:"line"`
	EndLine  int    `json:"end_line"`
	Complete bool   `json:"complete"`
	Retired  bool   `json:"retired,omitempty"`
	Summary  string `json:"summary"`
}

func draftRequested(cmd *cobra.Command, kind string, index bool) bool {
	return (kind == spec.Research || kind == spec.Plan || kind == spec.Requirements) && (index || cmd.Flags().Changed("item") || cmd.Flags().Changed("section"))
}

func invalidDraftSelection(cmd *cobra.Command, index bool, item, section string) bool {
	return cmd.Flags().Changed("item") && item == "" || cmd.Flags().Changed("section") && section == "" ||
		index && (item != "" || section != "") || item != "" && section != ""
}

func showDraft(cmd *cobra.Command, root *os.Root, kind, query string, item, section string) error {
	r, err := inspect(root, query)
	if err != nil {
		return err
	}
	fields, err := r.DraftFields(kind)
	if err != nil {
		return err
	}
	d := r.Records[kind]
	focus := draftFocus{Record: spec.Record{Kind: kind, ID: r.ID}, Path: d.Path, Digest: d.Digest, State: d.State}
	if err := focus.selectDraft(fields, item, section); err != nil {
		return err
	}
	if kind == spec.Plan {
		g := r.Approval(kind)
		focus.Approval = &g
		focus.judgePlanEdit(root, r)
	}
	for i, reason := range focus.Reasons {
		focus.Reasons[i] = projectHint(root.Name(), reason)
	}
	data, err := requirementsReport(cmd, focus, func(w io.Writer) {
		printTitle(w, commandName(cmd), focus.ID)
		focus.print(w)
	})
	if err != nil {
		return err
	}
	return deliverRequirements(cmd.OutOrStdout(), data)
}

// judgePlanEdit says whether plan edit accepts a change of the selected item,
// and why not.
func (f *draftFocus) judgePlanEdit(root *os.Root, r spec.Report) {
	switch item := f.Item; {
	case item == nil:
	case item.Retired:
		f.Reasons = append(f.Reasons, "A retired ID cannot be reused.")
	case item.Kind == draftDecision:
		f.Reasons = append(f.Reasons, "Preserve the decision. Only an explicit sourced supersession may change the outcome.")
	case item.Kind == "M" && len(item.Incoming) > 0:
		f.Restrictions = append(f.Restrictions, "A milestone with children cannot be removed.")
	}
	_, unadopted := projectInfo(root)
	for _, err := range []error{r.DraftEligibility(), unadopted, checkDraftAccess(root, r, f.Path)} {
		if err != nil {
			f.Reasons = append(f.Reasons, err.Error())
		}
	}
	eligible := len(f.Reasons) == 0
	f.Eligible = &eligible
}

func (f *draftFocus) selectDraft(fields []spec.DraftField, item, section string) error {
	if item == "" && section == "" {
		items := make([]draftSummary, 0, len(fields))
		for _, field := range fields {
			title := []rune(strings.Join(strings.Fields(field.Text), " "))
			if len(title) > 120 {
				title = append(title[:120], '…')
			}
			items = append(items, draftSummary{ID: field.ID, Kind: field.Kind, Parent: field.Parent, Line: field.Line,
				EndLine: field.EndLine, Complete: field.Complete, Retired: field.Retired, Summary: string(title)})
		}
		f.Items = &items
		return nil
	}
	f.Item = draftByID(fields, item+section)
	if f.Item == nil || (f.Item.Kind == "section") != (section != "") {
		return &spec.RequirementError{Reason: "missing_target", ID: item + section, Detail: "Inspect the current index for the exact item or section."}
	}
	return nil
}

func (f draftFocus) print(w io.Writer) {
	rows := [][]string{{f.Path, f.State, f.Digest}}
	if f.Eligible != nil {
		rows = append(rows, []string{"Eligible", fmt.Sprint(*f.Eligible)}, []string{"Approval", f.Approval.State})
	}
	printRows(w, rowIndent, rows)
	for _, reason := range slices.Concat(f.Reasons, f.Restrictions) {
		_, _ = fmt.Fprintln(w, rowIndent+terminalText(reason))
	}
	if f.Items != nil {
		rows := [][]string{}
		for _, item := range *f.Items {
			status := ""
			if item.Retired {
				status = "retired"
			} else if !item.Complete {
				status = "incomplete"
			}
			rows = append(rows, []string{fmt.Sprintf("L%d", item.Line), item.ID, status, terminalText(item.Summary)})
		}
		printRows(w, rowIndent, rows)
		return
	}
	v := f.Item
	_, _ = fmt.Fprintf(w, "\nL%d–L%d %s  complete=%t\n%s\n", v.Line, v.EndLine, v.ID, v.Complete, terminalText(v.Block))
	for i, links := range [][]spec.ChoiceLink{v.Links, v.Incoming} {
		label := []string{"Outgoing", "Incoming"}[i]
		if links == nil {
			_, _ = fmt.Fprintln(w, label, "unavailable")
		}
		for _, l := range links {
			_, _ = fmt.Fprintf(w, "%s  %s  %s  L%d\n", label, l.Relation, terminalText(l.ID), l.Line)
		}
	}
}
