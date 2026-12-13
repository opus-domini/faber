package portal

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
)

// CheckPreview uses the embedded static guard. No script from the target
// repository is executed. A passing check still needs a visual offline test.
func CheckPreview(ctx context.Context, root *os.Root, rel string) (string, error) {
	if !fs.ValidPath(rel) || !strings.HasPrefix(rel, ".work/tmp/previews/") || strings.ContainsAny(rel, "\\\r\n") ||
		(!strings.HasSuffix(rel, ".html") && !strings.HasSuffix(rel, ".htm")) {
		return "", errors.New("expected .work/tmp/previews/<name>.html or .htm")
	}
	if _, err := safefs.StatRegularNoSymlink(root, rel); errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("no preview at " + rel)
	} else if err != nil {
		return "", err
	}
	guard, err := templates.PreviewGuard()
	if err != nil {
		return "", err
	}
	// The script is embedded at build time. User input is a positional argument.
	cmd := exec.CommandContext(ctx, "/bin/sh", "-s", "--", rel) // #nosec G204 -- embedded script on stdin, validated path in $1
	cmd.Stdin = strings.NewReader(string(guard))
	cmd.Dir = root.Name()
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		// The guard labels its own lines for a terminal. The caller adds the label here.
		if msg := strings.TrimPrefix(strings.TrimSpace(string(out)), "FAIL: "); msg != "" {
			return "", errors.New(msg)
		}
		return "", err
	}
	u := url.URL{Scheme: "file", Path: filepath.Join(root.Name(), rel)}
	return u.String(), nil
}
