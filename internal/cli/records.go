package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

const (
	adrKind  = "adr"
	specKind = "spec"
)

// artifact is the common identity shared by every resource and operation.
type artifact struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Path   string `json:"path"`
	Title  string `json:"title,omitempty"`
	Status string `json:"status,omitempty"`
	Date   string `json:"date,omitempty"`
}

func datedArtifact(r spec.Record) artifact {
	return artifact{Kind: r.Kind, ID: r.ID, Path: r.Path()}
}

func decisionArtifact(d portal.Decision) artifact {
	return artifact{Kind: adrKind, ID: d.ID, Path: d.Path, Title: d.Title, Status: d.Status, Date: d.Date}
}

// recordHelp is the group-level help for one resource.
var recordHelp = map[string]struct{ short, long, example string }{
	specKind: {
		short: "Start a spec: one change, from requirements to review",
		long: "A spec is one change, from the first question to the last review. It has a\n" +
			"dated ID, and its records sit together in specs/YYYY-MM/DD-slug/.\n\n" +
			"new creates the spec with the draft of its requirements. The other records\n" +
			"join it later: faber research new, faber plan new, faber execution new and faber review new.\n" +
			"faber status lists every spec and shows where one stands.",
		example: "  faber spec new expire-stale-reservations --compact\n" +
			"  faber spec new move-billing-to-events --track architectural\n" +
			"  faber spec new expire-stale-reservations --date 2026-12-13 --dry-run",
	},
	spec.Requirements: {
		short: "State what must be true, and how to tell",
		long: "The requirements say what must be true when the work is done (FR, NFR) and how\n" +
			"to tell (AC). The plan and the review trace back to these acceptance criteria.\n\n" +
			"faber spec new writes the draft together with the spec. new adds it to a spec\n" +
			"that has none yet.\n" +
			"check reports structure only. Approving the content is a human decision.",
		example: "  faber requirements new expire-stale-reservations --compact\n" +
			"  faber requirements edit --help\n" +
			"  faber requirements check expire-stale-reservations\n" +
			"  faber requirements show expire-stale-reservations\n" +
			"  faber requirements list --json",
	},
	spec.Research: {
		short: "Answer one question before deciding",
		long: "A research answers one question. It says what was found, what to do with it\n" +
			"(REC-01, ...), on which sources (REF-01, ...) and on which evidence.\n\n" +
			"new creates the record with the commit that you start to examine. Write the\n" +
			"rest in Markdown and run check, which names what is missing and where.\n" +
			"While a decision waits, faber requirements check, faber plan check and\n" +
			"faber approve name each point to fix, adopt or settle that no item answers.",
		example: "  faber research new expire-stale-reservations\n" +
			"  faber research check expire-stale-reservations\n" +
			"  faber research show expire-stale-reservations --item REC-01\n" +
			"  faber research list --json",
	},
	spec.Plan: {
		short:   "Break the requirements into verifiable milestones",
		long:    "A plan declares tasks, validations, closure and final checks by ID.\nRecord progress separately with faber execution.",
		example: "  faber plan new expire-stale-reservations\n  faber plan check expire-stale-reservations\n  faber plan show expire-stale-reservations\n  faber plan list --json",
	},
	spec.Execution: {
		short:   "Track progress and evidence against a plan",
		long:    "Start a checklist from a complete plan. Record verified work or reopen it\nwithout modifying the plan. The history and checklist must agree.",
		example: "  faber execution new expire-stale-reservations\n  faber execution check expire-stale-reservations\n  faber execution show expire-stale-reservations\n  faber execution list --json\n  faber execution record --help",
	},
	spec.Review: {
		short: "Record findings and a verdict for each evaluation",
		long: "A review holds one evaluation after the other. Each one gives every acceptance\n" +
			"criterion a result, lists what it found (REV-001, ...) and ends in a verdict.\n\n" +
			"new creates the record. record appends a whole evaluation and computes the\n" +
			"first section again. No earlier evaluation changes.",
		example: "  faber review new expire-stale-reservations\n" +
			"  faber review record --help\n" +
			"  faber review check expire-stale-reservations\n" +
			"  faber review show expire-stale-reservations --index\n" +
			"  faber review show expire-stale-reservations --item REV-001\n" +
			"  faber review list --json",
	},
	adrKind: {
		short: "Record architecture decisions in the documentation portal",
		long: "Decision records live in the catalog that docs/_sidebar.md marks, by default\n" +
			"docs/internals/adr/. Create the portal first with faber docs init.\n\n" +
			"new picks the next four-digit ID, creates the file and adds the catalog row.",
		example: "  faber adr new strict-deadline --title \"Reject reservations at the deadline\"\n" +
			"  faber adr list\n" +
			"  faber adr show 0001\n" +
			"  faber adr check 0001",
	},
}

