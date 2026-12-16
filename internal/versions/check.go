package versions

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	// number is a version as a scan sees it: three numeric parts.
	number = regexp.MustCompile(`v?\d+\.\d+\.\d+`)
	// address is anything a browser or a tool could fetch.
	address = regexp.MustCompile("https?://[^\\s\"'`<>)\\\\]+")
	// majorSuffix is the last part of the path of a module of major version 2 or later.
	majorSuffix = regexp.MustCompile(`^v\d+$`)
	// decisionRecord is the file name of a numbered decision record.
	decisionRecord = regexp.MustCompile(`^\d{4}-[^/]+\.md$`)
	// runsOn is the runner a job asks for.
	runsOn = regexp.MustCompile(`^\s*runs-on:\s*(.*?)\s*$`)
	// tagged is a package or a module asked for by a tag, a range or a
	// version of one or two parts, as in tool@latest, lib@^2.1.0 or lint@v2.16.
	tagged = regexp.MustCompile("([\\w./:-]+@(?:latest|next|[\\^~<>=][^\\s\"'`]*|v?\\d+(?:\\.\\d+)?))(?:[^\\w.]|$)")
	// runner is a command that fetches a package and runs it, and the
	// package it names after its options.
	runner = regexp.MustCompile(`(?:^|[\s;&|(])(?:npx|bunx|uvx|pnpm\s+dlx|yarn\s+dlx|pipx\s+run)((?:\s+-[\w-]+(?:=\S+)?)*)\s+([^\s-]\S*)`)
	// exact is a package named with three numeric parts.
	exact = regexp.MustCompile(`(?:@|==)v?\d+\.\d+\.\d+`)
)

