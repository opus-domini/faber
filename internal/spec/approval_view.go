package spec

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

// ApprovalView is what a person reads before a decision on one record.
type ApprovalView struct {
	Kind   string `json:"kind"`
	Path   string `json:"path"`
	Digest string `json:"digest"`
	// Requirements is the digest of the approved scope that a plan follows.
	Requirements string   `json:"requirements,omitempty"`
	Approval     Approval `json:"approval"`
	Counts       []Count  `json:"counts"`
	// Open lists the questions without an answer, also the ones put off.
	// Uncovered lists the rules without a criterion.
	Open      []Choice       `json:"open"`
	Uncovered []RuleLocation `json:"uncovered"`
	// OpenRisks lists what a plan accepts without a solution.
	OpenRisks []Rule `json:"open_risks,omitempty"`
	// Unanswered lists what the research recommends and no item answers.
	Unanswered []Recommendation `json:"unanswered"`
	// Unaddressed lists the impacts that no task of the plan answers.
	Unaddressed []Impact `json:"unaddressed,omitempty"`
	// UnreadResearch is the state of a research that fails its check, so its
	// points could not be compared.
	UnreadResearch string       `json:"unread_research,omitempty"`
	Comparisons    []Comparison `json:"comparisons"`
}

// Count is the number of declarations of one family.
type Count struct {
	Name  string `json:"name"`
	Total int    `json:"total"`
}

// Results of a comparison with the text under the last approval.
const (
	ComparedChanged = "changed"
	ComparedSame    = "same"
	// ComparedSpacing means that only spacing or line endings differ.
	ComparedSpacing = "spacing"
	// ComparedHeader means that only lines that Faber writes differ.
	ComparedHeader = "approval lines"
	// ComparedMissing means that Git does not have the approved text, and
	// ComparedUnknown that Git could not be read.
	ComparedMissing = "missing"
	ComparedUnknown = "unknown"
	// ComparedUnreadable means that an edit damaged the last approval, so the
	// record no longer tells which text was approved. For the scope of a plan
	// it means that nothing in the plan points to another one than the current.
	ComparedUnreadable = "unreadable"
)

// Comparison tells how a record differs from the text of its last approval, or
// how the requirements differ from the scope that a plan was approved for.
type Comparison struct {
	Path    string       `json:"path"`
	Result  string       `json:"result"`
	Actor   string       `json:"actor"`
	Date    string       `json:"date"`
	Reason  string       `json:"reason,omitempty"`
	Changes []TextChange `json:"changes,omitempty"`
	// Items lists the declarations that are no longer what the owner approved.
	Items []Drift `json:"items,omitempty"`
	// Scope marks the requirements that changed under an approved plan. They are
	// compared with the scope that the plan names. It is Unverified when nothing
	// proves that the plan was approved for that one.
	Scope      bool `json:"scope,omitempty"`
	Unverified bool `json:"unverified,omitempty"`
}

// Words for what happened to an approved declaration.
const (
	DriftChanged = "changed"
	DriftGone    = "gone"
	DriftNew     = "new"
)

// Drift is one declaration that differs from the approved text. CitedBy names
// the items that rest on it, in this record and in the others.
type Drift struct {
	ID      string   `json:"id"`
	Change  string   `json:"change"`
	CitedBy []string `json:"cited_by"`
}

// TextChange holds neighboring lines that were removed or added under one
// declaration, section or header.
type TextChange struct {
	Where   string   `json:"where"`
	Removed []string `json:"removed,omitempty"`
	Added   []string `json:"added,omitempty"`
}

// FindVersion returns the newest committed text of a file that match accepts.
// It returns nil when Git has none.
type FindVersion func(path string, match func([]byte) bool) ([]byte, error)

// ViewApproval gathers what the decision on a record covers.
func (r Report) ViewApproval(kind string, find FindVersion) ApprovalView {
	d, scope := r.Records[kind], r.Records[Requirements]
	v := ApprovalView{Kind: kind, Path: d.Path, Digest: d.Digest, Approval: r.Approval(kind),
		Open: []Choice{}, Uncovered: scope.UncoveredRules, Unanswered: append([]Recommendation{}, d.Unanswered...), UnreadResearch: d.UnreadResearch, Comparisons: r.compareApproved(kind, find)}
	if v.Uncovered == nil {
		v.Uncovered = []RuleLocation{}
	}
	if kind == Plan {
		v.Requirements = scope.Digest
		v.OpenRisks, v.Unaddressed = d.OpenRisks, d.Unaddressed
		work, final, _ := d.PlanDeclarations()
		v.Counts = []Count{{"milestone", len(d.Milestones)}, {"item", len(work)}, {"final check", len(final)}}
	} else {
		v.Counts = d.declared()
	}
	for _, c := range scope.Choices {
		switch {
		case c.State == questionDelegated && kind == Requirements:
			// The plan still has to answer it.
		case c.kind() == "Q" && c.State != questionAnswered:
			v.Open = append(v.Open, c)
		}
	}
	return v
}

