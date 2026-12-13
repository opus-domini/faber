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
	"unicode"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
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
	sidebar, err := safefs.ReadRegularNoSymlink(root, "docs/_sidebar.md")
	if errors.Is(err, fs.ErrNotExist) {
		return "", noPortal("docs/_sidebar.md")
	}
	if err != nil {
		return "", fmt.Errorf("read docs/_sidebar.md: %w", err)
	}
	var index string
	for raw := range strings.SplitSeq(stripMarkdownCode(string(sidebar)), "\n") {
		if !strings.Contains(raw, "<!-- adr -->") {
			continue
		}
		links := MarkdownLinks(raw)
		if index != "" || len(links) != 1 || !strings.HasSuffix(links[0], "/") {
			return "", errors.New("expected one ADR directory link marked <!-- adr -->")
		}
		rel, skip, err := resolveDocLink("", links[0])
		if err != nil || skip || path.Base(rel) != indexFile || path.Dir(rel) == "." {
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
	c := catalog{index: index, source: data, entries: []Decision{}}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	at := slices.IndexFunc(lines, adrHeader.MatchString)
	if at < 0 || at+1 >= len(lines) || !adrRule.MatchString(lines[at+1]) || !strings.Contains(stripMarkdownCode(string(data)), lines[at]) {
		return catalog{}, fmt.Errorf("expected the five-column decision table in %s", index)
	}
	// The table ends at the first blank line. Text after it belongs to the team.
	rows := lines[at+2:]
	if end := slices.IndexFunc(rows, func(line string) bool { return strings.TrimSpace(line) == "" }); end >= 0 {
		rows = rows[:end]
	}
	c.last = at + 2 + len(rows)
	return c.readRows(root, rows, at+3)
}

func (c catalog) readRows(root *os.Root, rows []string, first int) (catalog, error) {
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
		if _, err := safefs.StatRegularNoSymlink(root, file); errors.Is(err, fs.ErrNotExist) {
			return catalog{}, fmt.Errorf("%s:%d: %s is missing", index, first+i, file)
		} else if err != nil {
			return catalog{}, fmt.Errorf("%s:%d: %w", index, first+i, err)
		}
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
				return "", fmt.Errorf("unlisted ADR %s. Reconcile %s before creating another decision", name, c.index)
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
	if !adrSlug.MatchString(slug) || len(slug) > 200 || strings.ContainsAny(title, "[]|<>\\`") || strings.IndexFunc(title, unicode.IsControl) >= 0 {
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
	if preview {
		return d, nil
	}
	body := decisionText(d, spec.TemplateLanguage(language) == "pt-BR")
	if err := safefs.CreateFile(root, file, []byte(body)); err != nil {
		return Decision{}, err
	}
	if err := c.register(root, d); err != nil {
		return Decision{}, fmt.Errorf("created %s. Register it manually in %s: %w", file, c.index, err)
	}
	return d, nil
}

func (c catalog) register(root *os.Root, d Decision) error {
	info, err := safefs.StatRegularNoSymlink(root, c.index)
	if err != nil {
		return err
	}
	before, err := safefs.ReadRegularNoSymlink(root, c.index)
	if err != nil {
		return err
	}
	if !bytes.Equal(before, c.source) {
		return errors.New("catalog changed")
	}
	eol := "\n"
	if bytes.Contains(before, []byte("\r\n")) {
		eol = "\r\n"
	}
	row := fmt.Sprintf("| %s | [%s](%s) | %s | %s | — |", d.ID, d.Title, path.Base(d.Path), d.Status, d.Date)
	// Insert after the last table line so text below the table stays below it.
	at := 0
	for range c.last {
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
	return safefs.WriteFileAtomic(root, c.index, body, info.Mode().Perm())
}

func decisionText(d Decision, pt bool) string {
	headings := []string{"Context", "Decision", "Alternatives considered", "Consequences"}
	date := "Date"
	if pt {
		headings = []string{"Contexto", "Decisão", "Alternativas consideradas", "Consequências"}
		date = "Data"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# ADR %s — %s\n\n- **Status:** %s\n- **%s:** %s\n", d.ID, d.Title, d.Status, date, d.Date)
	for i, h := range headings {
		fmt.Fprintf(&b, "\n## %d. %s\n", i+1, h)
	}
	return b.String()
}
