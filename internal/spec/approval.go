package spec

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

// States of an approval. Only GateApproved lets the work advance.
const (
	GatePending  = "pending"
	GateApproved = "approved"
	GateProposed = "proposed"
	// GateReopened marks an approval that no longer covers the text: the record
	// or the scope under a plan changed, or an amendment was confirmed.
	GateReopened = "reopened"
	// GateInvalid marks approval lines that say nothing, and an approved text
	// that changed after the work began, when no decision can cover it anymore.
	GateInvalid = "invalid"
	// GateUnrecorded marks a record that was decided on before Faber wrote
	// approvals. Its words can tell who decided, and nothing here proves it.
	GateUnrecorded = "unrecorded"
)

// The text of each state in the header.
var statusText = map[string]string{
	GatePending: GatePending, GateUnrecorded: GateUnrecorded, GateApproved: GateApproved,
	GateProposed: "amendment proposed", GateReopened: GateReopened,
}

func stateOf(status string) string {
	for state, text := range statusText {
		if text == status {
			return state
		}
	}
	return GateInvalid
}

// headerStates names what the header of a record can say. Only requirements
// have amendments.
func headerStates(kind string) []string {
	states := []string{GatePending, GateUnrecorded, GateApproved}
	if kind == Requirements {
		states = append(states, GateProposed, GateReopened)
	}
	return states
}

// approvalNote is the comment under the approval lines. It holds what a person
// has no use for: the digests, and one line for each approval that a later one
// or an amendment replaced.
type approvalNote struct {
	kind                   string
	reviewed, scope, bound string
	earlier                []string
}

const (
	approvedNote = "approval"
	amendedNote  = "amendment"
	noteEnd      = " -->"
	noteIndent   = "     "
)

var (
	wholeNote = regexp.MustCompile(`^\r?\n\r?\n<!-- faber:(approval|amendment)\r?\n((?: {5}earlier sha256:[0-9a-f]{64}(?: [^\r\n<>]*)?\r?\n)*)` +
		` {5}reviewed (sha256:[0-9a-f]{64})\r?\n(?: {5}scope (sha256:[0-9a-f]{64})\r?\n)? {5}bound (sha256:[0-9a-f]{64}) -->`)
	// A person can respell, break or move the comment. Whatever is left of it
	// still tells that the record had an approval.
	brokenNote = regexp.MustCompile(`^\s*<!--\s*(?i:faber:(?:approval|amendment))\b`)
	noteLines  = regexp.MustCompile(`^[^\r\n]*(?:\r?\n[ \t]+(?:earlier|reviewed|scope|bound)\b[^\r\n]*)*`)
	otherText  = regexp.MustCompile(`<!--|\n[ \t]*\r?\n`)
	noteTrace  = regexp.MustCompile(`(?i)^[\s>*_+-]*(?:<!--\s*)?(?:faber:(?:approval|amendment)\b|bound\W+sha256:[0-9a-f]{64})`)
	anyNote    = regexp.MustCompile(`(?i)faber:(?:approval|amendment)\b|bound\W+sha256:[0-9a-f]{64}`)
	amendedBy  = regexp.MustCompile(`^\[(AMD-[0-9]{2,})\]\(#amd-[0-9]{2,}\)$`)
)

// readApprovalNote reads the comment that follows the header, and returns where
// the approval lines end. A damaged comment belongs to them, but says nothing.
func readApprovalNote(source []byte, end int) (approvalNote, int) {
	rest := source[end:]
	m := wholeNote.FindSubmatch(rest)
	if m == nil {
		return approvalNote{}, end + damagedNote(rest)
	}
	n := approvalNote{kind: string(m[1]), reviewed: string(m[3]), scope: string(m[4]), bound: string(m[5])}
	for line := range strings.Lines(string(m[2])) {
		n.earlier = append(n.earlier, strings.TrimPrefix(strings.TrimRight(line, "\r\n"), noteIndent+"earlier "))
	}
	return n, end + len(m[0])
}

// damagedNote returns the length of a comment that an edit damaged. The next
// approval replaces it, so a comment without its end stops at the last line
// that Faber wrote, and the text of the author below it stays.
func damagedNote(rest []byte) int {
	at := len(brokenNote.Find(rest))
	if at == 0 {
		return 0
	}
	body, _, closed := bytes.Cut(rest[at:], []byte("-->"))
	if closed && !otherText.Match(body) {
		return at + len(body) + len("-->")
	}
	return at + len(noteLines.Find(rest[at:]))
}

