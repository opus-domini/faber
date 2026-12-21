package portal

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/pkg/faber"
)

// Decision is a catalog entry. Status is recorded by the team.
type Decision struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Path   string `json:"path"`
	Status string `json:"status"`
	Date   string `json:"date"`
}

var (
	adrNumber = regexp.MustCompile(`^[0-9]{4}$`)
	adrSlug   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	adrHeader = regexp.MustCompile(`^\|\s*ID\s*\|\s*(Decision|Decisão)\s*\|\s*(Status|Estado)\s*\|\s*(Date|Data)\s*\|\s*(Relationships|Relações)\s*\|$`) //nolint:misspell // Portuguese column heading.
	adrRule   = regexp.MustCompile(`^\|(\s*:?-{3,}:?\s*\|){5}$`)
	adrLink   = regexp.MustCompile(`^\[([^\]]+)\]\(([0-9]{4})-([a-z0-9-]+)\.md\)$`)
)

type catalog struct {
	index   string
	source  []byte
	entries []Decision
	// last is the file line of the last table line: the rule or the final row.
	last int
}

func adrIndex(root *os.Root) (string, error) {
	sidebar, err := safefs.ReadRegularNoSymlink(root, siteSidebar)
	if errors.Is(err, fs.ErrNotExist) {
		return "", noPortal(siteSidebar)
	}
	if err != nil {
		return "", fmt.Errorf("read docs/_sidebar.md: %w", err)
	}
	return catalogPath(sidebar)
}

func catalogPath(sidebar []byte) (string, error) {
	var index string
	for _, line := range markdown.Parse(sidebar) {
		if !strings.HasSuffix(strings.TrimSpace(line.Raw), "<!-- adr -->") {
			continue
		}
		if index != "" || len(line.Links) != 1 || line.LinkLines[0] != line.Number ||
			line.WithLabels == "" || line.Links[0].Label == "" || !strings.HasSuffix(line.Links[0].Target, "/") {
			return "", errors.New("expected one ADR directory link marked <!-- adr -->")
		}
		rel, skip, err := resolveDocLink("", line.Links[0].Target)
		if err != nil || skip || path.Base(rel) != indexFile || path.Dir(rel) == "." || strings.HasPrefix(rel, "assets/") {
			return "", errors.New("invalid ADR directory in sidebar")
		}
		index = "docs/" + rel
	}
	if index == "" {
		return "", errors.New("mark one ADR directory link in docs/_sidebar.md with <!-- adr -->")
	}
	return index, nil
}

func readCatalog(root *os.Root) (catalog, error) {
	index, err := adrIndex(root)
	if err != nil {
		return catalog{}, err
	}
	data, err := safefs.ReadRegularNoSymlink(root, index)
	if errors.Is(err, fs.ErrNotExist) {
		return catalog{}, fmt.Errorf("%s is missing. Restore the ADR catalog that docs/_sidebar.md links", index)
	}
	if err != nil {
		return catalog{}, fmt.Errorf("read the ADR catalog: %w", err)
	}
	c, err := parseCatalog(index, data)
	if err != nil {
		return catalog{}, err
	}
	for i, entry := range c.entries {
		line := c.last - len(c.entries) + i + 1
		if _, err := safefs.StatRegularNoSymlink(root, entry.Path); errors.Is(err, fs.ErrNotExist) {
			return catalog{}, fmt.Errorf("%s:%d: %s is missing", index, line, entry.Path)
		} else if err != nil {
			return catalog{}, fmt.Errorf("%s:%d: %w", index, line, err)
		}
	}
	return c, nil
}

