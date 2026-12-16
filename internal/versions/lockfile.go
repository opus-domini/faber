package versions

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// registry is where every package of a lockfile must come from.
const registry = "https://registry.npmjs.org/"

// lockfile is what an npm lockfile of version 3 says about its packages. The
// key of a package is its path under node_modules, and "" is the project.
type lockfile struct {
	Packages map[string]lockPackage `json:"packages"`
}

type lockPackage struct {
	Version      string            `json:"version"`
	Resolved     string            `json:"resolved"`
	Integrity    string            `json:"integrity"`
	Dev          bool              `json:"dev"`
	DevOptional  bool              `json:"devOptional"`
	Link         bool              `json:"link"`
	InBundle     bool              `json:"inBundle"`
	Dependencies map[string]string `json:"dependencies"`
}

// readLock reads a lockfile and its lines.
func readLock(fsys fs.FS, path string) (lockfile, []string, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return lockfile{}, nil, fmt.Errorf("%s: the packages are written here and the file cannot be read: %w", path, err)
	}
	var lock lockfile
	if err := json.Unmarshal(data, &lock); err != nil {
		return lockfile{}, nil, fmt.Errorf("%s: %w", path, err)
	}
	if _, ok := lock.Packages[""]; !ok {
		return lockfile{}, nil, fmt.Errorf("%s: no packages, as a lockfile of version 3 writes them", path)
	}
	return lock, strings.Split(string(data), "\n"), nil
}

// keys are the paths of the packages of a lockfile, in a stable order and
// without the project itself.
func (l lockfile) keys() []string {
	keys := make([]string, 0, len(l.Packages))
	for k := range l.Packages {
		if k != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// nameOf is the name of the package installed at a path under node_modules.
func nameOf(key string) string {
	return key[strings.LastIndex(key, "node_modules/")+len("node_modules/"):]
}

// lineOf is the line of a lockfile where a package starts, or 0.
func lineOf(lines []string, key string) int {
	opening := `"` + key + `": {`
	for i, line := range lines {
		if strings.TrimSpace(line) == opening {
			return i + 1
		}
	}
	return 0
}

// readLockfile gives one entry for each package the bundle carries: every
// package of the lockfile that is not for development, except those the
// project names itself, which have rows of their own.
func readLockfile(fsys fs.FS, e Entry) ([]Listed, error) {
	lock, lines, err := readLock(fsys, e.Lockfile)
	if err != nil {
		return nil, err
	}
	direct := lock.Packages[""].Dependencies
	var out []Listed
	for _, key := range lock.keys() {
		p := lock.Packages[key]
		name := nameOf(key)
		if p.Dev || p.DevOptional || p.Link {
			continue
		}
		if _, named := direct[name]; named && key == "node_modules/"+name {
			continue
		}
		out = append(out, Listed{
			Entry:   Entry{Name: name, Kind: NPM, Package: name, Browser: true, Carried: true},
			Written: []Written{{File: e.Lockfile, Line: lineOf(lines, key), Version: p.Version}},
		})
	}
	return out, nil
}

// Lockfile names every package of the lockfile of the scope that does not
// come from the registry of npm with a sha512 digest, and every entry that
// follows another package and is not the version that package declares in
// the lockfile.
func Lockfile(fsys fs.FS, listed []Listed, scope Scope) ([]Problem, error) {
	if scope.Lockfile == "" {
		return nil, nil
	}
	lock, lines, err := readLock(fsys, scope.Lockfile)
	if err != nil {
		return nil, err
	}
	var problems []Problem
	for _, key := range lock.keys() {
		p := lock.Packages[key]
		say := func(why string) {
			problems = append(problems, Problem{File: scope.Lockfile, Line: lineOf(lines, key), Text: nameOf(key) + "@" + p.Version, Why: why})
		}
		switch {
		case p.InBundle:
			// It comes inside the archive of the package that bundles it,
			// whose digest is checked.
		case p.Link:
			say("a package linked from a path, which the registry of npm does not serve")
		case !strings.HasPrefix(p.Resolved, registry):
			say(fmt.Sprintf("fetched from %q, and every package comes from %s", p.Resolved, registry))
		case !strings.HasPrefix(p.Integrity, "sha512-"):
			say("no sha512 digest, so what npm installs is not pinned")
		}
	}
	for _, l := range listed {
		f := l.Entry.Follows
		if f == nil || len(l.Written) == 0 {
			continue
		}
		w := l.Written[0]
		chooser, ok := lock.Packages["node_modules/"+f.Package]
		declared := declaredVersion(chooser.Dependencies[f.Dependency])
		switch {
		case !ok:
			problems = append(problems, Problem{File: w.File, Line: w.Line, Text: w.Version, Why: fmt.Sprintf("%s follows %s, which %s does not install", l.Entry.Name, f.Package, scope.Lockfile)})
		case bare(w.Version) != declared:
			problems = append(problems, Problem{File: w.File, Line: w.Line, Text: w.Version, Why: fmt.Sprintf("%s follows %s, and %s %s declares %s %s in %s",
				l.Entry.Name, f.Package, f.Package, chooser.Version, f.Dependency, cmpOr(declared, "nothing"), scope.Lockfile)})
		}
	}
	return problems, nil
}

// declaredVersion is the version a dependency is declared at: npm:name@1.2.3
// and =1.2.3 give 1.2.3.
func declaredVersion(spec string) string {
	if strings.HasPrefix(spec, "npm:") {
		spec = spec[strings.LastIndex(spec, "@")+1:]
	}
	return strings.TrimPrefix(spec, "=")
}

func cmpOr(s, otherwise string) string {
	if s == "" {
		return otherwise
	}
	return s
}