// Approval describes the latest recorded scope or design gate.
type Approval struct {
	State        string `json:"state"`
	Actor        string `json:"actor,omitempty"`
	Date         string `json:"date,omitempty"`
	Source       string `json:"source,omitempty"`
	Digest       string `json:"reviewed,omitempty"`
	Requirements string `json:"requirements,omitempty"`
	Amendment    string `json:"amendment,omitempty"`
}

// Approval returns the current gate independently of the structural check.
// A plan for an earlier scope remains readable while its author revises it.
func (r Report) Approval(kind string) Approval {
	d := r.Records[kind]
	if d == nil || !inspectable(d) {
		return Approval{State: GateInvalid}
	}
	g, ok := d.gate()
	switch {
	case !g.decided():
		if !ok {
			g.State = GateInvalid
		}
		return g
	case g.State == GateInvalid:
		return g
	case !ok:
		// The words of an amendment say nothing about a text that changed later.
		g.State, g.Amendment = GateReopened, ""
	case kind == Plan && g.Requirements != r.Records[Requirements].Digest:
		g.State = GateReopened
	case !d.Valid():
		g.State = GateInvalid
	}
	if g.State == GateReopened && r.openBaseline() != nil {
		g.State = GateInvalid
	}
	return g
}

// decided tells whether the state comes from a decision or an amendment.
func (g Approval) decided() bool { return g.State != GatePending && g.State != GateUnrecorded }

// gate reads the approval lines and reports whether Faber wrote them for this
// exact text. The seal binds the decision to one path and to every other byte
// of the file. It detects a stale decision and cannot authenticate the person.
func (d *Document) gate() (Approval, bool) {
	h := d.header()
	g := h.approval()
	raw := string(d.source[h.from:h.to])
	if !g.decided() {
		return g, sameWords(raw, statusLine(g.State))
	}
	seal := h.note.bound
	if !g.valid(h.kind) || raw != ending(d.source, g.block(h.note.earlier, seal)) {
		return Approval{State: GateInvalid}, false
	}
	at := h.to - len(noteEnd) - len(seal)
	return g, seal == gateHash(d.Path, string(d.source[:at])+string(d.source[at+len(seal):]))
}

func gateHash(path, body string) string {
	return manifest.HashContent([]byte(path + "\x00" + body))
}

func (h header) approval() Approval {
	g := Approval{State: stateOf(h.value(statusLabel)), Actor: h.value(decidedBy), Date: h.value(choiceDateField), Source: h.value(sourceField),
		Digest: h.note.reviewed, Requirements: h.note.scope}
	if m := amendedBy.FindStringSubmatch(h.value(amendmentLabel)); m != nil {
		g.Amendment = m[1]
	}
	return g
}

func statusLine(state string) string { return "- **" + statusLabel + "** " + statusText[state] }

// block writes the approval lines, from the status to the comment.
func (g Approval) block(earlier []string, seal string) string {
	lines, note := []string{statusLine(g.State)}, approvedNote
	if g.State == GateApproved {
		lines = append(lines, "- **"+decidedBy+"** "+g.Actor, "- **"+choiceDateField+"** "+g.Date, "- **"+sourceField+"** "+g.Source)
	} else {
		note = amendedNote
		lines = append(lines, "- **"+amendmentLabel+"** ["+g.Amendment+"](#"+strings.ToLower(g.Amendment)+")")
	}
	lines = append(lines, "", "<!-- faber:"+note)
	for _, prior := range earlier {
		lines = append(lines, noteIndent+"earlier "+prior)
	}
	lines = append(lines, noteIndent+"reviewed "+g.Digest)
	if g.Requirements != "" {
		lines = append(lines, noteIndent+"scope "+g.Requirements)
	}
	return strings.Join(append(lines, noteIndent+"bound "+seal), "\n") + noteEnd
}

// superseded lists the approvals that the next entry replaces, oldest first.
func (h header) superseded() []string {
	earlier := slices.Clone(h.note.earlier)
	if h.note.kind != approvedNote {
		return earlier
	}
	last := h.note.bound
	if g := h.approval(); g.attributed() {
		last += " " + g.Date + " " + g.Actor + ", " + g.Source
	}
	return append(earlier, last)
}

