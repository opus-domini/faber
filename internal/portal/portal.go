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
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
)

var unsafeTitle = regexp.MustCompile(`[^\p{L}\p{N} ._-]+`)

// Init preserves team Markdown and checks the resulting navigation before it
// writes. A dry run and a real run report the same files and the same pages
// that still need a sidebar link.
func Init(root *os.Root, lang string, preview bool) (files, unlinked []string, err error) {
	pending, err := planSite(root, lang)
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

func planSite(root *os.Root, lang string) ([]templates.File, error) {
	files, err := siteFiles(unsafeTitle.ReplaceAllString(filepath.Base(root.Name()), "-"), lang)
	if err != nil {
		return nil, err
	}
	const sidebar = "docs/_sidebar.md"
	current, err := safefs.ReadRegularNoSymlink(root, sidebar)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	// Recreate a missing catalog only when the sidebar is absent or is the shipped one.
	custom := false
	for _, f := range files {
		if f.Path == sidebar {
			custom = err == nil && !bytes.Equal(current, f.Content)
			break
		}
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
			if file.Path == sidebar {
				navigation = &file
			} else {
				pending = append(pending, file)
			}
		case err != nil:
			return nil, err
		case filepath.Ext(file.Path) == ".md", bytes.Equal(old, file.Content):
			continue
		default:
			return nil, fmt.Errorf("refusing to replace existing site file %s", file.Path)
		}
	}
	if navigation != nil {
		pending = append(pending, *navigation)
	}
	return pending, nil
}

// siteFiles lists the team's starter files, then the portal files.
func siteFiles(name, lang string) ([]templates.File, error) {
	files, err := templates.StarterFiles(name, lang)
	if err != nil {
		return nil, err
	}
	shipped, err := templates.PortalFiles()
	if err != nil {
		return nil, err
	}
	return append(files, shipped...), nil
}

// Serve exposes only docs/ on loopback until cancellation.
func Serve(ctx context.Context, root *os.Root, port int, out io.Writer) error {
	if _, err := safefs.StatRegularNoSymlink(root, "docs/index.html"); errors.Is(err, fs.ErrNotExist) {
		return noPortal("docs/index.html")
	} else if err != nil {
		return fmt.Errorf("expected docs/index.html: %w", err)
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
	server := &http.Server{Handler: http.FileServerFS(site.FS()), ReadHeaderTimeout: 5 * time.Second}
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
