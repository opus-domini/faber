package cli

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

const (
	terminalSource    = "Answered at a terminal"
	personPlaceholder = "<person who decided>"
	sourcePlaceholder = "<where they decided>"
)

type approveArgs struct {
	expect, requirements, by, source string
	preview                          bool
}

// approvalReport is the JSON document of one run. Approval is the state that
// the run leaves behind, and After the digest once a decision is recorded.
type approvalReport struct {
	ID string `json:"id"`
	spec.ApprovalView
	After  string `json:"after,omitempty"`
	DryRun bool   `json:"dry_run"`
	// basis holds the digest of each record that the decision rests on.
	basis map[string]string
}

func newApproveCmd() *cobra.Command {
	var a approveArgs
	cmd := &cobra.Command{
		Use:   "approve <id-or-slug>",
		Short: "Record a person's decision on the scope or the plan",
		Long: "Show the next decision that waits in a spec, first the requirements and then\n" +
			"the plan, with what is still open and what changed since the last approval.\n" +
			"One run records one decision.\n\n" +
			"At a terminal Faber asks, and only y or yes records the decision. The name\n" +
			"comes from git config user.name. Use --by for another person.\n\n" +
			"Anywhere else, and with --json, Faber never asks. Pass --expect, --by and\n" +
			"--source, and for a plan also --requirements. Without them the command prints\n" +
			"the complete call.\n\n" +
			"Faber records who decided, when, where and on which exact text. It does not\n" +
			"verify the person.",
		Example: "  faber approve expire-stale-reservations\n" +
			"  faber approve expire-stale-reservations --dry-run\n" +
			"  faber approve expire-stale-reservations --expect sha256:8f2c... \\\n" +
			"    --by \"Ana Lima\" --source \"Comment on PR 12\"",
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error { return runApprove(cmd, args[0], a) },
	}
	cmd.Flags().StringVar(&a.expect, "expect", "", "Complete digest of the record the person read")
	cmd.Flags().StringVar(&a.requirements, "requirements", "", "For a plan, complete digest of the approved requirements it follows")
	cmd.Flags().StringVar(&a.by, "by", "", "Person who decided (at a terminal: git config user.name)")
	cmd.Flags().StringVar(&a.source, "source", "", "Where they decided, such as a pull request comment (at a terminal: \""+terminalSource+"\")")
	cmd.Flags().BoolVar(&a.preview, "dry-run", false, "Show what the decision covers without asking or writing")
	return cmd
}

func runApprove(cmd *cobra.Command, query string, a approveArgs) error {
	report := approvalReport{DryRun: a.preview}
	if err := readProject(cmd, func(root *os.Root) error { return a.show(cmd, root, query, &report) }); err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	next := ""
	if !a.preview {
		var err error
		if next, err = recordApproval(cmd, &report, a); err != nil {
			return err
		}
	}
	switch {
	case asJSON(cmd):
		return writeJSON(out, report)
	case a.preview:
		_, _ = fmt.Fprintln(out, dryRunResult)
	default:
		_, _ = fmt.Fprintf(out, "Recorded in %s: approved by %s on %s\n", report.Path, terminalText(report.Approval.Actor), report.Approval.Date)
		printHint(out, stylerOf(cmd), terminalText(next))
	}
	return nil
}

