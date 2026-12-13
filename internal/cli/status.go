package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/initiative"
	"github.com/opus-domini/faber/internal/markdown"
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
					for _, e := range entries {
						cmd.Printf("%s  %s\n", e.ID, strings.ReplaceAll(strings.Join(e.Files, " "), "specs/"+e.ID+"/", ""))
					}
					if len(entries) == 0 {
						cmd.Printf("No initiatives yet. Start one with %s spec new <slug>\n", invocation(root.Name()))
					}
					return nil
				}
				r, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), r)
				}
				cmd.Println(r.ID)
				for _, kind := range []string{initiative.Research, initiative.Spec, initiative.Plan, initiative.Review} {
					describeRecord(cmd, r.Records[kind])
				}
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

func describeRecord(cmd *cobra.Command, d *initiative.Document) {
	describeReport(cmd, d.Report)
	for _, e := range d.Evaluations {
		open := "no open findings"
		if len(e.Open) > 0 {
			open = "open: " + strings.Join(e.Open, ", ")
		}
		cmd.Printf("  %s · %s · %s · %s\n", e.Phase, e.Revision, e.Verdict, open)
	}
	if !d.Valid() {
		return
	}
	for _, items := range [][]initiative.Item{d.Items, d.Final} {
		for _, item := range items {
			if !item.Checked {
				cmd.Printf("  L%d  [ ] %s\n", item.Line, strings.TrimSpace(item.ID+" "+item.Text))
			}
		}
	}
}

func describeReport(cmd *cobra.Command, d markdown.Report) {
	cmd.Println(strings.TrimSpace(d.Path + " · " + d.State + " " + d.Digest))
	for _, issue := range d.Issues {
		cmd.Printf("  %s:%d  %s  %s\n", d.Path, issue.Line, issue.Code, issue.Message)
	}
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
						describeReport(cmd, report)
					}
					return finishCheck(cmd, decisionArtifact(entry), report)
				}
				r, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				d := r.Records[kind]
				if !asJSON(cmd) {
					describeRecord(cmd, d)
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
