package portal

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// DecisionChange names one field, catalog row or directed relationship.
type DecisionChange struct {
	Op       string `json:"op"`
	Field    string `json:"field,omitempty"`
	Old      string `json:"old,omitempty"`
	New      string `json:"new,omitempty"`
	Source   string `json:"source,omitempty"`
	Relation string `json:"relation,omitempty"`
	ID       string `json:"id,omitempty"`
}

// CatalogChange keeps the exact rows for review. The fields it changes
// come from the two catalog entries, independently of the ADR on disk.
type CatalogChange struct {
	Old           string `json:"old"`
	New           string `json:"new"`
	before, after Decision
}

// CatalogChange records just the catalog effect of editing a decision.
func (d DecisionIndex) CatalogChange(after DecisionIndex) CatalogChange {
	return CatalogChange{Old: d.Row, New: after.Row, before: d.entry, after: after.entry}
}

// Changes reports generated metadata changes, including a catalog-only
// repair. Relationship changes have separate, individually granted effects.
func (c CatalogChange) Changes(field string) bool {
	switch field {
	case titleField:
		return c.before.Title != c.after.Title
	case dateField:
		return c.before.Date != c.after.Date
	case statusField:
		return c.before.Status != c.after.Status
	}
	return false
}

// SameEntry compares only the metadata registered in the catalog. A later
// edit to the ADR cannot redefine which catalog entry was reviewed.
func (d DecisionIndex) SameEntry(reviewed DecisionIndex) bool {
	return d.Listed && reviewed.Listed && d.entry == reviewed.entry
}

// EditDecision derives the document and catalog candidates from one snapshot.
// Catalog-only repair never replays edits from a previous publication.
func (d DecisionIndex) EditDecision(files map[string]string, edits []DecisionChange) (map[string]string, DecisionIndex, error) {
	next := maps.Clone(files)
	updated, err := d.editFields(files[d.Path], edits)
	if err != nil {
		return nil, DecisionIndex{}, err
	}
	next[d.Path] = updated
	after := d
	if err := after.readFields(updated); err != nil {
		return nil, DecisionIndex{}, err
	}
	row, err := d.editRow(after.Decision, edits)
	if err != nil {
		return nil, DecisionIndex{}, err
	}
	if row != d.Row {
		if !d.Listed {
			next[d.Catalog] = string(d.table.insertRow(row))
		} else {
			lines := strings.Split(files[d.Catalog], "\n")
			lines[d.rowLine] = row + strings.TrimPrefix(lines[d.rowLine], d.Row)
			next[d.Catalog] = strings.Join(lines, "\n")
		}
	}
	check, err := InspectDecision(next, d.ID)
	if err != nil {
		return nil, DecisionIndex{}, err
	}
	if !check.Matches {
		return nil, DecisionIndex{}, errors.New("include the catalog operation for changed or missing metadata")
	}
	if check.Status != proposedStatus && !check.Check.Valid() {
		return nil, DecisionIndex{}, errors.New("complete the ADR before changing its status")
	}
	return next, check, nil
}