// show finds the decision that waits, prints what it covers and, at a terminal,
// asks. It returns an error unless the decision can be recorded.
func (a *approveArgs) show(cmd *cobra.Command, root *os.Root, query string, report *approvalReport) error {
	if _, err := projectInfo(root); err != nil {
		return err
	}
	r, err := inspect(root, query)
	if err != nil {
		return err
	}
	kind, err := r.NextApproval()
	if err != nil {
		return err
	}
	report.ID, report.basis = r.ID, r.Basis(kind)
	report.ApprovalView = spec.ApprovalView{Kind: kind, Digest: r.Records[kind].Digest}
	if kind == spec.Plan {
		report.Requirements = r.Records[spec.Requirements].Digest
	}
	ask := !a.preview && !asJSON(cmd) && isTerminal(cmd.InOrStdin()) && isTerminal(cmd.OutOrStdout())
	if ask {
		a.by = cmp.Or(a.by, workspace.UserName(root))
		a.source = cmp.Or(a.source, terminalSource)
	}
	for _, value := range []*string{&a.by, &a.source} {
		*value = cmp.Or(strings.TrimSpace(*value), *value)
	}
	// Refuse a wrong call before the slower search in the Git history.
	if err := a.check(cmd, root.Name(), *report, ask); err != nil {
		return err
	}
	if err := r.CheckApproval(root, kind, a.decision(*report)); err != nil {
		return err
	}
	report.ApprovalView = r.ViewApproval(kind, func(path string, match func([]byte) bool) ([]byte, error) {
		return workspace.FindVersion(root, path, match)
	})
	if !asJSON(cmd) {
		printApprovalView(cmd, *report)
	}
	if ask {
		return askApproval(cmd, *report, a.by)
	}
	return nil
}

// sameText refuses a decision on another text.
func (a approveArgs) sameText(r approvalReport) error {
	for _, given := range []struct{ flag, value, kind, digest string }{
		{"--expect", a.expect, r.Kind, r.Digest}, {"--requirements", a.requirements, spec.Requirements, cmp.Or(r.Requirements, r.Digest)},
	} {
		switch {
		case given.value == "" || given.value == given.digest:
		case strings.HasPrefix(given.digest, given.value), strings.HasPrefix(given.digest, "sha256:"+given.value):
			// The screen shows only the start, which names no other text, and
			// other tools print a digest without its prefix.
			return fmt.Errorf("%w: pass %s with the complete digest. That of %s.md is now %s", faber.ErrUsage, given.flag, given.kind, given.digest)
		default:
			return fmt.Errorf("the decision that waits is on %s.md, and %s.md is not the text you name. Its digest is now %s. Nothing was recorded. Read it again before deciding",
				r.Kind, given.kind, given.digest)
		}
	}
	return nil
}

// attributed refuses a person or a source that Faber cannot record, and says why.
func (a approveArgs) attributed() error {
	for _, given := range []struct{ flag, value, what, placeholder string }{
		{"by", a.by, "the person who decided", personPlaceholder}, {"source", a.source, "where they decided", sourcePlaceholder},
	} {
		switch {
		case given.value == "" || spec.ValidApprovalAttribution(given.value):
		case !utf8.ValidString(given.value):
			return fmt.Errorf("%w: pass --%s as UTF-8 text. Faber cannot record %q", faber.ErrUsage, given.flag, given.value)
		case given.value != given.placeholder && strings.ContainsAny(given.value, "<>"):
			return fmt.Errorf("%w: pass --%s without < and >, which mark a placeholder. Faber cannot record %q", faber.ErrUsage, given.flag, given.value)
		default:
			return fmt.Errorf("%w: pass --%s with %s. %q says nothing about it", faber.ErrUsage, given.flag, given.what, given.value)
		}
	}
	return nil
}

// check refuses a call that cannot record the decision it names. A decision on
// another text comes first, because the complete call below must not turn it
// into a decision on this one.
func (a approveArgs) check(cmd *cobra.Command, dir string, r approvalReport, ask bool) error {
	if err := a.sameText(r); err != nil {
		return err
	}
	if err := a.attributed(); err != nil {
		return err
	}
	complete := a.expect != "" && a.by != "" && a.source != "" && (r.Kind != spec.Plan || a.requirements != "")
	switch {
	case a.preview || complete:
		return nil
	case !ask:
		return readyCommand{fmt.Errorf("%w: this run cannot ask about %s.md, because it needs a terminal for its input and its output and no --json. "+
			"See what the decision covers with `%s approve %s --dry-run`. Once the person has decided, run\n\n  %s",
			faber.ErrUsage, r.Kind, invocation(dir), r.ID, a.command(cmd, dir, r))}
	case a.by == "":
		return fmt.Errorf("%w: git config user.name is empty. Pass --by with the person who decided", faber.ErrUsage)
	default:
		return nil
	}
}

func (a approveArgs) decision(r approvalReport) spec.Approval {
	return spec.Approval{Actor: a.by, Date: time.Now().Format(time.DateOnly), Source: a.source, Digest: r.Digest, Requirements: r.Requirements}
}

