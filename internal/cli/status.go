package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

func newStatusCmd() *cobra.Command {
	var summary bool
	cmd := &cobra.Command{Use: "status [id-or-slug]", Short: "List specs, or show where one stands",
		Long: "Without an argument, list every spec under specs/ with its records.\n\n" +
			"With an ID or a unique slug, show each record's state and digest, the issues\n" +
			"its check reports, the review verdicts and the plan items still open.\n\n" +
			"For guarded requirements edits, run faber version --json first. Check for\n" +
			"both requirements edit and requirements reconcile before using status.\n\n" +
			"Use the record digest as --expect for faber execution record and\n" +
			"faber review record.\n\n" +
			"The optional --summary --json view for one spec shows digests, diagnostics,\n" +
			"unlinked rules, open IDs, the latest evaluation and the state of the project.\n" +
			"A reviewer takes project before reading and hands it to faber review record.",
		Example: "  faber status\n  faber status expire-stale-reservations --summary --json\n  faber status 2026-12/13-expire-stale-reservations --json",
		Args: func(cmd *cobra.Command, args []string) error {
			if summary && (len(args) != 1 || !asJSON(cmd)) {
				return fmt.Errorf("%w: use status <id-or-slug> --summary --json", faber.ErrUsage)
			}
			if len(args) > 1 {
				return fmt.Errorf("%w: expected %s", faber.ErrUsage, cmd.Use)
			}
			return nil
		}, RunE: func(cmd *cobra.Command, args []string) error {
			return readProject(cmd, func(root *os.Root) error {
				if len(args) == 0 {
					return listSpecs(cmd, root)
				}
				r, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				if summary {
					report := sessionStatus(r)
					snapshot, unread, err := projectSnapshot(root, r)
					if err != nil {
						return err
					}
					report.Project, report.Unread = snapshot.String(), unread
					return writeJSON(cmd.OutOrStdout(), report)
				}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), r)
				}
				records := make([]*spec.Document, len(recordKinds))
				for i, kind := range recordKinds {
					records[i] = r.Records[kind]
				}
				printRecords(cmd, r.ID, records)
				return nil
			})
		}}
	cmd.Flags().BoolVar(&summary, "summary", false, "Show session state without full records (requires a spec and --json)")
	return cmd
}

func listSpecs(cmd *cobra.Command, root *os.Root) error {
	entries, err := spec.Discover(root)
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
		_, _ = fmt.Fprintln(out, "No specs yet.")
		printHint(out, stylerOf(cmd), "Start one with `"+invocation(root.Name())+" spec new <slug>`")
		return nil
	}
	printRows(out, rowIndent, specRows(entries))
	_, _ = fmt.Fprintln(out, counted(len(entries), "spec"))
	return nil
}

type sessionReport struct {
	ID             string                     `json:"id"`
	Records        map[string]markdown.Report `json:"records"`
	UncoveredRules []spec.RuleLocation        `json:"uncovered_rules,omitempty"`
	OpenItems      []string                   `json:"open_items"`
	Latest         *spec.ReviewRound          `json:"latest_evaluation"`
	NextFinding    string                     `json:"next_finding,omitempty"`
	// Project says what the project holds, for the reviewer who starts to read.
	Project string `json:"project"`
	// Unread says why Project has no digest.
	Unread string `json:"project_unread,omitempty"`
}

func sessionStatus(r spec.Report) sessionReport {
	out := sessionReport{ID: r.ID, Records: make(map[string]markdown.Report), UncoveredRules: r.Records[spec.Requirements].UncoveredRules}
	for kind, doc := range r.Records {
		out.Records[kind] = doc.Report
	}
	s := spec.Summarize(r)
	// A null list means progress is unavailable. An empty array means all marked.
	if s.Plan {
		out.OpenItems = []string{}
		plan := r.Records[spec.Plan]
		for _, item := range slices.Concat(plan.Items, plan.Final) {
			if !item.Checked {
				out.OpenItems = append(out.OpenItems, item.ID)
			}
		}
	}
	review := r.Records[spec.Review]
	if s.Latest >= 0 {
		latest := review.Evaluations[s.Latest].Header()
		out.Latest = &latest
	}
	if review.Valid() || review.State == markdown.Partial {
		out.NextFinding = review.NextFinding()
	}
	return out
}