func parseCatalog(index string, data []byte) (catalog, error) {
	c := catalog{index: index, source: data, entries: []Decision{}}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	at := -1
	var paragraph string
	for _, line := range markdown.Parse(data) {
		// A table can immediately follow prose. The Markdown reader puts
		// the visible text of the whole paragraph on its opening line.
		if !line.Continued {
			paragraph = line.WithLabels
		}
		if !line.Nested && adrHeader.MatchString(line.Raw) && strings.Contains(paragraph, line.Raw) {
			if at >= 0 {
				return catalog{}, fmt.Errorf("ambiguous ADR table in %s", index)
			}
			at = line.Number - 1
		}
	}
	if at < 0 || at+1 >= len(lines) || !adrRule.MatchString(lines[at+1]) {
		return catalog{}, fmt.Errorf("expected the five-column decision table in %s", index)
	}
	// The table ends at the first blank line. Text after it belongs to the team.
	rows := lines[at+2:]
	if end := slices.IndexFunc(rows, func(line string) bool { return strings.TrimSpace(line) == "" }); end >= 0 {
		rows = rows[:end]
	}
	c.last = at + 2 + len(rows)
	return c.readRows(rows, at+3)
}

func (c catalog) readRows(rows []string, first int) (catalog, error) {
	index := c.index
	last := 0
	for i, raw := range rows {
		fields := strings.Split(raw, "|")
		if len(fields) != 7 || fields[0] != "" || strings.TrimSpace(fields[6]) != "" {
			return catalog{}, fmt.Errorf("%s:%d: expected one catalog row", index, first+i)
		}
		for j := range fields {
			fields[j] = strings.TrimSpace(fields[j])
		}
		link := adrLink.FindStringSubmatch(fields[2])
		n, err := strconv.Atoi(fields[1])
		if err != nil || n <= last || link == nil || link[2] != fields[1] || fields[3] == "" || fields[4] == "" {
			return catalog{}, fmt.Errorf("%s:%d: invalid or unordered ADR %q", index, first+i, fields[1])
		}
		file := path.Join(path.Dir(index), link[2]+"-"+link[3]+".md")
		c.entries = append(c.entries, Decision{fields[1], link[1], file, fields[3], fields[4]})
		last = n
	}
	return c, nil
}

// Decisions lists exactly the linked records in the marked catalog.
func Decisions(root *os.Root) ([]Decision, error) {
	c, err := readCatalog(root)
	return c.entries, err
}

func (c catalog) next(root *os.Root, slug string) (string, error) {
	next := 1
	listed := map[string]bool{}
	for _, d := range c.entries {
		if d.slug() == slug {
			return "", fmt.Errorf("decision already exists: %s", d.Path)
		}
		listed[path.Base(d.Path)] = true
		n, _ := strconv.Atoi(d.ID)
		next = n + 1
	}
	if next > 9999 {
		return "", errors.New("ADR catalog exhausted")
	}
	entries, err := fs.ReadDir(root.FS(), path.Dir(c.index))
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		name := entry.Name()
		if len(name) > 5 && name[4] == '-' && strings.HasSuffix(name, ".md") && !listed[name] {
			if _, err := strconv.Atoi(name[:4]); err == nil {
				return "", fmt.Errorf("unlisted ADR %s. Inspect with faber adr show %s --index, then use faber adr edit %s to repair %s before creating another decision", name, name[:4], name[:4], c.index)
			}
		}
	}
	return fmt.Sprintf("%04d", next), nil
}

// NewDecision creates the document first. Never overwrite a decision or silently
// reuse an ID after an interrupted catalog write.
func NewDecision(root *os.Root, slug, title, language string, preview bool) (Decision, error) {
	if adrNumber.MatchString(slug) {
		return Decision{}, fmt.Errorf("%w: four-digit numbers are reserved for ADR IDs. Choose another slug", faber.ErrUsage)
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = strings.ReplaceAll(slug, "-", " ")
	}
	if !adrSlug.MatchString(slug) || len(slug) > 200 || !plainTitle(title) {
		return Decision{}, fmt.Errorf("%w: choose a lowercase kebab-case slug and a plain title", faber.ErrUsage)
	}
	c, err := readCatalog(root)
	if err != nil {
		return Decision{}, err
	}
	id, err := c.next(root, slug)
	if err != nil {
		return Decision{}, err
	}
	file := path.Join(path.Dir(c.index), id+"-"+slug+".md")
	d := Decision{id, title, file, "Proposed", time.Now().Format(time.DateOnly)}
	return c.publish(root, d, language, preview)
}