func lineEnding(body string) string {
	if strings.Contains(body, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

func (d DecisionIndex) editFields(body string, edits []DecisionChange) (string, error) {
	type replacement struct {
		DecisionField
		text string
	}
	seen := map[string]bool{}
	var replacements []replacement
	eol := lineEnding(body)
	for _, edit := range edits {
		if edit.Op != "set-field" {
			continue
		}
		field, ok := d.Fields[edit.Field]
		if !ok || d.Status != proposedStatus || seen[edit.Field] || field.Text != edit.Old || edit.Old == edit.New {
			return "", errors.New("expected a unique changed field with its exact current value in a Proposed ADR")
		}
		seen[edit.Field] = true
		if err := edit.validateField(); err != nil {
			return "", err
		}
		value := strings.ReplaceAll(strings.ReplaceAll(edit.New, "\r\n", "\n"), "\n", eol)
		if field.Text == "" {
			value = eol + eol + value
		}
		replacements = append(replacements, replacement{field, value})
	}
	slices.SortFunc(replacements, func(a, b replacement) int { return b.start - a.start })
	for _, change := range replacements {
		body = body[:change.start] + change.text + body[change.end:]
	}
	return body, nil
}

func (e DecisionChange) validateField() error {
	switch e.Field {
	case statusField:
		if !plainLabel(e.Source) || !spec.ValidApprovalAttribution(e.Source) || (e.New != "Accepted" && e.New != "Rejected") {
			return errors.New("name an explicit decision source and choose Accepted or Rejected")
		}
	case dateField:
		if _, err := time.Parse(time.DateOnly, e.New); err != nil {
			return errors.New("expected a date in YYYY-MM-DD format")
		}
	case titleField:
		if !plainTitle(e.New) {
			return errors.New("expected a plain ADR title")
		}
	default:
		if e.Old != "" {
			if err := validateNarrative(e.Old, false); err != nil {
				return errors.New("preserve structured content and links in the existing ADR section")
			}
		}
		return validateNarrative(e.New, true)
	}
	return nil
}

func validateNarrative(text string, requireContent bool) error {
	if strings.Trim(text, "\r\n") != text || strings.ContainsAny(text, "<>[]") ||
		strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\r") || strings.ContainsFunc(text, func(r rune) bool {
		return unicode.In(r, unicode.Bidi_Control) || unicode.IsControl(r) && !strings.ContainsRune("\r\n\t", r)
	}) {
		return errors.New("use ordinary Markdown paragraphs or lists in the named ADR section")
	}
	visible := false
	for _, line := range markdown.Parse([]byte(text)) {
		if line.Level != 0 || line.Opaque || decisionField.MatchString(line.Raw) {
			return errors.New("leave headings, metadata and code blocks outside the section edit")
		}
		visible = visible || !markdown.Empty(line.WithLabels)
	}
	if requireContent && !visible {
		return errors.New("supply visible text in the named ADR section")
	}
	return nil
}

func (d DecisionIndex) editRow(after Decision, edits []DecisionChange) (string, error) {
	cell := d.relationships()
	register := false
	changed := map[[2]string]bool{}
	for _, edit := range edits {
		switch edit.Op {
		case "catalog":
			if register || d.Row != edit.Old {
				return "", errors.New("supply the exact old catalog row once for missing or changed metadata")
			}
			if d.entry == after {
				return "", errors.New("omit catalog when the row already matches the requested metadata")
			}
			register = true
		case "link", "unlink":
			if d.Status != proposedStatus {
				return "", errors.New("change relationships only on a Proposed ADR")
			}
			// The document publishes first. A final status would prevent
			// repair of an interrupted relationship change in the catalog.
			if after.Status != proposedStatus {
				return "", errors.New("obtain separate authorization to change and reconcile relationships before changing status")
			}
			key := [2]string{edit.Relation, edit.ID}
			if changed[key] {
				return "", errors.New("change each relationship only once per batch")
			}
			changed[key] = true
			var err error
			cell, err = d.changeRelation(cell, edit)
			if err != nil {
				return "", err
			}
		}
	}
	return d.updatedRow(register, after, cell)
}

func (d DecisionIndex) updatedRow(register bool, after Decision, cell string) (string, error) {
	if !register && !d.Listed {
		return "", errors.New("propose the missing catalog row with an empty old value")
	}
	if !d.Listed {
		for _, item := range d.table.entries {
			if item.ID >= d.ID || item.slug() == d.slug() {
				return "", errors.New("refuse a duplicate or out-of-order catalog entry")
			}
		}
		return after.row(cell), nil
	}
	fields := strings.Split(d.Row, "|")
	if register {
		desired := strings.Split(after.row(cell), "|")
		for i := 2; i <= 4; i++ {
			fields[i] = replaceCell(fields[i], strings.TrimSpace(desired[i]))
		}
	}
	fields[5] = replaceCell(fields[5], cell)
	return strings.Join(fields, "|"), nil
}

