// Package spec manages the Markdown records of a spec without granting workflow authority.
package spec

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/pkg/faber"
)

// A spec is one change under one dated identity. Its five records share that identity,
// and each kind names its file, its command and its skill.
const (
	Requirements = "requirements"
	Research     = "research"
	Plan         = "plan"
	Execution    = "execution"
	Review       = "review"
)

var (
	kinds       = []string{Research, Requirements, Plan, Execution, Review}
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+){2,5}$`)
	dated       = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}/[0-9]{2}-[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
)

// Record addresses a single record of a spec.
type Record struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// Path returns the project-relative Markdown path.
func (r Record) Path() string { return "specs/" + r.ID + "/" + r.Kind + ".md" }

// Valid checks a record address without requiring its contents to be complete.
func (r Record) Valid() bool { return validID(r.ID) && slices.Contains(kinds, r.Kind) }

func validID(id string) bool {
	if !dated.MatchString(id) {
		return false
	}
	_, err := time.Parse("2006-01/02", id[:10])
	return err == nil
}

// New names a spec that does not exist yet. Its first record states the requirements.
// The caller holds the project lock through creation.
func New(root *os.Root, slug, date string, opts Options) (Record, error) {
	if err := opts.template(); err != nil {
		return Record{}, err
	}
	entries, err := Discover(root)
	if err != nil {
		return Record{}, err
	}
	day := date
	if day == "" {
		day = time.Now().Format(time.DateOnly)
	}
	id, dateErr := datedID(day, slug)
	// An established name answers first, whatever rule a new one has to follow.
	for _, e := range entries {
		if date == "" && e.ID[11:] == slug || dateErr == nil && e.ID == id {
			return Record{ID: e.ID, Kind: Requirements}, ErrExists
		}
	}
	if !slugPattern.MatchString(slug) || len(slug) > 200 {
		return Record{}, fmt.Errorf("%w: use 3 to 6 lowercase kebab-case words, for example expire-stale-reservations", faber.ErrUsage)
	}
	if dateErr != nil {
		return Record{}, dateErr
	}
	return Record{ID: id, Kind: Requirements}, nil
}

// template rejects a combination the requirements templates do not offer.
func (o Options) template() error {
	if o.Track != "standard" && o.Track != "architectural" || o.Compact && o.Track == "architectural" {
		return fmt.Errorf("%w: choose standard or architectural. Only standard supports --compact", faber.ErrUsage)
	}
	return nil
}

// ErrExists reports a spec that was already started: New returns the one found.
// A spec is created once.
var ErrExists = errors.New("spec already exists")

// ErrNoSpec marks a name that matches no spec, apart from a project that cannot be read.
var ErrNoSpec = errors.New("no spec matches")

func datedID(date, slug string) (string, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return "", fmt.Errorf("%w: expected a valid date YYYY-MM-DD", faber.ErrUsage)
	}
	return day.Format("2006-01/02-") + slug, nil
}

// Create publishes only the requested draft. It never overwrites prior work.
func (r Record) Create(root *os.Root, opts Options, preview bool) error {
	if !r.Valid() {
		return errors.New("invalid spec record")
	}
	if r.Kind == Requirements {
		if err := opts.template(); err != nil {
			return err
		}
	}
	if _, err := safefs.StatRegularNoSymlink(root, r.Path()); err == nil {
		return fs.ErrExist
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	body, inputs, err := r.render(root, opts)
	if err != nil {
		return err
	}
	if _, err := safefs.CreationPermissions(root, r.Path(), 0o644); err != nil {
		return err
	}
	check := func() error { return checkInputs(root, inputs) }
	if err := check(); err != nil || preview {
		return err
	}
	return safefs.CreateFileIf(root, r.Path(), body, check)
}

// Entry is an inventory of observed files, independent of their format.
type Entry struct {
	ID    string   `json:"id"`
	Files []string `json:"files"`
}

func (e Entry) has(kind string) bool { return slices.Contains(e.Files, (Record{e.ID, kind}).Path()) }

// Discover walks only dated directories. Never follow directory links, even on reads.
func Discover(root *os.Root) ([]Entry, error) {
	entries := []Entry{}
	if err := safefs.RejectAncestorSymlinks(root, "specs/entry"); err != nil {
		return nil, err
	}
	months, err := fs.ReadDir(root.FS(), "specs")
	if errors.Is(err, fs.ErrNotExist) {
		return entries, nil
	}
	if err != nil {
		return nil, err
	}
	for _, month := range months {
		if _, err := time.Parse("2006-01", month.Name()); err != nil {
			continue
		}
		parent := "specs/" + month.Name()
		if !month.IsDir() {
			return nil, fmt.Errorf("expected a directory at %s", parent)
		}
		children, err := fs.ReadDir(root.FS(), parent)
		if err != nil {
			return nil, err
		}
		for _, child := range children {
			id := month.Name() + "/" + child.Name()
			if !validID(id) {
				continue
			}
			if !child.IsDir() {
				return nil, fmt.Errorf("expected a directory at specs/%s", id)
			}
			entry, err := inventory(root, id)
			if err != nil {
				return nil, err
			}
			if len(entry.Files) > 0 {
				entries = append(entries, entry)
			}
		}
	}
	return entries, nil
}

func inventory(root *os.Root, id string) (Entry, error) {
	e := Entry{ID: id}
	for _, kind := range kinds {
		path := (Record{id, kind}).Path()
		if _, err := safefs.StatRegularNoSymlink(root, path); err == nil {
			e.Files = append(e.Files, path)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return e, err
		}
	}
	return e, nil
}

// ResolveDraft addresses a record to add to a spec that already exists.
// The caller holds the project lock through creation.
func ResolveDraft(root *os.Root, kind, query string) (Record, error) {
	e, err := lookup(root, query)
	if err != nil {
		return Record{}, err
	}
	if e.ID == "" {
		return Record{}, fmt.Errorf("%w %q. Run `faber status` to list IDs, or start one with `faber spec new`", ErrNoSpec, query)
	}
	return Record{ID: e.ID, Kind: kind}, nil
}

// Resolve accepts an exact ID or an unambiguous slug. An empty kind selects any record.
func Resolve(root *os.Root, query, kind string) (Entry, error) {
	e, err := lookup(root, query)
	if err != nil {
		return Entry{}, err
	}
	if e.ID == "" {
		return Entry{}, notFound(query)
	}
	if kind != "" && !e.has(kind) {
		return Entry{}, fmt.Errorf("%s has no %s record. Run `faber status %s` to see its records", e.ID, kind, e.ID)
	}
	return e, nil
}

func notFound(query string) error {
	return fmt.Errorf("%w %q. Run `faber status` to list IDs", ErrNoSpec, query)
}

// lookup returns an empty entry for an unused name. Resolve ambiguity across
// all records before considering whether one specific file exists.
func lookup(root *os.Root, query string) (Entry, error) {
	if strings.Contains(query, "/") && !validID(query) {
		return Entry{}, fmt.Errorf("%w: expected YYYY-MM/DD-slug or a unique slug", faber.ErrUsage)
	}
	entries, err := Discover(root)
	if err != nil {
		return Entry{}, err
	}
	var found Entry
	var matches []string
	for _, e := range entries {
		if query == e.ID || query == e.ID[11:] {
			matches = append(matches, e.ID)
			found = e
		}
	}
	if len(matches) > 1 {
		return Entry{}, fmt.Errorf("ambiguous slug %q, use one of %s", query, strings.Join(matches, ", "))
	}
	return found, nil
}

// List returns the requested records in start-date order.
func List(root *os.Root, kind string) ([]Record, error) {
	entries, err := Discover(root)
	if err != nil {
		return nil, err
	}
	records := []Record{}
	for _, e := range entries {
		if e.has(kind) {
			records = append(records, Record{ID: e.ID, Kind: kind})
		}
	}
	return records, nil
}

// Show returns the original Markdown, including records without the format marker.
func Show(root *os.Root, kind, query string) (string, []byte, error) {
	e, err := Resolve(root, query, kind)
	if err != nil {
		return "", nil, err
	}
	data, err := safefs.ReadRegularNoSymlink(root, (Record{e.ID, kind}).Path())
	return e.ID, data, err
}
