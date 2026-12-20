package portal

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
)

const (
	proposedStatus = "Proposed"
	titleField     = "title"
	statusField    = "status"
	dateField      = "date"
)

func plainLabel(value string) bool {
	return !markdown.Empty(value) && value == strings.TrimSpace(value) &&
		!strings.ContainsAny(value, "[]|<>\\`") &&
		!strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control) }) &&
		markdown.LiteralCell(value)
}

// Closing ATX heading markers disappear in the document but remain in the
// catalog label. A literal suffix such as the one in "C#" is unambiguous.
func plainTitle(value string) bool {
	stem := strings.TrimRight(value, "#")
	return plainLabel(value) && stem != "" && !strings.HasSuffix(stem, " ")
}

// DecisionPaths includes unlisted decisions. A prior creation may have
// saved the document and stopped before publishing its catalog entry.
func DecisionPaths(root *os.Root, id string) ([]string, error) {
	if !adrNumber.MatchString(id) || id == "0000" {
		return nil, errors.New("use a four-digit ADR ID beginning at 0001")
	}
	index, err := adrIndex(root)
	if err != nil {
		return nil, err
	}
	if err := safefs.RejectAncestorSymlinks(root, index); err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(root.FS(), path.Dir(index))
	if err != nil {
		return nil, err
	}
	names := []string{siteSidebar, index}
	for _, e := range entries {
		name := e.Name()
		if len(name) > 5 && name[4] == '-' && adrNumber.MatchString(name[:4]) && strings.HasSuffix(name, ".md") {
			names = append(names, path.Join(path.Dir(index), name))
		}
	}
	return names, nil
}

// IsDecisionTarget bounds a read of a previously reviewed destination
// after a sidebar change. Only the current catalog authorizes a write.
func IsDecisionTarget(id, name string) bool {
	if !fs.ValidPath(name) || !strings.HasPrefix(name, "docs/") || path.Dir(name) == "docs" ||
		strings.HasPrefix(name, "docs/assets/") || !adrNumber.MatchString(id) || id == "0000" {
		return false
	}
	base := path.Base(name)
	return base == indexFile || strings.HasPrefix(base, id+"-") && strings.HasSuffix(base, ".md") &&
		validDecisionName(Decision{ID: id, Path: name})
}

// DecisionIndex reports the exact current record fields and catalog row.
// The document and its catalog metadata may disagree after an interruption.
type DecisionIndex struct {
	Decision
	Catalog string                   `json:"catalog"`
	Row     string                   `json:"row"`
	Fields  map[string]DecisionField `json:"fields"`
	Check   markdown.Report          `json:"check"`
	Listed  bool                     `json:"listed"`
	Matches bool                     `json:"matches_catalog"`
	table   catalog
	entry   Decision
	rowLine int
}

// DecisionField is a replaceable value and its source line.
type DecisionField struct {
	Text       string `json:"text"`
	Line       int    `json:"line"`
	start, end int
}

// InspectDecision resolves one unique record from the marked ADR directory.
// It never takes an arbitrary Markdown path as an authority to edit a file.
func InspectDecision(files map[string]string, id string) (DecisionIndex, error) {
	index, err := catalogPath([]byte(files[siteSidebar]))
	if err != nil {
		return DecisionIndex{}, err
	}
	c, err := parseCatalog(index, []byte(files[index]))
	if err != nil {
		return DecisionIndex{}, err
	}
	d := DecisionIndex{Catalog: index, table: c}
	if err := d.locate(files, id); err != nil {
		return DecisionIndex{}, err
	}
	for _, name := range []string{d.Path, index} {
		if !utf8.ValidString(files[name]) || strings.IndexByte(files[name], 0) >= 0 {
			return DecisionIndex{}, fmt.Errorf("expected UTF-8 without NUL bytes in %s", name)
		}
	}
	if err := d.readFields(files[d.Path]); err != nil {
		return DecisionIndex{}, err
	}
	for i, item := range c.entries {
		if _, ok := files[item.Path]; !ok {
			return DecisionIndex{}, fmt.Errorf("%s is missing", item.Path)
		}
		if item.ID == id {
			d.Listed = true
			d.entry = item
			d.Matches = item == d.Decision
			d.rowLine = c.last - len(c.entries) + i
			d.Row = strings.TrimSuffix(strings.Split(files[index], "\n")[d.rowLine], "\r")
		}
	}
	return d, nil
}

func (d *DecisionIndex) locate(files map[string]string, id string) error {
	for name := range files {
		if path.Dir(name) != path.Dir(d.Catalog) || !strings.HasPrefix(path.Base(name), id+"-") || !strings.HasSuffix(name, ".md") {
			continue
		}
		if d.Path != "" {
			return errors.New("ambiguous ADR ID in the catalog directory")
		}
		d.Decision = Decision{ID: id, Path: name}
	}
	if !adrNumber.MatchString(id) || id == "0000" || !validDecisionName(d.Decision) {
		return errors.New("expected one existing four-digit ADR in the catalog directory")
	}
	return nil
}

func (d *DecisionIndex) readFields(body string) error {
	d.Fields = map[string]DecisionField{}
	names := []string{"context", "decision", "alternatives", "consequences"}
	lines := markdown.Parse([]byte(body))
	for i, line := range lines {
		switch {
		case line.Level == 1:
			const prefix = "# ADR "
			text, ok := strings.CutPrefix(line.Raw, prefix+d.ID+" — ")
			if !ok {
				return errors.New("expected the ADR number and title in the heading")
			}
			d.Fields[titleField] = metadataRange(line, text)
		case line.Level == 2 && len(names) > 0:
			d.Fields[names[0]] = decisionRange(body, line, lines[i+1:])
			names = names[1:]
		case line.List:
			field := decisionField.FindStringSubmatch(line.Raw)
			if field != nil {
				key := dateField
				if field[1] == "Status" {
					key = statusField
				}
				d.Fields[key] = metadataRange(line, field[2])
			}
		}
	}
	d.Title, d.Status, d.Date = d.Fields[titleField].Text, d.Fields[statusField].Text, d.Fields[dateField].Text
	d.Check = d.Decision.Check([]byte(body))
	if len(names) > 0 || (!d.Check.Valid() && d.Check.State != markdown.Partial) || !plainTitle(d.Title) || !plainLabel(d.Status) {
		return errors.New("expected an unambiguous ADR with plain metadata and four numbered sections")
	}
	return nil
}

func metadataRange(line markdown.Line, value string) DecisionField {
	start := line.Offset + len(line.Raw) - len(value)
	text := strings.TrimSpace(value)
	start += len(value) - len(strings.TrimLeftFunc(value, unicode.IsSpace))
	return DecisionField{Text: text, Line: line.Number, start: start, end: start + len(text)}
}

// Stop at the next heading, preserving subsections and appendices verbatim.
func decisionRange(body string, heading markdown.Line, following []markdown.Line) DecisionField {
	end := len(body)
	for _, line := range following {
		if line.Level != 0 {
			end = line.Offset
			break
		}
	}
	start := heading.Offset + len(heading.Raw)
	raw := body[start:end]
	text := strings.Trim(raw, "\r\n")
	line := heading.Number + 1
	if text != "" {
		leading := len(raw) - len(strings.TrimLeft(raw, "\r\n"))
		start += leading
		line = heading.Number + strings.Count(raw[:leading], "\n")
	}
	return DecisionField{Text: text, Line: line, start: start, end: start + len(text)}
}

func validDecisionName(d Decision) bool { return d.Path != "" && adrSlug.MatchString(d.slug()) }
