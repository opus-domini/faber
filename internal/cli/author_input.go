package cli

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

const (
	authorVersion       = 1
	authorInputLimit    = 1 << 20
	authorScopeLimit    = 64 << 10
	authorProposalLimit = 4 << 20
	authorReceiptLimit  = 64 << 10
	authorRecoveryLimit = 4 << 20
	authorOperations    = 128
	authorDepth         = 8
)

type authorBounds struct {
	Version       int `json:"version"`
	InputBytes    int `json:"input_bytes"`
	ScopeBytes    int `json:"scope_bytes"`
	Operations    int `json:"operations"`
	Depth         int `json:"depth"`
	ProposalBytes int `json:"proposal_bytes"`
	ReceiptBytes  int `json:"receipt_bytes"`
	RecoveryBytes int `json:"recovery_bytes"`
}

func authorLimits() authorBounds {
	return authorBounds{authorVersion, authorInputLimit, authorScopeLimit, authorOperations, authorDepth, authorProposalLimit, authorReceiptLimit, authorRecoveryLimit}
}

type authorArgs struct {
	input, scope, save, from, review string
	dryRun                           bool
}

// Keep the first value intact. A second scope, project, review reference
// or exit status must never silently replace the one already supplied.
type singleFlag struct {
	pflag.Value
	flag *pflag.Flag
}

func (v singleFlag) Set(value string) error {
	if v.flag.Changed {
		return inputError(v.flag.Name, "Supply this flag only once.")
	}
	return v.Value.Set(value)
}

func guardAuthorFlags(root *cobra.Command) {
	wrap := func(f *pflag.Flag) {
		if f.Value.Type() == "string" || f.Value.Type() == "bool" {
			f.Value = singleFlag{f.Value, f}
		}
	}
	wrap(root.PersistentFlags().Lookup("dir"))
	for _, group := range root.Commands() {
		_, record := recordHelp[group.Name()]
		if record || group.Name() == previewRole || group.Name() == docsRole || group.Name() == challengeRole {
			for _, cmd := range group.Commands() {
				cmd.Flags().VisitAll(wrap)
			}
		}
	}
}

const authorHelp = `Fix the scope before preparing input. Use --scope with a JSON object.

  origin       source of the instruction, without private data
  role         %s
  destination  exact project-relative path
  required     one grant per required effect
  permitted    optional additional grants, each usable once
  exclude      excluded operations, targets, IDs (even in selectors) or paths. Use [] for none.

Each grant names op and target. Include path for another file, selector
for every nested key, and links for all affected relations in order.
Each link has relation and id. Use @name for a newly allocated ID
when the operation accepts aliases. The generated list in version --json
names effects to grant separately. Never put them in the input array.

Use --input - with --dry-run to write nothing. %s
Compare the entire proposal with the original request, including
selectors, generated IDs and links. Keep the review reference separately.
Apply the complete JSON with --from and --review
only after authorization. Never reconstruct it from the two digests.
The entire writer response with type "receipt" is the --receipt value.
Omit --receipt when the writer returned no receipt.
Retain the writer exit code separately from its receipt. Reconcile even
after a lost reply. Use --writer-status terminated only for a confirmed
end with a lost code. Use unknown if the writer could still publish.

Use --json for direct transport. Version 1 accepts 128 operations in 1 MiB
of strict UTF-8 JSON, eight container levels and a 64 KiB scope. Proposal
and recovery each allow 4 MiB. The receipt allows 64 KiB. Check version
--json for the installed limits and supported operations.`

func (d authorDomain) operand() string {
	if d.Kind == docsRole || d.Kind == previewRole {
		return "<path>"
	}
	return "<id>"
}

func newAuthorEditCmd(d authorDomain) *cobra.Command {
	var a authorArgs
	archive := "Use --save instead for a new private archive in a prepared workspace."
	if d.Role == spec.Review {
		archive = "Keep the review proposal outside the checkout. Only review.md may change."
	}
	cmd := &cobra.Command{
		Use: "edit " + d.operand(), Short: "Propose or apply a reviewed change to " + d.Kind,
		Long: strings.TrimSpace(d.Help + "\n\n" + fmt.Sprintf(authorHelp, d.Role, archive)), Example: d.Example, Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			if d.Role == spec.Review && a.from != "" && a.from != "-" {
				return inputError("from", "Only stdin can supply a review proposal. Use --from -.")
			}
			if err := a.validate(cmd); err != nil {
				return err
			}
			return runAuthorEdit(cmd, d, args[0], a)
		},
	}
	f := cmd.Flags()
	f.StringVar(&a.input, "input", "", "Read a nonempty JSON array from stdin with -")
	f.StringVar(&a.scope, "scope", "", "Independent JSON scope with origin, role, destination, required effects and exclusions")
	f.BoolVar(&a.dryRun, "dry-run", false, "Return the complete proposal without writing")
	if d.Role != spec.Review {
		f.StringVar(&a.save, "save", "", "Save privately in .work/tmp/<fresh-name>/proposal.json")
	}
	addReviewedFlags(cmd, &a, d.Role)
	return cmd
}

