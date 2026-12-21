package portal

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
)

const (
	previewDir = ".work/tmp/previews/"
	styleName  = "style"
	scriptName = "script"
)

// CheckPreview inspects the HTML without executing it. A browser check still
// has to exercise the interactive states and any dynamically generated URLs.
func CheckPreview(root *os.Root, rel string) (string, error) {
	if !fs.ValidPath(rel) || !strings.HasPrefix(rel, previewDir) || strings.ContainsAny(rel, "\\\r\n") ||
		(!strings.HasSuffix(rel, ".html") && !strings.HasSuffix(rel, ".htm")) {
		return "", errors.New("expected .work/tmp/previews/<name>.html or .htm")
	}
	data, err := safefs.ReadRegularNoSymlink(root, rel)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("no preview at " + rel)
	}
	if err != nil {
		return "", err
	}
	source, err := checkPreviewBytes(root, rel, data)
	if err != nil {
		return "", err
	}
	if _, err := safefs.StatRegularNoSymlink(root, source); err != nil {
		return "", fmt.Errorf("preview source %s: %w", source, err)
	}
	u := url.URL{Scheme: "file", Path: filepath.Join(root.Name(), rel)}
	return u.String(), nil
}

func checkPreviewBytes(root *os.Root, rel string, data []byte) (string, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	source, err := previewBanner(doc, rel)
	if err != nil {
		return "", err
	}
	for node := range doc.Descendants() {
		if node.Type == html.ElementNode {
			if err := previewElement(root, path.Dir(rel), node); err != nil {
				return "", err
			}
		}
	}
	return source, nil
}

// PreviewSource reads the visible link in a captured mockup. The caller
// checks its target against the same snapshot, without rereading the disk.
func PreviewSource(rel, body string) (string, error) {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return "", err
	}
	return previewBanner(doc, rel)
}

func previewBanner(doc *html.Node, rel string) (string, error) {
	var banner *html.Node
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		for _, a := range node.Attr {
			if a.Key == "data-faber-preview" && a.Val == "non-authoritative" {
				if banner != nil {
					return "", errors.New("use one non-authoritative preview notice")
				}
				banner = node
			}
		}
	}
	if banner == nil {
		return "", errors.New("missing required banner marker data-faber-preview=\"non-authoritative\"")
	}
	if banner.Data != "header" {
		return "", errors.New("put the preview marker on the header naming its source")
	}
	return bannerSource(banner, rel, hiddenPreviewSelectors(doc))
}

func showsBannerChild(child *html.Node) bool {
	parent := child.Parent
	switch parent.Data {
	case scriptName, styleName, "template", "title", "noscript", "textarea", "datalist", "canvas":
		return false
	case "dialog", "details":
		return slices.ContainsFunc(parent.Attr, func(a html.Attribute) bool { return a.Key == "open" }) ||
			parent.Data == "details" && firstSummary(child)
	}
	return true
}

// Closed details expose only their first direct summary element.
func firstSummary(child *html.Node) bool {
	if child.Type != html.ElementNode || child.Data != "summary" || child.Namespace != "" {
		return false
	}
	for sibling := child.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == html.ElementNode && sibling.Data == "summary" && sibling.Namespace == "" {
			return false
		}
	}
	return true
}

func hiddenPreviewNode(node *html.Node, hidden map[string]bool) bool {
	if hidden[node.Data] {
		return true
	}
	for _, attr := range node.Attr {
		switch attr.Key {
		case "hidden", "popover":
			return true
		case "aria-hidden":
			if strings.EqualFold(strings.TrimSpace(attr.Val), "true") {
				return true
			}
		case styleName:
			if hiddenStyle.MatchString(cssComment.ReplaceAllString(attr.Val, "")) {
				return true
			}
		case "id":
			if hidden["#"+attr.Val] {
				return true
			}
		case "class":
			for class := range strings.FieldsSeq(attr.Val) {
				if hidden["."+class] {
					return true
				}
			}
		}
	}
	return false
}

// Catch direct tag, class and ID rules. A browser check is still needed for
// the full CSS cascade, layout, media queries and scripted changes.
func hiddenPreviewSelectors(doc *html.Node) map[string]bool {
	hidden := map[string]bool{}
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode || node.Data != styleName || node.FirstChild == nil {
			continue
		}
		css := cssComment.ReplaceAllString(node.FirstChild.Data, "")
		for rule := range strings.SplitSeq(css, "}") {
			selectors, body, ok := strings.Cut(rule, "{")
			if !ok || strings.Contains(body, "{") || !hiddenStyle.MatchString(body) {
				continue
			}
			for item := range strings.SplitSeq(selectors, ",") {
				selector := strings.TrimSpace(item)
				if !strings.HasPrefix(selector, ".") && !strings.HasPrefix(selector, "#") {
					selector = strings.ToLower(selector)
				}
				hidden[selector] = true
			}
		}
	}
	return hidden
}

