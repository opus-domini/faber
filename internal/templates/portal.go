package templates

import (
	"bytes"
	"encoding/json"
	"html"
	"io/fs"
	"strings"
	"text/template"
)

const (
	portalRoot = "assets/base/docs"
	// portalDir holds the files of the portal that Faber owns. Everything else under
	// docs/ belongs to the team.
	portalDir = "docs/assets/faber/"
)

// InstalledFiles returns what this binary keeps current in a project: the harness, and
// the portal files when the project's manifest records the portal.
func InstalledFiles(portal bool) ([]File, error) {
	files, err := CanonicalHarnessFiles()
	if err != nil || !portal {
		return files, err
	}
	shipped, err := PortalFiles()
	return append(files, shipped...), err
}

// PortalFiles returns the files of the portal that the updater keeps current. They are
// the same bytes in every repository.
func PortalFiles() ([]File, error) {
	return walkPortal(func(rel string) bool { return strings.HasPrefix("docs/"+rel, portalDir) }, nil)
}

// StarterFiles renders the files a team owns from the first day: docs/index.html, which
// holds the name and the docs language, and the pages it goes on to edit.
func StarterFiles(name, lang string) ([]File, error) {
	data := struct {
		Name, DocsLang string
		DocsIsPTBR     bool
	}{name, lang, lang == "pt-BR"}
	funcs := template.FuncMap{"htmlEscape": html.EscapeString, "jsonQuote": func(s string) string { b, _ := json.Marshal(s); return string(b) }}
	render := func(rel string, body []byte) ([]byte, error) {
		t, err := template.New(rel).Delims("[[", "]]").Funcs(funcs).Parse(string(body))
		if err != nil {
			return nil, err
		}
		var out bytes.Buffer
		if err := t.Execute(&out, data); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	}
	return walkPortal(func(rel string) bool { return !strings.HasPrefix("docs/"+rel, portalDir) }, render)
}

func walkPortal(keep func(rel string) bool, render func(rel string, body []byte) ([]byte, error)) ([]File, error) {
	var files []File
	err := fs.WalkDir(assetsFS, portalRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(path, portalRoot+"/")
		if !keep(rel) {
			return nil
		}
		body, err := assetsFS.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".tmpl") {
			if body, err = render(rel, body); err != nil {
				return err
			}
			rel = strings.TrimSuffix(rel, ".tmpl")
			if rel == "nojekyll" {
				rel = ".nojekyll"
			}
		}
		files = append(files, File{Path: "docs/" + rel, Content: body})
		return nil
	})
	return files, err
}
