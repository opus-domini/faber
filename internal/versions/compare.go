package versions

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// State is what the comparison says about one entry.
type State int

const (
	// Current is an entry on the version that counts as the latest stable one.
	Current State = iota + 1
	// Behind is an entry on an older version, or on one that is not stable.
	Behind
	// Held is an entry behind under a hold whose date has not come.
	Held
	// Floating is an entry with no version to compare.
	Floating
	// NoAnswer is an entry whose source did not say enough to call it current.
	NoAnswer
)

func (s State) String() string {
	switch s {
	case Current:
		return "current"
	case Behind:
		return "behind"
	case Held:
		return "held"
	case Floating:
		return "floating"
	case NoAnswer:
		return "no answer"
	}
	return "unknown"
}

// Row is what the comparison found for one entry.
type Row struct {
	Listed Listed
	State  State
	// Counts is the version that counts as the latest stable one. It is
	// empty when the source gave none.
	Counts string
	// Advisories are the published ones that affect the written version.
	// They fail an entry the browser loads, and they are named for every
	// entry.
	Advisories []Advisory
	// Notes say what a reader needs beyond the state: the release that is
	// waiting, the hold, the answer that is missing.
	Notes []string
	// Wrong is true when the entry fails for a reason the state does not
	// show: an advisory that affects what the browser loads, or a commit
	// that is not the one of its version.
	Wrong bool
}

// Fails reports whether the entry keeps the comparison from passing.
func (r Row) Fails() bool {
	return r.State == Behind || r.State == NoAnswer || r.Wrong
}

// Compare asks the source of every entry and decides its state at one moment.
func (s Sources) Compare(ctx context.Context, listed []Listed, now time.Time) []Row {
	// The version of each package, for the entries that follow one.
	versions := map[string]string{}
	for _, l := range listed {
		if l.Entry.Kind == NPM && !l.Entry.Carried {
			versions[l.Entry.Package] = bare(l.Version())
		}
	}
	rows := make([]Row, 0, len(listed))
	for _, l := range listed {
		switch {
		case l.Entry.Floats != "":
			rows = append(rows, Row{Listed: l, State: Floating, Notes: []string{l.Entry.Floats}})
		case l.Entry.Follows != nil:
			rows = append(rows, s.following(ctx, l, versions[l.Entry.Follows.Package], now))
		case l.Entry.Carried:
			rows = append(rows, s.carried(ctx, l, now))
		default:
			rows = append(rows, s.compare(ctx, l, now))
		}
	}
	return rows
}

// following decides an entry whose version another package chooses: it is
// current when it is the version that package declares at its own version.
func (s Sources) following(ctx context.Context, l Listed, chooser string, now time.Time) Row {
	f := l.Entry.Follows
	declared, err := s.Declared(ctx, f.Package, chooser, f.Dependency)
	if err != nil {
		return Row{Listed: l, State: NoAnswer, Notes: []string{err.Error()}}
	}
	row := Row{Listed: l, State: Current, Counts: declared,
		Notes: []string{fmt.Sprintf("follows %s %s, which declares %s %s", f.Package, chooser, f.Dependency, declared)}}
	if bare(l.Version()) != declared {
		row.State = Behind
	}
	return s.withAdvisories(ctx, row, now)
}

// carried decides a package the bundle carries: the packages that need it
// choose its version, so only its advisories count.
func (s Sources) carried(ctx context.Context, l Listed, now time.Time) Row {
	row := Row{Listed: l, State: Current, Notes: []string{"carried in the bundle: the packages that need it choose its version"}}
	return s.withAdvisories(ctx, row, now)
}

// withAdvisories adds the advisories that affect the written version of a
// row. One that affects what the browser loads fails it.
func (s Sources) withAdvisories(ctx context.Context, row Row, now time.Time) Row {
	advisories, _, err := s.advisories(ctx, row.Listed.Entry, bare(row.Listed.Version()), Answer{}, now)
	if err != nil {
		row.Notes = append(row.Notes, "the advisories of this version are not known: "+err.Error())
		row.State = NoAnswer
		return row
	}
	row.Advisories = advisories
	row.Wrong = row.Listed.Entry.Browser && len(advisories) > 0
	return row
}

