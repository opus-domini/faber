package spec

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const finalGroup = "FINAL"

// Standing is a limit that no later entry lifted: what the evidence of these
// items does not cover.
type Standing struct {
	IDs   []string `json:"ids"`
	Text  string   `json:"text"`
	Entry string   `json:"entry"`
}

// mark is where an item stands: the entry that put it there and its word.
// Broken holds the entries that reopened or failed it since it last held.
type mark struct {
	checked     bool
	word, entry string
	broken      []string
}

// history replays the entries over the items of a plan, in their order.
type history struct {
	plan   *Document
	order  []string
	marks  map[string]mark
	limits []Standing
	seen   []string
	// corrected holds the entries that correct each entry.
	corrected map[string][]string
	// lines holds where section 1 shows each item.
	lines map[string]int
}

func newHistory(plan *Document) *history {
	h := &history{plan: plan, marks: map[string]mark{}, corrected: map[string][]string{}, lines: map[string]int{}}
	for _, item := range slices.Concat(plan.Items, plan.Final) {
		h.order = append(h.order, item.ID)
		h.marks[item.ID] = mark{}
	}
	return h
}

func (h *history) clone() *history {
	c := *h
	c.marks, c.limits, c.seen = maps.Clone(h.marks), slices.Clone(h.limits), slices.Clone(h.seen)
	c.corrected, c.lines = maps.Clone(h.corrected), map[string]int{}
	return &c
}

func milestoneOf(id string) string {
	if strings.HasPrefix(id, finalGroup) {
		return finalGroup
	}
	m, _, _ := strings.Cut(id, ".")
	return m
}

func isTask(id string) bool    { return strings.Contains(id, ".TASK") }
func isClosure(id string) bool { return strings.Contains(id, ".CLOSE") }

// groups lists the milestones of the plan and the final checks.
func (h *history) groups() []Passage {
	var groups []Passage
	for _, m := range h.plan.Milestones {
		groups = append(groups, m.Passage)
	}
	return append(groups, Passage{ID: finalGroup, Text: form(Plan, false, h.plan.portuguese()).sections[planFinal-1]})
}

// apply checks an entry against everything before it and then takes it in.
func (h *history) apply(e Event) error {
	next := maps.Clone(h.marks)
	// The newest entry comes first, and each one keeps the order of its lines.
	var stated []Standing
	limits := h.limits
	var changed []string
	for _, o := range e.Outcomes {
		if err := distinct(o.IDs); err != nil {
			return lineError{o.Line, fmt.Errorf("%s in %s: %w", o.Word, e.ID, err)}
		}
		var err error
		switch o.Word {
		case limitWord:
			err = h.declared(o.IDs, false)
			stated = append(stated, Standing{IDs: o.IDs, Text: o.Text, Entry: e.ID})
		case liftedWord:
			limits, err = lift(limits, o)
		case correctsWord:
			err = h.earlier(o.Entries)
		case observedWord:
			err = h.declared(o.IDs, true)
		default:
			err = h.move(next, o, e.ID, changed)
			changed = append(changed, o.IDs...)
		}
		if err != nil {
			return lineError{o.Line, fmt.Errorf("%s in %s: %w", o.Word, e.ID, err)}
		}
	}
	if err := h.closed(next, changed); err != nil {
		return fmt.Errorf("%s: %w", e.ID, err)
	}
	if want := h.repairs(e); !slices.Equal(e.Repairs, want) {
		return fmt.Errorf("%s in %s: expected %s", repairsWord, e.ID, map[bool]string{true: "no such line", false: idLinks(want, Execution)}[len(want) == 0])
	}
	h.marks, h.limits, h.seen = next, slices.Concat(stated, limits), append(h.seen, e.ID)
	for _, o := range e.Outcomes {
		if o.Word != correctsWord {
			continue
		}
		for _, id := range o.Entries {
			if !slices.Contains(h.corrected[id], e.ID) {
				h.corrected[id] = append(slices.Clone(h.corrected[id]), e.ID)
			}
		}
	}
	return nil
}

func distinct(ids []string) error {
	for i, id := range ids {
		if slices.Contains(ids[:i], id) {
			return fmt.Errorf("%s is repeated", id)
		}
	}
	return nil
}