// readyCommand is an error with a call to copy. The values in the call belong to
// the caller, so nothing in it can be spelled again.
type readyCommand struct{ error }

func (e readyCommand) Unwrap() error { return e.error }

// command spells the call that records this decision. A value that the caller
// did not give, or that a terminal cannot show, stays a placeholder, which the
// command refuses.
func (a approveArgs) command(cmd *cobra.Command, dir string, r approvalReport) string {
	call := []string{invocation(dir), "approve", r.ID, "--expect", r.Digest}
	if r.Kind == spec.Plan {
		call = append(call, "--requirements", r.Requirements)
	}
	for _, given := range [][3]string{{"--by", a.by, personPlaceholder}, {"--source", a.source, sourcePlaceholder}} {
		if given[1] == "" || terminalText(given[1]) != given[1] {
			given[1] = given[2]
		}
		call = append(call, given[0], shellQuote(given[1]))
	}
	if asJSON(cmd) {
		call = append(call, "--json")
	}
	return strings.Join(call, " ")
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func askApproval(cmd *cobra.Command, r approvalReport, by string) error {
	out := cmd.OutOrStdout()
	// Whatever was typed until now cannot answer a question that nobody saw.
	if err := discardTyped(cmd.InOrStdin()); err != nil {
		return fmt.Errorf("nothing was recorded, because Faber cannot discard what was typed before the question: %w", err)
	}
	_, _ = fmt.Fprintf(out, "\nFaber records the decision. It does not verify the person.\nRecord that %s approves %s? [y/N] ", terminalText(by), r.Path)
	answer, err := readAnswer(cmd.Context(), cmd.InOrStdin())
	if err != nil {
		_, _ = fmt.Fprintln(out)
		return fmt.Errorf("nothing was recorded: %w", err)
	}
	if !strings.EqualFold(answer, "y") && !strings.EqualFold(answer, "yes") {
		return errors.New("nothing was recorded, because the answer was neither y nor yes")
	}
	return nil
}

const signalDelay = 50 * time.Millisecond

// readAnswer waits for one complete line. The process turns Ctrl+C into a
// cancelled context, which a blocked read would never see.
func readAnswer(ctx context.Context, in io.Reader) (string, error) {
	type reply struct {
		line string
		err  error
	}
	replies := make(chan reply, 1)
	go func() {
		line, err := bufio.NewReader(in).ReadString('\n')
		replies <- reply{line, err}
	}()
	select {
	case <-ctx.Done():
		return "", errors.New("the question was interrupted")
	case r := <-replies:
		// The interruption has the last word. The signal of a Ctrl+C that came
		// before the line can take a moment longer than the line.
		select {
		case <-ctx.Done():
			return "", errors.New("the question was interrupted")
		case <-time.After(signalDelay):
		}
		if r.err != nil {
			return "", errors.New("the input ended before an answer")
		}
		return strings.TrimSpace(r.line), nil
	}
}

// unchanged refuses when a record under the decision is no longer the one that
// the command read. It names a command that shows each new text, because the
// question shows changes only since an approval, and never the research.
func (report *approvalReport) unchanged(r spec.Report) error {
	var changed, show []string
	for _, kind := range slices.Sorted(maps.Keys(report.basis)) {
		if r.Records[kind].Digest != report.basis[kind] {
			changed = append(changed, kind+".md")
			show = append(show, fmt.Sprintf("`faber %s show %s`", kind, r.ID))
		}
	}
	if len(changed) == 0 {
		return nil
	}
	return fmt.Errorf("%s changed before the decision was recorded. Nothing was recorded. Read the new text with %s. Then run `faber approve %s` again", inWords(changed), inWords(show), r.ID)
}

// inWords joins one or more names as "a", "a and b" or "a, b and c".
func inWords(names []string) string {
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// recordApproval takes the project lock only now, so a waiting question never
// blocks another writer. It writes to the exact text that was shown.
func recordApproval(cmd *cobra.Command, report *approvalReport, a approveArgs) (next string, err error) {
	err = withProject(cmd, false, func(root *os.Root, _ manifest.ProjectInfo) error {
		r, err := inspect(root, report.ID)
		if err != nil {
			return err
		}
		if err := report.unchanged(r); err != nil {
			return err
		}
		if cmd.Context().Err() != nil {
			return errors.New("nothing was recorded, because the command was interrupted")
		}
		edit, err := r.Approve(root, report.Kind, a.decision(*report))
		if err != nil {
			return err
		}
		if r, err = inspect(root, report.ID); err != nil {
			return err
		}
		report.After, report.Approval = edit.After, r.Approval(report.Kind)
		next = "Commit " + report.Kind + ".md, because the next approval compares with this text. " + projectHint(root.Name(), afterApproval(r, report.Kind))
		return nil
	})
	return next, err
}

// afterApproval names the step that a new approval of kind opens.
func afterApproval(r spec.Report, kind string) string {
	switch {
	case kind == spec.Plan:
		return "Start the execution record with `faber execution new " + r.ID + "`"
	case r.Records[spec.Plan].State == markdown.Absent:
		return "Create the plan with `faber plan new " + r.ID + "`"
	default:
		if _, err := r.NextApproval(); err != nil {
			return err.Error()
		}
		return "Decide on the plan with `faber approve " + r.ID + "`"
	}
}

func printApprovalView(cmd *cobra.Command, r approvalReport) {
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), r.ID)
	var counts []string
	for _, c := range r.Counts {
		if r.Kind == spec.Plan {
			counts = append(counts, counted(c.Total, c.Name))
		} else {
			counts = append(counts, fmt.Sprintf("%d %s", c.Total, c.Name))
		}
	}
	const shortDigest = len("sha256:") + 12
	rows := [][]string{{"Record", r.Path}, {"Digest", r.Digest[:shortDigest]}, {"Approval", approvalState(r)}, {"Declares", strings.Join(counts, ", ")}}
	if r.Kind == spec.Plan {
		rows = append(rows, []string{"Covers", "the work of this plan, and no commit, push, pull request or release"})
	}
	switch {
	case r.UnreadResearch != "":
		rows = append(rows, []string{"Research", r.UnreadResearch + ", so its points were not compared"})
	case len(r.Open)+len(r.Uncovered)+len(r.OpenRisks)+len(r.Unanswered)+len(r.Unaddressed) == 0:
		rows = append(rows, []string{"Open points", "none"})
	}
	printRows(out, rowIndent, rows)
	printPoints(out, "Questions without an answer", r.Open)
	if len(r.Uncovered) > 0 {
		_, _ = fmt.Fprintln(out, "Rules without a criterion")
		for _, rule := range r.Uncovered {
			_, _ = fmt.Fprintf(out, "%s%s\n", rowIndent, rule.ID)
		}
	}
	if len(r.OpenRisks) > 0 {
		_, _ = fmt.Fprintln(out, "Open risks")
		for _, risk := range r.OpenRisks {
			_, _ = fmt.Fprintf(out, "%s%s\n", rowIndent, terminalText(risk.Text))
		}
	}
	if len(r.Unaddressed) > 0 {
		_, _ = fmt.Fprintln(out, "Impacts that no task answers")
		printRows(out, rowIndent, impactRows(r.Unaddressed, ""))
	}
	if len(r.Unanswered) > 0 {
		_, _ = fmt.Fprintln(out, "Points of the research that no item answers")
		rows := make([][]string, len(r.Unanswered))
		for i, rec := range r.Unanswered {
			rows[i] = []string{rec.ID, rec.Word, terminalText(rec.Title)}
		}
		printRows(out, rowIndent, rows)
	}
	for _, c := range r.Comparisons {
		printComparison(out, stylerOf(cmd), r, c)
	}
}