// Inline markup can split a visible path into multiple text nodes. Preserve
// those joins, but separate the words on either side of a block or break.
func visibleBanner(banner *html.Node, hidden map[string]bool) string {
	for child := banner; child.Parent != nil; child = child.Parent {
		if !showsBannerChild(child) || hiddenPreviewNode(child.Parent, hidden) {
			return ""
		}
	}
	var text strings.Builder
	var visit func(*html.Node)
	visit = func(node *html.Node) {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
			return
		}
		if node.Type != html.ElementNode || hiddenPreviewNode(node, hidden) {
			return
		}
		switch node.Data {
		case "br", "hr", "div", "p", "pre", "blockquote", "figure", "figcaption",
			"ul", "ol", "menu", "li", "dl", "dt", "dd", "table", "caption", "tr", "th", "td",
			"section", "article", "aside", "nav", "main", "address", "header", "footer",
			"form", "fieldset", "legend", "details", "summary", "dialog",
			"hgroup", "h1", "h2", "h3", "h4", "h5", "h6":
			text.WriteByte(' ')
			defer text.WriteByte(' ')
		}
		for child := range node.ChildNodes() {
			if showsBannerChild(child) {
				visit(child)
			}
		}
	}
	visit(banner)
	return strings.Join(strings.Fields(text.String()), " ")
}

func bannerSource(banner *html.Node, rel string, hidden map[string]bool) (string, error) {
	visible := visibleBanner(banner, hidden)
	if strings.Contains(visible, "specs/{YYYY-MM}/{DD}-{slug}/") {
		return "", errors.New("the banner still shows the placeholder source. Name the record this preview comes from: " + rel)
	}
	var source string
	for word := range strings.FieldsFuncSeq(visible, func(r rune) bool {
		// Keep paths and URL parameters intact, including dots and slashes.
		return unicode.IsSpace(r) || unicode.In(r, unicode.Quotation_Mark, unicode.Ps, unicode.Pe) ||
			strings.ContainsRune("<>,;:`|–—", r)
	}) {
		word = strings.TrimRight(word, ".!?")
		dir, file := path.Split(word)
		record := spec.Record{ID: strings.TrimSuffix(strings.TrimPrefix(dir, "specs/"), "/"), Kind: strings.TrimSuffix(file, ".md")}
		if record.Path() != word || !record.Valid() {
			continue
		}
		if source != "" {
			return "", errors.New("name only one source record in the preview header")
		}
		source = word
	}
	if source == "" {
		return "", errors.New("name an existing specs/YYYY-MM/DD-slug/record.md in the preview header")
	}
	if !previewNotice.MatchString(visible) {
		return "", errors.New("display Non-Authoritative Preview or Prévia não autoritativa in the marked header")
	}
	return source, nil
}

const cssZero = `[+-]?(?:0+(?:\.0*)?|\.0+)(?:e[+-]?\d+)?`

var (
	cssComment    = regexp.MustCompile(`(?s)/\*.*?\*/`)
	hiddenStyle   = regexp.MustCompile(`(?i)(?:^|;)\s*(?:display\s*:\s*none|(?:content-)?visibility\s*:\s*hidden|opacity\s*:\s*` + cssZero + `%?|font-size\s*:\s*` + cssZero + `(?:px|em|rem|%)?)\s*(?:!\s*important\s*)?(?:;|$)`)
	previewNotice = regexp.MustCompile(`(?i)(?:^|[ \p{P}])(?:non-authoritative preview|prévia não autoritativa)(?:[ \p{P}]|$)`)
	networkJS     = regexp.MustCompile(`(?i)\b(fetch\s*\(|XMLHttpRequest\b|WebSocket\s*\(|EventSource\s*\(|sendBeacon\s*\(|import\s*\()`)
	// Quoted strings are resources only as direct image-set alternatives.
	// Consume comments and ordinary strings before looking for functions.
	cssTokens = regexp.MustCompile(`(?is)/\*.*?\*/|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|@import\b|\burl\s*\(\s*(?:"([^"]*)"|'([^']*)'|([^)]*))\s*\)|\b(?:-webkit-)?image-set\(|[()]`)
)

func previewElement(root *os.Root, dir string, n *html.Node) error {
	switch n.Data {
	case "base", "iframe", "object", "embed":
		return fmt.Errorf("unsupported <%s> in offline preview", n.Data)
	case scriptName, styleName:
		if n.Data == scriptName && dataScript(n) {
			break
		}
		for child := range n.ChildNodes() {
			if n.Data == styleName {
				if err := previewCSS(root, dir, child.Data); err != nil {
					return err
				}
			} else if networkJS.MatchString(child.Data) {
				return errors.New("network calls are forbidden in offline previews")
			}
		}
	}
	for _, a := range n.Attr {
		key := strings.ToLower(a.Key)
		if err := previewPolicy(n.Data, key, a.Val); err != nil {
			return err
		}
		if err := previewAttribute(root, dir, n, key, a.Val); err != nil {
			return err
		}
	}
	return nil
}

