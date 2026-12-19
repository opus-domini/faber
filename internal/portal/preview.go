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
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	if err := checkPreviewDocument(root, rel, doc); err != nil {
		return "", err
	}
	u := url.URL{Scheme: "file", Path: filepath.Join(root.Name(), rel)}
	return u.String(), nil
}

func checkPreviewDocument(root *os.Root, rel string, doc *html.Node) error {
	banner := false
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		for _, a := range node.Attr {
			if a.Key == "data-faber-preview" && a.Val == "non-authoritative" {
				if err := previewSource(root, node, rel); err != nil {
					return err
				}
				banner = true
			}
		}
		if err := previewElement(root, path.Dir(rel), node); err != nil {
			return err
		}
	}
	if !banner {
		return errors.New("missing required banner marker data-faber-preview=\"non-authoritative\"")
	}
	return nil
}

func bannerText(n *html.Node) bool {
	if n.Type != html.TextNode {
		return false
	}
	for parent := range n.Ancestors() {
		switch parent.Data {
		case scriptName, styleName, "template", "title", "noscript", "textarea":
			return false
		}
		for _, attr := range parent.Attr {
			if attr.Key == "hidden" {
				return false
			}
		}
	}
	return true
}

func previewSource(root *os.Root, banner *html.Node, rel string) error {
	if banner.Data != "header" {
		return errors.New("put the preview marker on the header naming its source")
	}
	found := false
	for child := range banner.Descendants() {
		if !bannerText(child) {
			continue
		}
		for _, word := range strings.Fields(child.Data) {
			if strings.HasPrefix(word, "specs/{YYYY-MM}/{DD}-{slug}/") {
				return errors.New("the banner still shows the placeholder source. Name the record this preview comes from: " + rel)
			}
			word = strings.TrimRight(word, ".,;:")
			dir, file := path.Split(word)
			record := spec.Record{ID: strings.TrimSuffix(strings.TrimPrefix(dir, "specs/"), "/"), Kind: strings.TrimSuffix(file, ".md")}
			if record.Path() != word || !record.Valid() {
				continue
			}
			if _, err := safefs.StatRegularNoSymlink(root, word); err != nil {
				return fmt.Errorf("preview source %s: %w", word, err)
			}
			found = true
		}
	}
	if found {
		return nil
	}
	return errors.New("name an existing specs/YYYY-MM/DD-slug/record.md in the preview header")
}

var (
	networkJS = regexp.MustCompile(`(?i)\b(fetch\s*\(|XMLHttpRequest\b|WebSocket\s*\(|EventSource\s*\(|sendBeacon\s*\(|import\s*\()`)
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
