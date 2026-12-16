package portal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
)

var unsafeTitle = regexp.MustCompile(`[^\p{L}\p{N} ._-]+`)

// ErrOwnPage reports a docs/index.html that Faber did not write, in a project whose
// manifest records no portal. The site belongs to someone, and Init leaves it alone.
var ErrOwnPage = errors.New("docs/index.html is not the file faber docs init creates, and .faber.json records no portal")

const (
	sitePage    = "docs/index.html"
	siteSidebar = "docs/_sidebar.md"
)

// Init writes the starter files of the site: docs/index.html and the pages a team goes
// on to edit. A file that exists is the team's and is never replaced. Init checks the
// resulting navigation before it writes, and a dry run and a real run report the same
// files and the same pages that still need a sidebar link.
//
// recorded says whether the manifest records the portal. Until it does, a page that
// differs from the one Faber writes belongs to another site and stops the run.
func Init(root *os.Root, lang string, recorded, preview bool) (files, unlinked []string, err error) {
	pending, err := planSite(root, lang, recorded)
	if err != nil {
		return nil, nil, err
	}
	next := site{planned: map[string][]byte{}}
	for _, file := range pending {
		next.planned[strings.TrimPrefix(file.Path, "docs/")] = file.Content
	}
	docs, err := root.OpenRoot("docs")
	switch {
	case err == nil:
		defer func() { _ = docs.Close() }()
		next.docs = docs
	case !errors.Is(err, fs.ErrNotExist):
		return nil, nil, fmt.Errorf("open docs/: %w", err)
	}
	broken, orphans, err := next.navigation()
	if err != nil {
		return nil, nil, err
	}
	if len(broken) > 0 {
		return nil, nil, fmt.Errorf("fix the documentation links before adding the portal: %s", strings.Join(broken, ", "))
	}
	unlinked = make([]string, 0, len(orphans))
	for _, page := range orphans {
		unlinked = append(unlinked, "docs/"+page)
	}
	// The portal files and the manifest are written between this plan and these files, so
	// a directory that refuses one of them has to stop the run here.
	for _, file := range pending {
		if err := safefs.CheckWritable(root, file.Path); err != nil {
			return nil, nil, err
		}
	}
	files = make([]string, 0, len(pending))
	for _, file := range pending {
		if !preview {
			if err := safefs.CreateFile(root, file.Path, file.Content); err != nil {
				return files, unlinked, err
			}
		}
		files = append(files, file.Path)
	}
	return files, unlinked, nil
}

// planSite lists the starter files that are missing, the sidebar last.
func planSite(root *os.Root, lang string, recorded bool) ([]templates.File, error) {
	files, err := templates.StarterFiles(unsafeTitle.ReplaceAllString(filepath.Base(root.Name()), "-"), lang)
	if err != nil {
		return nil, err
	}
	// Recreate a missing catalog only when the sidebar is absent or is the shipped one.
	custom, err := customSidebar(root, files)
	if err != nil {
		return nil, err
	}
	var pending []templates.File
	var navigation *templates.File
	for _, file := range files {
		if custom && strings.HasPrefix(file.Path, "docs/internals/adr/") {
			continue
		}
		old, err := safefs.ReadRegularNoSymlink(root, file.Path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if file.Path == siteSidebar {
				navigation = &file
			} else {
				pending = append(pending, file)
			}
		case err != nil:
			return nil, err
		case file.Path == sitePage && !recorded && !bytes.Equal(old, file.Content):
			return nil, ErrOwnPage
		}
	}
	if navigation != nil {
		pending = append(pending, *navigation)
	}
	return pending, nil
}

// customSidebar reports whether the team already keeps a sidebar of its own.
func customSidebar(root *os.Root, starters []templates.File) (bool, error) {
	current, err := safefs.ReadRegularNoSymlink(root, siteSidebar)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, f := range starters {
		if f.Path == siteSidebar {
			return !bytes.Equal(current, f.Content), nil
		}
	}
	return false, nil
}

// Serve exposes only docs/ on loopback until cancellation.
func Serve(ctx context.Context, root *os.Root, port int, out io.Writer) error {
	if _, err := safefs.StatRegularNoSymlink(root, sitePage); errors.Is(err, fs.ErrNotExist) {
		return noPortal(sitePage)
	} else if err != nil {
		return fmt.Errorf("expected %s: %w", sitePage, err)
	}
	site, err := root.OpenRoot("docs")
	if err != nil {
		return err
	}
	defer func() { _ = site.Close() }()
	var cfg net.ListenConfig
	listener, err := cfg.Listen(ctx, "tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	bound := listener.Addr().(*net.TCPAddr)
	server := &http.Server{Handler: guard(bound.Port, http.FileServerFS(site.FS())), ReadHeaderTimeout: 5 * time.Second}
	stop := context.AfterFunc(ctx, func() { _ = server.Close() })
	defer stop()
	if _, err := fmt.Fprintf(out, "Serving documentation at http://%s/\n", listener.Addr()); err != nil {
		_ = listener.Close()
		return err
	}
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// guard passes on a request that names this server and reads, and refuses the
// rest before the file server sees it. A page of another site reaches a server
// on loopback through a name of its own that resolves to 127.0.0.1, so a Host
// other than the server's is refused.
func guard(port int, next http.Handler) http.Handler {
	p := strconv.Itoa(port)
	hosts := map[string]bool{"127.0.0.1:" + p: true, "localhost:" + p: true}
	if port == 80 {
		hosts["127.0.0.1"], hosts["localhost"] = true, true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case !hosts[strings.ToLower(r.Host)]:
			http.Error(w, "This server answers 127.0.0.1 and localhost on its own port alone.", http.StatusForbidden)
		case r.Method != http.MethodGet && r.Method != http.MethodHead:
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "This server only reads.", http.StatusMethodNotAllowed)
		default:
			next.ServeHTTP(w, r)
		}
	})
}