func dataScript(n *html.Node) bool {
	for _, a := range n.Attr {
		if a.Key == "type" {
			mime, _, _ := strings.Cut(a.Val, ";")
			switch strings.ToLower(strings.TrimSpace(mime)) {
			case "application/json", "application/ld+json":
				return true
			}
		}
	}
	return false
}

func previewPolicy(tag, key, value string) error {
	value = strings.ToLower(strings.TrimSpace(value))
	switch {
	case tag == scriptName && (key == "src" || key == "href" || key == "type" && value == "module"):
		return errors.New("use classic inline scripts in offline previews")
	case tag == "link" && key == "rel" && slices.Contains(strings.Fields(value), "stylesheet"):
		return errors.New("inline styles instead of linking a stylesheet")
	case tag == "meta" && key == "http-equiv" && value == "refresh":
		return errors.New("redirects are forbidden in offline previews")
	case strings.HasPrefix(key, "on") && networkJS.MatchString(value):
		return errors.New("network calls are forbidden in offline previews")
	}
	return nil
}

func previewAttribute(root *os.Root, dir string, n *html.Node, key, value string) error {
	switch key {
	case styleName:
		return previewCSS(root, dir, value)
	case "srcset", "imagesrcset":
		return previewSources(root, dir, value)
	case "href":
		if n.Data == "a" || n.Data == "area" {
			return nil
		}
		return previewResource(root, dir, value)
	case "src", "poster", "background":
		return previewResource(root, dir, value)
	default:
		if n.Namespace == "svg" {
			return previewCSS(root, dir, value)
		}
	}
	return nil
}

// A srcset URL extends to ASCII whitespace. Commas inside it belong
// to the URL, including the separator in a data image.
func previewSources(root *os.Root, dir, value string) error {
	const space = " \t\r\n\f"
	for {
		value = strings.TrimLeft(value, space+",")
		if value == "" {
			return nil
		}
		end := strings.IndexAny(value, space)
		if end < 0 {
			end = len(value)
		}
		candidate := value[:end]
		if err := previewResource(root, dir, strings.TrimRight(candidate, ",")); err != nil {
			return err
		}
		value = value[end:]
		if !strings.HasSuffix(candidate, ",") {
			_, value, _ = strings.Cut(value, ",") // skip the width or density descriptor
		}
	}
}

func previewCSS(root *os.Root, dir, css string) error {
	var imageSet []bool
	for _, match := range cssTokens.FindAllStringSubmatch(css, -1) {
		token := match[0]
		switch token[0] {
		case '/': // comment
			continue
		case '@':
			return errors.New("inline styles instead of using @import")
		case '(':
			imageSet = append(imageSet, false)
		case ')':
			if len(imageSet) > 0 {
				imageSet = imageSet[:len(imageSet)-1]
			}
		case '"', '\'':
			if len(imageSet) > 0 && imageSet[len(imageSet)-1] {
				if err := previewResource(root, dir, token[1:len(token)-1]); err != nil {
					return err
				}
			}
		case 'u', 'U':
			if err := previewResource(root, dir, match[1]+match[2]+match[3]); err != nil {
				return err
			}
		default: // image-set( or -webkit-image-set(
			imageSet = append(imageSet, true)
		}
	}
	return nil
}

func previewResource(root *os.Root, dir, raw string) error {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "#") {
		return nil
	}
	if scheme, data, ok := strings.Cut(raw, ":"); ok && strings.EqualFold(scheme, "data") {
		// Keep inline assets local and never echo a payload in a diagnostic.
		header, _, present := strings.Cut(data, ",")
		media, _, _ := strings.Cut(header, "/")
		if present && (strings.EqualFold(media, "image") || strings.EqualFold(media, "font")) {
			return nil
		}
		return errors.New("expected an inline image or font")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" || strings.HasPrefix(u.Path, "/") || strings.ContainsAny(u.Path, "\\\r\n") {
		return fmt.Errorf("expected a local preview resource, got %q", raw)
	}
	file := path.Join(dir, u.Path)
	if !strings.HasPrefix(file, previewDir) {
		return fmt.Errorf("resource outside %s: %q", previewDir, raw)
	}
	if _, err := safefs.StatRegularNoSymlink(root, file); err != nil {
		return fmt.Errorf("preview resource %q: %w", raw, err)
	}
	return nil
}
