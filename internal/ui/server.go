// Package ui serves the interface of a project on loopback: the bundle the
// binary embeds and a read-only JSON API over the inspection of its specs.
package ui

import (
	"bytes"
	"compress/gzip"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

// dist holds what make build-web writes under dist/app. A clone that has not
// built it holds only dist/.gitkeep, and the binary then has no interface.
//
//go:embed all:dist
var dist embed.FS

// Bundle returns the interface this binary carries, or nil when it has none.
func Bundle() fs.FS {
	app, err := fs.Sub(dist, "dist/app")
	if err != nil {
		return nil
	}
	return Built(app)
}

// Built returns the bundle when it holds a page to serve, and nil otherwise.
func Built(bundle fs.FS) fs.FS {
	if bundle == nil {
		return nil
	}
	if info, err := fs.Stat(bundle, "index.html"); err != nil || !info.Mode().IsRegular() {
		return nil
	}
	return bundle
}

// ErrNoInterface refuses faber ui in a binary built without the bundle.
var ErrNoInterface = errors.New("this faber was built without the interface. Install a release with " +
	"https://raw.githubusercontent.com/opus-domini/faber/main/install.sh, or run `make build` in a clone of Faber")

// Options describe one server. Root is the project, opened confined, and Name
// is the base name of its directory. Path is the address the printed line names.
// Content identifies what the project holds, and FindContent the commits that
// hold what a reviewer read.
type Options struct {
	Root        *os.Root
	Name        string
	GitHead     func(*os.Root) (branch, detached string)
	Content     func(*os.Root) (string, error)
	FindContent func(*os.Root, []string) (map[string]string, error)
	Bundle      fs.FS
	Port        int
	Path        string
	Out         io.Writer
}

// Serve listens on 127.0.0.1 alone, prints the address and answers until the
// context ends. It reads the project on every request and writes nothing.
func Serve(ctx context.Context, o Options) error {
	var cfg net.ListenConfig
	listener, err := cfg.Listen(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(o.Port)))
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("port %d is in use. If faber ui already serves this project, its address is http://127.0.0.1:%d/. "+
			"Otherwise choose another port with --port, or --port 0 for a free one", o.Port, o.Port)
	}
	if err != nil {
		return err
	}
	bound := listener.Addr().(*net.TCPAddr)
	server := &http.Server{Handler: Handler(o, bound.Port), ReadHeaderTimeout: 5 * time.Second}
	stop := context.AfterFunc(ctx, func() { _ = server.Close() })
	defer stop()
	// The address comes from the listener, so the line says where the server really listens.
	if _, err := fmt.Fprintf(o.Out, "Serving the interface at http://%s%s\n", bound, o.Path); err != nil {
		_ = listener.Close()
		return err
	}
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Policy is the content security policy of every answer: the page runs and
// loads only what this server sends, and no style or script written inline.
const Policy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; " +
	"object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// Handler answers the requests of a server bound to port. The guard runs
// before anything reads the project.
func Handler(o Options, port int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/project", func(w http.ResponseWriter, r *http.Request) {
		m, found, err := manifest.ReadFromRoot(o.Root)
		if err == nil && !found {
			err = manifest.ErrMissing
		}
		if err != nil {
			answer(w, r, http.StatusInternalServerError, Failure{Error: err.Error()})
			return
		}
		project := Project{Name: o.Name, Language: lang.Template(m.Project.SpecsLang)}
		if o.GitHead != nil {
			project.Branch, project.Detached = o.GitHead(o.Root)
		}
		answer(w, r, http.StatusOK, project)
	})
	mux.HandleFunc("GET /api/specs", func(w http.ResponseWriter, r *http.Request) {
		list, err := listSpecs(o.Root)
		if err != nil {
			answer(w, r, status(err), Failure{Error: err.Error()})
			return
		}
		answer(w, r, http.StatusOK, list)
	})
	mux.HandleFunc("GET /api/specs/{month}/{day}", func(w http.ResponseWriter, r *http.Request) {
		one, err := readSpec(o, r.PathValue("month")+"/"+r.PathValue("day"))
		if err != nil {
			answer(w, r, status(err), Failure{Error: err.Error()})
			return
		}
		answer(w, r, http.StatusOK, one)
	})
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, r *http.Request) {
		answer(w, r, http.StatusNotFound, Failure{Error: "no answer at " + r.URL.Path})
	})
	mux.Handle("GET /", serveBundle(o.Bundle))
	return guard(port, exact(mux))
}

