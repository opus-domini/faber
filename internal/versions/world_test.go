package versions

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

// noon is the moment most of these tests run at.
var noon = day("2026-12-14").Add(12 * time.Hour)

// stamp is a day, or a full moment, the way a source writes it.
func stamp(s string) string {
	if strings.Contains(s, "T") {
		return s
	}
	return s + "T00:00:00Z"
}

type reply struct {
	status int
	body   string
	header map[string]string
}

// world answers in the place of every source. An address nobody set answers
// 404, and the last reply set for an address stays. A query sent by POST is
// known by its address and its body.
type world struct {
	t       *testing.T
	server  *httptest.Server
	mu      sync.Mutex
	replies map[string][]reply
	asked   []string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, replies: map[string][]reply{}}
	w.server = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		uri := r.URL.RequestURI()
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			uri += " " + string(body)
		}
		w.mu.Lock()
		asked := uri
		if auth := r.Header.Get("Authorization"); auth != "" {
			asked += " [" + auth + "]"
		}
		w.asked = append(w.asked, asked)
		rep := reply{status: http.StatusNotFound, body: "not found"}
		if queue := w.replies[uri]; len(queue) > 0 {
			rep = queue[0]
			if len(queue) > 1 {
				w.replies[uri] = queue[1:]
			}
		}
		w.mu.Unlock()
		for k, v := range rep.header {
			rw.Header().Set(k, strings.ReplaceAll(v, "{github}", w.server.URL+"/github"))
		}
		rw.WriteHeader(rep.status)
		_, _ = rw.Write([]byte(rep.body))
	}))
	t.Cleanup(w.server.Close)
	return w
}

func (w *world) sources(token string) Sources {
	return Sources{
		NPM:     w.server.URL + "/npm",
		Node:    w.server.URL + "/node",
		GitHub:  w.server.URL + "/github",
		GoDev:   w.server.URL + "/godev",
		GoProxy: w.server.URL + "/proxy",
		OSV:     w.server.URL + "/osv",
		Token:   token,
		Client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (w *world) say(uri string, replies ...reply) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.replies[uri] = replies
}

func (w *world) text(uri, body string) { w.say(uri, reply{status: http.StatusOK, body: body}) }

func (w *world) json(uri string, v any) {
	w.t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		w.t.Fatal(err)
	}
	w.text(uri, string(data))
}

// requests returns what was asked since the last call, without the answers.
func (w *world) requests() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	asked := w.asked
	w.asked = nil
	return asked
}

// npm publishes a package: the version under its latest tag and the day of
// each version.
func (w *world) npm(pkg, latest string, published map[string]string) {
	versions := map[string]struct{}{}
	times := map[string]string{"created": "2020-01-01T00:00:00.000Z", "modified": "2026-12-11T00:00:00.000Z"}
	for version, on := range published {
		versions[version] = struct{}{}
		times[version] = stamp(on)
	}
	w.json("/npm/"+pkg, map[string]any{"dist-tags": map[string]string{"latest": latest, "next": "99.0.0-next.1"}, "versions": versions, "time": times})
}

type released struct {
	tag, on    string
	draft, pre bool
}

func (r released) doc() map[string]any {
	return map[string]any{"tag_name": r.tag, "draft": r.draft, "prerelease": r.pre, "published_at": stamp(r.on)}
}

// github publishes the releases of a repository, in the order GitHub lists
// them, and marks one as the latest.
func (w *world) github(repo, latest string, releases ...released) {
	list := make([]map[string]any, 0, len(releases))
	for _, r := range releases {
		list = append(list, r.doc())
		if r.tag == latest {
			w.json("/github/repos/"+repo+"/releases/latest", r.doc())
		}
	}
	w.json("/github/repos/"+repo+"/releases?per_page=100", list)
}

// module publishes the versions of a module path. Every version carries the
// same go.mod.
func (w *world) module(path string, published map[string]string, gomod string) {
	if gomod == "" {
		gomod = "module " + path + "\n"
	}
	versions := make([]string, 0, len(published))
	for version, on := range published {
		versions = append(versions, version)
		w.json("/proxy/"+path+"/@v/"+version+".info", map[string]string{"Version": version, "Time": stamp(on)})
		w.text("/proxy/"+path+"/@v/"+version+".mod", gomod)
	}
	sort.Strings(versions)
	w.text("/proxy/"+path+"/@v/list", strings.Join(versions, "\n")+"\n")
}