func replaceCell(raw, value string) string {
	return strings.Replace(raw, strings.TrimSpace(raw), value, 1)
}

func (d DecisionIndex) relationships() string {
	if d.Row == "" {
		return "—"
	}
	return strings.TrimSpace(strings.Split(d.Row, "|")[5])
}

type decisionRelation struct {
	verb, link string
}

var relationVerbs = map[string]string{"extends": "Extends", "amends": "Amends", "supersedes": "Supersedes"}

func (d DecisionIndex) relation(verb, id string) (decisionRelation, error) {
	if verb == "" || relationVerbs[strings.ToLower(verb)] != verb {
		return decisionRelation{}, errors.New("use Extends, Amends or Supersedes")
	}
	i, found := slices.BinarySearchFunc(d.table.entries, id, func(item Decision, id string) int {
		return strings.Compare(item.ID, id)
	})
	if !found || id >= d.ID {
		return decisionRelation{}, errors.New("name a listed earlier four-digit ADR")
	}
	return decisionRelation{verb, fmt.Sprintf("[%s](%s)", id, path.Base(d.table.entries[i].Path))}, nil
}

// Each verb owns one contiguous list. A round trip verifies punctuation,
// ownership and case before any team-authored text can be regenerated.
func (d DecisionIndex) parseRelations(cell string) ([]decisionRelation, error) {
	if cell == "—" || cell == "" {
		return nil, nil
	}
	unsafe := errors.New("expected unique, grouped relationships to earlier ADRs without other text")
	var links []decisionRelation
	var verb string
	verbs, targets := map[string]bool{}, map[string]bool{}
	for part := range strings.SplitSeq(strings.ReplaceAll(cell, " and ", ", "), ", ") {
		if name, link, ok := strings.Cut(part, " "); ok {
			verb = relationVerbs[strings.ToLower(name)]
			if verbs[verb] {
				return nil, unsafe
			}
			verbs[verb] = true
			part = link
		}
		match := adrLink.FindStringSubmatch(part)
		if match == nil || targets[match[1]] {
			return nil, unsafe
		}
		item, err := d.relation(verb, match[1])
		if err != nil || item.link != part {
			return nil, unsafe
		}
		targets[match[1]] = true
		links = append(links, item)
	}
	if relationCell(links) != cell {
		return nil, unsafe
	}
	return links, nil
}

func relationCell(links []decisionRelation) string {
	if len(links) == 0 {
		return "—"
	}
	var cell strings.Builder
	for i, item := range links {
		switch {
		case i == 0:
			cell.WriteString(item.verb + " ")
		case links[i-1].verb != item.verb:
			cell.WriteString(", " + strings.ToLower(item.verb) + " ")
		case i+1 < len(links) && links[i+1].verb == item.verb:
			cell.WriteString(", ")
		default:
			cell.WriteString(" and ")
		}
		cell.WriteString(item.link)
	}
	return cell.String()
}

// HasRelation recognizes a complete named relationship. A matching title
// or an unrelated link elsewhere in the table is insufficient evidence.
func (d DecisionIndex) HasRelation(relation, id string) (bool, error) {
	want, err := d.relation(relation, id)
	if err != nil {
		return false, err
	}
	links, err := d.parseRelations(d.relationships())
	return slices.Contains(links, want), err
}

func (d DecisionIndex) changeRelation(cell string, edit DecisionChange) (string, error) {
	want, err := d.relation(edit.Relation, edit.ID)
	if err != nil {
		return "", err
	}
	links, err := d.parseRelations(cell)
	if err != nil {
		return "", err
	}
	if edit.Op == "link" {
		at := len(links)
		for i, item := range links {
			if item.link == want.link {
				return "", errors.New("the target already appears in the relationship cell")
			}
			if item.verb == want.verb {
				at = i + 1
			}
		}
		return relationCell(slices.Insert(links, at, want)), nil
	}
	i := slices.Index(links, want)
	if i == -1 {
		return "", errors.New("expected one complete named relationship to remove")
	}
	return relationCell(slices.Delete(links, i, i+1)), nil
}
