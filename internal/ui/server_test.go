package ui

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/fstest"
)

const (
	port     = 3100
	host     = "127.0.0.1:3100"
	expireID = "2026-12/15-expire-stale-reservations"
	// canary stands in a file of the project that no answer may ever carry.
	canary = "CANARY-7f3a9c-outside-specs"
)

// project copies the fixture into a temporary directory and opens it confined,
// with a canary beside specs/ that no answer may carry.
func project(t testing.TB) (*os.Root, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/project")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "outside.txt"), []byte(canary), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root, dir
}

// page is a bundle of one page, an asset of the build and two files of public/.
var page = fstest.MapFS{
	"index.html":            {Data: []byte("<!doctype html><title>Faber</title><div id=root></div>")},
	"assets/app-1a2b.js.gz": {Data: compressed("console.log('app')")},
	"theme.js":              {Data: []byte("document.documentElement.dataset.theme='light'")},
	"favicon.svg":           {Data: []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")},
}

func compressed(text string) []byte {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	_, _ = io.WriteString(writer, text)
	_ = writer.Close()
	return buf.Bytes()
}

func handler(t testing.TB) (http.Handler, string) {
	t.Helper()
	root, dir := project(t)
	return Handler(Options{Root: root, Name: "orders", Bundle: page}, port), dir
}

// get sends one request as a browser on this machine would, unless headers say otherwise.
func get(h http.Handler, method, target string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(context.Background(), method, target, nil)
	r.Host = host
	for i := 0; i+1 < len(headers); i += 2 {
		if headers[i] == "Host" {
			r.Host = headers[i+1]
			continue
		}
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestServerAnswersLoopbackHostsAlone(t *testing.T) {
	h, _ := handler(t)
	for name, c := range map[string]struct {
		host string
		want int
	}{
		"the printed address":    {"127.0.0.1:3100", http.StatusOK},
		"localhost":              {"localhost:3100", http.StatusOK},
		"localhost in capitals":  {"LOCALHOST:3100", http.StatusOK},
		"another name":           {"example.com", http.StatusForbidden},
		"another name, our port": {"attacker.example:3100", http.StatusForbidden},
		"no port":                {"127.0.0.1", http.StatusForbidden},
		"another port":           {"127.0.0.1:3101", http.StatusForbidden},
		"a trailing dot":         {"localhost.:3100", http.StatusForbidden},
		"IPv6 loopback":          {"[::1]:3100", http.StatusForbidden},
		"no host at all":         {"", http.StatusForbidden},
	} {
		for _, target := range []string{"/api/specs", "/"} {
			w := get(h, http.MethodGet, target, "Host", c.host)
			if w.Code != c.want {
				t.Errorf("%s at %s: %d, want %d", name, target, w.Code, c.want)
			}
			if c.want == http.StatusForbidden && (strings.Contains(w.Body.String(), expireID) || strings.Contains(w.Body.String(), "<title>")) {
				t.Errorf("%s at %s: a refusal carried data: %s", name, target, w.Body)
			}
		}
	}
	// A host without a port is port 80, so it is the server's own name only there.
	root, _ := project(t)
	on80 := Handler(Options{Root: root, Name: "orders", Bundle: page}, 80)
	for hostname, want := range map[string]int{"127.0.0.1": 200, "localhost:80": 200, "127.0.0.1:3100": 403} {
		if w := get(on80, http.MethodGet, "/api/specs", "Host", hostname); w.Code != want {
			t.Errorf("port 80, host %q: %d, want %d", hostname, w.Code, want)
		}
	}
}

func TestServerRefusesOtherSites(t *testing.T) {
	h, _ := handler(t)
	navigate := []string{"Sec-Fetch-Mode", "navigate", "Sec-Fetch-Dest", "document"}
	for name, c := range map[string]struct {
		target  string
		headers []string
		want    int
	}{
		"a fetch of the API from another site":       {"/api/specs", []string{"Sec-Fetch-Site", "cross-site", "Sec-Fetch-Mode", "cors", "Sec-Fetch-Dest", "empty"}, 403},
		"a fetch of the API from a sibling site":     {"/api/specs", []string{"Sec-Fetch-Site", "same-site", "Sec-Fetch-Mode", "cors", "Sec-Fetch-Dest", "empty"}, 403},
		"a script of the page from another site":     {"/assets/app-1a2b.js", []string{"Sec-Fetch-Site", "cross-site", "Sec-Fetch-Mode", "no-cors", "Sec-Fetch-Dest", "script"}, 403},
		"a frame from another site":                  {"/", []string{"Sec-Fetch-Site", "cross-site", "Sec-Fetch-Mode", "navigate", "Sec-Fetch-Dest", "iframe"}, 403},
		"a navigation to the API from a chat":        {"/api/specs", append([]string{"Sec-Fetch-Site", "cross-site"}, navigate...), 403},
		"a link followed from a chat":                {"/specs/" + expireID + "/plan", append([]string{"Sec-Fetch-Site", "cross-site"}, navigate...), 200},
		"a link followed from another local site":    {"/", append([]string{"Sec-Fetch-Site", "same-site"}, navigate...), 200},
		"the page reading its own API":               {"/api/specs", []string{"Sec-Fetch-Site", "same-origin", "Sec-Fetch-Mode", "cors", "Sec-Fetch-Dest", "empty"}, 200},
		"an address typed by the reader":             {"/api/specs", []string{"Sec-Fetch-Site", "none"}, 200},
		"a client that sends no metadata, like curl": {"/api/specs", nil, 200},
	} {
		w := get(h, http.MethodGet, c.target, c.headers...)
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", name, w.Code, c.want)
		}
		if c.want == 403 && strings.Contains(w.Body.String(), expireID) {
			t.Errorf("%s: a refusal carried data", name)
		}
	}
}

func TestServerRefusesEveryOtherMethod(t *testing.T) {
	h, dir := handler(t)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions, http.MethodTrace, "PROPFIND"} {
		for _, target := range []string{"/api/specs", "/api/specs/" + expireID, "/", "/assets/app-1a2b.js"} {
			w := get(h, method, target)
			if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET, HEAD" || strings.Contains(w.Body.String(), expireID) {
				t.Errorf("%s %s: %d, Allow %q", method, target, w.Code, w.Header().Get("Allow"))
			}
		}
	}
	// HEAD reads like GET and carries no body.
	w := get(h, http.MethodHead, "/api/specs/"+expireID)
	if w.Code != http.StatusOK || w.Body.Len() != 0 || w.Header().Get("Content-Length") == "" {
		t.Fatalf("HEAD: %d, %d bytes", w.Code, w.Body.Len())
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 3 {
		t.Fatalf("the project changed: %v %v", entries, err)
	}
}

func TestServerGrantsNoOtherOrigin(t *testing.T) {
	h, _ := handler(t)
	for _, target := range []string{"/api/project", "/api/specs", "/api/specs/" + expireID, "/", "/assets/app-1a2b.js", "/api/nothing"} {
		for _, method := range []string{http.MethodGet, http.MethodOptions} {
			w := get(h, method, target, "Origin", "https://attacker.example", "Access-Control-Request-Method", "GET")
			for name := range w.Header() {
				if strings.HasPrefix(strings.ToLower(name), "access-control-") {
					t.Errorf("%s %s sent %s", method, target, name)
				}
			}
		}
	}
}

func TestServerSendsItsPolicy(t *testing.T) {
	h, _ := handler(t)
	want := map[string]string{
		"Content-Security-Policy":      Policy,
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Cross-Origin-Opener-Policy":   "same-origin",
	}
	answers := map[string]*httptest.ResponseRecorder{
		"a page":          get(h, http.MethodGet, "/specs/"+expireID),
		"an asset":        get(h, http.MethodGet, "/assets/app-1a2b.js"),
		"an API answer":   get(h, http.MethodGet, "/api/specs"),
		"a missing spec":  get(h, http.MethodGet, "/api/specs/2026-01/01-no-such-spec"),
		"a refused host":  get(h, http.MethodGet, "/", "Host", "example.com"),
		"a refused write": get(h, http.MethodPost, "/api/specs"),
	}
	for name, w := range answers {
		for header, value := range want {
			if got := w.Header().Get(header); got != value {
				t.Errorf("%s: %s is %q", name, header, got)
			}
		}
	}
	for _, directive := range []string{"script-src 'self'", "style-src 'self'", "connect-src 'self'", "frame-ancestors 'none'", "object-src 'none'"} {
		if !strings.Contains(Policy, directive+";") && !strings.HasSuffix(Policy, directive) {
			t.Errorf("the policy lacks %s", directive)
		}
	}
	if strings.Contains(Policy, "unsafe-") || strings.Contains(Policy, "*") {
		t.Fatalf("the policy loosens itself: %s", Policy)
	}
	if got := answers["an API answer"].Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("API cache: %q", got)
	}
}

