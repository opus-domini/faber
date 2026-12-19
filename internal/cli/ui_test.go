package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// onePage is the bundle of a binary built with the interface.
var onePage = fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Faber</title>")}}

func withBundle(bundle fstest.MapFS) runtimeDeps {
	deps := defaultDeps()
	deps.bundle = bundle
	return deps
}

// twoSpecs adopts a project in the working directory with an older and a newer spec.
func twoSpecs(t *testing.T) (older, newer string) {
	t.Helper()
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	cliResult(t, 0, "spec", "new", "rotate-signing-keys", "--compact")
	made, err := filepath.Glob("specs/*/*-rotate-signing-keys")
	if err != nil || len(made) != 1 {
		t.Fatalf("spec new made %v %v", made, err)
	}
	if err := os.MkdirAll("specs/2020-01", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(made[0], "specs/2020-01/02-rotate-signing-keys"); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "spec", "new", "expire-stale-reservations", "--compact")
	made, _ = filepath.Glob("specs/*/*-expire-stale-reservations")
	return "2020-01/02-rotate-signing-keys", strings.TrimPrefix(made[0], "specs/")
}

// serving runs faber with args until the context ends and returns the address it printed.
func serving(t *testing.T, ctx context.Context, deps runtimeDeps, args ...string) (string, <-chan int) {
	t.Helper()
	out, in := io.Pipe()
	done := make(chan int, 1)
	var diag bytes.Buffer
	go func() {
		done <- execute(ctx, strings.NewReader(""), in, &diag, args, deps)
		_ = in.Close()
	}()
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("no address: %v %s", err, diag.String())
	}
	go func() { _, _ = io.Copy(io.Discard, out) }()
	prefix := "Serving the interface at "
	if slices.Contains(args, "serve") {
		prefix = "Serving documentation at "
	}
	address, found := strings.CutPrefix(strings.TrimSuffix(line, "\n"), prefix)
	if !found {
		t.Fatalf("printed %q", line)
	}
	return address, done
}