// declared counts the families of a scope in the order of the record.
func (d *Document) declared() []Count {
	totals := map[string]int{"AC": len(d.Criteria), impactKind: len(d.Impacts)}
	for id := range d.Rules {
		kind, _, _ := strings.Cut(id, "-")
		totals[kind]++
	}
	for _, item := range d.Scope {
		totals[item.Kind]++
	}
	var counts []Count
	for _, kind := range []string{"G", "NG", "FR", guaranteeKind, "AC", impactKind, riskKind} {
		if totals[kind] > 0 {
			counts = append(counts, Count{kind, totals[kind]})
		}
	}
	return counts
}

// SinceApproval tells how the text of a record differs from the one that the
// owner approved last, and which items rest on what changed. It is empty while
// the approval still covers the text, and for a record that never had one.
func (r Report) SinceApproval(kind string, find FindVersion) []Comparison {
	if r.Approval(kind).State == GateApproved || !inspectable(r.Records[kind]) {
		return nil
	}
	out := r.compareApproved(kind, find)
	for i := range out {
		for j := range out[i].Items {
			out[i].Items[j].CitedBy = r.citing(out[i].Items[j].ID)
		}
	}
	return out
}

func (r Report) citing(id string) []string {
	ids := []string{}
	for _, kind := range kinds {
		for _, edge := range r.Records[kind].edges(kind) {
			if edge.ID == id && edge.from != "" && !slices.Contains(ids, edge.from) {
				ids = append(ids, edge.from)
			}
		}
	}
	return ids
}

// compareApproved never stays silent about a record that had an approval: it
// shows what changed, or says why that is unknown.
func (r Report) compareApproved(kind string, find FindVersion) []Comparison {
	d := r.Records[kind]
	seal, had := d.lastApproved()
	c := Comparison{Path: d.Path, Result: ComparedUnreadable}
	var approved *Document
	if !had {
		lost, err := d.lostApproval(find)
		if err != nil {
			c.Result, c.Reason = ComparedUnknown, err.Error()
			return []Comparison{c}
		}
		if !lost {
			return []Comparison{}
		}
	}
	// The file can name another person or scope by now. The approved text still
	// names the right ones, and its seal proves it.
	g := d.header().approval()
	if seal != "" {
		// The seal covers every byte of the approved text and its path. An equal
		// seal that still verifies cannot belong to another version.
		c, approved = find.compare(d, func(d *Document) bool {
			// Most versions do not have the seal, and reading them takes longer.
			if !bytes.Contains(d.source, []byte(seal)) {
				return false
			}
			gate, ok := d.gate()
			return ok && gate.State == GateApproved && d.header().note.bound == seal
		})
		if approved != nil {
			g = approved.header().approval()
			c.Actor, c.Date = g.Actor, g.Date
		}
	}
	if kind != Plan {
		return []Comparison{c}
	}
	return append([]Comparison{c}, r.compareScope(g, approved != nil, find)...)
}

// compareScope compares the requirements with the ones that a plan was approved
// for. Only the approved text of the plan proves which ones those were, because
// a later edit can name others.
func (r Report) compareScope(plan Approval, verified bool, find FindVersion) []Comparison {
	scope := r.Records[Requirements]
	if verified && plan.Requirements == scope.Digest {
		return nil
	}
	c := Comparison{Path: scope.Path, Result: ComparedUnreadable}
	if plan.Requirements != "" && plan.Requirements != scope.Digest {
		c, _ = find.compare(scope, func(d *Document) bool {
			return manifest.HashContent(d.source) == plan.Requirements
		})
	}
	if verified {
		c.Actor, c.Date = plan.Actor, plan.Date
	}
	c.Scope, c.Unverified = true, !verified
	return []Comparison{c}
}