func TestBundleServesCompressedScripts(t *testing.T) {
	h, _ := handler(t)
	const target = "/assets/app-1a2b.js"
	w := get(h, http.MethodGet, target, "Accept-Encoding", "deflate, gzip, br")
	if w.Code != http.StatusOK || w.Header().Get("Vary") != "Accept-Encoding" ||
		w.Header().Get("Content-Encoding") != "gzip" || w.Header().Get("Content-Type") != types[".js"] ||
		!bytes.Equal(w.Body.Bytes(), page["assets/app-1a2b.js.gz"].Data) {
		t.Fatalf("compressed script: %d %v %q", w.Code, w.Header(), w.Body.Bytes())
	}
	w = get(h, http.MethodGet, target, "Accept-Encoding", "gzip;q=0", "Range", "bytes=0-6")
	if w.Code != http.StatusPartialContent || w.Header().Get("Vary") != "Accept-Encoding" ||
		w.Header().Get("Content-Encoding") != "" || w.Body.String() != "console" {
		t.Fatalf("script range: %d %v %q", w.Code, w.Header(), w.Body.Bytes())
	}
}

func TestBundleFallsBackToItsPage(t *testing.T) {
	h, _ := handler(t)
	for target, c := range map[string]struct {
		code         int
		kind, cache  string
		bodyContains string
	}{
		"/":                                  {200, "text/html; charset=utf-8", "no-cache", "<title>Faber</title>"},
		"/index.html":                        {200, "text/html; charset=utf-8", "no-cache", "<title>Faber</title>"},
		"/specs/" + expireID + "/plan?m=M01": {200, "text/html; charset=utf-8", "no-cache", "<title>Faber</title>"},
		"/assets/app-1a2b.js":                {200, "text/javascript; charset=utf-8", "public, max-age=31536000, immutable", "console.log"},
		"/theme.js":                          {200, "text/javascript; charset=utf-8", "no-cache", "dataset.theme"},
		"/favicon.svg":                       {200, "image/svg+xml", "no-cache", "<svg"},
		"/favicon.ico":                       {404, "text/plain; charset=utf-8", "no-store", ""},
		"/assets/missing-9z9z.js":            {404, "text/plain; charset=utf-8", "no-store", ""},
		"/assets":                            {200, "text/html; charset=utf-8", "no-cache", "<title>Faber</title>"},
	} {
		w := get(h, http.MethodGet, target)
		if w.Code != c.code || w.Header().Get("Content-Type") != c.kind || w.Header().Get("Cache-Control") != c.cache || !strings.Contains(w.Body.String(), c.bodyContains) {
			t.Errorf("%s: %d %q %q %q", target, w.Code, w.Header().Get("Content-Type"), w.Header().Get("Cache-Control"), w.Body.String())
		}
	}
	// A request the API does not know answers JSON, never the page.
	for _, target := range []string{"/api/", "/api/nothing", "/api/specs/2026-12", "/api/specs/a/b/c"} {
		w := get(h, http.MethodGet, target)
		var failure Failure
		if w.Code != http.StatusNotFound || json.Unmarshal(w.Body.Bytes(), &failure) != nil || failure.Error == "" {
			t.Errorf("%s: %d %s", target, w.Code, w.Body)
		}
	}
}