func newRecordCmd(kind string) *cobra.Command {
	help := recordHelp[kind]
	group := &cobra.Command{Use: kind, Short: help.short, Long: help.long, Example: help.example}
	group.AddCommand(newListCmd(kind), newShowCmd(kind), newRecordCheck(kind))
	switch kind {
	case adrKind:
		group.AddCommand(newDecisionDraftCmd(), newAuthorEditCmd(decisionDomain()), newAuthorReconcileCmd(decisionDomain()))
	case spec.Requirements:
		group.AddCommand(newDraftCmd(kind), newRequirementsEditCmd(), newRequirementsReconcileCmd())
	case spec.Research:
		group.AddCommand(newDraftCmd(kind))
	case spec.Plan:
		group.AddCommand(newDraftCmd(kind), newAuthorEditCmd(planDomain()), newAuthorReconcileCmd(planDomain()))
	case spec.Execution:
		group.AddCommand(newDraftCmd(kind), newExecutionRecordCmd())
	case spec.Review:
		group.AddCommand(newDraftCmd(kind), newReviewRecordCmd())
	default:
		group.AddCommand(newDraftCmd(kind))
	}
	return group
}

// newSpecCmd groups what acts on a spec as a whole. Reading one is faber status.
func newSpecCmd() *cobra.Command {
	help := recordHelp[specKind]
	group := &cobra.Command{Use: specKind, Short: help.short, Long: help.long, Example: help.example}
	group.AddCommand(newSpecDraftCmd())
	return group
}

func listArtifacts(root *os.Root, kind string) ([]artifact, error) {
	rows := []artifact{}
	if kind == adrKind {
		entries, err := portal.Decisions(root)
		if err != nil {
			return nil, err
		}
		for _, d := range entries {
			rows = append(rows, decisionArtifact(d))
		}
	} else {
		entries, err := spec.List(root, kind)
		if err != nil {
			return nil, err
		}
		for _, r := range entries {
			rows = append(rows, datedArtifact(r))
		}
	}
	return rows, nil
}

func newListCmd(kind string) *cobra.Command {
	return &cobra.Command{Use: "list", Short: "List records in ID order", Args: noArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return readProject(cmd, func(root *os.Root) error {
			records, err := listArtifacts(root, kind)
			if err != nil {
				return err
			}
			if len(records) == 0 {
				// As in status: nothing listed and nothing adopted means the next step is init.
				if _, err := projectInfo(root); err != nil {
					return err
				}
			}
			if asJSON(cmd) {
				return writeJSON(cmd.OutOrStdout(), records)
			}
			// A listing is its rows and nothing else, so the IDs can be piped to another command.
			rows := make([][]string, len(records))
			for i, r := range records {
				rows[i] = []string{r.ID, r.Status, r.Title, r.Path}
				if r.Kind != adrKind {
					rows[i] = []string{r.ID}
				}
			}
			printRows(cmd.OutOrStdout(), "", rows)
			return nil
		})
	}}
}

func readArtifact(root *os.Root, kind, query string) (artifact, []byte, error) {
	if kind == adrKind {
		d, b, err := portal.ReadDecision(root, query)
		return decisionArtifact(d), b, err
	}
	id, b, err := spec.Show(root, kind, query)
	return datedArtifact(spec.Record{Kind: kind, ID: id}), b, err
}