func (h *history) declared(ids []string, groups bool) error {
	for _, id := range ids {
		_, ok := h.marks[id]
		if !ok && groups {
			ok = slices.ContainsFunc(h.groups(), func(g Passage) bool { return g.ID == id })
		}
		if !ok {
			return fmt.Errorf("the plan has no %s", id)
		}
	}
	return nil
}

func (h *history) earlier(ids []string) error {
	for _, id := range ids {
		if !slices.Contains(h.seen, id) {
			return fmt.Errorf("there is no earlier %s", id)
		}
	}
	return nil
}

// move gives the items of one line their new mark.
func (h *history) move(next map[string]mark, o Outcome, entry string, changed []string) error {
	if err := h.declared(o.IDs, false); err != nil {
		return err
	}
	for _, id := range o.IDs {
		reason := "%s has two results in one entry"
		if !slices.Contains(changed, id) {
			reason = cmp.Or(wrongKind(o.Word, id), wrongState(o, h.marks[id].checked))
		}
		if reason != "" {
			return fmt.Errorf(reason, id)
		}
		m := mark{checked: slices.Contains([]string{doneWord, passedWord, archivedWord}, o.Word), word: o.Word, entry: entry}
		if o.Word == reopenedWord || o.Word == failedWord {
			m.broken = append(slices.Clone(h.marks[id].broken), entry)
		}
		next[id] = m
	}
	return nil
}

// wrongKind says why an item cannot take this word at all.
func wrongKind(word, id string) string {
	switch word {
	case doneWord:
		if !isTask(id) {
			return "%s is a check. Say that it passed, and with which result"
		}
	case passedWord, failedWord:
		if isTask(id) {
			return "%s is a task. A task is done or reopened, and its checks pass or fail"
		}
	case alsoReopenedWord:
		if !isClosure(id) && milestoneOf(id) != finalGroup {
			return "%s is no closure or final check. Reopen it with its reason"
		}
	}
	return ""
}

// wrongState says why an item cannot take this word where it stands.
func wrongState(o Outcome, checked bool) string {
	switch {
	case checked && (o.Word == doneWord || o.Word == archivedWord):
		return "%s is already marked. Leave it, or reopen it if it no longer holds"
	case checked && o.Word == failedWord:
		return "%s is marked. Reopen it, with what failed"
	case !checked && o.reopens():
		return "%s is not marked, so there is nothing to reopen"
	}
	return ""
}

// closed refuses a milestone that is closed over open work.
func (h *history) closed(marks map[string]mark, changed []string) error {
	for _, m := range h.plan.Milestones {
		if !slices.ContainsFunc(changed, func(id string) bool { return milestoneOf(id) == m.ID }) {
			continue
		}
		var open, closures []string
		for _, id := range h.order {
			switch {
			case milestoneOf(id) != m.ID:
			case isClosure(id) && marks[id].checked:
				closures = append(closures, id)
			case !isClosure(id) && !marks[id].checked:
				open = append(open, id)
			}
		}
		if len(open) > 0 && len(closures) > 0 {
			return fmt.Errorf("%s needs %s first", compactIDs(closures), compactIDs(open))
		}
	}
	return nil
}

// repairs names every entry that had reopened or failed what this one marks.
func (h *history) repairs(e Event) []string {
	broken := map[string]bool{}
	for _, o := range e.Outcomes {
		if o.Word != doneWord && o.Word != passedWord {
			continue
		}
		for _, id := range o.IDs {
			for _, entry := range h.marks[id].broken {
				broken[entry] = true
			}
		}
	}
	var entries []string
	for _, id := range h.seen {
		if broken[id] {
			entries = append(entries, id)
		}
	}
	return entries
}

// cascade lists the marks that do not outlive a reopening: the closure of the
// same milestone and every final check, which look at the finished whole.
func (h *history) cascade(outcomes []Outcome) []string {
	var stated, reopened []string
	for _, o := range outcomes {
		if slices.Contains([]string{doneWord, passedWord, failedWord, reopenedWord}, o.Word) {
			stated = append(stated, o.IDs...)
		}
		if o.Word == reopenedWord {
			reopened = append(reopened, o.IDs...)
		}
	}
	var ids []string
	for _, id := range h.order {
		if !h.marks[id].checked || slices.Contains(stated, id) {
			continue
		}
		group := milestoneOf(id)
		if slices.ContainsFunc(reopened, func(other string) bool {
			if group == finalGroup {
				return milestoneOf(other) != finalGroup
			}
			return isClosure(id) && !isClosure(other) && milestoneOf(other) == group
		}) {
			ids = append(ids, id)
		}
	}
	return ids
}

