// Package faber exposes build metadata and sentinel errors for the faber CLI.
// It stays dependency-free and never imports internal packages.
package faber

import "errors"

var (
	version = "dev"
	commit  = ""
)

// ErrUsage marks invalid user input, arguments, or flags (mapped to exit code 64).
var ErrUsage = errors.New("usage error")

// ErrCheckFailed marks a failing audit, an unhealthy doctor run, or an init/update conflict (mapped to exit code 1).
var ErrCheckFailed = errors.New("check failed")

// Version returns the build version stamped via ldflags, defaulting to "dev".
func Version() string {
	if version == "" {
		return "dev"
	}
	return version
}

// Commit returns the short VCS commit stamped via ldflags, if any.
func Commit() string {
	return commit
}