func (g Approval) attributed() bool {
	return ValidApprovalAttribution(g.Actor) && ValidApprovalAttribution(g.Source) && choiceDate(g.Date, "")
}

func (g Approval) valid(kind string) bool {
	switch {
	case g.Digest == "" || (kind == Plan) != (g.Requirements != ""):
		return false
	case g.State == GateApproved:
		return (kind == Requirements || kind == Plan) && g.Amendment == "" && g.attributed()
	case g.State == GateProposed || g.State == GateReopened:
		return kind == Requirements && retiredIDs[Requirements].MatchString(g.Amendment) && g.Actor+g.Date+g.Source == ""
	}
	return false
}

// ValidApprovalAttribution checks that an actor or decision source has
// visible, non-placeholder text. It cannot establish who gave approval.
func ValidApprovalAttribution(s string) bool {
	if !utf8.ValidString(s) || !singleLine(s) || markdown.HasComment(s) || strings.ContainsAny(s, "<>") {
		return false
	}
	// Inspect the visible label, so emphasis, entities and a link destination
	// cannot turn a placeholder into an owner or a decision source.
	const prefix = "Gate: "
	lines := markdown.Parse([]byte(prefix + s))
	if len(lines) != 1 {
		return false
	}
	line := lines[0]
	for _, link := range line.Links {
		if link.Target == "" {
			return false
		}
	}
	text := strings.TrimPrefix(line.Prose, prefix)
	label := strings.TrimPrefix(line.WithLabels, prefix)
	// A reference link needs another definition to tell us what it says.
	// Use an inline destination so every gate stands on its own.
	if strings.Contains(text, "][") || missingAuthority(label, "") {
		return false
	}
	return authorityName(text) == "" || !missingAuthority(text, "")
}

// NextApproval names the record that waits for a decision, first the scope and
// then the design. When none waits, the error says why and what comes next.
func (r Report) NextApproval() (string, error) {
	if err := r.openBaseline(); err != nil {
		return "", err
	}
	for _, kind := range []string{Requirements, Plan} {
		d := r.Records[kind]
		switch {
		case kind == Requirements && d.State == markdown.Absent && r.Records[Plan].State != markdown.Absent:
			return "", errors.New("no decision waits, because requirements.md is missing and plan.md follows it. Restore requirements.md from the Git history or from a copy")
		case d.State == markdown.Absent:
			return "", fmt.Errorf("no decision waits, because %s.md does not exist yet. Create it with `faber %s new %s`", kind, kind, r.ID)
		case r.Approval(kind).State == GateApproved:
			continue
		case !utf8.Valid(d.source) || bytes.IndexByte(d.source, 0) >= 0:
			return "", fmt.Errorf("%s.md is not ready for a decision, because it is not UTF-8 text without NUL bytes. Save it as UTF-8, then run `faber %s check %s`", kind, kind, r.ID)
		case !d.Valid():
			return "", fmt.Errorf("%s.md is not ready for a decision. L%d: %s. See every issue with `faber %s check %s`", kind, d.Issues[0].Line, strings.TrimSuffix(d.Issues[0].Message, "."), kind, r.ID)
		}
		return kind, nil
	}
	return "", fmt.Errorf("no decision waits, because the scope and the plan are approved. Continue with `faber execution new %s`", r.ID)
}

func (r Report) trialApproval(kind string) Approval {
	g := Approval{State: GateApproved, Actor: "Trial", Date: time.DateOnly, Source: "Trial", Digest: r.Records[kind].Digest}
	if kind == Plan {
		g.Requirements = r.Records[Requirements].Digest
	}
	return g
}

// PrepareApproval binds a sourced approval to the exact inspected input.
// A check, a declaration of role or a file name cannot supply that decision.
// Dates of earlier entries never matter, because a wrong one would block the
// record for good.
func (r Report) PrepareApproval(kind string, g Approval) (string, error) {
	next, err := r.NextApproval()
	if err != nil {
		return "", err
	}
	if next != kind {
		return "", fmt.Errorf("the decision that waits is the one on %s.md. Take it with `faber approve %s`", next, r.ID)
	}
	d := r.Records[kind]
	g.State = GateApproved
	if !g.valid(kind) || g.Digest != d.Digest {
		return "", fmt.Errorf("supply the exact complete %s digest, actor, date and approval source", kind)
	}
	if kind == Plan && g.Requirements != r.Records[Requirements].Digest {
		return "", fmt.Errorf("supply the digest of the approved requirements")
	}
	return r.writeGate(kind, string(d.source), g)
}