func TestAPIListsSpecsNewestFirst(t *testing.T) {
	h, _ := handler(t)
	var list SpecList
	decode(t, get(h, http.MethodGet, "/api/specs"), http.StatusOK, &list)
	var ids []string
	for _, s := range list.Specs {
		ids = append(ids, s.ID)
	}
	if want := []string{expireID, "2026-12/14-rotate-signing-keys", "2026-11/03-legacy-notes"}; !slices.Equal(ids, want) {
		t.Fatalf("order %v, want %v", ids, want)
	}
	expire, rotate, legacy := list.Specs[0], list.Specs[1], list.Specs[2]
	if expire.Title != "expire stale reservations" || !expire.Summary.Plan || expire.Summary.Items != (Progress{Marked: 4, Total: 6, Reopenings: 1}) {
		t.Errorf("expire: %+v", expire)
	}
	if expire.Summary.Latest != 1 || expire.Summary.Verdict != "approved" || expire.Summary.Revision != "d4e5f6a" {
		t.Errorf("expire review: %+v", expire.Summary)
	}
	if rotate.Summary.Plan || rotate.Summary.Latest != -1 || rotate.Summary.Verdict != "" {
		t.Errorf("rotate: %+v", rotate.Summary)
	}
	// A spec whose records are not recognized keeps its states and no count.
	states := map[string]string{}
	for _, r := range legacy.Records {
		states[r.Kind] = r.State
	}
	if states["requirements"] != "unrecognized" || states["plan"] != "absent" || legacy.Summary.Plan || legacy.Title != "Notes from before" {
		t.Errorf("legacy: %+v", legacy)
	}
	var p Project
	decode(t, get(h, http.MethodGet, "/api/project"), http.StatusOK, &p)
	if p != (Project{Name: "orders", Language: "en"}) {
		t.Fatalf("project %+v", p)
	}
}

