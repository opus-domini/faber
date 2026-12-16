package versions

import (
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"
)

var (
	// versionAt reads the version that starts where a place says.
	versionAt = regexp.MustCompile(`^v?\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]*[0-9A-Za-z])?`)
	// usesLine is a step or a job that runs an action or a workflow.
	usesLine = regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*(\S+)(.*)$`)
	// pinnedAction is an action named by a full commit hash.
	pinnedAction = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)(?:/[^@\s]+)?@([0-9a-f]{40})$`)
	// versionComment is the version that the commit hash of an action stands for.
	versionComment = regexp.MustCompile(`^\s+#\s+(v\d+\.\d+\.\d+)\s*$`)
)

// Read returns each entry of the inventory with the versions the repository
// writes for it. A go.mod gives one entry per module, a directory of
// workflows one per action, and an npm lockfile one per package it carries.
func Read(fsys fs.FS, inventory []Entry) ([]Listed, error) {
	var out []Listed
	for _, e := range inventory {
		shapes := 0
		for _, has := range []bool{len(e.Places) > 0, e.Modules != "", e.Workflows != "", e.Lockfile != "", e.Floats != ""} {
			if has {
				shapes++
			}
		}
		if shapes != 1 {
			return nil, fmt.Errorf("inventory: %s must have places, a go.mod, a directory of workflows, a lockfile or a reason to float, and only one of them", e.Name)
		}
		if e.Kind == GitHubRelease && len(e.Places) > 0 && e.Module == "" {
			return nil, fmt.Errorf("inventory: %s is published on GitHub and names no Go module, which is where the advisories about it are published", e.Name)
		}
		var (
			read []Listed
			err  error
		)
		switch {
		case e.Floats != "":
			read = []Listed{{Entry: e}}
		case e.Modules != "":
			read, err = readModules(fsys, e)
		case e.Workflows != "":
			read, err = readWorkflows(fsys, e)
		case e.Lockfile != "":
			read, err = readLockfile(fsys, e)
		default:
			read, err = readPlaces(fsys, e)
		}
		if err != nil {
			return nil, err
		}
		held, err := withHolds(e, read)
		if err != nil {
			return nil, err
		}
		out = append(out, held...)
	}
	return out, nil
}

// readPlaces reads the version of an entry at each of its places.
func readPlaces(fsys fs.FS, e Entry) ([]Listed, error) {
	l := Listed{Entry: e}
	for _, p := range e.Places {
		data, err := fs.ReadFile(fsys, p.File)
		if err != nil {
			return nil, fmt.Errorf("%s: the version of %s is written here and the file cannot be read: %w", p.File, e.Name, err)
		}
		text := string(data)
		switch strings.Count(text, p.Before) {
		case 0:
			return nil, fmt.Errorf("%s: the version of %s comes after %q, and the file no longer has that text", p.File, e.Name, p.Before)
		case 1:
		default:
			return nil, fmt.Errorf("%s: the version of %s comes after %q, and the file has that text more than once", p.File, e.Name, p.Before)
		}
		start := strings.Index(text, p.Before) + len(p.Before)
		line := 1 + strings.Count(text[:start], "\n")
		version := versionAt.FindString(text[start:])
		if version == "" {
			return nil, fmt.Errorf("%s:%d: no version of %s comes after %q", p.File, line, e.Name, p.Before)
		}
		l.Written = append(l.Written, Written{File: p.File, Line: line, Version: version})
	}
	return []Listed{l}, nil
}

// readModules reads every requirement of a go.mod, the indirect ones too.
func readModules(fsys fs.FS, e Entry) ([]Listed, error) {
	data, err := fs.ReadFile(fsys, e.Modules)
	if err != nil {
		return nil, fmt.Errorf("%s: the modules are written here and the file cannot be read: %w", e.Modules, err)
	}
	mod, err := modfile.Parse(e.Modules, data, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", e.Modules, err)
	}
	var out []Listed
	for _, r := range mod.Require {
		out = append(out, Listed{
			Entry:   Entry{Name: r.Mod.Path, Kind: GoModule, Package: r.Mod.Path},
			Written: []Written{{File: e.Modules, Line: r.Syntax.Start.Line, Version: r.Mod.Version}},
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Entry.Name < out[j].Entry.Name })
	return out, nil
}

// readWorkflows reads every action the workflows of a directory run. An
// action is named by a commit hash, with the version in a comment. An action
// of the repository itself is not third-party and is left out.
func readWorkflows(fsys fs.FS, e Entry) ([]Listed, error) {
	files, err := workflowFiles(fsys, e.Workflows)
	if err != nil {
		return nil, err
	}
	byRepo := map[string]*Listed{}
	for _, file := range files {
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			m := usesLine.FindStringSubmatch(line)
			if m == nil || strings.HasPrefix(m[1], "./") {
				continue
			}
			action := pinnedAction.FindStringSubmatch(m[1])
			version := versionComment.FindStringSubmatch(m[2])
			if action == nil || version == nil {
				return nil, fmt.Errorf("%s:%d: %s is not named by a commit hash with its exact version in a comment, as in owner/action@<hash> # v1.2.3", file, i+1, m[1])
			}
			l, ok := byRepo[action[1]]
			if !ok {
				l = &Listed{Entry: Entry{Name: action[1], Kind: GitHubRelease, Package: action[1]}}
				byRepo[action[1]] = l
			}
			l.Written = append(l.Written, Written{File: file, Line: i + 1, Version: version[1], Commit: action[2]})
		}
	}
	out := make([]Listed, 0, len(byRepo))
	for _, l := range byRepo {
		out = append(out, *l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Entry.Name < out[j].Entry.Name })
	return out, nil
}

// workflowFiles lists the workflows of a directory, in a stable order.
func workflowFiles(fsys fs.FS, dir string) ([]string, error) {
	var files []string
	for _, pattern := range []string{"*.yml", "*.yaml"} {
		found, err := fs.Glob(fsys, dir+"/"+pattern)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		files = append(files, found...)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no workflow to read", dir)
	}
	sort.Strings(files)
	return files, nil
}

// withHolds gives each entry its hold. A hold that names nothing the
// repository writes is an error, so a stale one cannot stay in the inventory.
func withHolds(e Entry, read []Listed) ([]Listed, error) {
	group := e.Modules != "" || e.Workflows != "" || e.Lockfile != ""
	for _, h := range e.Holds {
		hold := h
		if group == (hold.Package == "") {
			if group {
				return nil, fmt.Errorf("inventory: a hold of %s must name the module or the action it keeps", e.Name)
			}
			return nil, fmt.Errorf("inventory: the hold of %s names %s, and the entry is one thing", e.Name, hold.Package)
		}
		found := false
		for i := range read {
			if group && read[i].Entry.Package != hold.Package {
				continue
			}
			if read[i].Hold != nil {
				return nil, fmt.Errorf("inventory: %s has two holds", read[i].Entry.Name)
			}
			read[i].Hold = &hold
			found = true
		}
		if !found {
			return nil, fmt.Errorf("inventory: a hold of %s names %s, which the repository does not use", e.Name, hold.Package)
		}
	}
	return read, nil
}
