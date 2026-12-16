package versions

import (
	"bufio"
	"bytes"
	"flag"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite THIRD_PARTY_NOTICES")

const (
	notices        = "THIRD_PARTY_NOTICES"
	releaseConfig  = ".goreleaser.yaml"
	noticesCommand = "go test ./internal/versions -run '^TestNoticesCoverWhatTheBinaryLinks$' -update"
)

// licenseFile is a file at the root of a module that carries its terms.
var licenseFile = regexp.MustCompile(`(?i)^(licen[cs]e|copying|notice)([.-].*)?$`)

// TestNoticesCoverWhatTheBinaryLinks keeps THIRD_PARTY_NOTICES equal to the
// license files of the Go standard library and of every module that a release
// build links, for each platform the release builds, and keeps the file in
// every archive. The file is written by this test, so that no product code
// carries its generator. A release builds with the tag release, which asks for
// the bundle of the interface (internal/ui/release.go) that a test may run
// without: the listing leaves the tag out, and the test fails when the tag
// changes what a package imports.
func TestNoticesCoverWhatTheBinaryLinks(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(filepath.Join(root, releaseConfig))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(listUnder(config, "files:"), notices) {
		t.Errorf("%s puts no %s in the archives", releaseConfig, notices)
	}
	systems, arches := listUnder(config, "goos:"), listUnder(config, "goarch:")
	if len(systems) == 0 || len(arches) == 0 {
		t.Fatalf("%s names no platform: goos %q, goarch %q", releaseConfig, systems, arches)
	}

	if tagged, plain := imports(t, root, "-tags", "release"), imports(t, root); tagged != plain {
		t.Fatalf("the tag release changes what a package imports, so the modules of a release build are not the ones listed:\nwith it:\n%s\nwithout it:\n%s", tagged, plain)
	}
	modules := map[string]string{}
	for _, goos := range systems {
		for _, goarch := range arches {
			for path, dir := range linked(t, root, goos, goarch) {
				modules[path] = dir
			}
		}
	}
	if len(modules) == 0 {
		t.Fatal("the release links no module: the listing is wrong")
	}
	goroot := strings.TrimSpace(run(t, root, nil, "go", "env", "GOROOT"))

	var b strings.Builder
	b.WriteString("The faber binary of each release links the Go standard library and the Go\n")
	b.WriteString("modules below. Each section holds the license files of that source, as it\n")
	b.WriteString("ships them. The interface that faber ui serves lists its own at /licenses.txt.\n")
	section(t, &b, "Go standard library", goroot)
	for _, path := range slices.Sorted(maps.Keys(modules)) {
		section(t, &b, path, modules[path])
	}

	path := filepath.Join(root, notices)
	if *update {
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	written, err := os.ReadFile(path)
	if err != nil || string(written) != b.String() {
		t.Errorf("%s differs from the license files of what a release links (%v). Run %s and review the diff", notices, err, noticesCommand)
	}
}

// linked gives the directory of each module, other than this one, that the
// release build of cmd/faber links on goos and goarch.
func linked(t *testing.T, root, goos, goarch string) map[string]string {
	t.Helper()
	env := []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"}
	out := run(t, root, env, "go", "list", "-deps",
		"-f", "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Dir}}{{end}}{{end}}", "./cmd/faber")
	modules := map[string]string{}
	for line := range strings.Lines(out) {
		if path, dir, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			modules[path] = dir
		}
	}
	return modules
}

// imports gives what each package of this module imports, built with flags.
// The listing goes on past an error, such as a bundle a release build asks for
// and a test may run without.
func imports(t *testing.T, root string, flags ...string) string {
	t.Helper()
	args := append([]string{"list", "-e"}, flags...)
	args = append(args, "-f", `{{.ImportPath}}: {{join .Imports " "}}`, "./...")
	return run(t, root, nil, "go", args...)
}

// section writes the license files at the root of dir under the name of the
// code they cover, and fails when there is none.
func section(t *testing.T, b *strings.Builder, name, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var files []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && licenseFile.MatchString(entry.Name()) {
			files = append(files, entry.Name())
		}
	}
	if len(files) == 0 {
		t.Fatalf("%s ships no license file in %s", name, dir)
	}
	slices.Sort(files)
	for _, file := range files {
		text, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		title := name + " · " + file
		b.WriteString("\n\n" + title + "\n" + strings.Repeat("=", len([]rune(title))) + "\n\n")
		b.WriteString(strings.TrimRight(string(text), "\n") + "\n")
	}
}

// listUnder gives the items of every YAML list that follows a line holding
// key alone, in the order they are written.
func listUnder(config []byte, key string) []string {
	var items []string
	lines := bufio.NewScanner(bytes.NewReader(config))
	inside := false
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		switch {
		case line == key:
			inside = true
		case inside && strings.HasPrefix(line, "- "):
			items = append(items, strings.Trim(strings.TrimPrefix(line, "- "), `"'`))
		case inside && line != "" && !strings.HasPrefix(line, "#"):
			inside = false
		}
	}
	return items
}

// run gives what a command prints, in root, with env added to the environment
// of the test.
func run(t *testing.T, root string, env []string, name string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, stderr.String())
	}
	return string(out)
}
