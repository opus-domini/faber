package spec

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/markdown"
)

// Options controls only the new record. Its language comes from the project, its shape from the flags.
type Options struct {
	Language string
	Track    string
	Compact  bool
}

type layout struct {
	title    string
	sections []string
}

func form(kind string, compact, pt bool) layout {
	switch kind {
	case Requirements:
		if compact && pt {
			return layout{"Requisitos", []string{"Problema e escopo (incluindo fora de escopo)", "Requisitos (FR / NFR)", "Critérios de aceitação", "Consequências, riscos e questões em aberto"}}
		}
		if compact {
			return layout{"Requirements", []string{"Problem and Scope (Including Out of Scope)", "Requirements (FR / NFR)", "Acceptance Criteria", "Impacts and Risks (Code, Docs, and Open Questions)"}}
		}
		if pt {
			return layout{"Requisitos", []string{"Resumo e problema", "Contexto atual e evidências", "Objetivos", "Fora de escopo", "Requisitos funcionais", "Requisitos não funcionais e invariantes", "Critérios de aceitação", "Consequências esperadas", "Riscos e mitigação", "Decisões e questões em aberto"}}
		}
		return layout{"Requirements", []string{"Summary and Problem", "Current Context (Repository Evidence)", "Goals", "Out of Scope (Non-Goals)", "Functional Requirements", "Non-Functional Requirements and Invariants", "Acceptance Criteria", "Expected Impacts (Architecture, Contracts, CLI/API, Docs)", "Risks and Mitigations", "Decisions and Open Questions"}}
	case Review:
		if pt {
			return layout{"Revisão técnica", []string{"Resumo", "Verificação por dimensão", "Rastreabilidade", "Achados", "Próximos passos"}}
		}
		return layout{"Independent review", []string{"Executive Summary", "Verification by Axis", "AC Traceability", "Findings", "Recommended Next Steps"}}
	case Plan:
		if pt {
			return layout{"Plano de implementação", []string{"Resumo e objetivo", "Decisões e limites", "Documentação e ADRs", "Estratégia e sequência", "Marcos de implementação", "Validação integrada final"}}
		}
		return layout{"Implementation plan", []string{"Executive Summary and Target State", "Architectural Decisions and Boundaries", "Impact on docs and ADRs", "Execution Strategy and Ordering", "Implementation Milestones", "Final Integrated Validation"}}
	case Execution:
		return layout{title: executionForm(pt).title}
	case Research:
		if pt {
			return layout{"Pesquisa", []string{"Pergunta e escopo", "Fontes consultadas", "Comparação com o projeto", "Recomendação, riscos e incertezas"}}
		}
		return layout{"Research", []string{"Question and Scope", "Sources", "Comparison with This Project", "Recommendation, Risks and Uncertainties"}}
	}
	return layout{}
}

func marker(kind string) string {
	if kind == Plan || kind == Requirements {
		return "<!-- faber:" + kind + " v6 -->"
	}
	return "<!-- faber:" + kind + " v2 -->"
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
		body, err := report.executionDraft(pt)
		return body, inputs, err
	}
	if err := r.checkDraftStart(report); err != nil {
		return nil, nil, err
	}
	f := form(r.Kind, opts.Compact, pt)
	if len(f.sections) == 0 {
		return nil, nil, fmt.Errorf("no template for %s", r.Kind)
	}
	draft := "Record"
	if pt {
		draft = "Registro"
	}
	var body strings.Builder
	fmt.Fprintf(&body, "%s\n# %s — %s\n\n> %s · %s · `%s`\n", marker(r.Kind), f.title, strings.ReplaceAll(r.ID[11:], "-", " "), draft, opts.Language, r.Path())
	if r.Kind == Requirements {
		track := opts.Track
		if opts.Compact {
			track = "standard (compact)"
		}
		fmt.Fprintf(&body, "> Track: %s\n> Decision: PENDING\n", track)
	}
	if r.Kind == Plan || r.Kind == Review {
		fmt.Fprintf(&body, "> Requirements: `%s`\n", scope.Path)
	}
	if r.Kind == Review {
		body.WriteString("\n" + indexStart + "\n" + indexEnd + "\n")
		date := time.Now().Format(time.DateOnly)
		body.WriteString(roundDraft(pt, 1, date, "...", "...", scope.Criteria, nil))
		return indexedDraft(body.String(), date, pt), inputs, nil
	}
	r.writeSections(&body, f, scope, pt)
	return []byte(body.String()), inputs, nil
}
func (r Record) writeSections(body *strings.Builder, f layout, scope *Document, pt bool) {
	for i, h := range f.sections {
		fmt.Fprintf(body, "\n## %d. %s\n", i+1, h)
		if r.Kind == Requirements && i == len(f.sections)-1 {
			if pt {
				body.WriteString("\n### Questões\n\n### Decisões\n\n### Emendas\n")
			} else {
				body.WriteString("\n### Questions\n\n### Decisions\n\n### Amendments\n")
			}
		}
		if r.Kind == Plan {
			writePlan(body, i, scope.Criteria, pt)
		}
		if r.Kind == Research && i == 1 {
			body.WriteString("\n- REF-01: ...\n")
		}
	}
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

// A milestone has the same three sections in the plan and the execution record.
var milestoneKinds = []string{"TASK", "VAL", "CLOSE"}

func milestoneHeadings(pt bool) [3]string {
	if pt {
		return [3]string{"Tarefas", "Validações", "Critérios de fechamento"}
	}
	return [3]string{"Tasks", "Validations", "Closure criteria"}
}

func writePlan(b *strings.Builder, i int, criteria []string, pt bool) {
	if i == 4 {
		labels := milestoneHeadings(pt)
		fmt.Fprintf(b, "\n### M01: ...\n\n#### M01 %s\n\n- M01.TASK01: ...\n\n#### M01 %s\n\n", labels[0], labels[1])
		for j, ac := range criteria {
			fmt.Fprintf(b, "- M01.VAL%02d (%s): ...\n", j+1, ac)
		}
		fmt.Fprintf(b, "\n#### M01 %s\n\n- M01.CLOSE01: ...\n", labels[2])
	}
	if i == 5 {
		b.WriteString("\n### Local\n")
		if pt {
			b.WriteString("\n- FINAL01: Verificar todos os critérios na revisão final.\n- FINAL02: Conferir documentação e pendências da fase.\n")
			return
		}
		b.WriteString("\n- FINAL01: Verify all criteria against the final revision.\n- FINAL02: Recheck documentation and outstanding work for this phase.\n")
	}
}

func (r Report) readyToPlan() error {
	if err := r.openBaseline(); err != nil {
		return err
	}
	if research := r.Records[Research]; research == nil || research.State != markdown.Absent && !draftReadable(research) {
		return fmt.Errorf("cannot determine research.md dependencies. Check the record with `faber research check %s` before planning", r.ID)
	}
	return r.requireApproval(Requirements)
}