// Check runs every offline check and returns what they found.
func Check(fsys fs.FS, listed []Listed, scope Scope) ([]Problem, error) {
	problems := append(Disagreements(listed), Holds(listed)...)
	for _, check := range []func(fs.FS, []Listed, Scope) ([]Problem, error){Unlisted, Inexact, Runners, Lockfile} {
		found, err := check(fsys, listed, scope)
		if err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

// Disagreements names every copy of a version that differs from the one a
// person edits, and says where that one is.
func Disagreements(listed []Listed) []Problem {
	var problems []Problem
	for _, l := range listed {
		if len(l.Written) < 2 {
			continue
		}
		first := l.Written[0]
		for _, w := range l.Written[1:] {
			if bare(w.Version) == bare(first.Version) && w.Commit == first.Commit {
				continue
			}
			problems = append(problems, Problem{
				File: w.File, Line: w.Line, Text: w.describe(),
				Why: fmt.Sprintf("%s is %s in %s:%d", l.Entry.Name, first.describe(), first.File, first.Line),
			})
		}
	}
	return problems
}

// Holds names every hold that no longer keeps the version the repository
// writes, has no reason or has no day to be looked at again.
func Holds(listed []Listed) []Problem {
	var problems []Problem
	for _, l := range listed {
		h := l.Hold
		if h == nil {
			continue
		}
		w := l.Written[0]
		say := func(why string) {
			problems = append(problems, Problem{File: w.File, Line: w.Line, Text: "the hold of " + l.Entry.Name, Why: why})
		}
		if bare(h.Version) != bare(w.Version) {
			say(fmt.Sprintf("it keeps %s and the file has %s, so it has ended: remove it from the inventory", h.Version, w.Version))
		}
		if strings.TrimSpace(h.Reason) == "" {
			say("it gives no reason")
		}
		if _, err := time.Parse(time.DateOnly, h.Until); err != nil {
			say(fmt.Sprintf("its review date %q is not a day written as YYYY-MM-DD", h.Until))
		}
	}
	return problems
}

// Unlisted names every version in the files of the scope that the inventory
// does not list, every reference there that names no exact version, every
// path of the scope that is gone and every exception that no longer matches
// anything.
func Unlisted(fsys fs.FS, listed []Listed, scope Scope) ([]Problem, error) {
	written := map[string][]string{}
	for _, l := range listed {
		for _, w := range l.Written {
			key := place(w.File, w.Line)
			written[key] = append(written[key], w.Version)
		}
	}
	used := make([]bool, len(scope.Exceptions))
	var problems []Problem
	for _, path := range scope.Files {
		files, err := filesUnder(fsys, path)
		if err != nil {
			return nil, err
		}
		if len(files) == 0 {
			problems = append(problems, Problem{File: path, Why: "the check for unlisted versions reads this path, and it is gone or empty"})
		}
		for _, file := range files {
			lines, err := readLines(fsys, file)
			if err != nil {
				return nil, err
			}
			for i, line := range lines {
				problems = append(problems, lineProblems(file, i+1, line, written[place(file, i+1)], scope, used)...)
			}
		}
	}
	for i, e := range scope.Exceptions {
		if !used[i] {
			problems = append(problems, Problem{File: e.File, Text: e.Version, Why: "an exception that no longer matches anything"})
		}
	}
	return problems, nil
}

// lineProblems names the versions of one line that are neither read there
// nor excepted, and the references of the line with no exact version. used
// marks the exceptions that matched.
func lineProblems(file string, n int, line string, read []string, scope Scope, used []bool) []Problem {
	var problems []Problem
	for _, found := range numbers(line) {
		if isWritten(read, found.version) {
			continue
		}
		if e := exceptionFor(scope.Exceptions, file, found.version); e >= 0 {
			used[e] = true
			continue
		}
		problems = append(problems, Problem{File: file, Line: n, Text: found.word, Why: "a version that the inventory does not list"})
	}
	for _, ref := range loose(line) {
		// Inexact names every address of a shipped file that has no exact version.
		if isUnder([]string{scope.Shipped}, file) && strings.Contains(ref, "://") {
			continue
		}
		problems = append(problems, Problem{File: file, Line: n, Text: ref, Why: "a reference with no exact version, so what it fetches can change without an edit"})
	}
	return problems
}

// Inexact names every address in the shipped files that carries no exact
// version, unless it is the address of something that floats or a name that
// nothing fetches. An address with a version is the business of Unlisted.
func Inexact(fsys fs.FS, listed []Listed, scope Scope) ([]Problem, error) {
	var floating []string
	for _, l := range listed {
		floating = append(floating, l.Entry.Addresses...)
	}
	files, err := filesUnder(fsys, scope.Shipped)
	if err != nil {
		return nil, err
	}
	var problems []Problem
	for _, file := range files {
		lines, err := readLines(fsys, file)
		if err != nil {
			return nil, err
		}
		for i, line := range lines {
			for _, found := range address.FindAllString(line, -1) {
				if len(numbers(found)) > 0 || isUnder(floating, found) || isName(scope.Names, found) {
					continue
				}
				problems = append(problems, Problem{File: file, Line: i + 1, Text: found, Why: "an address with no exact version, which the inventory does not list as floating"})
			}
		}
	}
	return problems, nil
}

// Cited names every line of a page of the documentation under docs that
// writes the exact version of an entry next to the name of that entry. The
// documentation states the policy and where a version is written, so it never
// goes stale when a version moves. Another project can share a version
// number, so a number counts only on a line that names the entry, apart or
// run into the number as in go1.27.5. A numbered decision record in the
// directory records may name the versions of its day; the catalog beside it
// may not.
func Cited(fsys fs.FS, listed []Listed, docs, records string) ([]Problem, error) {
	type pin struct {
		name  string
		named *regexp.Regexp
	}
	pins := map[string][]pin{}
	for _, l := range listed {
		named := regexp.MustCompile(`(?i)(?:^|[^\w-])(?:` + strings.Join(namesOf(l.Entry), "|") + `)(?:[^\w-]|$|v?\d)`)
		for _, w := range l.Written {
			pins[bare(w.Version)] = append(pins[bare(w.Version)], pin{name: l.Entry.Name, named: named})
		}
	}
	files, err := filesUnder(fsys, docs)
	if err != nil {
		return nil, err
	}
	var problems []Problem
	for _, file := range files {
		if !strings.HasSuffix(file, ".md") || (path.Dir(file) == records && decisionRecord.MatchString(path.Base(file))) {
			continue
		}
		lines, err := readLines(fsys, file)
		if err != nil {
			return nil, err
		}
		for i, line := range lines {
			for _, found := range numbers(line) {
				for _, p := range pins[bare(found.version)] {
					if p.named.MatchString(line) {
						problems = append(problems, Problem{File: file, Line: i + 1, Text: found.word, Why: "the version " + p.name + " is pinned at, which a page of the documentation never names"})
						break
					}
				}
			}
		}
	}
	return problems, nil
}

// namesOf gives the words a page uses for an entry, quoted for a pattern: its
// name and the first word of a longer one, its package, and the last part of
// the path of the package without the suffix of a major version.
func namesOf(e Entry) []string {
	names := []string{e.Name}
	if first, _, ok := strings.Cut(e.Name, " "); ok {
		names = append(names, first)
	}
	if e.Package != "" {
		parts := strings.Split(e.Package, "/")
		last := parts[len(parts)-1]
		if len(parts) > 1 && majorSuffix.MatchString(last) {
			last = parts[len(parts)-2]
		}
		names = append(names, e.Package, last)
	}
	for i, n := range names {
		names[i] = regexp.QuoteMeta(n)
	}
	return names
}

// Runners names every job that asks for another runner than the one label
// the inventory lets float.
func Runners(fsys fs.FS, _ []Listed, scope Scope) ([]Problem, error) {
	files, err := workflowFiles(fsys, scope.Workflows)
	if err != nil {
		return nil, err
	}
	var problems []Problem
	for _, file := range files {
		lines, err := readLines(fsys, file)
		if err != nil {
			return nil, err
		}
		for i, line := range lines {
			m := runsOn.FindStringSubmatch(line)
			if m == nil || m[1] == scope.Runner {
				continue
			}
			problems = append(problems, Problem{File: file, Line: i + 1, Text: m[1], Why: "the inventory lists the runner image as floating on " + scope.Runner})
		}
	}
	return problems, nil
}

// loose returns the references of a line that fetch something without an
// exact version: a tag, a range or a short version after @, and a package that
// a runner such as npx fetches with no version of three parts.
func loose(line string) []string {
	var out []string
	for _, m := range tagged.FindAllStringSubmatch(line, -1) {
		out = append(out, m[1])
	}
	for _, m := range runner.FindAllStringSubmatch(line, -1) {
		if pkg := m[2]; !exact.MatchString(pkg) {
			out = append(out, strings.TrimSpace(m[0]))
		}
	}
	return out
}

type numbered struct {
	version string // the three parts, with their v when they have one
	word    string // the text around them, up to a space or a quote
}

// numbers returns the versions a line names. A number of four parts or more
// is the address of a machine, not a version.
func numbers(line string) []numbered {
	var out []numbered
	for _, m := range number.FindAllStringIndex(line, -1) {
		start, end := m[0], m[1]
		if end+1 < len(line) && line[end] == '.' && isDigit(line[end+1]) {
			continue
		}
		if start >= 2 && line[start-1] == '.' && isDigit(line[start-2]) {
			continue
		}
		from, to := start, end
		for from > 0 && !endsWord(line[from-1]) {
			from--
		}
		for to < len(line) && !endsWord(line[to]) {
			to++
		}
		out = append(out, numbered{version: line[start:end], word: line[from:to]})
	}
	return out
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func endsWord(b byte) bool {
	return strings.IndexByte(" \t\"'`<>(),;", b) >= 0
}

// isWritten reports whether a number of a scan is one of the versions read
// at the same place. A version can go on after the number with a prerelease.
func isWritten(versions []string, found string) bool {
	for _, v := range versions {
		rest, ok := strings.CutPrefix(v, found)
		if ok && (rest == "" || rest[0] == '-') {
			return true
		}
	}
	return false
}

func exceptionFor(exceptions []Exception, file, found string) int {
	for i, e := range exceptions {
		if e.File == file && (e.Version == "" || e.Version == bare(found)) {
			return i
		}
	}
	return -1
}

func isUnder(prefixes []string, found string) bool {
	for _, p := range prefixes {
		if found == p || strings.HasPrefix(found, p+"/") {
			return true
		}
	}
	return false
}

func isName(names []string, found string) bool {
	for _, n := range names {
		if found == n {
			return true
		}
	}
	return false
}

// filesUnder lists a file, or every file below a directory, in a stable
// order. A path that is gone gives no file.
func filesUnder(fsys fs.FS, path string) ([]string, error) {
	info, err := fs.Stat(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if !info.IsDir() {
		return []string{path}, nil
	}
	var files []string
	err = fs.WalkDir(fsys, path, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			files = append(files, name)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	sort.Strings(files)
	return files, nil
}

// readLines reads a text file. A file that is not text has no line to check.
func readLines(fsys fs.FS, file string) ([]string, error) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if !utf8.Valid(data) {
		return nil, nil
	}
	return strings.Split(string(data), "\n"), nil
}

func place(file string, line int) string { return fmt.Sprintf("%s:%d", file, line) }

// bare is a version without the v some tools write before it.
func bare(version string) string { return strings.TrimPrefix(version, "v") }

func (w Written) describe() string {
	if w.Commit == "" {
		return w.Version
	}
	return w.Version + " at " + w.Commit[:12]
}
