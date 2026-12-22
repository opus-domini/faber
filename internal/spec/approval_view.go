package spec

import (
	"bytes"
	"cmp"
	"regexp"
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
	// Decision is what the header says next to a pending approval, when it is
	// more than that the decision is pending.
	Decision string  `json:"decision,omitempty"`
	Counts   []Count `json:"counts"`
	// Open lists the questions without an answer, also the ones put off.
	// Unconfirmed lists the amendments without a recorded confirmation, and
	// Uncovered the rules without a criterion.
	Open        []Choice       `json:"open"`
	Unconfirmed []Choice       `json:"unconfirmed"`
	Uncovered   []RuleLocation `json:"uncovered"`
	Comparisons []Comparison   `json:"comparisons"`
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
	// Scope marks the requirements that changed under an approved plan. They are
	// compared with the scope that the plan names. It is Unverified when nothing
	// proves that the plan was approved for that one.
	Scope      bool `json:"scope,omitempty"`
	Unverified bool `json:"unverified,omitempty"`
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
		Open: []Choice{}, Unconfirmed: []Choice{}, Uncovered: scope.UncoveredRules, Comparisons: r.compareApproved(kind, find)}
	if v.Uncovered == nil {
		v.Uncovered = []RuleLocation{}
	}
	if decision := strings.TrimSpace(d.Decision); v.Approval.State == GatePending && decision != pending {
		v.Decision = decision
	}
	if kind == Plan {
		v.Requirements = scope.Digest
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
		case c.kind() == amendmentKind && c.State != amendmentConfirmed:
			v.Unconfirmed = append(v.Unconfirmed, c)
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
	for _, kind := range []string{"G", "NG", "FR", "NFR", "AC", impactKind, riskKind} {
		if totals[kind] > 0 {
			counts = append(counts, Count{kind, totals[kind]})
		}
	}
	return counts
}