func decode(t testing.TB, w *httptest.ResponseRecorder, code int, v any) {
	t.Helper()
	if w.Code != code || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("%d %q: %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatal(err)
	}
}

func TestAPIRefusesPathsOutsideSpecs(t *testing.T) {
	h, _ := handler(t)
	if w := get(h, http.MethodGet, "/api/specs/"+expireID); w.Code != http.StatusOK {
		t.Fatalf("the spec itself: %d %s", w.Code, w.Body)
	}
	for _, target := range []string{
		"/api/specs/2026-11/../" + expireID,
		"/api/specs/./" + expireID,
		"/api/specs//" + expireID,
		"/api/specs/..%2F..%2Foutside.txt",
		"/api/specs/%2e%2e/outside.txt",
		"/api/specs/..%2Fspecs/2026-11",
		"/api/specs/2026-12/15-expire-stale-reservations%2F..%2F..%2F..%2Foutside.txt",
		"/api/specs/2026-12/..%2F..%2Foutside.txt",
		"/api/specs/2026-12/15-expire-stale-reservations%00",
		"/api/specs/2026-12/%2Fetc%2Fpasswd",
		"/api/specs/2026-12/15-expire-stale-reservations/../../../outside.txt",
		"/outside.txt",
		"/../outside.txt",
		"/assets/../../outside.txt",
	} {
		w := get(h, http.MethodGet, target)
		if strings.Contains(w.Body.String(), canary) {
			t.Fatalf("%s carried a file outside specs/: %d", target, w.Code)
		}
		// An ID with .. in it, plain or encoded, names no spec: no redirect to another address.
		if w.Code != http.StatusNotFound && strings.HasPrefix(target, "/api/") {
			t.Errorf("%s: %d %s", target, w.Code, w.Body)
		}
	}
}

func TestAPISeparatesMissingFromBroken(t *testing.T) {
	missing := func(t *testing.T, h http.Handler) {
		for _, target := range []string{"/api/specs/2026-01/01-no-such-spec", "/api/specs/2026-12/not-a-dated-id", "/api/specs/x/y"} {
			var f Failure
			decode(t, get(h, http.MethodGet, target), http.StatusNotFound, &f)
		}
	}
	h, _ := handler(t)
	missing(t, h)
	for name, breakIt := range map[string]func(dir string) error{
		"a linked spec directory": func(dir string) error {
			return os.Symlink(t.TempDir(), filepath.Join(dir, "specs/2026-12/16-linked-elsewhere"))
		},
		"a linked record": func(dir string) error {
			target := filepath.Join(dir, "specs", expireID, "plan.md")
			if err := os.Rename(target, target+".real"); err != nil {
				return err
			}
			return os.Symlink(target+".real", target)
		},
		"a FIFO as a record": func(dir string) error {
			review := filepath.Join(dir, "specs", expireID, "review.md")
			if err := os.Remove(review); err != nil {
				return err
			}
			return syscall.Mkfifo(review, 0o600)
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, dir := project(t)
			if err := breakIt(dir); err != nil {
				t.Fatal(err)
			}
			h := Handler(Options{Root: root, Name: "orders", Bundle: page}, port)
			for _, target := range []string{"/api/specs", "/api/specs/" + expireID} {
				var f Failure
				decode(t, get(h, http.MethodGet, target), http.StatusInternalServerError, &f)
				if f.Error == "" || strings.Contains(f.Error, "no spec matches") {
					t.Errorf("%s: %q", target, f.Error)
				}
			}
		})
	}
}

