package templates

import (
	"bytes"
	"encoding/json"
	"html"
	"io/fs"
	"strings"
	"text/template"
)

// PortalFiles renders only the optional site, with no managed harness files.
func PortalFiles(name, lang string) ([]File, error) {
	const base = "assets/base/docs"
	data := struct {
		Name, DocsLang string
		DocsIsPTBR     bool
	}{name, lang, lang == "pt-BR"}
	funcs := template.FuncMap{"htmlEscape": html.EscapeString, "jsonQuote": func(s string) string { b, _ := json.Marshal(s); return string(b) }}
	var files []File
	err := fs.WalkDir(assetsFS, base, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(path, base+"/")
		body, err := assetsFS.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".tmpl") {
			t, err := template.New(rel).Delims("[[", "]]").Funcs(funcs).Parse(string(body))
			if err != nil {
				return err
			}
			var out bytes.Buffer
			if err := t.Execute(&out, data); err != nil {
				return err
			}
			body = out.Bytes()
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