// lift takes these items off the limits that an earlier entry stated.
func lift(limits []Standing, o Outcome) ([]Standing, error) {
	var out []Standing
	lifted := map[string]bool{}
	for _, l := range limits {
		if l.Entry == o.Entries[0] {
			var rest []string
			for _, id := range l.IDs {
				if slices.Contains(o.IDs, id) {
					lifted[id] = true
				} else {
					rest = append(rest, id)
				}
			}
			l.IDs = rest
		}
		if len(l.IDs) > 0 {
			out = append(out, l)
		}
	}
	for _, id := range o.IDs {
		if !lifted[id] {
			return nil, fmt.Errorf("%s states no limit that still stands for %s", o.Entries[0], id)
		}
	}
	return out, nil
}

var progressItem = regexp.MustCompile(`^- \[[ x]\] ([A-Z0-9.]+)[: (]`)

// progress writes section 1: how many items of each milestone hold, the limits
// that stand, and every item with the entry that put it where it is.
func (h *history) progress(pt bool) string {
	f := executionForm(pt)
	var b strings.Builder
	groups := h.groups()
	h.board(&b, f, groups)
	if len(h.limits) > 0 {
		b.WriteString("\n")
	}
	for _, l := range h.limits {
		fmt.Fprintf(&b, "- **%s** %s: %s · %s\n", limitWord, compactIDs(l.IDs), l.Text, idLink(l.Entry, Execution))
	}
	phases := map[string]bool{}
	for _, item := range h.plan.Final {
		phases[item.Phase] = true
	}
	for _, g := range groups {
		fmt.Fprintf(&b, "\n### %s: %s\n\n", g.ID, g.Text)
		phase := ""
		for _, item := range slices.Concat(h.plan.Items, h.plan.Final) {
			if milestoneOf(item.ID) != g.ID {
				continue
			}
			if g.ID == finalGroup && len(phases) > 1 && item.Phase != phase {
				if phase != "" {
					b.WriteString("\n")
				}
				phase = item.Phase
				b.WriteString("#### " + phase + "\n\n")
			}
			b.WriteString(h.item(item, pt) + "\n")
		}
	}
	return b.String()
}

// board writes the table that counts what holds in each milestone.
func (h *history) board(b *strings.Builder, f executionLayout, groups []Passage) {
	b.WriteString(f.progress + "\n\n" + f.computed + "\n\n" + f.table + "\n| --- | ---: | --- |\n")
	for _, g := range groups {
		done, total := 0, 0
		var open []string
		for _, id := range h.order {
			if milestoneOf(id) != g.ID {
				continue
			}
			total++
			if h.marks[id].checked {
				done++
			} else {
				open = append(open, id)
			}
		}
		rest := "—"
		if len(open) > 0 {
			rest = compactIDs(open)
		}
		fmt.Fprintf(b, "| %s: %s | "+f.count+" | %s |\n", g.ID, strings.ReplaceAll(g.Text, "|", `\|`), done, total, rest)
	}
}

func (h *history) item(item Item, pt bool) string {
	m := h.marks[item.ID]
	box, links := "- [ ] ", ""
	if m.checked {
		box = "- [x] "
	}
	if refs := slices.Concat(item.Criteria, item.Impacts); len(refs) > 0 {
		links = " (" + strings.Join(refs, ", ") + ")"
	}
	line := box + item.ID + links + ": " + item.Text
	if m.entry == "" {
		return line
	}
	how := ""
	switch {
	case m.word == failedWord && pt:
		how = "falhou em "
	case m.word == failedWord:
		how = "failed in "
	case !m.checked && pt:
		how = "reaberto em "
	case !m.checked:
		how = "reopened in "
	}
	line += " · " + how + idLink(m.entry, Execution)
	if later := h.corrected[m.entry]; len(later) > 0 {
		line += ", " + map[bool]string{true: "corrigida em ", false: "corrected in "}[pt] + idLinks(later, Execution)
	}
	return line
}