func printPoints(out io.Writer, title string, choices []spec.Choice) {
	if len(choices) == 0 {
		return
	}
	_, _ = fmt.Fprintln(out, title)
	var rows [][]string
	for _, c := range choices {
		title := c.Title
		switch c.State {
		case "deferred":
			title += " — revisit when " + c.Condition
		case "historical":
			title += " — outcome unrecorded"
		}
		rows = append(rows, []string{c.ID, terminalText(title)})
	}
	printRows(out, rowIndent, rows)
}

func approvalState(r approvalReport) string {
	const damaged = "damaged, because an edit changed its lines"
	switch g := r.Approval; g.State {
	case spec.GatePending:
		// What is left of a damaged entry can look like none at all.
		if slices.ContainsFunc(r.Comparisons, func(c spec.Comparison) bool { return c.Result == spec.ComparedUnreadable }) {
			return damaged
		}
		return "none yet"
	case spec.GateUnrecorded:
		return "not recorded, because it came before Faber wrote approvals"
	case spec.GateReopened:
		// Only an unchanged plan proves which scope it was approved for.
		if len(r.Comparisons) > 0 && r.Comparisons[0].Result == spec.ComparedSame {
			return "reopened, because the scope changed after it"
		}
		return "reopened, because the file changed after it"
	default:
		return damaged
	}
}

