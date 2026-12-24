package cli

import (
	"os"
	"path"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/spec"
)

type challengeHandoff struct {
	Role    string `json:"role"`
	Owner   string `json:"owner"`
	Command string `json:"command"`
	Path    string `json:"path"`
	Field   string `json:"field"`
	Line    int    `json:"line"`
	Digest  string `json:"digest"`
	Current string `json:"current"`
	Summary string `json:"summary"`
	Notice  string `json:"notice"`
}

func newChallengeCmd() *cobra.Command {
	var field, input string
	group := &cobra.Command{Use: challengeRole, Short: "Return a decision challenge to the record author"}
	cmd := &cobra.Command{
		Use: "handoff <path>", Args: oneArg, Short: "Locate one existing field and return a read-only handoff",
		Long: `Use a dated requirements, research or plan path with a visible
narrative field, or a listed Proposed ADR and alternatives or consequences.
Supply [{"op":"handoff","summary":"..."}] on stdin. The owner decides
what belongs in the field and verifies authority before proposing any edit.
No file is written. The handoff grants no permission.`,
		Example: `  faber challenge handoff specs/2026-01/01-name-the-clock/plan.md --field strategy --input - --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if input != "-" || !authorLabel(field) || !authorPath(args[0]) {
				return inputError("input", "Name one existing path, --field and --input -.")
			}
			body, err := readAuthorStdin(cmd.InOrStdin(), "input", authorInputLimit)
			if err != nil {
				return err
			}
			summary, err := singlePortalOp(body, handoffOp, "summary")
			if err != nil {
				return err
			}
			if !markdown.ValidProseCharacters(summary) || !markdown.HasVisibleContent([]byte(summary)) {
				return inputError("summary", "Supply a visible decision summary.")
			}
			return readProject(cmd, func(root *os.Root) error {
				h := challengeHandoff{Role: challengeRole, Path: args[0], Field: field, Summary: summary, Notice: "Read only. The named author must review the summary and confirm authority before proposing a change."}
				if err := h.inspect(root); err != nil {
					return err
				}
				return h.print(cmd)
			})
		},
	}
	cmd.Flags().StringVar(&field, "field", "", "Existing visible narrative field for the owning author")
	cmd.Flags().StringVar(&input, "input", "", "Read one JSON handoff operation from stdin with -")
	group.AddCommand(cmd)
	return group
}

func (h *challengeHandoff) inspect(root *os.Root) error {
	if strings.HasPrefix(h.Path, "docs/") {
		return h.inspectDecision(root)
	}
	r, err := namedRecord(h.Path)
	if err != nil {
		return err
	}
	switch r.Kind {
	case spec.Requirements, spec.Plan, spec.Research:
	default:
		return inputError("path", "Hand a challenge to the requirements, research, plan or ADR author.")
	}
	snapshot, err := captureAuthorSnapshot(root, spec.RecordPaths(r.ID))
	if err != nil {
		return err
	}
	d := spec.InspectSnapshot(r.ID, snapshot.source).Records[r.Kind]
	h.Current, h.Line, err = d.HandoffSection(r.Kind, h.Field)
	if err != nil {
		return err
	}
	h.Digest, h.Owner, h.Command = d.Digest, r.Kind, r.Kind+" edit "+r.ID
	if r.Kind == spec.Research {
		// The author changes the Markdown and checks it.
		h.Command = "research check " + r.ID
	}
	return snapshot.verify(root)
}

func (h *challengeHandoff) inspectDecision(root *os.Root) error {
	id, _, _ := strings.Cut(path.Base(h.Path), "-")
	paths, err := portal.DecisionPaths(root, id)
	if err != nil {
		return err
	}
	snapshot, err := captureAuthorSnapshot(root, paths)
	if err != nil {
		return err
	}
	d, err := portal.InspectDecision(snapshot.source, id)
	if err != nil {
		return err
	}
	if d.Path != h.Path || !d.Matches || d.Status != "Proposed" || (h.Field != "alternatives" && h.Field != "consequences") {
		return inputError("field", "Use alternatives or consequences of one listed Proposed ADR.")
	}
	f := d.Fields[h.Field]
	h.Current, h.Line = f.Text, f.Line
	h.Digest, h.Owner, h.Command = manifest.HashContent([]byte(snapshot.source[h.Path])), docsRole, "adr edit "+id
	return snapshot.verify(root)
}

func (h challengeHandoff) print(cmd *cobra.Command) error {
	wire, err := marshalAuthorReply(h, "handoff", authorProposalLimit)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if asJSON(cmd) {
		return deliverRequirements(out, wire)
	}
	printTitle(out, commandName(cmd), h.Owner)
	printRows(out, rowIndent, [][]string{{"Destination", terminalText(h.Path)}, {"Field", terminalText(h.Field)}, {"Current", terminalText(h.Current)}, {"Summary", terminalText(h.Summary)}, {"Decision", h.Notice}})
	return nil
}
