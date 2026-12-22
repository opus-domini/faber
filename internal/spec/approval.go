package spec

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

// States of an approval. Only GateApproved lets the work advance.
const (
	GateApproved = "approved"
	GatePending  = "pending"
	GateProposed = "proposed"
	GateRenew    = "renewal"
	GateStale    = "stale"
	GateInvalid  = "invalid"
)

// Each gate is a separate, visible entry in the preamble. The seal binds
// the recorded decision to one path and the exact resulting bytes. It
// detects a stale decision, it cannot authenticate the named person.
const (
	gateStart = "> Gate: "
	gateEnd   = "> Bound: "

	decisionField   = "> Decision: "
	decisionRenewal = "RENEWAL REQUIRED"
)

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
	g, ok := d.gate(kind)
	if g.State == GatePending {
		return g
	}
	if kind == Plan && g.Requirements != "" && g.Requirements != r.Records[Requirements].Digest {
		g.State = GateStale
	} else if !ok || !d.Valid() || kind == Requirements && d.Decision != g.decision() {
		g.State = GateInvalid
	}
	return g
}

func (g Approval) decision() string {
	if g.State == GateApproved {
		return strings.ToUpper(GateApproved)
	}
	return decisionRenewal
}

func (d *Document) preambleEnd() int {
	for _, l := range markdown.Parse(d.source) {
		if l.Level == 2 {
			return l.Offset
		}
	}
	return 0
}

func (d *Document) gate(kind string) (Approval, bool) {
	pre := d.source[:d.preambleEnd()]
	start := bytes.LastIndex(pre, []byte("\n"+gateStart))
	if start < 0 {
		return Approval{State: GatePending}, true
	}
	start++
	raw := string(pre[start:])
	// Read exactly one paragraph. Later text and all earlier gates remain
	// part of the bound Markdown, including line endings and spacing.
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) < 6 {
		return Approval{State: GateInvalid}, false
	}
	state, amd, _ := strings.Cut(strings.TrimPrefix(lines[0], gateStart), " ")
	g := Approval{State: state, Amendment: amd, Actor: strings.TrimPrefix(lines[1], "> By: "), Date: strings.TrimPrefix(lines[2], "> Date: "), Source: strings.TrimPrefix(lines[3], "> Source: "), Digest: strings.TrimPrefix(lines[4], "> Reviewed: ")}
	if kind == Plan {
		g.Requirements = strings.TrimPrefix(lines[5], "> Scope: ")
	}
	prefix := ending(d.source, g.entry())
	if !g.valid(kind) || !strings.HasPrefix(raw, prefix) {
		return Approval{State: GateInvalid}, false
	}
	pos := start + len(prefix)
	tail := d.source[pos:]
	i := bytes.IndexByte(tail, '\n')
	if i < 0 {
		return Approval{State: GateInvalid}, false
	}
	seal := strings.TrimSuffix(string(tail[:i]), "\r")
	end := pos + len(seal)
	return g, seal == gateHash(d.Path, string(d.source[:pos])+string(d.source[end:]))
}

func gateHash(path, body string) string {
	return manifest.HashContent([]byte(path + "\x00" + body))
}

func (g Approval) entry() string {
	state := g.State
	if g.Amendment != "" {
		state += " " + g.Amendment
	}
	raw := fmt.Sprintf("%s%s\n> By: %s\n> Date: %s\n> Source: %s\n> Reviewed: %s\n", gateStart, state, g.Actor, g.Date, g.Source, g.Digest)
	if g.Requirements != "" {
		raw += "> Scope: " + g.Requirements + "\n"
	}
	return raw + gateEnd
}

func (g Approval) valid(kind string) bool {
	if !ValidApprovalAttribution(g.Actor) || !ValidApprovalAttribution(g.Source) || !choiceDate(g.Date, "") || g.Digest == "" {
		return false
	}
	if kind == Plan {
		return g.Requirements != "" && g.State == GateApproved && g.Amendment == ""
	}
	if kind != Requirements || g.Requirements != "" {
		return false
	}
	if g.State == GateApproved {
		return g.Amendment == ""
	}
	return (g.State == GateProposed || g.State == GateRenew) && strings.HasPrefix(g.Amendment, "AMD-") && retiredIDs[Requirements].MatchString(g.Amendment)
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
		// Find out before anyone is asked whether the decision can be written.
		if _, err := r.writeGate(kind, string(d.source), r.trialApproval(kind)); err != nil {
			return "", fmt.Errorf("cannot record a decision in %s.md, because %w. Correct its header, then run `faber %s check %s`", kind, err, kind, r.ID)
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
// record itself, the scope under a plan and the research that they cite.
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
	if cited {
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
	end := d.preambleEnd()
	if end <= 0 || end > len(body) {
		return "", fmt.Errorf("missing %s preamble", kind)
	}
	head := body[:end]
	if kind == Requirements {
		var err error
		if head, err = d.decide(head, g.decision()); err != nil {
			return "", err
		}
	}
	head += ending(d.source, gap([]byte(head))+g.entry())
	tail := ending(d.source, "\n\n") + body[end:]
	next := head + gateHash(d.Path, head+tail) + tail
	updated := r.withBaseline(kind, next)
	// Only the inserted gate is new here. A confirmed amendment may have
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

// decide replaces the decision in the header. Words that a person wrote there
// move to a line of their own, so the record keeps them.
func (d *Document) decide(head, decision string) (string, error) {
	index := draftIndex{doc: d}
	index.checkHeader()
	if len(index.reasons) > 0 {
		return "", errors.New(strings.TrimSuffix(index.reasons[0], "."))
	}
	// Another one below would contradict what Faber writes here.
	if strings.Count(head, decisionField) != 1 {
		return "", fmt.Errorf("the header must state one decision")
	}
	next := decisionField + decision
	if !ownDecision(d.Decision) {
		next += ending(d.source, "\n") + "> Earlier decision: " + d.Decision
	}
	return strings.Replace(head, decisionField+d.Decision, next, 1), nil
}

// ownDecision reports a value that Faber writes, as opposed to a sentence that
// a person wrote in its place.
func ownDecision(value string) bool {
	return slices.Contains([]string{pending, strings.ToUpper(GateApproved), decisionRenewal}, strings.TrimSpace(value))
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