func inspect(root *os.Root, query string) (spec.Report, error) {
	entry, err := spec.Resolve(root, query, "")
	if err != nil {
		return spec.Report{}, err
	}
	return spec.Inspect(root, entry)
}

// recordKinds is the order in which a spec's records are shown.
var recordKinds = []string{spec.Research, spec.Requirements, spec.Plan, spec.Execution, spec.Review}

// specRows gives each kind of record its own column, so a missing one leaves a gap.
func specRows(entries []spec.Entry) [][]string {
	rows := make([][]string, len(entries))
	for i, e := range entries {
		rows[i] = []string{e.ID}
		for _, kind := range recordKinds {
			file := ""
			if slices.Contains(e.Files, (spec.Record{ID: e.ID, Kind: kind}).Path()) {
				file = kind + ".md"
			}
			rows[i] = append(rows[i], file)
		}
	}
	return rows
}

// printRecords reports one record per row: its file, state and digest. Under each row come
// the lines that need attention: structural issues, review evaluations and open plan items.
// A record that belongs to a spec is named by its file, any other by its path.
func printRecords(cmd *cobra.Command, subject string, records []*spec.Document) {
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

func printDetails(w io.Writer, d *spec.Document) {
	var open []spec.Item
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

	for _, c := range d.Choices {
		widest = max(widest, c.Line)
	}
	for _, rule := range d.UncoveredRules {
		widest = max(widest, rule.Line)
	}
	issues := make([][]string, len(d.Issues))
	for i, issue := range d.Issues {
		issues[i] = []string{lineRef(issue.Line, widest), issue.Code, issue.Message}
	}
	for _, rule := range d.UncoveredRules {
		issues = append(issues, []string{lineRef(rule.Line, widest), rule.ID, "No declared AC link"})
	}
	printRows(w, detailIndent, issues)
	printChoices(w, d, widest)
	unanswered := make([][]string, len(d.Unanswered))
	for i, rec := range d.Unanswered {
		unanswered[i] = []string{rec.ID, "unanswered", rec.Word + " — " + terminalText(rec.Title)}
	}
	printRows(w, detailIndent, unanswered)

	evaluations := make([][]string, len(d.Evaluations))
	for i, e := range d.Evaluations {
		findings := "no open findings"
		if len(e.Open) > 0 {
			findings = "open: " + strings.Join(e.Open, ", ")
		}
		evaluations[i] = []string{lineRef(e.Line, widest), e.ID, e.Date, e.Revision, e.Verdict, findings}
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
						printRecords(cmd, entry.ID, []*spec.Document{{Report: report}})
					}
					return finishCheck(cmd, decisionArtifact(entry), report)
				}
				r, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				d := r.Records[kind]
				if !asJSON(cmd) {
					printRecords(cmd, r.ID, []*spec.Document{d})
					switch {
					case d.UnreadResearch != "":
						printHint(cmd.OutOrStdout(), stylerOf(cmd), "The research is "+d.UnreadResearch+", so its points were not compared. Run `faber research check "+r.ID+"`")
					case len(d.Unanswered) > 0:
						printHint(cmd.OutOrStdout(), stylerOf(cmd), unansweredHint(d.Unanswered[0]))
					}
				}
				return finishCheck(cmd, artifact{Kind: kind, ID: r.ID, Path: d.Path}, d)
			})
		}}
}

func unansweredHint(rec spec.Recommendation) string {
	return "No item answers these points of the research. Link each one, as [" + rec.ID + "](research.md), from the item that takes it up or leaves it out. If nobody decided that yet, ask the owner"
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

func printChoices(w io.Writer, d *spec.Document, widest int) {
	var choices [][]string
	for _, c := range d.Choices {
		detail := c.Title
		switch c.State {
		case "deferred":
			detail += " — revisit when " + c.Condition
		case "pending", "unknown":
			detail += " — reconsider affected approvals"
		case "historical":
			detail += " — outcome unrecorded"
		case "open", "delegated":
		default:
			continue
		}
		choices = append(choices, []string{lineRef(c.Line, widest), c.ID, c.State, detail})
	}
	printRows(w, detailIndent, choices)
}