func TestAPIServesConcurrentReaders(t *testing.T) {
	h, _ := handler(t)
	targets := []string{"/api/specs", "/api/specs/" + expireID, "/api/project", "/specs/" + expireID}
	want := map[string]string{}
	for _, target := range targets {
		want[target] = get(h, http.MethodGet, target).Body.String()
	}
	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for i := range 32 {
		wg.Go(func() {
			target := targets[i%len(targets)]
			for range 4 {
				if w := get(h, http.MethodGet, target); w.Code != http.StatusOK || w.Body.String() != want[target] {
					errs <- target
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for target := range errs {
		t.Errorf("%s answered differently under concurrent reading", target)
	}
}

// snapshotTree lists every path of a directory with its mode and content.
func snapshotTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	tree := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		content := ""
		if d.Type().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			content = string(data)
		}
		tree[p] = info.Mode().String() + info.ModTime().String() + content
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestServingWritesNothing(t *testing.T) {
	root, dir := project(t)
	targets := []string{"/api/project", "/api/specs", "/api/specs/" + expireID, "/api/specs/2026-12/14-rotate-signing-keys", "/api/specs/2026-11/03-legacy-notes", "/", "/specs/" + expireID + "/review"}
	h := Handler(Options{Root: root, Name: "orders", Bundle: page}, port)
	serveAll := func() {
		for _, target := range targets {
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				if w := get(h, method, target); w.Code != http.StatusOK {
					t.Errorf("%s %s: %d %s", method, target, w.Code, w.Body)
				}
			}
		}
	}
	// Writable, a write would show in the tree even if its error were ignored.
	before := snapshotTree(t, dir)
	serveAll()
	if after := snapshotTree(t, dir); !maps.Equal(before, after) {
		t.Fatal("serving changed the project")
	}
	// Read-only, and without the marker of a prepared workspace: reading needs neither.
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		if d.IsDir() {
			return os.Chmod(p, 0o555)
		}
		return os.Chmod(p, 0o444)
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = filepath.WalkDir(dir, func(p string, _ fs.DirEntry, _ error) error { return os.Chmod(p, 0o755) })
	})
	before = snapshotTree(t, dir)
	serveAll()
	if after := snapshotTree(t, dir); !maps.Equal(before, after) {
		t.Fatal("serving changed the read-only project")
	}
}

// FuzzAPIRequest sends raw requests through the guard and the handlers. Whatever
// the bytes, the status is one the server means to send, and no answer carries a
// file outside specs/.
func FuzzAPIRequest(f *testing.F) {
	for _, seed := range []string{
		"GET /api/specs HTTP/1.1\r\nHost: 127.0.0.1:3100\r\n\r\n",
		"GET /api/specs/2026-12/15-expire-stale-reservations HTTP/1.1\r\nHost: localhost:3100\r\n\r\n",
		"GET /api/specs/..%2F..%2Foutside.txt HTTP/1.1\r\nHost: 127.0.0.1:3100\r\n\r\n",
		"GET /../outside.txt HTTP/1.0\r\n\r\n",
		"HEAD /assets/app-1a2b.js HTTP/1.1\r\nHost: 127.0.0.1:3100\r\nRange: bytes=0-3\r\n\r\n",
		"POST /api/specs HTTP/1.1\r\nHost: 127.0.0.1:3100\r\nContent-Length: 2\r\n\r\n{}",
		"GET / HTTP/1.1\r\nHost: 127.0.0.1:3100\r\nSec-Fetch-Site: cross-site\r\nSec-Fetch-Mode: navigate\r\nSec-Fetch-Dest: document\r\n\r\n",
		"GET //api/specs HTTP/1.1\r\nHost: 127.0.0.1:3100\r\n\r\n",
	} {
		f.Add([]byte(seed))
	}
	h, _ := handler(f)
	// Measured by widening the set one status at a time: 206 and 416 answer a range,
	// 307 a path the mux cleans and 400 the target *. The fixture holds no broken spec.
	allowed := []int{200, 206, 307, 400, 403, 404, 405, 416}
	f.Fuzz(func(t *testing.T, raw []byte) {
		r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(raw)))
		if err != nil {
			return
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if !slices.Contains(allowed, w.Code) {
			t.Fatalf("status %d for %q: %s", w.Code, raw, w.Body)
		}
		body, _ := io.ReadAll(w.Result().Body)
		if bytes.Contains(body, []byte(canary)) {
			t.Fatalf("%q carried a file outside specs/", raw)
		}
	})
}

