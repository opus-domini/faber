package portal

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
)

// SidebarPaths includes every page for orphan detection and the local
// targets checked by both the original and proposed navigation.
func SidebarPaths(root *os.Root, name string, changes []SidebarChange, limit int) ([]string, error) {
	if name != siteSidebar {
		return nil, errors.New("name docs/_sidebar.md as the navigation destination")
	}
	if err := safefs.RejectAncestorSymlinks(root, siteSidebar); err != nil {
		return nil, err
	}
	docs, err := root.OpenRoot("docs")
	if err != nil {
		return nil, err
	}
	defer func() { _ = docs.Close() }()
	pages, err := (site{docs: docs}).pages()
	if err != nil {
		return nil, err
	}
	paths := []string{siteSidebar}
	for _, page := range pages {
		paths = append(paths, "docs/"+page)
	}
	// Keep the same set when reconciling an added or removed directory.
	var requested []string
	for _, change := range changes {
		if !validSidebarTarget(change.Old) || !validSidebarTarget(change.New) {
			return nil, errors.New("change only local Markdown links")
		}
		requested = append(requested, change.Old, change.New)
	}
	targets, err := navigationTargets(root, name, requested, limit)
	if err != nil {
		return nil, err
	}
	paths = append(paths, targets...)
	for _, index := range targets {
		if path.Base(index) != indexFile || path.Dir(index) == "docs" {
			continue
		}
		links, err := navigationTargets(root, index, nil, limit)
		if err != nil {
			return nil, err
		}
		paths = append(paths, links...)
	}
	return paths, nil
}

func navigationTargets(root *os.Root, name string, extra []string, limit int) ([]string, error) {
	body, _, err := safefs.ReadSnapshot(root, name, limit)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	base := path.Dir(strings.TrimPrefix(name, "docs/"))
	var targets []string
	for _, raw := range append(MarkdownLinks(string(body)), extra...) {
		if clean, skip, err := resolveDocLink(base, raw); err == nil && !skip {
			targets = append(targets, "docs/"+clean)
		}
	}
	slices.Sort(targets)
	return slices.Compact(targets), nil
}

// SidebarCheck exposes both kinds of issues reported by docs check.
type SidebarCheck struct {
	Broken  []string `json:"broken"`
	Orphans []string `json:"orphans"`
}

// InspectNavigation runs the same link checks on a captured or projected site.
func InspectNavigation(files map[string]string) (SidebarCheck, error) {
	s := site{planned: map[string][]byte{}}
	for name, body := range files {
		if rel, ok := strings.CutPrefix(name, "docs/"); ok {
			s.planned[rel] = []byte(body)
		}
	}
	broken, orphans, err := s.navigation()
	return SidebarCheck{broken, orphans}, err
}

var (
	sidebarBullet      = regexp.MustCompile(`^\s*[-*+]\s+\[([^\]]+)\]\(([^)]+)\)\s*$`)
	sidebarDestination = regexp.MustCompile(`^/(?:[a-zA-Z0-9_-]+/)*(?:[a-zA-Z0-9_-]+\.md)?$`)
)

// SidebarTarget looks up a complete named list item. Code examples,
// prose and the marked ADR directory cannot be edited as standalone links.
func SidebarTarget(body, name string) (string, int, error) {
	if !plainLabel(name) {
		return "", 0, errors.New("expected a plain navigation label")
	}
	target, line := "", 0
	lines := markdown.Parse([]byte(body))
	for i, item := range lines {
		if item.WithLabels == "" || !slices.ContainsFunc(item.Links, func(link markdown.Link) bool { return link.Label == name }) {
			continue
		}
		link := sidebarBullet.FindStringSubmatch(item.Raw)
		standalone := (item.List || item.NestedItem) && (i+1 == len(lines) || !lines[i+1].Continued)
		if line != 0 || !standalone || link == nil || link[1] != name || len(item.Links) != 1 || item.Links[0].Target != link[2] {
			return "", 0, errors.New("expected a single unambiguous navigation link on its own line")
		}
		target, line = link[2], item.Number
	}
	return target, line, nil
}

// SidebarChange uses an empty old value for insertion and an empty new
// value for removal. Both directions are visible to scope authorization.
type SidebarChange struct {
	Name string `json:"name"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

func validSidebarTarget(target string) bool {
	return target == "" || target != "/" && target != "/_sidebar.md" && !strings.HasPrefix(target, "/assets/") && sidebarDestination.MatchString(target)
}

// Removing a list marker can silently move a nested group to the previous
// parent. Protect indented content, including comments omitted by the parser.
func sidebarHasChildren(lines []string) bool {
	indent := func(line string) int {
		n := 0
		for _, c := range line {
			switch c {
			case ' ':
				n++
			case '\t':
				n += 4 - n%4
			default:
				return n
			}
		}
		return n
	}
	for _, next := range lines[1:] {
		if strings.TrimSpace(next) != "" {
			return indent(next) >= indent(lines[0])+2
		}
	}
	return false
}

func (e SidebarChange) apply(body string) (string, error) {
	old, line, err := SidebarTarget(body, e.Name)
	if err != nil {
		return "", err
	}
	if old != e.Old || old == e.New || !validSidebarTarget(old) || !validSidebarTarget(e.New) {
		return "", errors.New("use the exact old target and change one local Markdown link")
	}
	if old == "" {
		eol := lineEnding(body)
		if !strings.HasSuffix(body, "\n") {
			body += eol
		}
		return body + "- [" + e.Name + "](" + e.New + ")" + eol, nil
	}
	lines := strings.SplitAfter(body, "\n")
	if e.New == "" {
		if sidebarHasChildren(lines[line-1:]) {
			return "", errors.New("remove only a navigation link without nested content")
		}
		lines[line-1] = ""
	} else {
		lines[line-1] = strings.Replace(lines[line-1], "]("+old+")", "]("+e.New+")", 1)
	}
	return strings.Join(lines, ""), nil
}

// EditSidebar allows a team to clear old orphans incrementally. Never
// introduce a broken link or make a previously reachable page unreachable.
func EditSidebar(files map[string]string, changes []SidebarChange) (string, SidebarCheck, error) {
	before, err := InspectNavigation(files)
	if err != nil {
		return "", SidebarCheck{}, err
	}
	body := files[siteSidebar]
	seen := map[string]bool{}
	for _, change := range changes {
		if seen[change.Name] {
			return "", SidebarCheck{}, errors.New("name each navigation link only once")
		}
		seen[change.Name] = true
		body, err = change.apply(body)
		if err != nil {
			return "", SidebarCheck{}, err
		}
	}
	for _, change := range changes {
		if got, _, err := SidebarTarget(body, change.Name); err != nil || got != change.New {
			return "", SidebarCheck{}, errors.New("the resulting navigation does not show the requested link change")
		}
	}
	updated := maps.Clone(files)
	updated[siteSidebar] = body
	after, err := InspectNavigation(updated)
	if err != nil {
		return "", SidebarCheck{}, err
	}
	if len(after.Broken) != 0 || slices.ContainsFunc(after.Orphans, func(name string) bool { return !slices.Contains(before.Orphans, name) }) {
		return "", SidebarCheck{}, errors.New("resolve broken links and keep previously linked pages reachable")
	}
	return body, after, nil
}
