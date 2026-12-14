package spec

import (
	"fmt"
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
			return layout{"Requisitos", []string{"Resumo e problema", "Contexto atual e evidências", "Objetivos", "Fora de escopo", "Requisitos funcionais", "Requisitos não funcionais e invariantes", "Critérios de aceitação", "Consequências esperadas", "Riscos e mitigação", "Questões em aberto e sugestões"}}
		}
		return layout{"Requirements", []string{"Summary and Problem", "Current Context (Repository Evidence)", "Goals", "Out of Scope (Non-Goals)", "Functional Requirements", "Non-Functional Requirements and Invariants", "Acceptance Criteria", "Expected Impacts (Architecture, Contracts, CLI/API, Docs)", "Risks and Mitigations", "Open Questions and Suggested Defaults"}}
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
	case Research:
		if pt {
			return layout{"Pesquisa", []string{"Resumo", "Pergunta e escopo", "Fontes consultadas", "Situação atual", "Comparação", "Pré-requisitos e riscos", "Recomendações", "Questões em aberto"}}
		}
		return layout{"Research", []string{"Executive Summary", "Central Question and Scope", "Sources Consulted", "Current Project State", "Direct Comparison", "Enabling Prerequisites and Risks", "Recommendations", "Open Questions"}}
	}
	return layout{}
}

func marker(kind string) string { return "<!-- faber:" + kind + " v1 -->" }

func (r Record) render(root *os.Root, opts Options) ([]byte, error) {
	pt := lang.Template(opts.Language) == "pt-BR"
	f := form(r.Kind, opts.Compact, pt)
	if len(f.sections) == 0 {
		return nil, fmt.Errorf("no template for %s", r.Kind)
	}
	draft := "Draft"
	if pt {
		draft = "Rascunho"
	}
	var scope *Document
	if r.Kind == Plan || r.Kind == Review {
		var err error
		scope, err = r.scope(root)
		if err != nil {
			return nil, err
		}
	}
	var body strings.Builder
	fmt.Fprintf(&body, "%s\n# %s — %s\n\n> %s · %s · `%s`\n", marker(r.Kind), f.title, strings.ReplaceAll(r.ID[11:], "-", " "), draft, opts.Language, r.Path())
	if r.Kind == Requirements {
		track := opts.Track
		if opts.Compact {
			track = "standard (compact)"
		}
		fmt.Fprintf(&body, "> Track: %s\n", track)
	}
	if scope != nil {
		fmt.Fprintf(&body, "> Requirements: `%s`\n", scope.Path)
	}
	if r.Kind == Review {
		body.WriteString("> Phase: ...\n> Revision: ...\n> Verdict: PENDING\n")
	}
	r.writeSections(&body, f, opts, scope, pt)
	return []byte(body.String()), nil
}
func (r Record) writeSections(body *strings.Builder, f layout, opts Options, scope *Document, pt bool) {
	for i, h := range f.sections {
		fmt.Fprintf(body, "\n## %d. %s\n", i+1, h)
		if r.Kind == Requirements {
			writeRequirements(body, i, opts.Compact)
		}
		if r.Kind == Plan {
			writePlan(body, i, scope.Criteria, pt)
		}
		if r.Kind == Review && i == 2 {
			writeTrace(body, scope.Criteria)
		}
		if r.Kind == Research && i == 2 {
			body.WriteString("\n- REF-01: ...\n")
		}
	}
}

func writeRequirements(body *strings.Builder, i int, compact bool) {
	if i == 4 || compact && i == 1 {
		body.WriteString("\n- FR-01: ...\n")
	}
	if i == 5 || compact && i == 1 {
		body.WriteString("\n- NFR-01: ...\n")
	}
	if i == 6 || compact && i == 2 {
		body.WriteString("\n- AC-01: ...\n")
	}
}

func (r Record) scope(root *os.Root) (*Document, error) {
	e, err := inventory(root, r.ID)
	if err != nil {
		return nil, err
	}
	report, err := Inspect(root, e)
	if err != nil {
		return nil, err
	}
	scope := report.Records[Requirements]
	if scope.State == markdown.Absent {
		return nil, fmt.Errorf("%s has no requirements yet. Draft them with `faber requirements new %s`", r.ID, r.ID)
	}
	if !scope.Valid() {
		return nil, fmt.Errorf("the requirements of %s are not complete yet. See what is missing with `faber requirements check %s`", r.ID, r.ID)
	}
	return scope, nil
}

func writePlan(b *strings.Builder, i int, criteria []string, pt bool) {
	if i == 4 {
		b.WriteString("\n### M01: ...\n\n- [ ] M01.TASK01: ...\n")
		for j, ac := range criteria {
			fmt.Fprintf(b, "- [ ] M01.VAL%02d (%s): ...\n", j+1, ac)
		}
		b.WriteString("- [ ] M01.CLOSE01: ...\n")
	}
	if i == 5 {
		if pt {
			b.WriteString("\n- [ ] Verificar todos os critérios na revisão final.\n- [ ] Conferir documentação e pendências da fase.\n")
			return
		}
		b.WriteString("\n- [ ] Verify all criteria against the final revision.\n- [ ] Recheck documentation and outstanding work for this phase.\n")
	}
}
