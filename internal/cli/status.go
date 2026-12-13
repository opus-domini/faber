package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/initiative"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/pkg/faber"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{Use: "status [id-or-slug]", Short: "List initiatives, or show where one stands",
		Long: "Without an argument, list every initiative under specs/ with its files.\n\n" +
			"With an ID or a unique slug, show each record's state and digest, the issues\n" +
			"its check reports, the review verdicts and the plan items still open.\n\n" +
			"Start every session here. The digest printed for a record is the --expect\n" +
			"value that faber plan record and faber review reassess require.",
		Example: "  faber status\n  faber status expire-stale-reservations\n  faber status 2026-12/13-expire-stale-reservations --json",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("%w: expected %s", faber.ErrUsage, cmd.Use)
			}
			return nil
		}, RunE: func(cmd *cobra.Command, args []string) error {
			return readProject(cmd, func(root *os.Root) error {
				if len(args) == 0 {
					entries, err := initiative.Discover(root)
					if err != nil {
						return err
					}
					if len(entries) == 0 {
						// An empty list in a directory nobody adopted would point at the wrong next step.
						if _, err := projectInfo(root); err != nil {
							return err
						}
					}
					if asJSON(cmd) {
						return writeJSON(cmd.OutOrStdout(), entries)
					}
					out := cmd.OutOrStdout()
					printTitle(out, commandName(cmd), root.Name())
					if len(entries) == 0 {
						_, _ = fmt.Fprintln(out, "No initiatives yet.")
						printHint(out, stylerOf(cmd), "Start one with `"+invocation(root.Name())+" spec new <slug>`")
						return nil
					}
					printRows(out, rowIndent, initiativeRows(entries))
					_, _ = fmt.Fprintln(out, counted(len(entries), "initiative"))
					return nil
				}
				r, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), r)
				}
				records := make([]*initiative.Document, len(recordKinds))
				for i, kind := range recordKinds {
					records[i] = r.Records[kind]
				}
				printRecords(cmd, r.ID, records)
				return nil
			})
		}}
}

func inspect(root *os.Root, query string) (initiative.Report, error) {
	entry, err := initiative.Resolve(root, query, "")
	if err != nil {
		return initiative.Report{}, err
	}
	return initiative.Inspect(root, entry)
}

// recordKinds is the order in which an initiative's records are shown.
var recordKinds = []string{initiative.Research, initiative.Spec, initiative.Plan, initiative.Review}

// initiativeRows gives each kind of record its own column, so a missing one leaves a gap.
func initiativeRows(entries []initiative.Entry) [][]string {
	rows := make([][]string, len(entries))
	for i, e := range entries {
		rows[i] = []string{e.ID}
		for _, kind := range recordKinds {
			file := ""
			if slices.Contains(e.Files, (initiative.Record{ID: e.ID, Kind: kind}).Path()) {
				file = kind + ".md"
			}
			rows[i] = append(rows[i], file)
		}
	}
	return rows
}

// printRecords reports one record per row: its file, state and digest. Under each row come
// the lines that need attention: structural issues, review evaluations and open plan items.
// A record that belongs to an initiative is named by its file, any other by its path.
func printRecords(cmd *cobra.Command, subject string, records []*initiative.Document) {
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), subject)
	rows := make([][]string, len(records))
	for i, d := range records {
		rows[i] = []string{strings.TrimPrefix(d.Path, "specs/"+subject+"/"), d.State, d.Digest}
	}
	lines := alignRows(rowIndent, rows)
	for i, d := range records {
		_, _ = fmt.Fprintln(out, lines[i])
		printDetails(out, d)
	}
}

func printDetails(w io.Writer, d *initiative.Document) {
	var open []initiative.Item
	if d.Valid() {
		for _, item := range slices.Concat(d.Items, d.Final) {
			if !item.Checked {
				open = append(open, item)
			}
		}
	}
	widest := 0
	for _, issue := range d.Issues {
		widest = max(widest, issue.Line)
	}
	for _, e := range d.Evaluations {
		widest = max(widest, e.Line)
	}
	for _, item := range open {
		widest = max(widest, item.Line)
	}

	issues := make([][]string, len(d.Issues))
	for i, issue := range d.Issues {
		issues[i] = []string{lineRef(issue.Line, widest), issue.Code, issue.Message}
	}
	printRows(w, detailIndent, issues)

	evaluations := make([][]string, len(d.Evaluations))
	for i, e := range d.Evaluations {
		findings := "no open findings"
		if len(e.Open) > 0 {
			findings = "open: " + strings.Join(e.Open, ", ")
		}
		evaluations[i] = []string{lineRef(e.Line, widest), e.Phase, e.Revision, e.Verdict, findings}
	}
	printRows(w, detailIndent, evaluations)

	items := make([][]string, len(open))
	for i, item := range open {
		items[i] = []string{lineRef(item.Line, widest), "[ ]", item.ID, item.Text}
	}
	printRows(w, detailIndent, items)
}

func newRecordCheck(kind string) *cobra.Command {
	return &cobra.Command{Use: "check <id-or-slug>", Short: "Check structure without approving content",
		Long: "Print the record's state and digest, then every structural issue with its line.\n" +
			"Exit 0 only when the record is recognized: complete and consistent.\n\n" +
			"A passing check means the record is well formed. Whether its content is\n" +
			"right stays a human decision.",
		Args: oneArg, RunE: func(cmd *cobra.Command, args []string) error {
			return readProject(cmd, func(root *os.Root) error {
				if kind == adrKind {
					entry, body, err := portal.ReadDecision(root, args[0])
					if err != nil {
						return err
					}
					report := entry.Check(body)
					if !asJSON(cmd) {
						printRecords(cmd, entry.ID, []*initiative.Document{{Report: report}})
					}
					return finishCheck(cmd, decisionArtifact(entry), report)
				}
				r, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				d := r.Records[kind]
				if !asJSON(cmd) {
					printRecords(cmd, r.ID, []*initiative.Document{d})
				}
				return finishCheck(cmd, artifact{Kind: kind, ID: r.ID, Path: d.Path}, d)
			})
		}}
}

func finishCheck(cmd *cobra.Command, file artifact, record interface{ Valid() bool }) error {
	if asJSON(cmd) {
		err := writeJSON(cmd.OutOrStdout(), struct {
			artifact
			OK     bool `json:"ok"`
			Record any  `json:"record"`
		}{file, record.Valid(), record})
		if err != nil {
			return err
		}
	}
	if !record.Valid() {
		return faber.ErrCheckFailed
	}
	return nil
}