func fetch(t *testing.T, address string) *http.Response {
	t.Helper()
	r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	w, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestUIServesUntilInterrupted(t *testing.T) {
	older, newer := twoSpecs(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	address, done := serving(t, ctx, withBundle(onePage), "ui", "--port", "0")
	if !strings.HasPrefix(address, "http://127.0.0.1:") || !strings.HasSuffix(address, "/") {
		t.Fatalf("address %q", address)
	}
	page := fetch(t, address)
	if page.StatusCode != http.StatusOK {
		t.Fatalf("page: %v", page)
	}
	_ = page.Body.Close()
	// The server listens on loopback alone: every other address of the machine refuses its port.
	listening := strings.TrimSuffix(strings.TrimPrefix(address, "http://"), "/")
	dialer := net.Dialer{Timeout: time.Second}
	if others := dialElsewhere(t, &dialer, listening); others == 0 {
		t.Log("this machine has no address but loopback, so no other address was dialed")
	}
	answer := fetch(t, address+"api/specs")
	var list struct {
		Specs []struct{ ID string } `json:"specs"`
	}
	if err := json.NewDecoder(answer.Body).Decode(&list); err != nil || len(list.Specs) != 2 || list.Specs[0].ID != newer || list.Specs[1].ID != older {
		t.Fatalf("specs %+v %v", list, err)
	}
	_ = answer.Body.Close()
	cancel()
	select {
	case code := <-done:
		if code != exitOK {
			t.Fatalf("an interruption exits %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the server did not stop when interrupted")
	}
	if conn, err := dialer.DialContext(t.Context(), "tcp", listening); err == nil {
		_ = conn.Close()
		t.Fatal("the port still answers after the interruption")
	}

	// A slug names the address of its spec.
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	address, done = serving(t, ctx, withBundle(onePage), "ui", "rotate-signing-keys", "--port", "0")
	if !strings.HasSuffix(address, "/specs/"+older) {
		t.Fatalf("address of a spec: %q", address)
	}
	cancel()
	<-done
}

// dialElsewhere dials the port of a server on every address of the machine that
// is not loopback, fails the test when one answers, and counts the addresses.
func dialElsewhere(t *testing.T, dialer *net.Dialer, listening string) int {
	t.Helper()
	_, port, err := net.SplitHostPort(listening)
	if err != nil {
		t.Fatal(err)
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	others := 0
	for _, a := range addrs {
		ip, ok := a.(*net.IPNet)
		// A link-local address needs the zone of its interface, which InterfaceAddrs omits.
		if !ok || ip.IP.IsLoopback() || ip.IP.IsLinkLocalUnicast() {
			continue
		}
		others++
		if conn, err := dialer.DialContext(t.Context(), "tcp", net.JoinHostPort(ip.IP.String(), port)); err == nil {
			_ = conn.Close()
			t.Fatalf("the server answers on %s, an address that is not loopback", ip.IP)
		}
	}
	return others
}

// takenPort holds a loopback port for the test. A refusal that reached the
// listener on it would name the port instead of its own reason.
func takenPort(t *testing.T) string {
	t.Helper()
	var cfg net.ListenConfig
	busy, err := cfg.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = busy.Close() })
	return strconv.Itoa(busy.Addr().(*net.TCPAddr).Port)
}

// Every refusal comes before the server listens, so a mistyped name never leaves a port open.
func TestUIRefusesBeforeListening(t *testing.T) {
	twoSpecs(t)
	taken := takenPort(t)
	for name, c := range map[string]struct {
		args []string
		code int
		told string
	}{
		"an unknown spec":  {[]string{"ui", "no-such-spec-here", "--port", taken}, exitGeneric, "no spec matches \"no-such-spec-here\". Run `faber status` to list IDs"},
		"a malformed ID":   {[]string{"ui", "2026-12/x/y", "--port", taken}, exitUsage, "expected YYYY-MM/DD-slug"},
		"a port too large": {[]string{"ui", "--port", "70000"}, exitUsage, "port must be between 0 and 65535"},
		"JSON":             {[]string{"ui", "--json", "--port", taken}, exitUsage, "produces native output only"},
		"two names":        {[]string{"ui", "a-b-c", "d-e-f", "--port", taken}, exitUsage, "expected ui [id-or-slug]"},
		"a taken port":     {[]string{"ui", "--port", taken}, exitGeneric, "port " + taken + " is in use. If faber ui already serves this project, its address is http://127.0.0.1:" + taken + "/. Otherwise choose another port with --port, or --port 0 for a free one"},
	} {
		var out, diag bytes.Buffer
		code := execute(t.Context(), strings.NewReader(""), &out, &diag, c.args, withBundle(onePage))
		told := out.String() + diag.String()
		if code != c.code || !strings.Contains(told, c.told) || strings.Contains(told, "Serving the interface") ||
			(name != "a taken port" && strings.Contains(told, "is in use")) {
			t.Errorf("%s: exit %d, %s", name, code, told)
		}
	}
	// A directory that Faber has not adopted gets the error of every other command.
	t.Chdir(t.TempDir())
	var diag bytes.Buffer
	if code := execute(t.Context(), strings.NewReader(""), io.Discard, &diag, []string{"ui", "--port", taken}, withBundle(onePage)); code != exitGeneric || !strings.Contains(diag.String(), "init` to adopt this project") {
		t.Fatalf("unadopted: exit %d, %s", code, diag.String())
	}
}

// A binary built without the interface refuses faber ui and runs every other command.
func TestUIRefusesWithoutInterface(t *testing.T) {
	twoSpecs(t)
	taken := takenPort(t)
	for name, bundle := range map[string]fstest.MapFS{
		"a clone that never built it":  {".gitkeep": {}},
		"no bundle at all":             nil,
		"a directory named index.html": {"index.html/app.js": {Data: []byte("x")}},
	} {
		deps := withBundle(bundle)
		var out, diag bytes.Buffer
		code := execute(t.Context(), strings.NewReader(""), &out, &diag, []string{"ui", "--port", taken}, deps)
		if code != exitGeneric || out.Len() > 0 || !strings.Contains(diag.String(), "built without the interface") ||
			!strings.Contains(diag.String(), "install.sh") || !strings.Contains(diag.String(), "`make build`") {
			t.Errorf("%s: exit %d, %s %s", name, code, out.String(), diag.String())
		}
		out.Reset()
		if code := execute(t.Context(), strings.NewReader(""), &out, io.Discard, []string{"status"}, deps); code != exitOK || !strings.Contains(out.String(), "2 specs") {
			t.Errorf("%s: status exits %d: %s", name, code, out.String())
		}
	}
}
