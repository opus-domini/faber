//go:build release

package ui

import _ "embed"

// A release always carries the interface. GoReleaser builds with the release
// tag, and this file then fails to compile when make build-web has not
// written the bundle.
//
//go:embed dist/app/index.html
var _ []byte