func printComparison(out io.Writer, s styler, r approvalReport, c spec.Comparison) {
	_, _ = fmt.Fprintln(out, comparisonText(r.ID, r.Approval.State, c))
	if c.Result == spec.ComparedChanged {
		printChanges(out, s, c.Changes)
	}
}

// comparisonText says in one line how a record differs from its approved text,
// or why nobody can tell.
func comparisonText(id, state string, c spec.Comparison) string {
	file := strings.TrimPrefix(c.Path, "specs/"+id+"/")
	since := "since the last approval"
	if c.Actor != "" && c.Date != "" {
		since = "since " + terminalText(c.Actor) + " approved it on " + terminalText(c.Date)
	}
	doubt := ""
	if c.Scope {
		since = "since the scope that this plan was approved for"
		if c.Unverified {
			since = "since the scope that plan.md names now"
			doubt = ". Nothing proves that this plan was approved for that scope, so read the whole record"
		}
	}
	switch c.Result {
	case spec.ComparedSame:
		return file + " has not changed " + since
	case spec.ComparedSpacing:
		return "Only the spacing or the line endings of " + file + " changed " + since + doubt
	case spec.ComparedHeader:
		return "Only the approval lines of " + file + " changed " + since + doubt
	case spec.ComparedMissing:
		return "Git does not have the approved text of " + file + " under this path. What changed " + since + " is unknown, so read the whole record"
	case spec.ComparedUnknown:
		unknown := "What changed " + since
		if !c.Scope && state == spec.GatePending {
			unknown = "Whether it had an approval"
		}
		return "Faber could not search the whole Git history of " + file + ". " + unknown + " is unknown, so read the whole record: " + terminalText(c.Reason)
	case spec.ComparedUnreadable:
		why := "An edit damaged or removed the last approval"
		if c.Scope {
			why = "Nothing proves which scope this plan was approved for"
		}
		return why + ". What changed in " + file + " since then is unknown, so read the whole record"
	}
	return "Changes in " + file + " " + since + doubt
}

// visibleText also spells the characters that a terminal does not draw, or
// draws as a space, and the spaces at the end of a line.
func visibleText(line string) string {
	var out strings.Builder
	text := strings.TrimRight(line, " ")
	for _, r := range text {
		if unicode.IsPrint(r) && !unicode.In(r, unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point) {
			out.WriteRune(r)
			continue
		}
		quoted := strconv.QuoteRuneToASCII(r)
		out.WriteString(quoted[1 : len(quoted)-1])
	}
	return out.String() + strings.Repeat(`\x20`, len(line)-len(text))
}

func printChanges(out io.Writer, s styler, changes []spec.TextChange) {
	where := ""
	for _, change := range changes {
		if change.Where != where {
			where = change.Where
			_, _ = fmt.Fprintln(out, rowIndent+terminalText(where))
		}
		for _, line := range change.Removed {
			_, _ = fmt.Fprintln(out, detailIndent+s.wrap(ansiRed, "- "+visibleText(line)))
		}
		for _, line := range change.Added {
			_, _ = fmt.Fprintln(out, detailIndent+s.wrap(ansiGreen, "+ "+visibleText(line)))
		}
	}
}
