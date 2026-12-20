package spec

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

var (
	retiredStart = regexp.MustCompile(listPrefix + `(?i:Retired)\s*:`)
	retiredIDs   = map[string]*regexp.Regexp{
		Requirements: regexp.MustCompile(`^(?:G|NG|N?FR|AC|RISK|IMP|Q|DEC|AMD)-[0-9]{2,}$`),
		Research:     regexp.MustCompile(`^REF-[0-9]{2,}$`),
		Plan:         regexp.MustCompile(`^(?:DEC-[0-9]{2,}|FINAL[0-9]{2,}|M[0-9]{2,}(?:\.(?:TASK|VAL|CLOSE)[0-9]{2,})?)$`),
		Review:       regexp.MustCompile(`^REV-[0-9]{3,}$`),
	}
	digits = regexp.MustCompile(`[0-9]+`)
)

// Compare every component, including a task's parent, without imposing a
// machine-word limit on an existing ID. Links keep their exact spelling.
func numericID(id string) string {
	return digits.ReplaceAllStringFunc(id, func(n string) string {
		if s := strings.TrimLeft(n, "0"); s != "" {
			return s
		}
		return "0"
	})
}

// ConflictingID reports a number occupied by a different spelling or by
// multiple declarations. An exact lookup miss cannot prove removal then.
func (d *Document) ConflictingID(id string) bool {
	key := numericID(id)
	return d.ambiguous[key] || d.identities[key] != "" && d.identities[key] != id
}

func (d *Document) claimID(id string, line int) {
	key := numericID(id)
	if prior := d.identities[key]; prior != "" {
		if d.ambiguous == nil {
			d.ambiguous = map[string]bool{}
		}
		d.ambiguous[key] = true
		switch {
		case prior != id:
			d.Problem(line, "duplicate", "Duplicate ID "+id+" shares the number of "+prior)
		case choiceStart.MatchString(id):
			d.Problem(line, "choice", "Duplicate ID "+id)
		default:
			d.Problem(line, "duplicate", "Duplicate "+id)
		}
		return
	}
	d.identities[key] = id
}

// A reservation owns a number, never a link target. Read all of them before
// registering live declarations. Only DEC spans two records. Execution events
// and review evaluations are immutable sequences, so neither can be retired.
func (d *Document) readReservations(lines []markdown.Line, kind string, scope *Document) {
	d.identities = map[string]string{}
	if kind == Plan && scope != nil {
		for key, id := range scope.identities {
			if strings.HasPrefix(id, "DEC-") {
				d.identities[key] = id
			}
		}
	}
	boundary := len(d.source)
	if kind == Review {
		if at := bytes.Index(d.source, []byte(indexStart)); at >= 0 {
			boundary = at
		}
	}
	for _, l := range lines {
		if l.Level == 2 {
			boundary = min(boundary, l.Offset)
		}
		if kind != Requirements && isImpact(l) {
			d.Problem(l.Number, "location", "Declare impacts in requirements.md")
		}
		if !listOpener(l) || !retiredStart.MatchString(l.Raw) {
			continue
		}
		if l.Offset >= boundary {
			d.Problem(l.Number, "location", "Put retired IDs in the preamble before any section or review index")
			continue
		}
		d.reserve(l, kind)
	}
}

func listOpener(l markdown.Line) bool {
	return (l.List || l.Nested) && !l.Continued
}

func (d *Document) reserve(l markdown.Line, kind string) {
	id, ok := strings.CutPrefix(l.Raw, "- Retired: ")
	family := retiredIDs[kind]
	if !ok || l.ItemLines != 1 || family == nil || !family.MatchString(id) {
		d.Problem(l.Number, "retired", "Use - Retired: followed by one removable ID owned by this record")
		return
	}
	d.claimID(id, l.Number)
	d.Retired = append(d.Retired, RuleLocation{ID: id, Line: l.Number})
}
