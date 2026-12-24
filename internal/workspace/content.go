package workspace

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// recordsDir holds the records. Writing them is no change of the project.
const recordsDir = "specs"

// Content identifies what the project holds now outside specs/: tracked files as
// they are on disk and new ones that Git does not ignore. A commit of the same
// files gives the same digest, whoever makes it and whenever. A submodule counts as
// the commit that it is at. It returns nothing without a commit. The index and the objects of the repository stay as they are.
func Content(root *os.Root) (string, error) {
	dir := root.Name()
	revision, err := Revision(root)
	if err != nil || revision == "" {
		return "", err
	}
	if !strings.HasSuffix(revision, uncommitted) {
		return treeDigest(nil, dir, "HEAD")
	}
	scratch, err := os.MkdirTemp("", "faber-content-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	env, err := scratchIndex(dir, scratch)
	if err != nil {
		return "", err
	}
	if _, err := gitWith(env, dir, "", "add", "--all", "--sparse", "--", ".", ":(exclude)"+recordsDir); err != nil {
		return "", err
	}
	tree, err := gitWith(env, dir, "", "write-tree")
	if err != nil {
		return "", err
	}
	return treeDigest(env, dir, strings.TrimSpace(string(tree)))
}

// scratchIndex copies the index, so that Git reads only what changed, and sends
// every new object to a directory that goes away.
func scratchIndex(dir, scratch string) ([]string, error) {
	paths, err := git(dir, "", "rev-parse", "--path-format=absolute", "--git-path", "index", "--git-path", "objects")
	if err != nil {
		return nil, err
	}
	index, objects, ok := strings.Cut(strings.TrimRight(string(paths), "\r\n"), "\n")
	if !ok {
		return nil, fmt.Errorf("cannot locate the Git index: %q", paths)
	}
	target := filepath.Join(scratch, "index")
	if err := copyFile(index, target); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	added := filepath.Join(scratch, "objects")
	if err := os.Mkdir(added, 0o700); err != nil {
		return nil, err
	}
	return []string{"GIT_INDEX_FILE=" + target, "GIT_OBJECT_DIRECTORY=" + added, "GIT_ALTERNATE_OBJECT_DIRECTORIES=" + quoted(objects)}, nil
}

// quoted keeps a path whole where Git takes a list of them.
func quoted(path string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(path) + `"`
}

// copyFile keeps the time of the file. Git compares it with the time of each entry
// to know which files may have changed right after it wrote the index, and a newer
// copy would hide such a change.
func copyFile(from, to string) (err error) {
	in, err := os.Open(from) //nolint:gosec // Git names its own index.
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // A new file in a private directory.
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close(), os.Chtimes(to, info.ModTime(), info.ModTime()))
}

// treeDigest reads the top of a tree. Each entry names the object of a file or of
// a whole directory, so the digest covers everything below it.
func treeDigest(env []string, dir, tree string) (string, error) {
	prefix, err := git(dir, "", "rev-parse", "--show-prefix")
	if err != nil {
		return "", err
	}
	list, err := gitWith(env, dir, "", "ls-tree", "-z", "--full-tree", tree+":"+strings.TrimSpace(string(prefix)))
	if err != nil {
		return "", err
	}
	var entries []string
	for entry := range strings.SplitSeq(strings.TrimRight(string(list), "\x00"), "\x00") {
		mode, name, _ := strings.Cut(entry, "\t")
		fields := strings.Fields(mode)
		if len(fields) == 3 {
			entries = appendEntry(entries, fields[0], fields[2], name)
		}
	}
	return digestEntries(entries), nil
}

func appendEntry(entries []string, mode, object, name string) []string {
	if name == recordsDir {
		return entries
	}
	return append(entries, strings.TrimLeft(mode, "0")+" "+object+" "+name)
}

func digestEntries(entries []string) string {
	slices.Sort(entries)
	sum := sha256.Sum256([]byte(strings.Join(entries, "\x00")))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// FindContent names the oldest commit that leads to HEAD and holds one of these
// contents outside specs/. A content that no commit holds has no entry.
func FindContent(root *os.Root, contents []string) (map[string]string, error) {
	dir := root.Name()
	found := map[string]string{}
	if len(contents) == 0 {
		return found, nil
	}
	if inside, err := inCheckout(dir); err != nil || !inside {
		return found, err
	}
	if head, err := git(dir, "", "rev-parse", "--verify", "--quiet", "HEAD"); err != nil || len(head) == 0 {
		return found, err
	}
	prefix, err := git(dir, "", "rev-parse", "--show-prefix")
	if err != nil {
		return nil, err
	}
	list, err := git(dir, "", "rev-list", fmt.Sprintf("--max-count=%d", contentHistory), "HEAD")
	if err != nil {
		return nil, err
	}
	for commits := range slices.Chunk(strings.Fields(string(list)), contentBatch) {
		digests, err := commitContents(dir, strings.TrimSpace(string(prefix)), commits)
		if err != nil {
			return nil, err
		}
		for i, digest := range digests {
			if slices.Contains(contents, digest) {
				// The list goes back in time, so the last one that matches is the oldest.
				found[digest] = commits[i]
			}
		}
	}
	for digest, commit := range found {
		short, err := git(dir, "", "rev-parse", "--verify", "--quiet", "--short", commit)
		if err != nil {
			return nil, err
		}
		found[digest] = strings.TrimSpace(string(short))
	}
	return found, nil
}

// commitContents reads the content that each commit holds under prefix. A commit
// without that directory has none.
func commitContents(dir, prefix string, commits []string) ([]string, error) {
	var names strings.Builder
	for _, commit := range commits {
		_, _ = fmt.Fprintln(&names, commit+":"+prefix)
	}
	data, err := git(dir, names.String(), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	digests := make([]string, len(commits))
	for i, commit := range commits {
		var tree []byte
		if tree, data, err = nextObject(data); err != nil {
			return nil, err
		}
		if tree != nil {
			digests[i] = digestEntries(treeEntries(tree, len(commit)/2))
		}
	}
	return digests, nil
}

const (
	// contentBatch bounds how many trees Faber holds at a time, and
	// contentHistory how far back it looks.
	contentBatch   = 512
	contentHistory = 10_000
)

// treeEntries splits a tree object: a mode, a name up to a NUL byte and the raw
// name of an object, over and over.
func treeEntries(tree []byte, size int) []string {
	var entries []string
	for len(tree) > 0 {
		head, rest, ok := bytes.Cut(tree, []byte{0})
		mode, name, named := strings.Cut(string(head), " ")
		if !ok || !named || len(rest) < size {
			return nil
		}
		entries = appendEntry(entries, mode, hex.EncodeToString(rest[:size]), name)
		tree = rest[size:]
	}
	return entries
}