func (s Sources) compare(ctx context.Context, l Listed, now time.Time) Row {
	written := bare(l.Version())
	answer, err := s.Releases(ctx, l.Entry, now.Add(-Wait))
	if err != nil {
		return Row{Listed: l, State: NoAnswer, Notes: []string{err.Error()}}
	}
	var unknown []string
	advisories, fixed, err := s.advisories(ctx, l.Entry, written, answer, now)
	if err != nil {
		unknown = append(unknown, "the advisories of this version are not known: "+err.Error())
	}
	row := decide(l, answer, advisories, fixed, now)
	// The hash of an action is what runs, and its comment is what this
	// inventory reads. make ci-fast proves that the lines of one action
	// agree, so asking for the first is asking for all.
	if w := l.Written[0]; w.Commit != "" {
		commit, err := s.Commit(ctx, l.Entry.Package, w.Version)
		switch {
		case err != nil:
			unknown = append(unknown, "the commit of "+w.Version+" is not known: "+err.Error())
		case commit != w.Commit:
			row.Wrong = true
			row.Notes = append(row.Notes, fmt.Sprintf("%s:%d names the commit %s, and %s is the commit %s", w.File, w.Line, w.Commit[:12], w.Version, commit[:12]))
		}
	}
	if len(unknown) > 0 {
		row.Notes = append(row.Notes, unknown...)
		if row.State == Current || row.State == Held {
			row.State = NoAnswer
		}
	}
	return row
}

// advisories returns the published advisories that affect the written
// version and, when there are some, the newest release still waiting that at
// least one of them no longer affects.
func (s Sources) advisories(ctx context.Context, e Entry, written string, answer Answer, now time.Time) ([]Advisory, string, error) {
	affecting := s.lookup(ctx, e)
	found, err := affecting(written)
	if err != nil || len(found) == 0 {
		return nil, "", err
	}
	for _, r := range answer.Releases {
		if compare(r.Version, written) <= 0 || !now.Before(r.Published.Add(Wait)) {
			break
		}
		still, err := affecting(r.Version)
		if err != nil {
			return found, "", err
		}
		for _, a := range found {
			if !slices.ContainsFunc(still, func(b Advisory) bool { return b.ID == a.ID }) {
				return found, r.Version, nil
			}
		}
	}
	return found, "", nil
}

// lookup returns what tells which advisories affect a version of an entry.
// The database that publishes them answers first: the Go vulnerability
// database for Go, and the advisory database of GitHub for the rest. Then
// come the advisories the repository of the entry published itself. One that
// GitHub has not reviewed is read with the ranges the repository writes. One
// it reviewed under the package asked for was answered by the database; under
// another name, such as the path of a module without its major version, it
// is read with the reviewed ranges. The repository is asked once, and GitHub
// once for each of its advisories.
func (s Sources) lookup(ctx context.Context, e Entry) func(version string) ([]Advisory, error) {
	var (
		published []Published
		asked     bool
		reviews   = map[string]Review{}
	)
	repo, ecosystem := repositoryOf(e)
	return func(version string) ([]Advisory, error) {
		pkg := packageOf(e, version)
		found, err := s.affecting(ctx, e, ecosystem, pkg, version)
		if err != nil || repo == "" {
			return found, err
		}
		if !asked {
			if published, err = s.RepositoryAdvisories(ctx, repo, ecosystem); err != nil {
				return nil, err
			}
			asked = true
		}
		for _, p := range published {
			if !p.Affects(version) || slices.ContainsFunc(found, func(a Advisory) bool { return a.ID == p.ID }) {
				continue
			}
			r, ok := reviews[p.ID]
			if !ok {
				if r, err = s.Review(ctx, p.ID, ecosystem); err != nil {
					return nil, err
				}
				reviews[p.ID] = r
			}
			if !r.Reviewed || (!slices.Contains(r.Packages, pkg) && r.Affects(version)) {
				found = append(found, p.Advisory)
			}
		}
		sort.Slice(found, func(i, j int) bool { return found[i].ID < found[j].ID })
		return found, nil
	}
}

// repositoryOf names the GitHub repository that publishes the advisories of
// an entry, when there is one, and the ecosystem the databases file the entry
// under: npm, go or actions.
func repositoryOf(e Entry) (repo, ecosystem string) {
	switch {
	case e.Kind == GoToolchain:
		return "", "Go"
	case e.Kind == Node:
		// Node publishes its security releases in its index, which the
		// comparison reads.
		return "", ""
	case e.Kind == NPM:
		return e.Repository, "npm"
	case e.Kind == GoModule:
		if parts := strings.Split(e.Package, "/"); len(parts) >= 3 && parts[0] == "github.com" {
			return parts[1] + "/" + parts[2], "go"
		}
		return "", "go"
	case e.Module != "":
		return e.Package, "go"
	}
	return e.Package, "actions"
}

// affecting asks the database that publishes the advisories of an entry
// which of them affect one version of its package.
func (s Sources) affecting(ctx context.Context, e Entry, ecosystem, pkg, version string) ([]Advisory, error) {
	if e.Kind == GoToolchain {
		return s.GoAdvisories(ctx, version)
	}
	if e.Kind == Node {
		// Node publishes its security releases in its index, which counts them at once.
		return nil, nil
	}
	return s.Advisories(ctx, ecosystem, pkg, version)
}