func (c catalog) publish(root *os.Root, d Decision, language string, preview bool) (Decision, error) {
	info, err := safefs.StatForReplacement(root, c.index)
	if err != nil {
		return Decision{}, err
	}
	if err := safefs.CheckWritable(root, d.Path); err != nil {
		return Decision{}, err
	}
	guard := func() error {
		index, err := adrIndex(root)
		if err != nil || index != c.index {
			return errors.New("ADR catalog location changed")
		}
		before, current, err := safefs.ReadSnapshot(root, c.index, len(c.source))
		if err != nil || !safefs.SameFileMetadata(info, current) || !bytes.Equal(before, c.source) {
			return errors.New("catalog changed")
		}
		return nil
	}
	if err := guard(); err != nil || preview {
		return d, err
	}
	body := decisionText(d, lang.Template(language) == "pt-BR")
	if err := safefs.CreateFileIf(root, d.Path, []byte(body), guard); err != nil {
		return Decision{}, err
	}
	verify := func() error {
		current, _, err := safefs.ReadSnapshot(root, d.Path, len(body))
		if err != nil || string(current) != body {
			return errors.New("new ADR changed before registration")
		}
		return guard()
	}
	if err := safefs.WriteFileAtomicIf(root, c.index, c.insertRow(d.ID, d.row("—")), info.Mode().Perm(), verify); err != nil {
		return d, fmt.Errorf("saved %s, pending %s (%w). Inspect faber adr show %s --index and propose only the missing catalog row with faber adr edit %s", d.Path, c.index, err, d.ID, d.ID)
	}
	return d, nil
}

func (d Decision) row(relation string) string {
	return fmt.Sprintf("| %s | [%s](%s) | %s | %s | %s |", d.ID, d.Title, path.Base(d.Path), d.Status, d.Date, relation)
}

func (c catalog) position(id string) (int, bool) {
	return slices.BinarySearchFunc(c.entries, id, func(item Decision, id string) int {
		return strings.Compare(item.ID, id)
	})
}

func (c catalog) insertRow(id, row string) []byte {
	before := c.source
	eol := "\n"
	if bytes.Contains(before, []byte("\r\n")) {
		eol = "\r\n"
	}
	// A repair may precede later decisions. Leave their bytes and any footer intact.
	position, _ := c.position(id)
	at := 0
	for range c.last - len(c.entries) + position {
		next := bytes.IndexByte(before[at:], '\n')
		if next < 0 {
			at = len(before)
			break
		}
		at += next + 1
	}
	body := bytes.Clone(before[:at])
	if !bytes.HasSuffix(body, []byte("\n")) {
		body = append(body, eol...)
	}
	body = append(body, row+eol...)
	body = append(body, before[at:]...)
	return body
}

var decisionSections = [...]struct{ field, english, portuguese string }{
	{"context", "Context", "Contexto"},
	{"decision", "Decision", "Decisão"},
	{"alternatives", "Alternatives considered", "Alternativas consideradas"},
	{"consequences", "Consequences", "Consequências"},
}

func decisionText(d Decision, pt bool) string {
	date := "Date"
	if pt {
		date = "Data"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# ADR %s — %s\n\n- **Status:** %s\n- **%s:** %s\n", d.ID, d.Title, d.Status, date, d.Date)
	for i, section := range decisionSections {
		title := section.english
		if pt {
			title = section.portuguese
		}
		fmt.Fprintf(&b, "\n## %d. %s\n", i+1, title)
	}
	return b.String()
}