// golang publishes Go: the releases go.dev calls current, and the day of
// each toolchain the proxy lists.
func (w *world) golang(current []string, published map[string]string) {
	list := make([]map[string]any, 0, len(current))
	for _, version := range current {
		list = append(list, map[string]any{"version": "go" + version, "stable": !strings.Contains(version, "rc"), "files": []string{}})
	}
	w.json("/godev/dl/?mode=json", list)
	var lines []string
	for version, on := range published {
		for _, platform := range []string{"linux-amd64", "darwin-arm64"} {
			name := "v0.0.1-go" + version + "." + platform
			lines = append(lines, name)
			w.json("/proxy/golang.org/toolchain/@v/"+name+".info", map[string]string{"Version": name, "Time": stamp(on)})
		}
	}
	sort.Strings(lines)
	w.text("/proxy/golang.org/toolchain/@v/list", strings.Join(lines, "\n")+"\n")
}

func advisoriesURI(ecosystem, kind, pkg, version string) string {
	return "/github/advisories?ecosystem=" + ecosystem + "&type=" + kind + "&per_page=100&affects=" + url.QueryEscape(pkg+"@"+version)
}

func ghsa(ids []string) []map[string]any {
	list := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		list = append(list, map[string]any{"ghsa_id": id, "severity": "medium", "summary": "summary of " + id, "withdrawn_at": nil})
	}
	return list
}

// advisories publishes the reviewed advisories that affect one version of a
// package in GitHub's database, and no report of malware.
func (w *world) advisories(ecosystem, pkg, version string, ids ...string) {
	w.json(advisoriesURI(ecosystem, "reviewed", pkg, version), ghsa(ids))
	w.json(advisoriesURI(ecosystem, "malware", pkg, version), ghsa(nil))
}

// malware publishes reports of malware about one version of a package.
func (w *world) malware(ecosystem, pkg, version string, ids ...string) {
	w.json(advisoriesURI(ecosystem, "malware", pkg, version), ghsa(ids))
}

func repositoryURI(repo string) string {
	return "/github/repos/" + repo + "/security-advisories?state=published&per_page=100"
}

// repositoryAdvisory is the advisory GHSA-rrrr-rrrr-rrrr, which a repository
// published itself about one package of an ecosystem.
func repositoryAdvisory(ecosystem, ranges string) map[string]any {
	const id = "GHSA-rrrr-rrrr-rrrr"
	return map[string]any{"ghsa_id": id, "severity": "medium", "summary": "summary of " + id, "withdrawn_at": nil,
		"vulnerabilities": []map[string]any{{"package": map[string]string{"ecosystem": ecosystem, "name": "pkg"}, "vulnerable_version_range": ranges}}}
}

// reviewedAs is the record of the advisory database of GitHub for
// GHSA-rrrr-rrrr-rrrr, reviewed under one Go package and one range.
func reviewedAs(pkg, ranges string) string {
	return `{"ghsa_id":"GHSA-rrrr-rrrr-rrrr","type":"reviewed","vulnerabilities":[{"package":{"ecosystem":"go","name":"` + pkg + `"},"vulnerable_version_range":"` + ranges + `"}]}`
}

// published sets the advisories a repository published itself.
func (w *world) published(repo string, advisories ...map[string]any) {
	if advisories == nil {
		advisories = []map[string]any{}
	}
	w.json(repositoryURI(repo), advisories)
}

func osvQuery(name, version string) string {
	return `/osv/v1/query {"version":"` + version + `","package":{"name":"` + name + `","ecosystem":"Go"}}`
}

// goAdvisories publishes the advisories of the Go vulnerability database that
// affect the standard library of one version of Go, and none about its
// toolchain.
func (w *world) goAdvisories(version string, ids ...string) {
	vulns := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		vulns = append(vulns, map[string]any{"id": id, "summary": "summary of " + id})
	}
	w.json(osvQuery("stdlib", version), map[string]any{"vulns": vulns})
	w.text(osvQuery("toolchain", version), "{}")
}

func (w *world) commit(repo, tag, hash string) {
	w.text("/github/repos/"+repo+"/commits/"+tag, hash)
}

// run compares a small repository with this world.
func (w *world) run(files map[string]string, inventory []Entry, now time.Time) (string, int) {
	var out bytes.Buffer
	code := Run(context.Background(), &out, tree(files), inventory, w.sources(""), now)
	return out.String(), code
}

// rowOf returns the line of an entry in a report and the notes below it,
// each with single spaces.
func rowOf(report, name string) string {
	var out []string
	for _, line := range strings.Split(report, "\n") {
		switch {
		case strings.HasPrefix(line, "  "+name+" "):
			out = append(out, strings.Join(strings.Fields(line), " "))
		case len(out) > 0 && strings.HasPrefix(line, "    "):
			out = append(out, strings.Join(strings.Fields(line), " "))
		case len(out) > 0:
			return strings.Join(out, "\n")
		}
	}
	return strings.Join(out, "\n")
}
