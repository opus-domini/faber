// Package portal creates and checks an optional Docsify site.
package portal

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/safefs"
)

var docLinkRe = regexp.MustCompile(`\[[^\]]+\]\(([^)]+)\)`)

// ErrNoPortal reports that the project has no documentation portal yet.
var ErrNoPortal = errors.New("no documentation portal")

func noPortal(missing string) error {
	return fmt.Errorf("%w: %s is missing", ErrNoPortal, missing)
}

// site reads docs/ as it is, plus the files a pending docs init would add.
type site struct {
	docs    *os.Root          // nil while docs/ does not exist
	planned map[string][]byte // slash paths relative to docs/
}

func (s site) read(rel string) ([]byte, error) {
	if data, ok := s.planned[rel]; ok {
		return data, nil
	}
	if s.docs == nil {
		return nil, fs.ErrNotExist
	}
	return safefs.ReadRegularNoSymlink(s.docs, filepath.FromSlash(rel))
}

func (s site) has(rel string) bool {
	if _, ok := s.planned[rel]; ok {
		return true
	}
	if s.docs == nil {
		return false
	}
	_, err := safefs.StatRegularNoSymlink(s.docs, filepath.FromSlash(rel))
	return err == nil
}

// pages lists every Markdown page outside assets/ in a stable order.
func (s site) pages() ([]string, error) {
	var pages []string
	for rel := range s.planned {
		if strings.HasSuffix(rel, ".md") && !strings.HasPrefix(rel, "assets/") {
			pages = append(pages, rel)
		}
	}
	if s.docs != nil {
		err := fs.WalkDir(s.docs.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if rel == "assets" {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), ".md") {
				pages = append(pages, rel)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("list the pages under docs/: %w", err)
		}
	}
	slices.Sort(pages)
	return pages, nil
}

// navigation returns the broken links and the pages nothing links to.
func (s site) navigation() (broken, orphans []string, err error) {
	sidebar, err := s.read("_sidebar.md")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, noPortal("docs/_sidebar.md")
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read docs/_sidebar.md: %w", err)
	}
	referenced := map[string]bool{
		indexFile:     true,
		"_sidebar.md": true,
		"_404.md":     true,
	}
	subIndexes, broken, err := s.checkNavigation(sidebar, referenced)
	if err != nil {
		return nil, nil, err
	}
	broken = append(broken, s.checkIndexes(subIndexes, referenced)...)
	pages, err := s.pages()
	if err != nil {
		return nil, nil, err
	}
	for _, page := range pages {
		if !referenced[page] {
			orphans = append(orphans, page)
		}
	}
	return broken, orphans, nil
}

// CheckSidebar checks every sidebar and index target and reports orphan pages.
func CheckSidebar(docsRoot string) ([]string, error) {
	info, err := os.Lstat(docsRoot)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, noPortal("docs/")
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("expected directory at %s", docsRoot)
	}
	docs, err := os.OpenRoot(docsRoot)
	if err != nil {
		return nil, fmt.Errorf("open docs root %s: %w", docsRoot, err)
	}
	defer func() { _ = docs.Close() }()

	issues, orphans, err := site{docs: docs}.navigation()
	if err != nil {
		return nil, err
	}
	for _, page := range orphans {
		issues = append(issues, fmt.Sprintf("docs page %s is orphaned (not linked in docs/_sidebar.md or its directory index)", page))
	}
	return issues, nil
}

// MarkdownLinks extracts ordinary links outside inline and fenced code.
func MarkdownLinks(content string) []string {
	stripped := stripMarkdownCode(content)
	matches := docLinkRe.FindAllStringSubmatchIndex(stripped, -1)
	links := make([]string, 0, len(matches))
	for _, m := range matches {
		if m[0] > 0 && stripped[m[0]-1] == '!' {
			continue
		}
		links = append(links, stripped[m[2]:m[3]])
	}
	return links
}

func stripMarkdownCode(src string) string {
	normalized := strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	kept := make([]string, 0, len(lines))
	var fenceChar byte
	var fenceLen int
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if fenceLen == 0 {
			if indent <= 3 && len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
				ch := trimmed[0]
				n := countLeadingByte(trimmed, ch)
				if n >= 3 && (ch == '~' || !strings.ContainsRune(trimmed[n:], '`')) {
					fenceChar = ch
					fenceLen = n
					continue
				}
			}
			kept = append(kept, line)
			continue
		}
		if indent <= 3 && len(trimmed) >= fenceLen && trimmed[0] == fenceChar {
			n := countLeadingByte(trimmed, fenceChar)
			if n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
				fenceChar = 0
				fenceLen = 0
			}
		}
	}
	return stripInlineCode(strings.Join(kept, "\n"))
}