func showArtifact(cmd *cobra.Command, root *os.Root, kind, query string, index bool, item, section string) error {
	if kind == adrKind && index {
		return showDecisionIndex(cmd, root, query)
	}
	if kind == spec.Review && (index || cmd.Flags().Changed("item")) {
		return showReview(cmd, root, query, index, item)
	}
	if draftRequested(cmd, kind, index) {
		if invalidDraftSelection(cmd, index, item, section) {
			if cmd.Flags().Changed("section") {
				return inputError("section", "Choose --index, --item ID or --section NAME.")
			}
			return inputError("item", "Choose --index, --item ID or --section NAME.")
		}
		if kind == spec.Requirements {
			return showRequirements(cmd, root, query, item, section)
		}
		return showDraft(cmd, root, kind, query, item, section)
	}
	file, body, err := readArtifact(root, kind, query)
	if err != nil {
		return err
	}
	if asJSON(cmd) {
		return writeJSON(cmd.OutOrStdout(), struct {
			artifact
			Content string `json:"content"`
		}{file, string(body)})
	}
	_, err = cmd.OutOrStdout().Write(body)
	return err
}

func newShowCmd(kind string) *cobra.Command {
	var item, section string
	var index bool
	cmd := &cobra.Command{Use: "show <id-or-slug>", Short: "Print the record's Markdown", Args: oneArg, RunE: func(cmd *cobra.Command, args []string) error {
		return readProject(cmd, func(root *os.Root) error {
			return showArtifact(cmd, root, kind, args[0], index, item, section)
		})
	}}
	if kind == adrKind {
		cmd.Flags().BoolVar(&index, "index", false, "Inspect exact fields and the catalog row by four-digit ID, including unlisted decisions")
	}
	if kind == spec.Review {
		cmd.Flags().BoolVar(&index, "index", false, "List where the evaluations, findings and criteria stand")
		cmd.Flags().StringVar(&item, "item", "", "Read one evaluation, finding or criterion with what was said about it")
	}
	if kind == spec.Research || kind == spec.Plan {
		cmd.Flags().BoolVar(&index, "index", false, "List named sections, declarations, draft slots and retired IDs")
		cmd.Flags().StringVar(&item, "item", "", "Read a declaration with its exact source and links")
		cmd.Flags().StringVar(&section, "section", "", "Read a named narrative without subordinate headings")
	}
	if kind == spec.Requirements {
		cmd.Flags().BoolVar(&index, "index", false, "List current declarations, choices, sections and retired IDs")
		cmd.Flags().StringVar(&section, "section", "", "Read the exact named narrative, track or no-impacts field")
		cmd.Flags().StringVar(&item, "item", "", "Read a declaration by ID, with its source range and declared links")
	}
	return cmd
}

func createdArtifact(cmd *cobra.Command, file artifact, language string, preview, compact bool) error {
	if asJSON(cmd) {
		return writeJSON(cmd.OutOrStdout(), struct {
			artifact
			DryRun           bool   `json:"dry_run"`
			Language         string `json:"language"`
			TemplateLanguage string `json:"template_language"`
			Compact          bool   `json:"compact,omitempty"`
		}{file, preview, language, lang.Template(language), compact})
	}
	describeTemplate(cmd, language)
	out := cmd.OutOrStdout()
	if preview {
		printTitle(out, commandName(cmd), file.ID)
		printRows(out, rowIndent, [][]string{{"Would create", file.Path}})
		_, _ = fmt.Fprintln(out, dryRunResult)
		return nil
	}
	// A new record prints only its ID, so a script can capture it.
	_, _ = fmt.Fprintln(out, file.ID)
	return nil
}

