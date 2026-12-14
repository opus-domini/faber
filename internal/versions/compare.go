package versions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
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
	Advisories []Advisory
	// Notes say what a reader needs beyond the state: the release that is
	// waiting, the hold, the answer that is missing.
	Notes []string
	// Wrong is true when the entry fails for a reason the state does not
	// show: an advisory, or a commit that is not the one of its version.
	Wrong bool
}

// Fails reports whether the entry keeps the comparison from passing.
func (r Row) Fails() bool {
	return r.State == Behind || r.State == NoAnswer || r.Wrong
}

// Compare asks the source of every entry and decides its state at one moment.
func (s Sources) Compare(ctx context.Context, listed []Listed, now time.Time) []Row {
	rows := make([]Row, 0, len(listed))
	for _, l := range listed {
		rows = append(rows, s.compare(ctx, l, now))
	}
	return rows
}

func (s Sources) compare(ctx context.Context, l Listed, now time.Time) Row {
	if l.Entry.Floats != "" {
		return Row{Listed: l, State: Floating, Notes: []string{l.Entry.Floats}}
	}
	written := bare(l.Version())
	answer, err := s.Releases(ctx, l.Entry, now.Add(-Wait))
	if err != nil {
		return Row{Listed: l, State: NoAnswer, Notes: []string{err.Error()}}
	}
	var (
		advisories []Advisory
		fixed      string
		unknown    []string
	)
	if l.Entry.Browser {
		advisories, fixed, err = s.advisories(ctx, l.Entry.Package, written, answer, now)
		if err != nil {
			unknown = append(unknown, "the advisories of this version are not known: "+err.Error())
		}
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
func (s Sources) advisories(ctx context.Context, pkg, written string, answer Answer, now time.Time) ([]Advisory, string, error) {
	affecting, err := s.Advisories(ctx, pkg, written)
	if err != nil || len(affecting) == 0 {
		return nil, "", err
	}
	for _, r := range answer.Releases {
		if compare(r.Version, written) <= 0 || !now.Before(r.Published.Add(Wait)) {
			break
		}
		still, err := s.Advisories(ctx, pkg, r.Version)
		if err != nil {
			return affecting, "", err
		}
		for _, a := range affecting {
			if !slices.ContainsFunc(still, func(b Advisory) bool { return b.ID == a.ID }) {
				return affecting, r.Version, nil
			}
		}
	}
	return affecting, "", nil
}

// decide gives an entry its state from what its source answered. fixed is a
// release still waiting that fixes an advisory of the written version: it
// counts at once.
func decide(l Listed, answer Answer, advisories []Advisory, fixed string, now time.Time) Row {
	row := Row{Listed: l, State: Current, Advisories: advisories, Wrong: len(advisories) > 0}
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
	if h := l.Hold; h != nil && row.State == Behind && bare(h.Version) == written {
		held, note := h.at(now, len(advisories) > 0)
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
		case !now.Before(r.Published.Add(Wait)) || r.Version == fixed:
			counts = r.Version
		case waiting == nil && compare(r.Version, written) > 0:
			waiting = &answer.Releases[i]
		}
	}
	return counts, waiting, known
}

// at says whether a hold still keeps its entry at one moment, and the note
// that goes with the answer. A hold never covers an advisory.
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