func addReviewedFlags(cmd *cobra.Command, a *authorArgs, role string) {
	from := "Read the complete proposal from -"
	if role != spec.Review {
		from += " or its saved project-relative file"
	}
	cmd.Flags().StringVar(&a.from, "from", "", from)
	cmd.Flags().StringVar(&a.review, "review", "", "Independent review reference retained during inspection")
}

func (a authorArgs) validate(cmd *cobra.Command) error {
	changed := cmd.Flags().Changed
	if changed("from") || changed("review") {
		if a.from == "" || a.review == "" || changed("input") || changed("scope") || changed("dry-run") || changed("save") {
			return inputError("from", "Apply only with --from and the independently retained --review reference.")
		}
		return nil
	}
	if a.input != "-" || a.scope == "" || changed("dry-run") == changed("save") || a.dryRun == (a.save != "") {
		if cmd.Flags().Lookup("save") == nil {
			return inputError("input", "Use --input - and --scope with --dry-run. Only review.md may change.")
		}
		return inputError("input", "Use --input - and --scope with exactly one of --dry-run or --save <file>.")
	}
	return nil
}

func readAuthorStdin(in io.Reader, field string, limit int) ([]byte, error) {
	if f, ok := in.(*os.File); ok && isCharDevice(f) {
		return nil, inputError(field, "Supply the complete JSON through a pipe.")
	}
	data, err := io.ReadAll(io.LimitReader(in, int64(limit)+1))
	if err != nil {
		return nil, inputError(field, "Could not read the complete JSON.")
	}
	if len(data) > limit {
		return nil, authorLimitError(field, limit)
	}
	return data, nil
}

func authorLimitError(field string, limit int) error {
	return inputError(field, fmt.Sprintf("The %s exceeds %d bytes. Reduce the batch or inspect the original Markdown.", field, limit))
}

// jsontext rejects duplicate decoded keys, invalid UTF-8 and unpaired
// surrogates. Require a single value and never interpret null as an omission.
func validateAuthorJSON(data []byte, field string, first jsontext.Kind) error {
	d := jsontext.NewDecoder(bytes.NewReader(data))
	if token, err := d.ReadToken(); err != nil || token.Kind() != first {
		return inputError(field, "Supply one JSON scope object and a nonempty array of operation objects.")
	}
	count := 0
	for d.StackDepth() > 0 {
		if first == '[' && d.StackDepth() == 1 && d.PeekKind() != ']' {
			count++
			if count > authorOperations || d.PeekKind() != '{' {
				return inputError(field, "Supply at most 128 operation objects.")
			}
		}
		token, err := d.ReadToken()
		if err != nil || token.Kind() == 'n' || d.StackDepth() > authorDepth {
			return inputError(field, "Use strict UTF-8 JSON, unique keys, no nulls and at most eight container levels.")
		}
	}
	if _, err := d.ReadToken(); !errors.Is(err, io.EOF) || first == '[' && count == 0 {
		return inputError(field, "Supply a single complete value and at least one operation.")
	}
	return nil
}

func parseAuthorScope(raw string) (authorScope, error) {
	var scope authorScope
	if len(raw) > authorScopeLimit {
		return scope, authorLimitError("scope", authorScopeLimit)
	}
	if err := validateAuthorJSON([]byte(raw), "scope", '{'); err != nil {
		return scope, err
	}
	if err := json.Unmarshal([]byte(raw), &scope, json.RejectUnknownMembers(true)); err != nil {
		return scope, inputError("scope", "Check the names and types of all scope fields.")
	}
	return scope, nil
}

func (d authorDomain) checkScope(id string, scope authorScope) error {
	if d.Role == "" || scope.Role != d.Role {
		return inputError("scope.role", "This command requires the "+d.Role+" role. A role declaration cannot establish authority.")
	}
	if !authorLabel(scope.Origin) || markdown.EmptyInline(scope.Origin) || !authorPath(scope.Destination) || len(scope.Required) == 0 || scope.Exclude == nil {
		return inputError("scope", "Supply an origin, role, project-relative destination, required effects and an explicit exclude list.")
	}
	if slices.Contains(recordKinds, d.Kind) {
		record := spec.Record{ID: id, Kind: d.Kind}
		if !record.Valid() || scope.Destination != record.Path() {
			return inputError("scope.destination", "Supply the exact dated ID and corresponding record path.")
		}
	}
	return scope.validatePermissions()
}

func (scope authorScope) validatePermissions() error {
	for _, list := range [][]authorPermission{scope.Required, scope.Permitted} {
		for _, p := range list {
			if !authorLabel(p.Op) || !authorLabel(p.Target) || p.Path != "" && !authorPath(p.Path) {
				return inputError("scope.required", "Name the exact operation, target and any additional destination.")
			}
			if scope.Role == spec.Requirements && p.Op == textOperation {
				if p.Exact == nil || *p.Exact == "" {
					return inputError("scope.exact", "Copy the authorized replacement into exact on each replace-text grant before preparing new.")
				}
			} else if p.Exact != nil {
				return inputError("scope.exact", "Use exact only on requirements replace-text grants.")
			}
		}
	}
	for _, name := range scope.Exclude {
		if !authorLabel(name) {
			return inputError("scope.exclude", "Name each excluded operation or target explicitly.")
		}
	}
	return nil
}