func stripInlineCode(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		if src[i] != '`' {
			b.WriteByte(src[i])
			i++
			continue
		}
		n := countLeadingByte(src[i:], '`')
		closeIdx := findClosingBackticks(src, i+n, n)
		if closeIdx < 0 {
			b.WriteString(src[i : i+n])
			i += n
			continue
		}
		b.WriteByte(' ')
		i = closeIdx + n
	}
	return b.String()
}

func findClosingBackticks(s string, start, width int) int {
	for i := start; i < len(s); {
		if s[i] == '\n' && i+1 < len(s) && s[i+1] == '\n' {
			return -1
		}
		if s[i] != '`' {
			i++
			continue
		}
		run := countLeadingByte(s[i:], '`')
		if run == width {
			return i
		}
		i += run
	}
	return -1
}

func countLeadingByte(s string, target byte) int {
	n := 0
	for n < len(s) && s[n] == target {
		n++
	}
	return n
}

func resolveDocLink(baseDir, raw string) (string, bool, error) {
	link := strings.TrimSpace(raw)
	if fields := strings.Fields(link); len(fields) > 0 {
		link = fields[0]
	}
	link = strings.TrimPrefix(link, "<")
	link = strings.TrimSuffix(link, ">")
	if skipLink(link) {
		return "", true, nil
	}
	link, _, _ = strings.Cut(link, "#")
	link, _, _ = strings.Cut(link, "?")
	if link == "" || link == "/" {
		return "", true, nil
	}
	if strings.Contains(link, "\\") {
		return "", false, fmt.Errorf("backslash not allowed in %q", raw)
	}

	rootRelative := strings.HasPrefix(link, "/")
	if rootRelative {
		link = strings.TrimPrefix(link, "/")
	}
	if strings.HasSuffix(link, "/") {
		link += indexFile
	}

	var joined string
	if rootRelative || baseDir == "" || baseDir == "." {
		joined = link
	} else {
		joined = baseDir + "/" + link
	}

	clean := path.Clean(joined)
	if clean == "." || !fs.ValidPath(clean) {
		return "", false, fmt.Errorf("path %q escapes docs root", raw)
	}
	return clean, false, nil
}

func (s site) checkNavigation(sidebar []byte, referenced map[string]bool) ([]string, []string, error) {
	errs := []string{}
	var subIndexes []string
	seenIndexes := map[string]bool{}

	// Phase A: verify every link in docs/_sidebar.md and collect linked subdirectory indexes.
	checked := 0
	for _, rawLink := range MarkdownLinks(string(sidebar)) {
		clean, skip, resolveErr := resolveDocLink(".", rawLink)
		if skip {
			continue
		}
		checked++
		if resolveErr != nil {
			errs = append(errs, fmt.Sprintf("sidebar link %s is invalid: %v", rawLink, resolveErr))
			continue
		}
		if !s.has(clean) {
			errs = append(errs, fmt.Sprintf("sidebar link %s points to missing file docs/%s", rawLink, clean))
			continue
		}
		referenced[clean] = true
		if path.Base(clean) == indexFile && path.Dir(clean) != "." && !seenIndexes[clean] {
			seenIndexes[clean] = true
			subIndexes = append(subIndexes, clean)
		}
	}
	if checked == 0 {
		return nil, nil, errors.New("docs/_sidebar.md links no page. Add at least one link to a page under docs/")
	}

	return subIndexes, errs, nil
}

func (s site) checkIndexes(subIndexes []string, referenced map[string]bool) []string {
	var errs []string
	// Phase B: verify links inside each linked subdirectory index (<dir>/README.md)
	// and mark targets within <dir>/ as referenced.
	for _, indexPath := range subIndexes {
		content, readErr := s.read(indexPath)
		if readErr != nil {
			errs = append(errs, fmt.Sprintf("read directory index %s: %v", indexPath, readErr))
			continue
		}
		dir := path.Dir(indexPath)
		prefix := dir + "/"
		for _, rawLink := range MarkdownLinks(string(content)) {
			clean, skip, resolveErr := resolveDocLink(dir, rawLink)
			if skip {
				continue
			}
			if resolveErr != nil {
				errs = append(errs, fmt.Sprintf("index %s link %s is invalid: %v", indexPath, rawLink, resolveErr))
				continue
			}
			if !s.has(clean) {
				errs = append(errs, fmt.Sprintf("index %s link %s points to missing file docs/%s", indexPath, rawLink, clean))
				continue
			}
			if strings.HasPrefix(clean, prefix) {
				referenced[clean] = true
			}
		}
	}

	return errs
}

func skipLink(link string) bool {
	lower := strings.ToLower(link)
	return link == "" || link == "/" || strings.HasPrefix(link, "#") || strings.Contains(link, "://") || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:")
}

const indexFile = "README.md"