// packageOf is the name the advisory database of GitHub knows an entry by at
// one version. A tool is known by the module it is built from, whose path
// ends in the major version from 2 on, and an action by its repository.
func packageOf(e Entry, version string) string {
	if e.Module != "" {
		return withMajor(e.Module, version)
	}
	return e.Package
}

// withMajor is the path of a module at a version: from version 2 on, the path
// ends in its major version.
func withMajor(module, version string) string {
	if major := semver.Major("v" + version); major != "v0" && major != "v1" {
		return module + "/" + major
	}
	return module
}

// decide gives an entry its state from what its source answered. fixed is a
// release still waiting that fixes an advisory of the written version: it
// counts at once.
func decide(l Listed, answer Answer, advisories []Advisory, fixed string, now time.Time) Row {
	row := Row{Listed: l, State: Current, Advisories: advisories, Wrong: l.Entry.Browser && len(advisories) > 0}
	written := bare(l.Version())
	like := func(version string) string { return strings.TrimSuffix(l.Version(), written) + version }

	counts, waiting, known := counting(answer, written, fixed, now)
	if counts != "" {
		row.Counts = like(counts)
	}
	ahead := counts == "" || compare(written, counts) > 0
	switch {
	case !isStable(written):
		row.State = Behind
		row.Notes = append(row.Notes, l.Version()+" is not a stable version")
	case !ahead && written != counts:
		row.State = Behind
	case ahead && !known:
		row.State = NoAnswer
		row.Notes = append(row.Notes, fmt.Sprintf("the source does not list %s among its stable releases up to %s", l.Version(), like(answer.Latest)))
	case ahead:
		// The entry is on a stable release that is still waiting, which is
		// newer than the one that counts.
		row.Counts = l.Version()
	}
	row.Notes = append(row.Notes, waitingNotes(l.Version(), like, counts, fixed, waiting)...)
	row.Notes = append(row.Notes, urgentNotes(answer, counts, like, now)...)
	if h := l.Hold; h != nil && row.State == Behind && bare(h.Version) == written {
		held, note := h.at(now, l.Entry.Browser && len(advisories) > 0)
		if held {
			row.State = Held
		}
		row.Notes = append(row.Notes, note)
	}
	return row
}

// waitingNotes says which release counts at once and which one is still
// waiting, in the way the entry writes its versions.
func waitingNotes(written string, like func(string) string, counts, fixed string, waiting *Release) []string {
	var notes []string
	if fixed != "" && fixed == counts {
		notes = append(notes, fmt.Sprintf("%s counts at once: it fixes an advisory that affects %s", like(fixed), written))
	}
	if waiting != nil {
		notes = append(notes, fmt.Sprintf("%s was published on %s and counts from %s",
			like(waiting.Version), waiting.Published.UTC().Format(time.DateOnly), waiting.Published.Add(Wait).UTC().Format(time.DateOnly)))
	}
	return notes
}

// urgentNotes says that the release that counts does so before its wait is
// over, because its source flags it as a security release.
func urgentNotes(answer Answer, counts string, like func(string) string, now time.Time) []string {
	for _, r := range answer.Releases {
		if r.Version == counts && r.Urgent && now.Before(r.Published.Add(Wait)) {
			return []string{like(counts) + " counts at once: its source flags it as a security release"}
		}
	}
	return nil
}

// counting reads the releases of an answer, the newest version first. It
// returns the version that counts as the latest stable one, the newest
// release above the written version that is still waiting, and whether the
// source lists the written version.
func counting(answer Answer, written, fixed string, now time.Time) (counts string, waiting *Release, known bool) {
	for i, r := range answer.Releases {
		known = known || r.Version == written
		if counts != "" {
			continue
		}
		switch {
		case !now.Before(r.Published.Add(Wait)) || r.Version == fixed || r.Urgent:
			counts = r.Version
		case waiting == nil && compare(r.Version, written) > 0:
			waiting = &answer.Releases[i]
		}
	}
	return counts, waiting, known
}

// at says whether a hold still keeps its entry at one moment, and the note
// that goes with the answer. A hold never covers an advisory that affects
// what the browser loads.
func (h Hold) at(now time.Time, advisory bool) (held bool, note string) {
	until, err := time.Parse(time.DateOnly, h.Until)
	switch {
	case err != nil:
		return false, fmt.Sprintf("the hold has no review date that reads as a day (%q): %s", h.Until, h.Reason)
	case advisory:
		return false, fmt.Sprintf("the hold until %s does not cover an advisory: %s", h.Until, h.Reason)
	case now.Before(until):
		return true, fmt.Sprintf("held until %s: %s", h.Until, h.Reason)
	}
	return false, fmt.Sprintf("the hold ended on %s: %s", h.Until, h.Reason)
}
