// Package versions names every third-party version this repository writes and
// compares each with the source that publishes it. It is tooling of the
// repository: no package of the product imports it and no release carries it.
package versions

import "fmt"

// Kind says which source publishes the versions of an entry.
type Kind int

const (
	// NPM is a package of the npm registry.
	NPM Kind = iota + 1
	// GitHubRelease is a repository that publishes its releases on GitHub.
	GitHubRelease
	// GoToolchain is the Go distribution.
	GoToolchain
	// GoModule is a module that the Go proxy serves.
	GoModule
	// Node is the Node.js runtime, which nodejs.org publishes.
	Node
)

// Entry is one third-party thing the repository depends on. It either has a
// version written somewhere, or it floats and says why.
type Entry struct {
	// Name is how a person calls it.
	Name string
	// Kind and Package say where its versions are published. Package is the
	// name the source knows it by: an npm package, owner/repository or a
	// module path.
	Kind    Kind
	Package string
	// Repository is the GitHub repository of an npm package, where its
	// maintainers publish advisories before GitHub reviews them.
	Repository string
	// Module is the Go module a tool published on GitHub is built from,
	// without the suffix of its major version. The advisories about the
	// tool are published under it.
	Module string
	// Places are where the version is written. The first is the one a
	// person edits. The others are copies that a tool forces, and they must
	// agree with it.
	Places []Place
	// Modules names a go.mod whose requirements are one entry each.
	Modules string
	// Workflows names a directory of GitHub workflows whose actions are one
	// entry each.
	Workflows string
	// Lockfile names an npm lockfile whose packages that are not for
	// development are one entry each, except those its manifest names.
	Lockfile string
	// Follows says that another package chooses this version: the entry
	// holds to it instead of to the latest one.
	Follows *Follow
	// Carried is true for a package of a lockfile: the packages that need
	// it choose its version, and only its advisories are looked up.
	Carried bool
	// Browser is true for what a reader's browser loads: the portal, and
	// the packages of the interface. An advisory that affects its written
	// version fails the comparison, held or not.
	Browser bool
	// Holds keep the entry behind for a reason, until a date. An entry that
	// reads a go.mod or the workflows can hold several of its members.
	Holds []Hold
	// Floats is the reason an entry has no version at all.
	Floats string
	// Addresses are the addresses a floating entry is loaded from.
	Addresses []string
}

// Follow names the package that chooses the version of an entry, and the
// dependency of that package whose version the entry must be.
type Follow struct {
	Package    string
	Dependency string
}

// Place is a file and the text that comes right before a version in it. The
// text appears once in the file.
type Place struct {
	File   string
	Before string
}

// Hold keeps one version of an entry in place while a newer one counts. It
// ends when the written version moves and fails when its date comes.
type Hold struct {
	// Package names the module or the action, in an entry that reads a
	// go.mod or the workflows. It is empty everywhere else.
	Package string
	Version string
	Reason  string
	Until   string // YYYY-MM-DD, the day the hold must be looked at again
}

// Exception is a number in a scanned file that looks like a third-party
// version and is not one. An empty Version covers every number of the file.
type Exception struct {
	File    string
	Version string
	Reason  string
}

// Scope says which files the offline checks read and what they accept there.
type Scope struct {
	// Files are the files and directories that ship or build Faber.
	Files []string
	// Shipped is the directory whose files reach a team. Every address in
	// it is checked.
	Shipped string
	// Names are addresses that name something and are never fetched.
	Names []string
	// Workflows is the directory of GitHub workflows, and Runner the one
	// label a job may run on, because the runner image floats.
	Workflows string
	Runner    string
	// Exceptions are the numbers that are not third-party versions.
	Exceptions []Exception
	// Lockfile is the npm lockfile whose packages must come from the
	// registry of npm with a sha512 digest.
	Lockfile string
}

// Written is a version read from the repository.
type Written struct {
	File    string
	Line    int
	Version string
	// Commit is the commit hash a GitHub Action is pinned by.
	Commit string
}

// Listed is an entry with every version the repository writes for it.
type Listed struct {
	Entry   Entry
	Written []Written
	// Hold is the hold of this entry, when the inventory has one.
	Hold *Hold
}

// Version is the version a person edits: the first one written.
func (l Listed) Version() string {
	if len(l.Written) == 0 {
		return ""
	}
	return l.Written[0].Version
}

// Problem is one thing an offline check found.
type Problem struct {
	File string
	Line int
	Text string
	Why  string
}

func (p Problem) String() string {
	where := p.File
	if p.Line > 0 {
		where = fmt.Sprintf("%s:%d", p.File, p.Line)
	}
	if p.Text == "" {
		return fmt.Sprintf("%s: %s", where, p.Why)
	}
	return fmt.Sprintf("%s: %s: %s", where, p.Text, p.Why)
}