// newSpecDraftCmd creates a spec, once, with the record every spec starts from.
func newSpecDraftCmd() *cobra.Command {
	opts := spec.Options{}
	var date string
	var preview bool
	cmd := &cobra.Command{Use: "new <slug>", Short: "Create a spec with its requirements draft",
		Long: "Create specs/YYYY-MM/DD-slug/requirements.md from the template and print the\n" +
			"spec ID. A spec is created once: a slug already in use is refused.\n\n" +
			"The slug is 3 to 6 lowercase words joined by hyphens, and the spec is dated\n" +
			"today. Use --date to choose another day, or to start a second spec under a\n" +
			"slug that an earlier one uses.",
		Example: recordHelp[specKind].example,
		Args:    oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("date") && date == "" {
				return fmt.Errorf("%w: expected a valid date YYYY-MM-DD", faber.ErrUsage)
			}
			return withWriter(cmd, preview, func(root *os.Root) error {
				draft, err := spec.New(root, args[0], date, opts)
				if errors.Is(err, spec.ErrExists) {
					return fmt.Errorf("spec %s already exists. See where it stands with `%s status %s`", draft.ID, invocation(root.Name()), draft.ID)
				}
				if err != nil {
					return err
				}
				return createDraft(cmd, root, draft, opts, preview)
			})
		}}
	addTemplateFlags(cmd, &opts)
	cmd.Flags().StringVar(&date, "date", "", "Date of the spec (YYYY-MM-DD) instead of today")
	cmd.Flags().BoolVar(&preview, "dry-run", false, "Show the path without writing")
	return cmd
}

// newDraftCmd adds one more record to a spec that already exists.
func newDraftCmd(kind string) *cobra.Command {
	opts := spec.Options{}
	var preview bool
	cmd := &cobra.Command{Use: "new <id-or-slug>", Short: "Add this record to an existing spec",
		Long: "Create " + kind + ".md from the template and print the spec ID.\n" +
			"Name the spec by its ID or by a slug that matches only one.\n" +
			"An existing file is never replaced.",
		Example: "  faber " + kind + " new expire-stale-reservations\n  faber " + kind + " new 2026-12/13-expire-stale-reservations --dry-run",
		Args:    oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return withWriter(cmd, preview, func(root *os.Root) error {
				draft, err := spec.ResolveDraft(root, kind, args[0])
				if err != nil {
					return err
				}
				return createDraft(cmd, root, draft, opts, preview)
			})
		}}
	if kind == spec.Requirements {
		// faber spec new writes this draft with the spec. This command serves a spec that
		// has none: one that started from another record, or lost the file.
		cmd.Long = "Create requirements.md from the template and print the spec ID. faber spec new\n" +
			"already writes this draft with a new spec: use this command for a spec that has\n" +
			"no requirements yet. If a plan, execution or review exists, restore the\n" +
			"original requirements.\n" +
			"Name the spec by its ID or by a slug that matches only one.\n" +
			"An existing file is never replaced."
		cmd.Example = "  faber requirements new expire-stale-reservations --compact\n  faber requirements new 2026-12/13-expire-stale-reservations --dry-run"
		addTemplateFlags(cmd, &opts)
	}
	switch kind {
	case spec.Research:
		cmd.Long += "\nCreate research before the review. Its first line under the title names the\nday and the commit that you start to examine."
	case spec.Plan:
		cmd.Long += "\nVerify scope approval and research dependencies before execution or review."
	case spec.Review:
		cmd.Long += "\nStarting review closes scope and design edits and approvals."
	}
	cmd.Flags().BoolVar(&preview, "dry-run", false, "Show the path without writing")
	return cmd
}

// addTemplateFlags offers the choices of the requirements template.
func addTemplateFlags(cmd *cobra.Command, opts *spec.Options) {
	cmd.Flags().StringVar(&opts.Track, "track", "standard", "Template to use: standard or architectural")
	cmd.Flags().BoolVar(&opts.Compact, "compact", false, "Use the four-section template instead of the full one")
}

// createDraft writes the record in the language the project chose for its specs.
func createDraft(cmd *cobra.Command, root *os.Root, draft spec.Record, opts spec.Options, preview bool) error {
	project, err := projectInfo(root)
	if err != nil {
		return err
	}
	opts.Language = project.SpecsLang
	if draft.Kind == spec.Research {
		if opts.Revision, err = workspace.Revision(root); err != nil {
			return err
		}
	}
	err = draft.Create(root, opts, preview)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists. Read it with `%s %s show %s`", draft.Path(), invocation(root.Name()), draft.Kind, draft.ID)
	}
	if err != nil {
		return err
	}
	return createdArtifact(cmd, datedArtifact(draft), opts.Language, preview, opts.Compact)
}
