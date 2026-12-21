package portal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewReferences(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	write := func(file, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, file)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := root.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const (
		file   = previewDir + "sample/view.htm"
		src    = "specs/2026-12/14-review-a-sample/plan.md"
		header = `<header data-faber-preview="non-authoritative">Non-Authoritative Preview. Source: <code>` + src + `</code></header>`
		table  = "<table><tr><th>Source</th><td>" + src + "</td></tr></table>"
		list   = "<dl><dt>Source</dt><dd>" + src + "</dd></dl>"
	)
	write(src, "# Example")
	write(previewDir+"shared/logo 1.png", "inline fixture")
	write(".work/tmp/private.png", "not part of this preview")
	write(file, header)
	for link, target := range map[string]string{"shared/alias.png": "logo 1.png", "sample/alias": "../shared"} {
		if err := root.Symlink(target, previewDir+link); err != nil {
			t.Fatal(err)
		}
	}
	for name, bad := range map[string]string{
		"empty":               `<header data-faber-preview="non-authoritative"></header>`,
		"comment":             "<!-- " + header + " -->",
		"script":              "<script>" + header + "</script>",
		"inert":               "<template>" + header + "</template>",
		"hidden":              strings.Replace(header, "<code>", "<code hidden>", 1),
		"zero opacity":        strings.Replace(header, "<code>", `<code style="opacity:0.0">`, 1),
		"zero percent":        strings.Replace(header, "<code>", `<code style="opacity: .00% !important">`, 1),
		"hidden content":      `<div style="content-visibility:hidden">` + header + "</div>",
		"closed dialog":       "<dialog>" + header + "</dialog>",
		"closed details":      "<details><summary>Expand</summary>" + header + "</details>",
		"second summary":      strings.Replace(header, src, "<details><summary>Source</summary><summary>"+src+"</summary></details>", 1),
		"popover ancestor":    "<div popover>" + header + "</div>",
		"manual popover":      strings.Replace(header, "<code>", `<code popover="manual">`, 1),
		"hidden header":       "<style>header { display: none }</style>" + header,
		"hidden class":        "<style>.draft { opacity: 0% }</style>" + strings.Replace(header, "<code>", `<code class="path draft">`, 1),
		"second source":       strings.Replace(header, src, src+" specs/2026-12/14-review-a-sample/review.md", 1),
		"bracketed source":    strings.Replace(header, src, src+" (specs/2026-12/14-review-a-sample/review.md)", 1),
		"adjacent sources":    strings.Replace(header, src, src+",specs/2026-12/14-review-a-sample/review.md", 1),
		"quoted source":       strings.Replace(header, src, src+" «"+src+"»", 1),
		"second inline path":  strings.Replace(header, src, src+" specs/2026-12/14-review-a-sample/<b>plan.md</b>", 1),
		"second table path":   strings.Replace(header, "</header>", " "+table+"</header>", 1),
		"second list path":    strings.Replace(header, "</header>", " "+list+"</header>", 1),
		"wrong extension":     strings.Replace(header, src, src+"<em>.bak</em>", 1),
		"wrong directory":     strings.Replace(header, src, "<span>archive/</span>"+src, 1),
		"split placeholder":   strings.Replace(header, src, src+" specs/{YYYY-MM}/<em>{DD}-{slug}</em>/plan.md", 1),
		"example URL":         strings.Replace(header, src, "https://example.org/read?path="+src, 1),
		"attribute only":      strings.Replace(header, src, "<a href=\""+src+"\">Source</a>", 1),
		"notice joined":       strings.Replace(header, "Non-Authoritative Preview", "<b>Non-Authoritative</b>Preview", 1),
		"parent alias":        header + `<img src="alias/logo%201.png">`,
		"script src":          header + `<script src="../shared/logo%201.png"></script>`,
		"external stylesheet": header + `<link rel="stylesheet" href="../shared/logo%201.png">`,
		"link":                header + `<link href="https://remote/a" rel="preload">`,
		"event":               header + `<button onclick="fetch('page')">More</button>`,
		"refresh":             header + `<meta http-equiv="refresh" content="1;url=https://remote/">`,
		"svg paint":           header + `<svg><path fill="url(https://remote/ink)"/></svg>`,
		"unrelated":           `<header data-faber-preview="non-authoritative">Example</header>` + src,
		"missing":             strings.Replace(header, "plan.md", "research.md", 1),
		"empty file":          "",
		"outside":             header + `<img src="../../private.png">`,
		"encoded":             header + `<img src="%2e%2e/%2e%2e/private.png">`,
		"absolute":            header + `<img src="/tmp/local.png">`,
		"alias":               header + `<img src="../shared/alias.png">`,
		"missing image":       header + `<img src="missing.png">`,
		"image set":           header + `<style>body {background:image-set("missing.png" 1x)}</style>`,
		"alternate source":    header + `<style>p {background:-webkit-image-set(url("../shared/logo%201.png") 1x, "https://remote/other" 2x)}</style>`,
		"outside image set":   header + `<div style="background: IMAGE-SET('../../private.png' 1x)"></div>`,
		"comma in filename":   header + `<img srcset="../shared/logo%201.png,logo%201.png 1x">`,
		"after data":          header + `<img srcset="data:image/svg+xml,%3Csvg%3E%3C/svg%3E 1x,//remote/image.png 2x">`,
		"srcset":              header + `<img srcset="../shared/logo%201.png 1x, //remote/img 2x">`,
		"svg":                 header + `<svg><image xlink:href="https://remote/image"/></svg>`,
		"base":                header + `<base href="https://remote/">`,
		"css":                 header + `<style>@import 'theme.css';</style>`,
		"outside font":        header + `<style>@font-face{font-family:F;src:url("../../private.png")}</style>`,
		"missing font":        header + `<style>@font-face{font-family:F;src:url("missing.woff2")}</style>`,
		"remote font":         header + `<style>@font-face{font-family:F;src:url("https://example.test/fa.woff2")}</style>`,
		"unsupported data":    header + `<img src="data:text/html,example">`,
		"style":               header + `<div style="background:url('missing.png')"></div>`,
		"module":              header + `<script type="module"></script>`,
		"network":             header + `<script>new XMLHttpRequest()</script>`,
	} {
		t.Run(name, func(t *testing.T) {
			write(file, bad)
			if u, err := CheckPreview(root, file); err == nil || u != "" {
				t.Fatalf("accepted %q", bad)
			}
		})
	}
	write(file, header+`<img src="../shared/logo%201.png"><style>p{background:url('../shared/logo%201.png')}</style><svg><use href="#symbol"/></svg><a href="https://example.com">Source</a>`)
	if u, err := CheckPreview(root, file); err != nil || !strings.HasPrefix(u, "file://") {
		t.Fatal(u, err)
	}
	for _, body := range []string{
		strings.Replace(header, "<code>"+src+"</code>", src+".", 1),
		strings.Replace(header, "<code>"+src+"</code>", "("+src+").", 1),
		strings.Replace(header, "plan.md", "<em>plan.md</em>", 1),
		strings.Replace(header, "plan.md", "<wbr>plan.md", 1),
		strings.Replace(header, src, "<a href=\""+src+"\">"+src+"</a>", 1),
		strings.Replace(header, "plan.md", "<template><br></template>plan.md", 1),
		strings.Replace(header, src, src+"<span hidden>"+src+"</span>", 1),
		strings.Replace(header, src, src+"<details><summary>More</summary>"+src+"</details>", 1),
		header + "<main>Example: " + src + "</main>",
		strings.Replace(header, "<code>"+src+"</code>", "<div>"+src+"</div>Next", 1),
		strings.Replace(header, ". Source: <code>"+src+"</code>", table, 1),
		strings.Replace(header, ". Source: <code>"+src+"</code>", list, 1),
		strings.Replace(header, ". Source: <code>"+src+"</code>", "<figure>"+src+"</figure>", 1),
		strings.Replace(header, ". Source: <code>"+src+"</code>", "<blockquote>"+src+"</blockquote>", 1),
		strings.Replace(header, ". Source: ", "—", 1),
		strings.Replace(header, "Non-Authoritative Preview", "(Prévia não autoritativa)", 1),
		strings.Replace(header, "<code>"+src+"</code>", "<code>"+src+"</code><br>Next", 1),
		strings.Replace(header, "Non-Authoritative Preview", "Prévia não autoritativa", 1),
		strings.Replace(header, "<code>", `<code style="opacity:0.8">`, 1),
		"<details open>" + header + "</details>",
		strings.Replace(header, src, "<details>\n<!-- note --><summary><b>"+src+"</b></summary>More</details>", 1),
		strings.Replace(header, src, "<details open><summary>Source</summary><summary>"+src+"</summary></details>", 1),
		"<dialog open>" + header + "</dialog>",
		"<style>.other { display:none }</style>" + header,
		header + `<style>/* background:url('missing.png') */ body{ background-image:image-set("../shared/logo%201.png" type("image/png") 1x, url(../shared/logo%201.png) 2x) }</style>`,
		header + `<img srcset="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw== 1x, ../shared/logo%201.png?q=red,blue 2x">`,
		header + `<style>@font-face{font-family:F;src:url("DATA:FONT/woff2;base64,d09GMg==")}</style>`,
		header + `<script type="application/json">{"sample":"fetch(1)"}</script>`,
	} {
		write(file, body)
		if _, err := CheckPreview(root, file); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
	if err := root.Remove(src); err != nil {
		t.Fatal(err)
	}
	if err := root.Symlink("notes.md", src); err != nil {
		t.Fatal(err)
	}
	write("specs/2026-12/14-review-a-sample/notes.md", "symlink target")
	if u, err := CheckPreview(root, file); err == nil {
		t.Fatal("accepted symlink source", u)
	}
}