// TestWhatTheReviewCovers compares what the reviewer read with the project. An
// evaluation that does not say what it read, and a project without an answer from
// Git, leave the question open.
func TestWhatTheReviewCovers(t *testing.T) {
	const read = "sha256:1b4f0e9851971998e732078544c96b36c3d01cedf7caa332359d6f1d83567014"
	root, _ := project(t)
	held := func(content func(*os.Root) (string, error), find func(*os.Root, []string) (map[string]string, error)) (first, second Held) {
		t.Helper()
		h := Handler(Options{Root: root, Bundle: page, Content: content, FindContent: find}, port)
		var answer Spec
		decode(t, get(h, http.MethodGet, "/api/specs/"+expireID), http.StatusOK, &answer)
		return answer.Records.Review.Evaluations[0].Held, answer.Records.Review.Evaluations[1].Held
	}
	is := func(content string) func(*os.Root) (string, error) {
		return func(*os.Root) (string, error) { return content, nil }
	}
	commits := func(found map[string]string) func(*os.Root, []string) (map[string]string, error) {
		return func(_ *os.Root, contents []string) (map[string]string, error) {
			if !slices.Equal(contents, []string{read}) {
				t.Errorf("asked for %v", contents)
			}
			return found, nil
		}
	}
	broken := func(*os.Root) (string, error) { return "", os.ErrPermission }
	lost := func(*os.Root, []string) (map[string]string, error) { return nil, os.ErrPermission }
	for name, c := range map[string]struct {
		content func(*os.Root) (string, error)
		find    func(*os.Root, []string) (map[string]string, error)
		want    Held
	}{
		"the same":                  {is(read), commits(nil), Held{Known: true, Now: true}},
		"the same, and committed":   {is(read), commits(map[string]string{read: "a1b2c3d"}), Held{Known: true, Now: true, Commit: "a1b2c3d"}},
		"changed after that commit": {is("sha256:other"), commits(map[string]string{read: "a1b2c3d"}), Held{Known: true, Commit: "a1b2c3d"}},
		"in no commit":              {is("sha256:other"), commits(nil), Held{Known: true}},
		"no commit in the project":  {is(""), commits(nil), Held{}},
		"no answer about the files": {broken, commits(nil), Held{}},
		"no answer about commits":   {is(read), lost, Held{}},
		"nothing to ask":            {nil, nil, Held{}},
	} {
		if first, second := held(c.content, c.find); first != (Held{}) || second != c.want {
			t.Errorf("%s: %+v and %+v, want nothing and %+v", name, first, second, c.want)
		}
	}
}

func TestInvalidExecutionKeepsThePlan(t *testing.T) {
	h, dir := handler(t)
	path := filepath.Join(dir, "specs", expireID, "execution.md")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read := func(old, new string) (answer Spec) {
		t.Helper()
		after := strings.Replace(string(before), old, new, 1)
		if after == string(before) {
			t.Fatal("unchanged execution.md")
		}
		if err := os.WriteFile(path, []byte(after), 0600); err != nil {
			t.Fatal(err)
		}
		decode(t, get(h, http.MethodGet, "/api/specs/"+expireID), http.StatusOK, &answer)
		return answer
	}
	// The log decides, so an edit in the section that Faber computes hides nothing.
	edited := read("- [x] M01.TASK01", "- [ ] M01.TASK01")
	if run := edited.Records.Execution; !edited.Summary.Plan || run.State != "partial" || len(run.Diagnostics) != 1 || len(run.Events) == 0 ||
		edited.Records.Plan.Items[0].Checked == nil || !*edited.Records.Plan.Items[0].Checked {
		t.Fatalf("an edit in section 1 hid the evidence: %+v", run)
	}
	broken := read("### EV-001", "### EV-009")
	plan := broken.Records.Plan
	if broken.Summary.Plan || plan.State != "recognized" || broken.Records.Execution.State != "invalid" || len(plan.Items) != 6 || len(plan.Final) != 2 ||
		plan.Items[0].Mark != 0 || plan.Final[0].Mark != 0 || plan.Items[0].Checked != nil || plan.Final[0].Checked != nil || plan.Final[0].Phase != "Local" || plan.Items[0].Line == 0 {
		t.Fatalf("lost declarations or invented progress: %+v, %+v", plan.Items, plan.Final)
	}
}
