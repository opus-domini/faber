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
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

func newStatusCmd() *cobra.Command {
	var summary bool
	cmd := &cobra.Command{Use: "status [id-or-slug]", Short: "List specs, or show where one stands",
		Long: "Without an argument, list every spec under specs/ with its records.\n\n" +
			"With an ID or a unique slug, show each record with its digest and approval, the\n" +
			"issues that its check reports, the evaluations, the open plan items and, on the\n" +
			"last lines, where the spec stands and what the project holds now.\n\n" +
			"Use the digest of a record as --expect for faber execution record and\n" +
			"faber review record. A reviewer takes the project line before reading and\n" +
			"hands it to faber review record with --read.\n\n" +
			"--summary --json gives the same facts about one spec without the parsed records.",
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
				now := standing{Approvals: approvals(r), Stands: r.Stands()}
				snapshot, unread, err := projectSnapshot(root, r)
				if err != nil {
					return err
				}
				now.Project, now.Unread = snapshot.String(), unread
				switch {
				case summary:
					return writeJSON(cmd.OutOrStdout(), sessionStatus(r, now))
				case asJSON(cmd):
					return writeJSON(cmd.OutOrStdout(), struct {
						spec.Report
						standing
					}{r, now})
				}
				records := make([]*spec.Document, len(recordKinds))
				for i, kind := range recordKinds {
					records[i] = r.Records[kind]
				}
				printRecords(cmd, r.ID, records, func(kind string) string { return recordFact(r, kind) })
				out := cmd.OutOrStdout()
				printRows(out, rowIndent, [][]string{{"Stands", now.Stands}, {"Project", now.Project}})
				if unread != "" {
					printHint(out, stylerOf(cmd), unread)
				}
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
	standing
}

// standing holds what is computed from the whole spec and from the project.
type standing struct {
	Approvals map[string]spec.Approval `json:"approvals"`
	Stands    string                   `json:"stands"`
	// Project says what the project holds, for the reviewer who starts to read.
	Project string `json:"project"`
	// Unread says why Project has no digest.
	Unread string `json:"project_unread,omitempty"`
}

// approvals gives the state of each approval that Faber computes, which the file
// alone does not tell.
func approvals(r spec.Report) map[string]spec.Approval {
	out := map[string]spec.Approval{}
	for _, kind := range []string{spec.Requirements, spec.Plan} {
		if r.Records[kind].State != markdown.Absent {
			out[kind] = r.Approval(kind)
		}
	}
	return out
}

// recordFact says in a few words where a record stands.
func recordFact(r spec.Report, kind string) string {
	d := r.Records[kind]
	switch {
	case d.State == markdown.Absent, d.State == markdown.Unrecognized:
		return ""
	case kind == spec.Requirements || kind == spec.Plan:
		g := r.Approval(kind)
		if g.State == spec.GateApproved {
			return "approved by " + terminalText(g.Actor) + " on " + g.Date
		}
		return g.State
	case kind == spec.Execution && d.Replays():
		s := spec.Summarize(r)
		fact := fmt.Sprintf("%d of %d", s.Items.Marked+s.Final.Marked, s.Items.Total+s.Final.Total)
		if len(d.Limits) > 0 {
			fact += ", " + counted(len(d.Limits), "limit")
		}
		return fact
	case kind == spec.Review && len(d.Evaluations) > 0:
		latest := d.Evaluations[len(d.Evaluations)-1]
		return latest.Verdict + " in " + latest.ID
	}
	return ""
}

func sessionStatus(r spec.Report, now standing) sessionReport {
	out := sessionReport{ID: r.ID, standing: now, Records: make(map[string]markdown.Report), UncoveredRules: r.Records[spec.Requirements].UncoveredRules}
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

// printRecords reports one record per row: its file, state, digest and, with fact, where it
// stands. Under each row come the lines that need attention: structural issues, review
// evaluations and open plan items. A record that belongs to a spec is named by its file, any
// other by its path.
func printRecords(cmd *cobra.Command, subject string, records []*spec.Document, fact func(kind string) string) {
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), subject)
	rows := make([][]string, len(records))
	for i, d := range records {
		rows[i] = []string{strings.TrimPrefix(d.Path, "specs/"+subject+"/"), d.State, d.Digest}
		if fact != nil {
			rows[i] = append(rows[i], fact(recordKinds[i]))
		}
	}
	lines := alignRows(rowIndent, rows)
	for i, d := range records {
		_, _ = fmt.Fprintln(out, lines[i])
		printDetails(out, d)
	}
}

