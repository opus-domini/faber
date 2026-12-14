package versions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

// Wait is how long a release must be public before it counts as the latest
// stable one.
const Wait = 7 * 24 * time.Hour

// Release is one stable version a source published.
type Release struct {
	Version   string // without the v some sources write before it
	Published time.Time
}

// Answer is what a source says about one package.
type Answer struct {
	// Latest is the version the source marks as its latest stable one.
	Latest string
	// Releases are the stable releases that are not newer than Latest, the
	// newest version first. The list goes down to the first release that
	// has been public for the whole wait, and may stop there.
	Releases []Release
}

// Advisory is a published security advisory.
type Advisory struct {
	ID       string
	Severity string
	Summary  string
}

// Sources are the public services the comparison asks. Each address can be
// replaced, so a test answers in their place.
type Sources struct {
	NPM     string
	GitHub  string
	GoDev   string
	GoProxy string
	// Token is sent to GitHub alone.
	Token  string
	Client *http.Client
}

// Public returns the sources as the world sees them.
func Public(token string) Sources {
	return Sources{
		NPM:     "https://registry.npmjs.org",
		GitHub:  "https://api.github.com",
		GoDev:   "https://go.dev",
		GoProxy: "https://proxy.golang.org",
		Token:   token,
		Client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// errGone is the answer of a source for something it does not have.
var errGone = errors.New("the source does not have it")

var (
	toolchain  = regexp.MustCompile(`^v0\.0\.1-go(\d+\.\d+\.\d+)\.linux-amd64$`)
	majorPath  = regexp.MustCompile(`^(.+)/v(\d+)$`)
	nextLink   = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)
	commitHash = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// Releases asks the source of an entry for its stable releases. ripe is the
// latest moment a release can have been published and count.
func (s Sources) Releases(ctx context.Context, e Entry, ripe time.Time) (Answer, error) {
	switch e.Kind {
	case NPM:
		return s.npm(ctx, e.Package)
	case GitHubRelease:
		return s.github(ctx, e.Package, ripe)
	case GoToolchain:
		return s.goToolchain(ctx, ripe)
	case GoModule:
		return s.goModule(ctx, e.Package, ripe)
	}
	return Answer{}, fmt.Errorf("the inventory names no source for %s", e.Name)
}

// npm reads the versions and the latest tag of a package.
func (s Sources) npm(ctx context.Context, pkg string) (Answer, error) {
	body, _, err := s.get(ctx, s.NPM+"/"+url.PathEscape(pkg), "")
	if err != nil {
		return Answer{}, err
	}
	var doc struct {
		Tags     map[string]string          `json:"dist-tags"`
		Versions map[string]struct{}        `json:"versions"`
		Time     map[string]json.RawMessage `json:"time"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return Answer{}, fmt.Errorf("npm answered for %s with something that is not its document: %w", pkg, err)
	}
	latest := doc.Tags["latest"]
	if !isStable(latest) {
		return Answer{}, fmt.Errorf("npm answered for %s without a stable version under its latest tag", pkg)
	}
	var releases []Release
	for version := range doc.Versions {
		if !isStable(version) || compare(version, latest) > 0 {
			continue
		}
		var published time.Time
		if err := json.Unmarshal(doc.Time[version], &published); err != nil || published.IsZero() {
			return Answer{}, fmt.Errorf("npm answered for %s without the date of %s", pkg, version)
		}
		releases = append(releases, Release{Version: version, Published: published})
	}
	return answer(latest, releases, "npm", pkg)
}

// github reads the release a repository marks as latest and the stable ones
// before it.
func (s Sources) github(ctx context.Context, repo string, ripe time.Time) (Answer, error) {
	type release struct {
		Tag        string    `json:"tag_name"`
		Draft      bool      `json:"draft"`
		Prerelease bool      `json:"prerelease"`
		Published  time.Time `json:"published_at"`
	}
	body, _, err := s.get(ctx, s.GitHub+"/repos/"+repo+"/releases/latest", "")
	if err != nil {
		return Answer{}, err
	}
	var marked release
	if err := json.Unmarshal(body, &marked); err != nil {
		return Answer{}, fmt.Errorf("GitHub answered for %s with something that is not a release: %w", repo, err)
	}
	latest := bare(marked.Tag)
	if !isStable(latest) {
		return Answer{}, fmt.Errorf("GitHub answered for %s without a stable version as its latest release", repo)
	}
	releases := []Release{{Version: latest, Published: marked.Published}}
	next := s.GitHub + "/repos/" + repo + "/releases?per_page=100"
	if !marked.Published.After(ripe) {
		next = ""
	}
	for next != "" {
		body, header, err := s.get(ctx, next, "")
		if err != nil {
			return Answer{}, err
		}
		var page []release
		if err := json.Unmarshal(body, &page); err != nil {
			return Answer{}, fmt.Errorf("GitHub answered for %s with something that is not a list of releases: %w", repo, err)
		}
		found := false
		for _, r := range page {
			version := bare(r.Tag)
			if r.Draft || r.Prerelease || !isStable(version) || compare(version, latest) >= 0 {
				continue
			}
			releases = append(releases, Release{Version: version, Published: r.Published})
			found = found || !r.Published.After(ripe)
		}
		if found {
			break
		}
		next = s.sameHost(header.Get("Link"))
	}
	return answer(latest, releases, "GitHub", repo)
}

// goToolchain reads the newest stable Go and the releases before it. go.dev
// names the current releases, and the Go proxy dates each one.
func (s Sources) goToolchain(ctx context.Context, ripe time.Time) (Answer, error) {
	body, _, err := s.get(ctx, s.GoDev+"/dl/?mode=json", "")
	if err != nil {
		return Answer{}, err
	}
	var current []struct {
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
	}
	if err := json.Unmarshal(body, &current); err != nil {
		return Answer{}, fmt.Errorf("go.dev answered with something that is not its list of releases: %w", err)
	}
	latest := ""
	for _, r := range current {
		version := strings.TrimPrefix(r.Version, "go")
		if r.Stable && isStable(version) && (latest == "" || compare(version, latest) > 0) {
			latest = version
		}
	}
	if latest == "" {
		return Answer{}, errors.New("go.dev answered without a stable release")
	}
	const module = "golang.org/toolchain"
	listed, err := s.proxyList(ctx, module)
	if err != nil {
		return Answer{}, err
	}
	var versions []string
	for _, line := range listed {
		if m := toolchain.FindStringSubmatch(line); m != nil && compare(m[1], latest) <= 0 {
			versions = append(versions, m[1])
		}
	}
	releases, err := s.dated(ctx, versions, ripe, func(version string) string {
		return module + "/@v/v0.0.1-go" + version + ".linux-amd64.info"
	})
	if err != nil {
		return Answer{}, err
	}
	return answer(latest, releases, "the Go proxy", "Go")
}

// goModule reads the stable versions of a module that its newest go.mod does
// not retract. A module that has moved to a path of a newer major version is
// read there too, so that a new major version is not missed.
func (s Sources) goModule(ctx context.Context, path string, ripe time.Time) (Answer, error) {
	var stable []string
	origin := map[string]string{}
	for at, first := path, true; at != ""; at, first = nextMajor(at), false {
		listed, err := s.proxyList(ctx, at)
		if errors.Is(err, errGone) && !first {
			break
		}
		if err != nil {
			return Answer{}, err
		}
		kept, err := s.unretracted(ctx, at, listed)
		if err != nil {
			return Answer{}, err
		}
		if len(kept) == 0 && !first {
			break
		}
		for _, version := range kept {
			origin[version] = at
		}
		stable = append(stable, kept...)
	}
	if len(stable) == 0 {
		return Answer{}, fmt.Errorf("the Go proxy answered for %s without a stable version", path)
	}
	sort.Slice(stable, func(i, j int) bool { return compare(stable[i], stable[j]) > 0 })
	releases, err := s.dated(ctx, stable, ripe, func(version string) string {
		return origin[version] + "/@v/v" + version + ".info"
	})
	if err != nil {
		return Answer{}, err
	}
	return answer(stable[0], releases, "the Go proxy", path)
}

// unretracted returns the stable versions of a module path, without the ones
// that the go.mod of its newest version retracts.
func (s Sources) unretracted(ctx context.Context, path string, listed []string) ([]string, error) {
	var stable []string
	for _, line := range listed {
		if version := bare(line); isStable(version) {
			stable = append(stable, version)
		}
	}
	if len(stable) == 0 {
		return nil, nil
	}
	sort.Slice(stable, func(i, j int) bool { return compare(stable[i], stable[j]) > 0 })
	body, _, err := s.get(ctx, s.GoProxy+"/"+path+"/@v/v"+stable[0]+".mod", "")
	if err != nil {
		return nil, err
	}
	mod, err := modfile.ParseLax(path+"/go.mod", body, nil)
	if err != nil {
		return nil, fmt.Errorf("the Go proxy answered for %s with a go.mod that does not parse: %w", path, err)
	}
	var kept []string
	for _, version := range stable {
		retracted := false
		for _, r := range mod.Retract {
			if semver.Compare("v"+version, r.Low) >= 0 && semver.Compare("v"+version, r.High) <= 0 {
				retracted = true
			}
		}
		if !retracted {
			kept = append(kept, version)
		}
	}
	return kept, nil
}

// proxyList reads the versions the Go proxy lists for a module path.
func (s Sources) proxyList(ctx context.Context, path string) ([]string, error) {
	body, _, err := s.get(ctx, s.GoProxy+"/"+path+"/@v/list", "")
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(body)), nil
}

// dated asks the Go proxy when each version was published, the newest first,
// and stops at the first one that has been public for the whole wait.
func (s Sources) dated(ctx context.Context, versions []string, ripe time.Time, info func(string) string) ([]Release, error) {
	sort.Slice(versions, func(i, j int) bool { return compare(versions[i], versions[j]) > 0 })
	var releases []Release
	for _, version := range versions {
		body, _, err := s.get(ctx, s.GoProxy+"/"+info(version), "")
		if err != nil {
			return nil, err
		}
		var doc struct {
			Time time.Time `json:"Time"`
		}
		if err := json.Unmarshal(body, &doc); err != nil || doc.Time.IsZero() {
			return nil, fmt.Errorf("the Go proxy answered for %s without the date of %s", info(version), version)
		}
		releases = append(releases, Release{Version: version, Published: doc.Time})
		if !doc.Time.After(ripe) {
			break
		}
	}
	return releases, nil
}

// Advisories asks GitHub for the published advisories that affect one
// version of an npm package. A withdrawn advisory is left out.
func (s Sources) Advisories(ctx context.Context, pkg, version string) ([]Advisory, error) {
	var out []Advisory
	next := s.GitHub + "/advisories?ecosystem=npm&per_page=100&affects=" + url.QueryEscape(pkg+"@"+version)
	for next != "" {
		body, header, err := s.get(ctx, next, "")
		if err != nil {
			return nil, err
		}
		var page []struct {
			ID        string  `json:"ghsa_id"`
			Severity  string  `json:"severity"`
			Summary   string  `json:"summary"`
			Withdrawn *string `json:"withdrawn_at"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("GitHub answered for the advisories of %s with something that is not a list: %w", pkg, err)
		}
		for _, a := range page {
			if a.ID == "" {
				return nil, fmt.Errorf("GitHub answered for the advisories of %s with one that has no identifier", pkg)
			}
			if a.Withdrawn == nil {
				out = append(out, Advisory{ID: a.ID, Severity: a.Severity, Summary: a.Summary})
			}
		}
		next = s.sameHost(header.Get("Link"))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Commit asks GitHub which commit a tag of a repository names.
func (s Sources) Commit(ctx context.Context, repo, tag string) (string, error) {
	body, _, err := s.get(ctx, s.GitHub+"/repos/"+repo+"/commits/"+url.PathEscape(tag), "application/vnd.github.sha")
	if err != nil {
		return "", err
	}
	commit := strings.TrimSpace(string(body))
	if !commitHash.MatchString(commit) {
		return "", fmt.Errorf("GitHub answered for the tag %s of %s with something that is not a commit", tag, repo)
	}
	return commit, nil
}

// get reads one address. It asks a second time after a failure of the
// network or of the server, and never after an answer that says no.
func (s Sources) get(ctx context.Context, address, accept string) ([]byte, http.Header, error) {
	body, header, retry, err := s.once(ctx, address, accept)
	if err != nil && retry {
		body, header, _, err = s.once(ctx, address, accept)
	}
	return body, header, err
}

func (s Sources) once(ctx context.Context, address, accept string) (body []byte, header http.Header, retry bool, err error) {
	where := strings.SplitN(address, "?", 2)[0]
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return nil, nil, false, fmt.Errorf("%s: %w", where, err)
	}
	req.Header.Set("User-Agent", "versions-check")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if s.Token != "" && strings.HasPrefix(address, s.GitHub+"/") {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, nil, true, fmt.Errorf("%s gave no answer: %w", where, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err = io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, nil, true, fmt.Errorf("%s stopped in the middle of its answer: %w", where, err)
	}
	switch {
	case resp.StatusCode == http.StatusOK:
		return body, resp.Header, false, nil
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return nil, nil, false, fmt.Errorf("%s answered %d: %w", where, resp.StatusCode, errGone)
	case resp.Header.Get("X-RateLimit-Remaining") == "0":
		return nil, nil, false, fmt.Errorf("%s answered %d: the rate limit of the API is used up", where, resp.StatusCode)
	case resp.StatusCode == http.StatusUnauthorized && s.Token != "":
		return nil, nil, false, fmt.Errorf("%s answered %d: it rejected the token of GH_TOKEN or GITHUB_TOKEN", where, resp.StatusCode)
	}
	return nil, nil, resp.StatusCode >= 500, fmt.Errorf("%s answered %d", where, resp.StatusCode)
}

// sameHost returns the next page a Link header names, when GitHub serves it.
// A link to another host is not followed, so the token goes nowhere else.
func (s Sources) sameHost(link string) string {
	m := nextLink.FindStringSubmatch(link)
	if m == nil || !strings.HasPrefix(m[1], s.GitHub+"/") {
		return ""
	}
	return m[1]
}

// answer orders the releases and refuses a list that leaves the latest out.
func answer(latest string, releases []Release, source, pkg string) (Answer, error) {
	sort.Slice(releases, func(i, j int) bool { return compare(releases[i].Version, releases[j].Version) > 0 })
	if len(releases) == 0 || releases[0].Version != latest {
		return Answer{}, fmt.Errorf("%s answered for %s without the date of %s, its latest stable version", source, pkg, latest)
	}
	return Answer{Latest: latest, Releases: releases}, nil
}

// nextMajor is the path a module takes for its next major version. A path
// of gopkg.in follows another rule and is left alone.
func nextMajor(path string) string {
	if strings.HasPrefix(path, "gopkg.in/") {
		return ""
	}
	if m := majorPath.FindStringSubmatch(path); m != nil {
		var n int
		if _, err := fmt.Sscanf(m[2], "%d", &n); err != nil {
			return ""
		}
		return fmt.Sprintf("%s/v%d", m[1], n+1)
	}
	return path + "/v2"
}

// isStable reports whether a version has three parts and nothing after them.
func isStable(version string) bool {
	v := "v" + version
	return semver.IsValid(v) && semver.Canonical(v) == v && semver.Prerelease(v) == "" && semver.Build(v) == ""
}

// compare orders two versions written without a v.
func compare(a, b string) int { return semver.Compare("v"+a, "v"+b) }