// exact answers 404 to an address under /api/ that is not clean, such as one
// with a dot segment or a double slash, where the mux would redirect to the
// cleaned address: an ID with .. in it names no spec.
func exact(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") && path.Clean(r.URL.Path) != r.URL.Path {
			answer(w, r, http.StatusNotFound, Failure{Error: "no answer at " + r.URL.Path})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Failure is the answer of the API when it has no other.
type Failure struct {
	Error string `json:"error"`
}

func listSpecs(root *os.Root) (SpecList, error) {
	entries, err := spec.Discover(root)
	if err != nil {
		return SpecList{}, err
	}
	list := SpecList{Specs: []SpecRow{}}
	// Discover walks the dated directories in order: the newest is the last.
	for i := len(entries) - 1; i >= 0; i-- {
		report, err := spec.Inspect(root, entries[i])
		if err != nil {
			return SpecList{}, err
		}
		list.Specs = append(list.Specs, row(report))
	}
	return list, nil
}

func readSpec(o Options, id string) (Spec, error) {
	entry, err := spec.Resolve(o.Root, id, "")
	if err != nil {
		return Spec{}, err
	}
	report, err := spec.Inspect(o.Root, entry)
	if err != nil {
		return Spec{}, err
	}
	out, err := describe(report)
	out.Records.Review.hold(o, report.Records[spec.Review].Evaluations)
	return out, err
}

// status tells a name that matches nothing from a project the server cannot read.
func status(err error) int {
	if errors.Is(err, spec.ErrNoSpec) || errors.Is(err, faber.ErrUsage) {
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

func answer(w http.ResponseWriter, r *http.Request, code int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		code, body = http.StatusInternalServerError, []byte(`{"error":"cannot encode the answer"}`)
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(code)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// guard refuses, before anything reads the project, a request that names another
// host, comes from another site, or asks for anything but reading.
func guard(port int, next http.Handler) http.Handler {
	p := strconv.Itoa(port)
	hosts := map[string]bool{"127.0.0.1:" + p: true, "localhost:" + p: true}
	if port == 80 {
		hosts["127.0.0.1"], hosts["localhost"] = true, true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", Policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		reading := r.Method == http.MethodGet || r.Method == http.MethodHead
		switch {
		case !hosts[strings.ToLower(r.Host)]:
			refuse(w, http.StatusForbidden, "This server answers 127.0.0.1 and localhost on its own port alone.")
		case otherSite(r) && (!reading || !navigation(r)):
			refuse(w, http.StatusForbidden, "This server answers its own pages alone.")
		case !reading:
			h.Set("Allow", "GET, HEAD")
			refuse(w, http.StatusMethodNotAllowed, "This server only reads.")
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// otherSite reports a request a browser sent for another site. A request without
// the header, from a test, curl or the proxy of development, is not one.
func otherSite(r *http.Request) bool {
	site := r.Header.Get("Sec-Fetch-Site")
	return site == "cross-site" || site == "same-site"
}

// navigation is a reader following the printed address from elsewhere, such as a
// chat or a pull request. It opens a page and reads no data.
func navigation(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Mode") == "navigate" && r.Header.Get("Sec-Fetch-Dest") == "document" &&
		!strings.HasPrefix(r.URL.Path, "/api/")
}

func refuse(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = io.WriteString(w, message+"\n")
}

// types is the one source of a content type: the tables of the system could
// change them on another machine.
var types = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".svg": "image/svg+xml", ".json": "application/json; charset=utf-8", ".woff2": "font/woff2", ".png": "image/png",
	".txt": "text/plain; charset=utf-8", ".map": "application/json; charset=utf-8",
}

// serveBundle answers a file of the bundle, a 404 for a missing file with an
// extension, and the page for any other path, which the router of the page reads.
func serveBundle(bundle fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name != "" && name != "index.html" {
			data, err := readAsset(w, r, bundle, name)
			if err == nil {
				cache := "no-cache"
				if strings.HasPrefix(name, "assets/") {
					cache = "public, max-age=31536000, immutable"
				}
				file(w, r, name, data, cache)
				return
			}
			if path.Ext(name) != "" {
				refuse(w, http.StatusNotFound, "No such file.")
				return
			}
		}
		page, err := fs.ReadFile(bundle, "index.html")
		if err != nil {
			refuse(w, http.StatusInternalServerError, "The bundle has no page.")
			return
		}
		file(w, r, "index.html", page, "no-cache")
	})
}

// The build stores hashed scripts compressed. Browsers normally accept gzip
// directly. Keep byte ranges and the public script URL usable without it too.
func readAsset(w http.ResponseWriter, r *http.Request, bundle fs.FS, name string) ([]byte, error) {
	if !strings.HasPrefix(name, "assets/") || path.Ext(name) != ".js" {
		return fs.ReadFile(bundle, name)
	}
	data, err := fs.ReadFile(bundle, name+".gz")
	if err != nil {
		return nil, err
	}
	w.Header().Set("Vary", "Accept-Encoding")
	for encoding := range strings.SplitSeq(r.Header.Get("Accept-Encoding"), ",") {
		if strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			return data, nil
		}
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	script, err := io.ReadAll(reader)
	return script, errors.Join(err, reader.Close())
}

func file(w http.ResponseWriter, r *http.Request, name string, data []byte, cache string) {
	kind, known := types[path.Ext(name)]
	if !known {
		kind = "application/octet-stream"
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", cache)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
