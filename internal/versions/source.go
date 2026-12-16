package versions

import (
	"bytes"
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
	// Urgent is a security release, which counts at once.
	Urgent bool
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

// Advisory is a published security advisory, or a report that a release is
// malware.
type Advisory struct {
	ID       string
	Severity string
	Summary  string
}

// Sources are the public services the comparison asks. Each address can be
// replaced, so a test answers in their place.
type Sources struct {
	NPM     string
	Node    string
	GitHub  string
	GoDev   string
	GoProxy string
	OSV     string
	// Token is sent to GitHub alone.
	Token  string
	Client *http.Client
}

// Public returns the sources as the world sees them.
func Public(token string) Sources {
	return Sources{
		NPM:     "https://registry.npmjs.org",
		Node:    "https://nodejs.org",
		GitHub:  "https://api.github.com",
		GoDev:   "https://go.dev",
		GoProxy: "https://proxy.golang.org",
		OSV:     "https://api.osv.dev",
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
	// bound is one bound of a range of versions an advisory writes, and glue
	// what may stand between two bounds.
	bound = regexp.MustCompile(`(>=|<=|>|<|=)?\s*v?(\d+(?:\.\d+){0,2}(?:-[0-9A-Za-z.]+)?)(\+)?`)
	glue  = regexp.MustCompile(`^[\s,&]*$`)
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
	case Node:
		return s.node(ctx)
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

// Declared reads the version one version of an npm package declares for one
// of its dependencies.
func (s Sources) Declared(ctx context.Context, pkg, version, dependency string) (string, error) {
	body, _, err := s.get(ctx, s.NPM+"/"+url.PathEscape(pkg)+"/"+url.PathEscape(version), "")
	if err != nil {
		return "", err
	}
	var doc struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", fmt.Errorf("npm answered for %s %s with something that is not its document: %w", pkg, version, err)
	}
	declared := declaredVersion(doc.Dependencies[dependency])
	if !isStable(declared) {
		return "", fmt.Errorf("npm answered that %s %s declares no exact version of %s", pkg, version, dependency)
	}
	return declared, nil
}

// node reads the index of the releases of Node. The newest version without a
// prerelease tag is the latest stable one, which may be a Current line rather
// than an LTS one, and a release the index flags as a security release counts
// at once.
func (s Sources) node(ctx context.Context) (Answer, error) {
	body, _, err := s.get(ctx, s.Node+"/dist/index.json", "")
	if err != nil {
		return Answer{}, err
	}
	var index []struct {
		Version  string `json:"version"`
		Date     string `json:"date"`
		Security bool   `json:"security"`
	}
	if err := json.Unmarshal(body, &index); err != nil {
		return Answer{}, fmt.Errorf("nodejs.org answered with something that is not its index of releases: %w", err)
	}
	latest := ""
	var releases []Release
	for _, r := range index {
		version := bare(r.Version)
		if !isStable(version) {
			continue
		}
		published, err := time.Parse(time.DateOnly, r.Date)
		if err != nil {
			return Answer{}, fmt.Errorf("nodejs.org answered without the date of %s", version)
		}
		releases = append(releases, Release{Version: version, Published: published, Urgent: r.Security})
		if latest == "" || compare(version, latest) > 0 {
			latest = version
		}
	}
	if latest == "" {
		return Answer{}, errors.New("nodejs.org answered without a stable release")
	}
	return answer(latest, releases, "nodejs.org", "Node")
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

// Advisories asks the advisory database of GitHub for the advisories that
// affect one version of a package: the reviewed ones and the reports of
// malware. ecosystem is npm, go or actions, as the database names them. A
// withdrawn advisory is left out.
func (s Sources) Advisories(ctx context.Context, ecosystem, pkg, version string) ([]Advisory, error) {
	var out []Advisory
	for _, kind := range []string{"reviewed", "malware"} {
		next := s.GitHub + "/advisories?ecosystem=" + ecosystem + "&type=" + kind + "&per_page=100&affects=" + url.QueryEscape(pkg+"@"+version)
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
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// GoAdvisories asks OSV for the advisories of the Go vulnerability database
// that affect one version of Go: its standard library and its toolchain. The
// advisory database of GitHub has neither. A withdrawn advisory is left out.
func (s Sources) GoAdvisories(ctx context.Context, version string) ([]Advisory, error) {
	type query struct {
		Version string `json:"version"`
		Package struct {
			Name      string `json:"name"`
			Ecosystem string `json:"ecosystem"`
		} `json:"package"`
		PageToken string `json:"page_token,omitempty"`
	}
	var out []Advisory
	for _, name := range []string{"stdlib", "toolchain"} {
		q := query{Version: version}
		q.Package.Name, q.Package.Ecosystem = name, "Go"
		for {
			payload, err := json.Marshal(q)
			if err != nil {
				return nil, err
			}
			body, err := s.post(ctx, s.OSV+"/v1/query", payload)
			if err != nil {
				return nil, err
			}
			var page struct {
				Vulns []struct {
					ID        string  `json:"id"`
					Summary   string  `json:"summary"`
					Withdrawn *string `json:"withdrawn"`
				} `json:"vulns"`
				Next string `json:"next_page_token"`
			}
			if err := json.Unmarshal(body, &page); err != nil {
				return nil, fmt.Errorf("OSV answered for the advisories of Go %s with something that is not a list: %w", version, err)
			}
			for _, v := range page.Vulns {
				if v.ID == "" {
					return nil, fmt.Errorf("OSV answered for the advisories of Go %s with one that has no identifier", version)
				}
				if v.Withdrawn == nil {
					out = append(out, Advisory{ID: v.ID, Summary: v.Summary})
				}
			}
			if page.Next == "" {
				break
			}
			q.PageToken = page.Next
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Published is an advisory a repository published itself, with the range of
// versions it writes for each affected package of the ecosystem asked for.
type Published struct {
	Advisory
	Ranges []string
}

// RepositoryAdvisories asks GitHub for the advisories a repository published
// itself about packages of one ecosystem, or of none named. GitHub reviews
// only some of them into its advisory database. A withdrawn advisory is left
// out.
func (s Sources) RepositoryAdvisories(ctx context.Context, repo, ecosystem string) ([]Published, error) {
	var out []Published
	next := s.GitHub + "/repos/" + repo + "/security-advisories?state=published&per_page=100"
	for next != "" {
		body, header, err := s.get(ctx, next, "")
		if err != nil {
			return nil, err
		}
		var page []struct {
			ID              string  `json:"ghsa_id"`
			Severity        string  `json:"severity"`
			Summary         string  `json:"summary"`
			Withdrawn       *string `json:"withdrawn_at"`
			Vulnerabilities []struct {
				Package struct {
					Ecosystem string `json:"ecosystem"`
				} `json:"package"`
				Range string `json:"vulnerable_version_range"`
			} `json:"vulnerabilities"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("GitHub answered for the advisories of %s with something that is not a list: %w", repo, err)
		}
		for _, a := range page {
			if a.ID == "" {
				return nil, fmt.Errorf("GitHub answered for the advisories of %s with one that has no identifier", repo)
			}
			p := Published{Advisory: Advisory{ID: a.ID, Severity: a.Severity, Summary: a.Summary}}
			for _, v := range a.Vulnerabilities {
				if e := strings.TrimSpace(v.Package.Ecosystem); e == "" || strings.EqualFold(e, ecosystem) {
					p.Ranges = append(p.Ranges, v.Range)
				}
			}
			if a.Withdrawn == nil && len(p.Ranges) > 0 {
				out = append(out, p)
			}
		}
		next = s.sameHost(header.Get("Link"))
	}
	return out, nil
}

// Affects reports whether an advisory a repository published affects a
// version. A range that cannot be read counts as every version, so no
// advisory is dropped for the way it is written.
func (p Published) Affects(version string) bool {
	for _, r := range p.Ranges {
		if in, ok := inRange(version, r); in || !ok {
			return true
		}
	}
	return false
}

// Review is what the advisory database of GitHub holds for an advisory:
// whether it reviewed it, as an advisory or as malware, and the packages of
// one ecosystem it names, each with its range.
type Review struct {
	Reviewed bool
	Packages []string
	Published
}

// Review asks the advisory database of GitHub for an advisory. One it does
// not hold is not reviewed.
func (s Sources) Review(ctx context.Context, id, ecosystem string) (Review, error) {
	body, _, err := s.get(ctx, s.GitHub+"/advisories/"+url.PathEscape(id), "")
	if errors.Is(err, errGone) {
		return Review{}, nil
	}
	if err != nil {
		return Review{}, err
	}
	var doc struct {
		Type            string `json:"type"`
		Vulnerabilities []struct {
			Package struct {
				Ecosystem string `json:"ecosystem"`
				Name      string `json:"name"`
			} `json:"package"`
			Range string `json:"vulnerable_version_range"`
		} `json:"vulnerabilities"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return Review{}, fmt.Errorf("GitHub answered for the advisory %s with something that is not an advisory: %w", id, err)
	}
	r := Review{Reviewed: doc.Type == "reviewed" || doc.Type == "malware"}
	for _, v := range doc.Vulnerabilities {
		if strings.EqualFold(v.Package.Ecosystem, ecosystem) {
			r.Packages = append(r.Packages, v.Package.Name)
			r.Ranges = append(r.Ranges, v.Range)
		}
	}
	return r, nil
}

// inRange reports whether a version is in a range of versions as a repository
// writes it for an advisory: bounds such as >= 2.14.0, <1.24, = 1.26.0,
// v1.23.0 or 8+, which all hold, apart or joined by commas or &&. ok is false
// when the range cannot be read.
func inRange(version, ranges string) (in, ok bool) {
	matches := bound.FindAllStringSubmatchIndex(ranges, -1)
	if len(matches) == 0 {
		return false, false
	}
	in, last := true, 0
	for _, m := range matches {
		if !glue.MatchString(ranges[last:m[0]]) {
			return false, false
		}
		last = m[1]
		op, limit, read := boundAt(ranges, m)
		if !read {
			return false, false
		}
		in = in && holds(op, semver.Compare("v"+version, limit))
	}
	if !glue.MatchString(ranges[last:]) {
		return false, false
	}
	return in, true
}

// boundAt reads the operator and the version of one bound that bound
// matched. A version alone means that version, and 8+ means >= 8.
func boundAt(ranges string, m []int) (op, limit string, ok bool) {
	limit = "v" + ranges[m[4]:m[5]]
	if m[2] >= 0 {
		op = ranges[m[2]:m[3]]
	}
	if m[6] >= 0 {
		if op != "" {
			return "", "", false
		}
		op = ">="
	}
	return op, limit, semver.IsValid(limit)
}

// holds reports whether a comparison of a version with a bound satisfies
// the operator of the bound.
func holds(op string, c int) bool {
	switch op {
	case ">=":
		return c >= 0
	case ">":
		return c > 0
	case "<=":
		return c <= 0
	case "<":
		return c < 0
	}
	return c == 0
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
	body, header, retry, err := s.once(ctx, address, accept, nil)
	if err != nil && retry {
		body, header, _, err = s.once(ctx, address, accept, nil)
	}
	return body, header, err
}

// post sends a query in JSON to one address and reads the answer, with the
// same second attempt as get.
func (s Sources) post(ctx context.Context, address string, payload []byte) ([]byte, error) {
	body, _, retry, err := s.once(ctx, address, "", payload)
	if err != nil && retry {
		body, _, _, err = s.once(ctx, address, "", payload)
	}
	return body, err
}

// once asks one address once: a GET, or a POST of payload when there is one.
func (s Sources) once(ctx context.Context, address, accept string, payload []byte) (body []byte, header http.Header, retry bool, err error) {
	where := strings.SplitN(address, "?", 2)[0]
	method, content := http.MethodGet, io.Reader(http.NoBody)
	if payload != nil {
		method, content = http.MethodPost, bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, address, content)
	if err != nil {
		return nil, nil, false, fmt.Errorf("%s: %w", where, err)
	}
	req.Header.Set("User-Agent", "versions-check")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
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
	if resp.StatusCode == http.StatusOK {
		return body, resp.Header, false, nil
	}
	retry, err = s.refusal(where, resp)
	return nil, nil, retry, err
}

// refusal says why a source answered with something else than its data, and
// whether a second request could get it: only a server error can.
func (s Sources) refusal(where string, resp *http.Response) (retry bool, err error) {
	spent := resp.Header.Get("X-RateLimit-Remaining") == "0"
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return false, fmt.Errorf("%s answered %d: %w", where, resp.StatusCode, errGone)
	case spent && s.Token == "":
		return false, fmt.Errorf("%s answered %d: the rate limit of the API is used up. Without a token GitHub answers 60 requests an hour, fewer than a comparison makes, so set GH_TOKEN", where, resp.StatusCode)
	case spent:
		return false, fmt.Errorf("%s answered %d: the rate limit of the API is used up", where, resp.StatusCode)
	case resp.StatusCode == http.StatusUnauthorized && s.Token != "":
		return false, fmt.Errorf("%s answered %d: it rejected the token of GH_TOKEN or GITHUB_TOKEN", where, resp.StatusCode)
	}
	return resp.StatusCode >= 500, fmt.Errorf("%s answered %d", where, resp.StatusCode)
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