// compare finds the version that match accepts and lists what differs from it.
func (find FindVersion) compare(now *Document, match func(*Document) bool) (Comparison, *Document) {
	c := Comparison{Path: now.Path}
	// The file itself can still be the approved text, as in a plan whose scope
	// changed. Git has nothing to add then.
	if match(now) {
		c.Result = ComparedSame
		return c, now
	}
	text, err := find(now.Path, func(text []byte) bool { return match(version(now.Path, text)) })
	switch {
	case err != nil:
		c.Result, c.Reason = ComparedUnknown, err.Error()
	case text == nil:
		c.Result = ComparedMissing
	default:
		approved := version(now.Path, text)
		c.Result, c.Changes = compareText(approved, now)
		if c.Result == ComparedChanged {
			c.Items = drift(approved.parts(""), now.parts(""), c.Changes)
		}
		return c, approved
	}
	return c, nil
}

// drift names the declarations that the changed lines belong to, in the order of
// the file, and then the ones that are gone.
func drift(approved, now []Part, changes []TextChange) []Drift {
	had := func(parts []Part, id string) bool {
		return slices.ContainsFunc(parts, func(p Part) bool { return p.ID == id })
	}
	var out []Drift
	for _, p := range now {
		switch {
		case !had(approved, p.ID):
			out = append(out, Drift{ID: p.ID, Change: DriftNew, CitedBy: []string{}})
		case slices.ContainsFunc(changes, func(c TextChange) bool { return c.Where == p.ID }):
			out = append(out, Drift{ID: p.ID, Change: DriftChanged, CitedBy: []string{}})
		}
	}
	for _, p := range approved {
		if !had(now, p.ID) {
			out = append(out, Drift{ID: p.ID, Change: DriftGone, CitedBy: []string{}})
		}
	}
	return out
}

func version(path string, text []byte) *Document {
	return &Document{Report: markdown.Report{Path: path}, source: text}
}

// lostApproval tells whether a record without an approval in its header had one.
// The comment can be somewhere else by now, or only in a committed version, where
// it can have been void already. That version is no text to compare with,
// because another one can have followed it.
func (d *Document) lostApproval(find FindVersion) (bool, error) {
	if d.tracesApproval() {
		return true, nil
	}
	text, err := find(d.Path, func(text []byte) bool {
		if !anyNote.Match(text) {
			return false
		}
		_, had := version(d.Path, text).lastApproved()
		return had
	})
	return text != nil, err
}

// tracesApproval tells whether anything of the comment that Faber writes is left
// in the record. The lines of a code block have no text here, so a record can
// quote the approval of another one in it.
func (d *Document) tracesApproval() bool {
	return slices.ContainsFunc(markdown.Parse(d.source), func(l markdown.Line) bool { return noteTrace.MatchString(l.Raw) }) ||
		slices.ContainsFunc(markdown.Comments(d.source), anyNote.MatchString)
}

// lastApproved reads the seal of the last approval, and reports whether the
// header has any trace of one. The comment alone tells it, because a person can
// change the lines above it. A damaged comment never gives way to an earlier
// approval, whose text is not the last that was approved.
func (d *Document) lastApproved() (seal string, had bool) {
	h := d.header()
	if h.note.bound != "" {
		return h.note.bound, true
	}
	state := h.approval().State
	return "", !sameWords(string(d.source[h.from:h.to]), statusLine(state)) || state != GatePending && state != GateUnrecorded
}

// textLine is a source line and the declaration, section or header around it.
type textLine struct{ raw, text, where string }

// same tells whether two versions keep a line. The same words under another
// declaration say something else, so the holder counts too.
func (l textLine) same(other textLine) bool { return l.text == other.text && l.where == other.where }

// compareText lists the lines that differ between two versions of a record. The
// approval lines count too, unless Faber wrote the later ones.
func compareText(before, after *Document) (string, []TextChange) {
	if bytes.Equal(before.source, after.source) {
		return ComparedSame, nil
	}
	own := after.ownApproval()
	old, now := before.authoredLines(own), after.authoredLines(own)
	if slices.EqualFunc(old, now, func(a, b textLine) bool { return a.raw == b.raw }) {
		return ComparedHeader, nil
	}
	blank := func(l textLine) bool { return l.text == "" }
	old, now = slices.DeleteFunc(old, blank), slices.DeleteFunc(now, blank)
	if slices.EqualFunc(old, now, func(a, b textLine) bool { return a.where == b.where && sameWords(a.text, b.text) }) {
		return ComparedSpacing, nil
	}
	return ComparedChanged, changedLines(old, now)
}

func sameWords(a, b string) bool { return slices.Equal(strings.Fields(a), strings.Fields(b)) }

// ownApproval tells whether Faber wrote the approval lines for this very text.
func (d *Document) ownApproval() bool {
	g, ok := d.gate()
	return ok && g.decided()
}

