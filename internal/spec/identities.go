package spec

import (
	"regexp"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

var digits = regexp.MustCompile(`[0-9]+`)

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

func (d *Document) claimID(id string, line int) {
	d.claimed[line] = true
	key := numericID(id)
	if prior := d.identities[key]; prior != "" {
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

// reserveDecisions starts the IDs of a record. A plan goes on counting the
// decisions of its requirements, so both never use one number.
func (d *Document) reserveDecisions(kind string, scope *Document) {
	d.identities, d.claimed = map[string]string{}, map[int]bool{}
	if kind != Plan {
		return
	}
	for key, id := range scope.identities {
		if strings.HasPrefix(id, "DEC-") {
			d.identities[key] = id
		}
	}
}

func listOpener(l markdown.Line) bool {
	return (l.List || l.Nested) && !l.Continued
}