// compareApproved never stays silent about a record that had an approval: it
// shows what changed, or says why that is unknown.
func (r Report) compareApproved(kind string, find FindVersion) []Comparison {
	d := r.Records[kind]
	g, seal, had := d.lastApproved()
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
	if seal != "" {
		var own []string
		if kind == Requirements {
			own = []string{GateProposed, GateRenew}
		}
		// The seal covers every byte of the approved text and its path. An equal
		// seal that still verifies cannot belong to another version.
		c, approved = find.compare(d, own, func(d *Document) bool {
			// Most versions do not have the seal, and reading them takes longer.
			if !bytes.Contains(d.source, []byte(seal)) {
				return false
			}
			_, found, _ := d.lastApproved()
			gate, ok := d.gate(kind)
			return ok && gate.State == GateApproved && found == seal
		})
		// The file can name another person or scope by now. The approved text
		// still names the right ones, and its seal proves it.
		if approved != nil {
			g, _, _ = approved.lastApproved()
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
		c, _ = find.compare(scope, []string{GateApproved, GateProposed, GateRenew}, func(d *Document) bool {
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
func (find FindVersion) compare(now *Document, own []string, match func(*Document) bool) (Comparison, *Document) {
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
		c.Result, c.Changes = compareText(text, now.source, own)
		return c, version(now.Path, text)
	}
	return c, nil
}

func version(path string, text []byte) *Document {
	return &Document{Report: markdown.Report{Path: path}, source: text}
}

// lostApproval tells whether a record without an approval in its header had one.
// The entry can be somewhere else by now, or only in a committed version, where
// it can have been void already. That version is no text to compare with,
// because another one can have followed it.
func (d *Document) lostApproval(find FindVersion) (bool, error) {
	// Only an approval that waits for its renewal puts this in the header.
	if strings.TrimSpace(d.Decision) == decisionRenewal {
		return true, nil
	}
	// The lines of a code block have no text here, so a record can quote the
	// approval of another one in it.
	for _, l := range markdown.Parse(d.source) {
		if movedSeal.MatchString(l.Raw) {
			return true, nil
		}
	}
	text, err := find(d.Path, func(text []byte) bool {
		if !anyTrace.Match(text) {
			return false
		}
		_, _, had := version(d.Path, text).lastApproved()
		return had
	})
	return text != nil, err
}

// lastApproved reads the last approval in the header and its seal, and reports
// whether the header has any trace of one. A later edit can damage an entry, so
// each field is read on its own. A damaged entry never gives way to an earlier
// one, whose text is not the last that was approved.
func (d *Document) lastApproved() (g Approval, seal string, had bool) {
	const none, approved, other = 0, 1, 2
	entry := none
	for line := range strings.Lines(string(d.source[:d.preambleEnd()])) {
		line = strings.TrimRight(line, " \t\r\n")
		label, value, _ := strings.Cut(line, ": ")
		switch {
		case line == gateStart+GateApproved:
			g, seal, had, entry = Approval{State: GateApproved}, "", true, approved
		case amendedGate.MatchString(line):
			// An amendment can only follow an approval.
			had, entry = true, other
		case gateTrace.MatchString(line), entry == none && sealTrace.MatchString(line):
			g, seal, had, entry = Approval{}, "", true, other
		case !strings.HasPrefix(line, ">"):
			entry = none
		case entry != approved:
		case label == "> By":
			g.Actor = value
		case label == "> Date":
			g.Date = value
		case label == "> Scope":
			g.Requirements = value
		case label == strings.TrimSuffix(gateEnd, ": ") && wholeSeal.MatchString(value):
			seal = value
		}
	}
	return g, seal, had
}

// textLine is a source line and the declaration, section or header around it.
type textLine struct{ raw, text, where string }

// same tells whether two versions keep a line. The same words under another
// declaration say something else, so the holder counts too.
func (l textLine) same(other textLine) bool { return l.text == other.text && l.where == other.where }

// compareText lists the lines that differ between two versions of a record.
// Faber can have added entries in the states of own since the earlier one.
func compareText(before, after []byte, own []string) (string, []TextChange) {
	if bytes.Equal(before, after) {
		return ComparedSame, nil
	}
	// Faber writes a decision only in the header of the requirements, which are
	// also the only record where it adds entries of its own.
	decides := len(own) > 0
	old, now := authoredLines(before, decides, nil), authoredLines(after, decides, laterEntries(before, after, own))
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

// laterEntries returns the lines of the complete entries that Faber added to
// the header after the last entry of the earlier version, each with the blank
// line above it. Any other entry counts as a change that a person made. So does
// the entry of an amendment that the record does not declare in the same words.
func laterEntries(before, after []byte, own []string) map[int]bool {
	split := func(source []byte) (header, rest string) {
		end := version("", source).preambleEnd()
		text := func(part []byte) string { return strings.ReplaceAll(string(part), "\r\n", "\n") }
		return text(source[:end]), text(source[end:])
	}
	earlier, _ := split(before)
	now, rest := split(after)
	from := 0
	if entries := wholeEntry.FindAllString(earlier, -1); len(entries) > 0 {
		last := entries[len(entries)-1]
		if from = strings.LastIndex(now, last); from < 0 {
			return nil
		}
		from += len(last)
	}
	lines, later := strings.Split(now, "\n"), map[int]bool{}
	for _, at := range wholeEntry.FindAllStringSubmatchIndex(now[from:], -1) {
		entry := wholeEntry.FindStringSubmatch(now[from+at[0] : from+at[1]])
		if !slices.Contains(own, entry[1]) || !sameAmendment(rest, entry[1:]) {
			continue
		}
		first := strings.Count(now[:from+at[0]], "\n")
		if first > 0 && lines[first-1] == "" {
			later[first-1] = true
		}
		for i := range strings.Count(now[from+at[0]:from+at[1]], "\n") + 1 {
			later[first+i] = true
		}
	}
	return later
}

// sameAmendment compares the state, the ID, the person, the date and the source
// of an entry with the amendment that the record declares.
func sameAmendment(record string, entry []string) bool {
	var fields []string
	switch entry[0] {
	case GateProposed:
		fields = []string{proposedBy, "Changed", proposalSource}
	case GateRenew:
		fields = []string{confirmedBy, confirmedDate, sourceField}
	default:
		return entry[1] == ""
	}
	_, amendment, _ := strings.Cut(record, "\n#### "+entry[1]+"\n")
	amendment, _, _ = strings.Cut(amendment, "\n#")
	for i, field := range fields {
		if !strings.Contains(amendment+"\n", "\n- **"+field+"** "+entry[2+i]+"\n") {
			return false
		}
	}
	return true
}

// authoredLines returns every source line except those in skip and, if the
// record holds one, a decision that Faber writes in the header.
func authoredLines(source []byte, decides bool, skip map[int]bool) []textLine {
	end, at := version("", source).preambleEnd(), 0
	where := holders(source)
	var out []textLine
	for i, raw := range slices.Collect(strings.Lines(string(source))) {
		l := textLine{raw: raw, text: strings.TrimRight(raw, "\r\n"), where: where[i]}
		if strings.TrimSpace(l.text) == "" {
			l.text = ""
		}
		decision, own := strings.CutPrefix(l.text, decisionField)
		own = own && decides && at < end && ownDecision(decision)
		if !skip[i] && !own {
			out = append(out, l)
		}
		at += len(raw)
	}
	return out
}

var (
	// wholeEntry is an entry of the requirements exactly as Faber writes it.
	wholeEntry = regexp.MustCompile(`(?m)^> Gate: (approved|proposed|renewal)(?: (AMD-[0-9]{2,}))?\n> By: (.+)\n> Date: ([0-9-]{10})\n> Source: (.+)\n` +
		`> Reviewed: sha256:[0-9a-f]{64}\n> Bound: sha256:[0-9a-f]{64}$`)
	amendedGate = regexp.MustCompile(`^> Gate: (?:proposed|renewal) AMD-[0-9]{2,}$`)
	wholeSeal   = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	// A person can respell, break or move these lines. Whatever is left of them
	// still tells that the record had an approval.
	gateTrace = regexp.MustCompile(`(?i)^\s*>\s*Gate\s*:`)
	sealTrace = regexp.MustCompile(`(?i)^\s*>\s*(?:Bound\s*:|(?:Reviewed|Scope)\s*:\s*sha256:)`)
	anyTrace  = regexp.MustCompile(`(?im)^\s*>\s*(?:(?:Gate|Bound)\s*:|(?:Reviewed|Scope)\s*:\s*sha256:)`)
	movedSeal = regexp.MustCompile(`(?i)^[\s>*_+-]*Bound\W*:\W*sha256:[0-9a-f]{64}`)

	headingID     = regexp.MustCompile(`^(?:M[0-9]{2,}|(?:Q|DEC|AMD)-[0-9]{2,})\b`)
	declarationID = regexp.MustCompile(`^- ([A-Z]+-[0-9]{2,}|M[0-9]{2,}\.[A-Z]+[0-9]{2,}|FINAL[0-9]{2,})\b`)
)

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