// Approve records a decision on the inspected bytes. The caller holds the
// project lock and has compared those bytes with the text the person read.
func (r Report) Approve(root *os.Root, kind string, g Approval) (Edit, error) {
	return r.approve(root, kind, g, false)
}

// CheckApproval finds out, before anyone is asked, whether a decision can be
// recorded. A person or a source that is not known yet cannot stop it.
func (r Report) CheckApproval(root *os.Root, kind string, g Approval) error {
	trial := r.trialApproval(kind)
	g.Actor, g.Source = cmp.Or(g.Actor, trial.Actor), cmp.Or(g.Source, trial.Source)
	_, err := r.approve(root, kind, g, true)
	return err
}

func (r Report) approve(root *os.Root, kind string, g Approval, preview bool) (Edit, error) {
	body, err := r.PrepareApproval(kind, g)
	if err != nil {
		return Edit{}, err
	}
	// Work that has begun stops a decision. No other record outside its basis can.
	basis := r.Basis(kind)
	r.Records = maps.Clone(r.Records)
	maps.DeleteFunc(r.Records, func(name string, _ *Document) bool {
		_, needed := basis[name]
		return !needed && name != Execution && name != Review
	})
	return r.publish(root, r.Records[kind], []byte(body), "", preview)
}

// Basis returns the digest of each record that a decision on kind rests on: the
// record itself, the scope under a plan and the research. The view lists what the
// research recommends and nothing answers, so that text counts even without a link.
func (r Report) Basis(kind string) map[string]string {
	basis, cited := map[string]string{}, false
	for _, name := range []string{Requirements, Plan} {
		d := r.Records[name]
		basis[name] = d.Digest
		cited = cited || len(d.citations) > 0
		if name == kind {
			break
		}
	}
	if cited || r.Records[Research].Valid() {
		basis[Research] = r.Records[Research].Digest
	}
	return basis
}

func (r Report) openBaseline() error {
	for _, name := range []string{Execution, Review} {
		if d := r.Records[name]; d == nil || d.State != markdown.Absent {
			return fmt.Errorf("approvals are closed, because %s.md exists. Undo any later edit of the approved records, or move the change to a new spec", name)
		}
	}
	return nil
}

func (r Report) requireApproval(kind string) error {
	if r.Approval(kind).State != GateApproved {
		return fmt.Errorf("the exact %s revision needs an approval first. The person who decides runs `faber approve %s`", kind, r.ID)
	}
	return nil
}

func (r Report) writeGate(kind, body string, g Approval) (string, error) {
	d := r.Records[kind]
	h := version(d.Path, []byte(body)).header()
	if len(h.issues) > 0 {
		return "", fmt.Errorf("invalid header at L%d: %s", h.issues[0].Line, h.issues[0].Message)
	}
	block := ending(d.source, g.block(h.superseded(), ""))
	head, tail := body[:h.from]+strings.TrimSuffix(block, noteEnd), noteEnd+body[h.to:]
	next := head + gateHash(d.Path, head+tail) + tail
	updated := r.withBaseline(kind, next)
	// Only the approval lines are new here. A confirmed amendment may have
	// already changed authorized citations in the supplied body.
	before := d.researchCitations(markdown.Parse([]byte(body)))
	if len(changedCitations(before, updated.Records[kind].citations)) != 0 {
		return "", fmt.Errorf("the person and the source of an approval cannot cite research.md. Cite it in the record first")
	}
	if updated.Approval(kind) != g {
		return "", fmt.Errorf("the proposed %s gate could not be verified", kind)
	}
	return next, nil
}

func (r Report) withBaseline(kind, body string) Report {
	files := map[string]string{}
	for _, d := range r.Records {
		if d != nil && d.State != markdown.Absent {
			files[d.Path] = string(d.source)
		}
	}
	files[r.Records[kind].Path] = body
	return InspectSnapshot(r.ID, files)
}