// authoredLines returns every source line, without the approval lines if Faber
// wrote them. What follows their comment on its last line is the author's.
func (d *Document) authoredLines(own bool) []textLine {
	h := d.header()
	first, last, rest := -1, -1, ""
	if own {
		first, last = bytes.Count(d.source[:h.from], []byte("\n")), bytes.Count(d.source[:h.to], []byte("\n"))
		rest, _, _ = strings.Cut(string(d.source[h.to:]), "\n")
	}
	where := holders(d.source)
	var out []textLine
	for i, raw := range slices.Collect(strings.Lines(string(d.source))) {
		if own && i >= first && i <= last {
			if i < last || strings.TrimSpace(rest) == "" {
				continue
			}
			raw = rest + "\n"
		}
		l := textLine{raw: raw, text: strings.TrimRight(raw, "\r\n"), where: where[i]}
		if strings.TrimSpace(l.text) == "" {
			l.text = ""
		}
		out = append(out, l)
	}
	return out
}

// holders names what holds each source line: a declaration by its ID, or the
// heading above the line, or the header of the record.
func holders(source []byte) []string {
	names := make([]string, bytes.Count(source, []byte("\n"))+1)
	fill := func(from int, name string) {
		for i := from - 1; i < len(names); i++ {
			names[i] = name
		}
	}
	current, section := "Header", false
	fill(1, current)
	for _, l := range markdown.ParseWithLiteralTags(source, outlineParameters(source)) {
		switch id := declarationID.FindStringSubmatch(l.Raw); {
		case l.Level >= 2:
			section = true
			current = cmp.Or(strings.TrimSpace(l.WithLabels), strings.Trim(l.Raw, "# "))
			if id := headingID.FindString(current); id != "" {
				current = id
			}
			fill(l.Number, current)
		case section && l.ItemLines > 0 && id != nil:
			fill(l.Number, id[1])
			fill(bytes.Count(source[:l.ItemEnd], []byte("\n"))+2, current)
		}
	}
	return names
}

// changedLines pairs the longest run of lines that both versions keep in the
// same order. Every other line was removed or added. It works from the end, so
// a block that was put above a similar one shows up from its first line.
func changedLines(old, now []textLine) []TextChange {
	for len(old) > 0 && len(now) > 0 && old[len(old)-1].same(now[len(now)-1]) {
		old, now = old[:len(old)-1], now[:len(now)-1]
	}
	start := 0
	for start < len(old) && start < len(now) && old[start].same(now[start]) {
		start++
	}
	old, now = old[start:], now[start:]
	var out []TextChange
	run := 0
	change := func(l textLine) *TextChange {
		i := slices.IndexFunc(out[run:], func(c TextChange) bool { return c.Where == l.where })
		if i < 0 {
			out = append(out, TextChange{Where: l.where})
			return &out[len(out)-1]
		}
		return &out[run+i]
	}
	i, j := 0, 0
	for _, pair := range append(commonLines(old, now), [2]int{len(old), len(now)}) {
		for ; i < pair[0]; i++ {
			c := change(old[i])
			c.Removed = append(c.Removed, old[i].text)
		}
		for ; j < pair[1]; j++ {
			c := change(now[j])
			c.Added = append(c.Added, now[j].text)
		}
		i, j, run = i+1, j+1, len(out)
	}
	return out
}

// The table of a comparison grows with the product of both sizes. Beyond this
// limit the changed part counts as replaced, which is still a true answer.
const comparisonLimit = 1 << 24

// commonLines returns the index pairs of a longest common subsequence.
func commonLines(old, now []textLine) [][2]int {
	width := len(now) + 1
	if (len(old)+1)*width > comparisonLimit {
		return nil
	}
	// Each cell holds the length for the first i and the first j lines.
	length := make([]int32, (len(old)+1)*width)
	for i := 1; i <= len(old); i++ {
		for j := 1; j <= len(now); j++ {
			if old[i-1].same(now[j-1]) {
				length[i*width+j] = length[(i-1)*width+j-1] + 1
			} else {
				length[i*width+j] = max(length[(i-1)*width+j], length[i*width+j-1])
			}
		}
	}
	var pairs [][2]int
	for i, j := len(old), len(now); i > 0 && j > 0; {
		switch {
		case old[i-1].same(now[j-1]):
			i, j = i-1, j-1
			pairs = append(pairs, [2]int{i, j})
		case length[(i-1)*width+j] > length[i*width+j-1]:
			i--
		default:
			j--
		}
	}
	slices.Reverse(pairs)
	return pairs
}
