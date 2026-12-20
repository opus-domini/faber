package spec

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

// Each gate is a separate, visible entry in the preamble. The seal binds
// the recorded decision to one path and the exact resulting bytes. It
// detects a stale decision, it cannot authenticate the named person.
const (
	gateApproved = "approved"
	gatePending  = "pending"
	gateProposed = "proposed"
	gateRenew    = "renewal"
	gateStale    = "stale"
	gateInvalid  = "invalid"
	gateStart    = "> Gate: "
	gateEnd      = "> Bound: "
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
		return Approval{State: gateInvalid}
	}
	g, ok := d.gate(kind)
	if g.State == gatePending {
		return g
	}
	if kind == Plan && g.Requirements != "" && g.Requirements != r.Records[Requirements].Digest {
		g.State = gateStale
	} else if !ok || !d.Valid() || kind == Requirements && d.Decision != g.decision() {
		g.State = gateInvalid
	}
	return g
}

func (g Approval) decision() string {
	if g.State == gateApproved {
		return strings.ToUpper(gateApproved)
	}
	return "RENEWAL REQUIRED"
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
		return Approval{State: gatePending}, true
	}
	start++
	raw := string(pre[start:])
	// Read exactly one paragraph. Later text and all earlier gates remain
	// part of the bound Markdown, including line endings and spacing.
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) < 6 {
		return Approval{State: gateInvalid}, false
	}
	state, amd, _ := strings.Cut(strings.TrimPrefix(lines[0], gateStart), " ")
	g := Approval{State: state, Amendment: amd, Actor: strings.TrimPrefix(lines[1], "> By: "), Date: strings.TrimPrefix(lines[2], "> Date: "), Source: strings.TrimPrefix(lines[3], "> Source: "), Digest: strings.TrimPrefix(lines[4], "> Reviewed: ")}
	if kind == Plan {
		g.Requirements = strings.TrimPrefix(lines[5], "> Scope: ")
	}
	prefix := ending(d.source, g.entry())
	if !g.valid(kind) || !strings.HasPrefix(raw, prefix) {
		return Approval{State: gateInvalid}, false
	}
	pos := start + len(prefix)
	tail := d.source[pos:]
	i := bytes.IndexByte(tail, '\n')
	if i < 0 {
		return Approval{State: gateInvalid}, false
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
		return g.Requirements != "" && g.State == gateApproved && g.Amendment == ""
	}
	if kind != Requirements || g.Requirements != "" {
		return false
	}
	if g.State == gateApproved {
		return g.Amendment == ""
	}
	return (g.State == gateProposed || g.State == gateRenew) && strings.HasPrefix(g.Amendment, "AMD-") && retiredIDs[Requirements].MatchString(g.Amendment)
}

// ValidApprovalAttribution checks that an actor or decision source has
// visible, non-placeholder text. It cannot establish who gave approval.
func ValidApprovalAttribution(s string) bool {
	if !singleLine(s) || markdown.HasComment(s) || strings.ContainsAny(s, "<>") {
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

// PrepareApproval binds a sourced approval to the exact inspected input.
// A check, a declaration of role or a file name cannot supply that decision.
func (r Report) PrepareApproval(kind string, g Approval) (string, error) {
	d := r.Records[kind]
	g.State = gateApproved
	if !g.valid(kind) || d == nil || !d.Valid() || !draftReadable(d) || g.Digest != d.Digest {
		return "", fmt.Errorf("supply the exact complete %s digest, actor, date and approval source", kind)
	}
	if err := r.openBaseline(); err != nil {
		return "", err
	}
	prior := r.Approval(kind)
	if g.Date < prior.Date {
		return "", fmt.Errorf("approval predates the previous gate")
	}
	if kind == Plan {
		if err := r.DraftEligibility(Plan); err != nil {
			return "", err
		}
		if g.Requirements != r.Records[Requirements].Digest || g.Date < r.Approval(Requirements).Date {
			return "", fmt.Errorf("select the approved scope digest and a date on or after that decision")
		}
	} else if err := r.canApproveScope(prior); err != nil {
		return "", err
	}
	return r.writeGate(kind, string(d.source), g)
}

func (r Report) openBaseline() error {
	for _, name := range []string{Execution, Review} {
		if d := r.Records[name]; d == nil || d.State != markdown.Absent {
			return fmt.Errorf("cannot confirm absence of %s.md. Start a new spec for scope or design changes", name)
		}
	}
	return nil
}

func (r Report) canApproveScope(prior Approval) error {
	d := r.Records[Requirements]
	if prior.State != gateRenew && (prior.State != gatePending || d.Decision != pending) {
		return fmt.Errorf("approve a pending draft or the result of a confirmed amendment")
	}
	index := draftIndex{doc: d}
	index.checkHeader()
	if len(index.reasons) > 0 {
		return fmt.Errorf("resolve ambiguous approval metadata in the opening quote")
	}
	for _, name := range []string{Research, Plan} {
		other := r.Records[name]
		if other == nil || other.State != markdown.Absent && !draftReadable(other) {
			return fmt.Errorf("cannot verify %s.md", name)
		}
	}
	return nil
}

func (r Report) requireApproval(kind string) error {
	if r.Approval(kind).State != gateApproved {
		return fmt.Errorf("obtain explicit approval of the exact %s revision with %s edit before advancing", kind, kind)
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
		field := "> Decision: " + d.Decision
		if strings.Count(head, field) != 1 {
			return "", fmt.Errorf("ambiguous decision in the requirements preamble")
		}
		head = strings.Replace(head, field, "> Decision: "+g.decision(), 1)
	}
	head += ending(d.source, g.entry())
	tail := ending(d.source, "\n\n") + body[end:]
	next := head + gateHash(d.Path, head+tail) + tail
	updated := r.withBaseline(kind, next)
	// Only the inserted gate is new here. A confirmed amendment may have
	// already changed authorized citations in the supplied body.
	before := d.researchCitations(markdown.Parse([]byte(body)))
	if len(changedCitations(before, updated.Records[kind].citations)) != 0 {
		return "", fmt.Errorf("record research citations in the draft before approval")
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