func printDetails(w io.Writer, d *spec.Document) {
	var open []spec.Item
	if d.Replays() {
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
	printRows(w, detailIndent, impactRows(d.Unaddressed, "no task"))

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

func impactRows(impacts []spec.Impact, state string) [][]string {
	rows := make([][]string, len(impacts))
	for i, impact := range impacts {
		text := impact.Text
		if impact.Area != "" {
			text = impact.Area + " — " + text
		}
		rows[i] = []string{impact.ID, state, terminalText(text)}
	}
	return rows
}

func newRecordCheck(kind string) *cobra.Command {
	since := ""
	if kind == spec.Requirements || kind == spec.Plan {
		since = " If the record had an\napproval and changed since, the check also names each item that changed and what\ncites it."
	}
	return &cobra.Command{Use: "check <id-or-slug>", Short: "Check structure without approving content",
		Long: "Print the record's state and digest, then every structural issue with its line.\n" +
			"Exit 0 only when the record is recognized: complete and consistent.\n\n" +
			"A passing check means the record is well formed. Whether its content is\n" +
			"right stays a human decision." + since,
		Args: oneArg, RunE: func(cmd *cobra.Command, args []string) error {
			return readProject(cmd, func(root *os.Root) error {
				if kind == adrKind {
					entry, body, err := portal.ReadDecision(root, args[0])
					if err != nil {
						return err
					}
					report := entry.Check(body)
					if !asJSON(cmd) {
						printRecords(cmd, entry.ID, []*spec.Document{{Report: report}}, nil)
					}
					return finishCheck(cmd, decisionArtifact(entry), report, nil)
				}
				r, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				d := r.Records[kind]
				var since []spec.Comparison
				if kind == spec.Requirements || kind == spec.Plan {
					since = r.SinceApproval(kind, func(path string, match func([]byte) bool) ([]byte, error) {
						return workspace.FindVersion(root, path, match)
					})
				}
				if !asJSON(cmd) {
					printRecords(cmd, r.ID, []*spec.Document{d}, nil)
					printDrift(cmd.OutOrStdout(), r, since)
					switch {
					case d.UnreadResearch != "":
						printHint(cmd.OutOrStdout(), stylerOf(cmd), "The research is "+d.UnreadResearch+", so its points were not compared. Run `faber research check "+r.ID+"`")
					case len(d.Unanswered) > 0:
						printHint(cmd.OutOrStdout(), stylerOf(cmd), unansweredHint(d.Unanswered[0]))
					}
				}
				return finishCheck(cmd, artifact{Kind: kind, ID: r.ID, Path: d.Path}, d, since)
			})
		}}
}

func unansweredHint(rec spec.Recommendation) string {
	return "No item answers these points of the research. Link each one, as [" + rec.ID + "](research.md), from the item that takes it up or leaves it out. If nobody decided that yet, ask the owner"
}

// printDrift names what the owner approved and is no longer there, so nobody
// takes the old approval for this text.
func printDrift(out io.Writer, r spec.Report, since []spec.Comparison) {
	for _, c := range since {
		file := strings.TrimPrefix(c.Path, "specs/"+r.ID+"/")
		who := "the last approval"
		if c.Actor != "" {
			who = terminalText(c.Actor) + " approved it on " + terminalText(c.Date)
		}
		switch {
		case c.Result == spec.ComparedSame:
			continue
		case c.Result != spec.ComparedChanged:
			state := r.Approval(strings.TrimSuffix(file, ".md")).State
			_, _ = fmt.Fprintln(out, rowIndent+comparisonText(r.ID, state, c))
			continue
		case len(c.Items) == 0:
			_, _ = fmt.Fprintf(out, "%s%s changed since %s, outside its items\n", rowIndent, file, who)
			continue
		}
		_, _ = fmt.Fprintf(out, "%s%s changed since %s\n", rowIndent, file, who)
		rows := make([][]string, len(c.Items))
		for i, item := range c.Items {
			rows[i] = []string{item.ID, item.Change, ""}
			if len(item.CitedBy) > 0 {
				rows[i][2] = "cited by " + strings.Join(item.CitedBy, ", ")
			}
		}
		printRows(out, detailIndent, rows)
	}
	if slices.ContainsFunc(since, func(c spec.Comparison) bool { return c.Result != spec.ComparedSame }) {
		next := "The owner has to approve this text again"
		if closed := r.Frozen(); closed != "" {
			next = "Approvals are closed, because " + closed + ".md exists. Undo the change, or move it to a new spec"
		}
		_, _ = fmt.Fprintln(out, rowIndent+next)
	}
}

func finishCheck(cmd *cobra.Command, file artifact, record interface{ Valid() bool }, since []spec.Comparison) error {
	if asJSON(cmd) {
		err := writeJSON(cmd.OutOrStdout(), struct {
			artifact
			OK            bool              `json:"ok"`
			Record        any               `json:"record"`
			SinceApproval []spec.Comparison `json:"since_approval,omitempty"`
		}{file, record.Valid(), record, since})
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