func authorLabel(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0 && !strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, unicode.Bidi_Control) })
}

func authorPath(s string) bool {
	return authorLabel(s) && fs.ValidPath(s) && s != "." && !strings.Contains(s, `\`)
}

// Match a multiset. Two requests for the same family require two grants.
// Optional grants never count toward a required effect.
func (s authorScope) authorize(files []authorFile, effects []authorEffect) error {
	allowed, err := s.resolvePermissions(effects)
	if err != nil {
		return err
	}
	used := make([]bool, len(allowed))
	paths := map[string]bool{}
	for _, file := range files {
		if file.Create && !slices.ContainsFunc(effects, func(e authorEffect) bool {
			return e.Path == file.Path && e.Op == "create"
		}) {
			return inputError("scope", "Each new file requires an explicit create effect.")
		}
		paths[file.Path] = false
	}
	for _, effect := range effects {
		if _, ok := paths[effect.Path]; !ok || s.excluded(effect) {
			return inputError("scope", "An effect is excluded or names an unexpected path.")
		}
		i, err := s.permission(allowed, used, effect)
		if err != nil {
			return err
		}
		used[i] = true
		paths[effect.Path] = true
	}
	if !paths[s.Destination] || slices.Contains(used[:len(s.Required)], false) {
		return inputError("scope.required", "A required effect is missing at the authorized destination.")
	}
	for _, covered := range paths {
		if !covered {
			return inputError("scope", "Every changed file needs its own authorized effect.")
		}
	}
	return nil
}

// A request can refer to a generated subject without predicting its ID.
// Resolve aliases from the reviewed allocation, never from the input alone.
func (s authorScope) resolvePermissions(effects []authorEffect) ([]authorPermission, error) {
	aliases := map[string]string{}
	for _, e := range effects {
		if e.As != "" {
			if e.ID == "" || aliases[e.As] != "" {
				return nil, inputError("scope", "Expected a unique local name for each generated ID.")
			}
			aliases[e.As] = e.ID
		}
	}
	allowed := slices.Concat(s.Required, s.Permitted)
	for i, p := range allowed {
		if alias, ok := strings.CutPrefix(p.Target, "@"); ok && p.Op == addResponseOp {
			if aliases[alias] == "" {
				return nil, inputError("scope", "Unknown local name for a risk.")
			}
			allowed[i].Target = aliases[alias]
		}
		if alias, ok := strings.CutPrefix(p.Selector["parent"], "@"); ok {
			if aliases[alias] == "" {
				return nil, inputError("scope", "Unknown local name in an authorized parent.")
			}
			allowed[i].Selector = maps.Clone(p.Selector)
			allowed[i].Selector["parent"] = aliases[alias]
		}
		allowed[i].Links = slices.Clone(p.Links)
		for j, l := range p.Links {
			if alias, ok := strings.CutPrefix(l.ID, "@"); ok {
				if aliases[alias] == "" {
					return nil, inputError("scope", "Unknown local name in an authorized link.")
				}
				allowed[i].Links[j].ID = aliases[alias]
			}
		}
	}
	return allowed, nil
}

func (s authorScope) excluded(e authorEffect) bool {
	for _, name := range s.Exclude {
		if name == e.Op || name == e.Target || name == e.ID || name == e.Path || e.As != "" && name == "@"+e.As || e.changesCatalogField(name) {
			return true
		}
		// Only address-bearing selectors are IDs. A literal table cell
		// or response text can happen to contain the same string.
		for _, key := range []string{roundKey, "parent", "before", "after", "item"} {
			if e.Selector[key] == name {
				return true
			}
		}
		if slices.ContainsFunc(e.Links, func(link authorLink) bool { return link.ID == name || link.Relation == name }) {
			return true
		}
	}
	return false
}

func (s authorScope) permission(allowed []authorPermission, used []bool, e authorEffect) (int, error) {
	textMismatch := false
	for i, p := range allowed {
		path := p.Path
		if path == "" {
			path = s.Destination
		}
		if used[i] || p.Op != e.Op || p.Target != e.Target || path != e.Path ||
			!maps.Equal(p.Selector, e.Selector) || !slices.Equal(p.Links, e.Links) {
			continue
		}
		if p.Exact != nil {
			change, ok := e.Details.(spec.RequirementChange)
			if !ok || change.New != *p.Exact {
				textMismatch = true
				continue
			}
		}
		return i, nil
	}
	if textMismatch {
		return -1, inputError("scope.exact", "The replacement for "+e.Target+" differs from the authorized text. Compare new with the original wording, including punctuation and spaces.")
	}
	return -1, inputError("scope", "An operation, target, selector, link or destination differs from the authorized effects.")
}
