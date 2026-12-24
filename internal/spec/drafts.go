package spec

import (
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/markdown"
)

// Options controls only the new record. Its language comes from the project, its shape from the flags.
type Options struct {
	Language string
	Track    string
	Compact  bool
	// Revision is the commit that a new research starts from.
	Revision string
}

func (r Record) render(root *os.Root, opts Options) ([]byte, []*Document, error) {
	pt := lang.Template(opts.Language) == "pt-BR"
	// Pin the absence of later records through creation. A missing file
	// alone does not imply that a new draft could still be edited.
	e, err := inventory(root, r.ID)
	if err != nil {
		return nil, nil, err
	}
	// Never inspect a concurrent writer's draft as a prerequisite.
	// CreateFileIf still rejects a destination published after inventory.
	if e.has(r.Kind) {
		return nil, nil, fs.ErrExist
	}
	report, err := Inspect(root, e)
	if err != nil {
		return nil, nil, err
	}
	scope := report.Records[Requirements]
	inputs := report.inputsExcept(report.Records[r.Kind])
	if r.Kind == Execution {
		body, err := report.executionDraft(opts.Language)
		return body, inputs, err
	}
	if err := r.checkDraftStart(report); err != nil {
		return nil, nil, err
	}
	switch r.Kind {
	case Review:
		return report.reviewDraft(opts.Language, pt), inputs, nil
	case Research:
		return r.researchDraft(opts, pt), inputs, nil
	}
	f := form(r.Kind, opts.Compact, pt)
	if len(f.sections) == 0 {
		return nil, nil, fmt.Errorf("no template for %s", r.Kind)
	}
	var body strings.Builder
	body.WriteString(r.title(opts.Language, f.title))
	switch r.Kind {
	case Requirements:
		track := opts.Track
		if opts.Compact {
			track = compactTrack
		}
		fmt.Fprintf(&body, "\n- **%s** %s\n%s\n", trackLabel, track, statusLine(GatePending))
	case Plan:
		fmt.Fprintf(&body, "\n%s\n%s\n", scopeLink, statusLine(GatePending))
	}
	for i, h := range f.sections {
		fmt.Fprintf(&body, "\n## %d. %s\n\n", i+1, h)
		if r.Kind == Plan {
			writePlan(&body, i+1, scope.Criteria, pt)
		} else {
			body.WriteString(requirementShapes(opts.Compact)[i])
		}
	}
	return []byte(body.String()), inputs, nil
}

// title writes the marker and the first heading of a record.
func (r Record) title(language, name string) string {
	return marker(r.Kind, language) + "\n\n# " + name + " — " + strings.ReplaceAll(r.ID[11:], "-", " ") + "\n"
}

// requirementShapes shows the form of each item where the author writes it. The
// check asks for every value that is still missing.
func requirementShapes(compact bool) []string {
	const (
		prose  = "...\n"
		goal   = "- G-01: ...\n"
		beyond = "- NG-01: ...\n"
		rule   = "- FR-01 (G-01): ...\n"
		bound  = "- NFR-01 (G-01): ...\n"
		proof  = "- AC-01 (FR-01): ...\n  - Given ...\n  - When ...\n  - Then ...\n"
		effect = "- IMP-01 (FR-01): **...** — ...\n"
		risk   = "- RISK-01: ...\n  - Mitigation (FR-01): ...\n"
	)
	if compact {
		return []string{prose + "\n" + goal + "\n" + beyond, rule, proof, effect + "\n" + risk}
	}
	return []string{prose, prose, goal, beyond, rule, bound, proof, effect, risk, prose}
}

func (r Record) checkDraftStart(report Report) error {
	if r.Kind == Research {
		if report.Records[Review].State != markdown.Absent {
			return fmt.Errorf("research.md is protected because review.md exists")
		}
		return nil
	}

	scope := report.Records[Requirements]
	if scope.State == markdown.Absent {
		// Plans and reviews must not suggest creating a replacement for a
		// baseline that another record already depends on.
		for _, later := range []string{Plan, Execution, Review} {
			if report.Records[later].State != markdown.Absent {
				return fmt.Errorf("%s.md already exists. Restore the original requirements instead of creating a new draft", later)
			}
		}
		if r.Kind == Requirements {
			return nil
		}
		return fmt.Errorf("%s has no requirements yet. Draft them with `faber requirements new %s`", r.ID, r.ID)
	}
	if !scope.Valid() {
		return fmt.Errorf("the requirements of %s are not complete yet. See what is missing with `faber requirements check %s`", r.ID, r.ID)
	}
	if r.Kind == Plan {
		return report.readyToPlan()
	}
	return nil
}

// Each milestone of a plan has these three groups, in this order.
var milestoneKinds = []string{"TASK", validationKind, "CLOSE"}

func milestoneHeadings(pt bool) [3]string {
	if pt {
		return [3]string{"Tarefas", "Validações", "Critérios de fechamento"}
	}
	return [3]string{"Tasks", "Validations", "Closure criteria"}
}

func writePlan(b *strings.Builder, section int, criteria []string, pt bool) {
	group := func(titles []string) string {
		if pt {
			return titles[1]
		}
		return titles[0]
	}
	switch section {
	case planSummary:
		b.WriteString("...\n")
	case planDecisions:
		b.WriteString(group(partHeadings) + "\n\n- **...** — ...\n")
	case planStrategy:
		fmt.Fprintf(b, "- **%s** ...\n\n...\n\n%s\n\n- ...\n", branchLabel, group(riskHeadings))
	case planMilestones:
		labels := milestoneHeadings(pt)
		fmt.Fprintf(b, "### M01: ...\n\n#### M01 %s\n\n- M01.TASK01: ...\n\n#### M01 %s\n\n", labels[0], labels[1])
		for j, ac := range criteria {
			fmt.Fprintf(b, "- M01.VAL%02d (%s): ...\n", j+1, ac)
		}
		fmt.Fprintf(b, "\n#### M01 %s\n\n- M01.CLOSE01: ...\n", labels[2])
	case planFinal:
		b.WriteString("### Local\n\n" + group([]string{
			"- FINAL01: Verify all criteria against the final revision\n- FINAL02: Verify that the documentation and the open risks match the result\n",
			"- FINAL01: Verificar todos os critérios na revisão final\n- FINAL02: Verificar se a documentação e os riscos em aberto refletem o resultado\n",
		}))
	}
}

func (r Report) readyToPlan() error {
	if err := r.openBaseline(); err != nil {
		return err
	}
	if research := r.Records[Research]; research == nil || research.State != markdown.Absent && !inspectable(research) {
		return fmt.Errorf("cannot determine research.md dependencies. Check the record with `faber research check %s` before planning", r.ID)
	}
	return r.requireApproval(Requirements)
}
