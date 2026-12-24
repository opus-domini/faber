package workspace

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// historyBatch bounds how many versions of a file Faber holds at a time.
const historyBatch = 32

// UserName returns what git config user.name prints in the shell of the caller,
// or nothing. It is the one question where exported configuration counts.
func UserName(root *os.Root) string {
	exported := slices.DeleteFunc(os.Environ(), func(v string) bool { return !strings.HasPrefix(v, "GIT_CONFIG") })
	name, err := gitWith(exported, root.Name(), "", "config", "--get", "user.name")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(name))
}

// uncommitted ends the name of a revision with changes on top of it.
const uncommitted = ", uncommitted"

// Revision names what the project holds now: the commit at HEAD and, after a
// comma, that files outside specs/ differ from it. Writing the records of a spec
// is no change of the project. It returns nothing without a commit.
func Revision(root *os.Root) (string, error) {
	dir := root.Name()
	if found, err := inCheckout(dir); err != nil || !found {
		return "", err
	}
	head, err := git(dir, "", "rev-parse", "--verify", "--quiet", "--short", "HEAD")
	if err != nil || len(head) == 0 {
		return "", err
	}
	changed, err := git(dir, "", "status", "--porcelain", "--untracked-files=normal", "--ignore-submodules=dirty", "--", ".", ":(exclude)"+recordsDir)
	if err != nil {
		return "", err
	}
	revision := strings.TrimSpace(string(head))
	if len(changed) > 0 {
		revision += uncommitted
	}
	return revision, nil
}

// FindVersion returns the newest version of a file, among the commits that lead
// to HEAD, that match accepts. It returns nil when there is none, and an error
// when it cannot tell.
func FindVersion(root *os.Root, path string, match func([]byte) bool) ([]byte, error) {
	dir := root.Name()
	if found, err := inCheckout(dir); err != nil || !found {
		return nil, err
	}
	if head, err := git(dir, "", "rev-parse", "--verify", "--quiet", "HEAD"); err != nil || len(head) == 0 {
		return nil, err
	}
	// Without the full history Git skips a merged side whose result equals
	// the other one, and the approved text can be there.
	list, err := git(dir, "", "rev-list", "--full-history", "HEAD", "--", path)
	if err != nil {
		return nil, err
	}
	var missing []string
	for commits := range slices.Chunk(strings.Fields(string(list)), historyBatch) {
		found, gone, err := findIn(dir, path, commits, match)
		if found != nil || err != nil {
			return found, err
		}
		missing = append(missing, gone...)
	}
	if err := absent(dir, path, missing); err != nil {
		return nil, err
	}
	return nil, cutShort(dir, path)
}

// findIn looks at the file in each of these commits, and names those for which
// Git gave no text.
func findIn(dir, path string, commits []string, match func([]byte) bool) (found []byte, missing []string, err error) {
	var names strings.Builder
	for _, commit := range commits {
		_, _ = fmt.Fprintf(&names, "%s:./%s\n", commit, path)
	}
	// In a partial clone an older Git stops at the first version that it does not
	// have. The newer ones that came before it still count.
	data, stopped := git(dir, names.String(), "cat-file", "--batch")
	for _, commit := range commits {
		if len(data) == 0 {
			break
		}
		var text []byte
		if text, data, err = nextObject(data); err != nil {
			return nil, nil, cmp.Or(stopped, err)
		}
		if text == nil {
			missing = append(missing, commit)
		} else if match(text) {
			return text, nil, nil
		}
	}
	return nil, missing, stopped
}

// absent returns an error when one of these commits has the file and the clone
// lacks its text. Git gives the same answer for a commit that deleted the file.
func absent(dir, path string, commits []string) error {
	for _, commit := range commits {
		id, err := git(dir, "", "rev-parse", "--verify", "--quiet", commit+":./"+path)
		if err != nil {
			return err
		}
		if len(id) != 0 {
			return errors.New("this clone does not have every version of the file. Get them with `git fetch --refetch --no-filter`")
		}
	}
	return nil
}

// cutShort returns an error when a shallow clone can lack versions of a file. The
// first commits that it has stand for all the earlier ones, so what they hold
// can be older than they are.
func cutShort(dir, path string) error {
	shallow, err := git(dir, "", "rev-parse", "--is-shallow-repository")
	if err != nil || strings.TrimSpace(string(shallow)) != "true" {
		return err
	}
	first, err := git(dir, "", "rev-list", "--full-history", "--max-parents=0", "HEAD", "--", path)
	if err != nil || len(first) == 0 {
		return err
	}
	return errors.New("this clone does not have the older commits. Get them with `git fetch --unshallow`")
}

// nextObject splits one reply of cat-file --batch from the rest. A commit that
// deleted the file, or an object this clone does not have, gives no text.
func nextObject(data []byte) (text, rest []byte, err error) {
	head, rest, _ := bytes.Cut(data, []byte("\n"))
	fields := strings.Fields(string(head))
	if len(fields) == 2 && fields[1] == "missing" {
		return nil, rest, nil
	}
	if len(fields) == 3 {
		if size, err := strconv.Atoi(fields[2]); err == nil && size >= 0 && size < len(rest) {
			return rest[:size:size], rest[size+1:], nil
		}
	}
	return nil, nil, fmt.Errorf("cannot read the history from git cat-file: %q", head)
}
