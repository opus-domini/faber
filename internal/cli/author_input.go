package cli

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/opus-domini/faber/internal/markdown"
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
		if group.Name() == adrKind || group.Name() == docsRole {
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
  exclude      excluded operations, targets, IDs or paths. Use [] for none.

Each grant names op and target. Include path for another file, and links
for all affected relations in order. Each link has relation and id.

Use --input - with --dry-run to write nothing. Use --save instead for a new
private archive in a prepared workspace.
Compare the entire proposal with the original request, including the
generated IDs and links. Keep the review reference separately.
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
	if d.Kind == docsRole {
		return "<path>"
	}
	return "<id>"
}

func newAuthorEditCmd(d authorDomain) *cobra.Command {
	var a authorArgs
	cmd := &cobra.Command{
		Use: "edit " + d.operand(), Short: "Propose or apply a reviewed change to " + d.Kind,
		Long: strings.TrimSpace(d.Help + "\n\n" + fmt.Sprintf(authorHelp, d.Role)), Example: d.Example, Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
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
	f.StringVar(&a.save, "save", "", "Save privately in .work/tmp/<fresh-name>/proposal.json")
	addReviewedFlags(cmd, &a)
	return cmd
}

func addReviewedFlags(cmd *cobra.Command, a *authorArgs) {
	cmd.Flags().StringVar(&a.from, "from", "", "Read the complete proposal from - or its saved project-relative file")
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
		return inputError("input", "Use --input - and --scope with exactly one of --dry-run or --save <file>.")
	}
	return nil
}

func readAuthorStdin(in io.Reader, field string, limit int) ([]byte, error) {
	if isTerminal(in) {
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

func (d authorDomain) checkScope(scope authorScope) error {
	if d.Role == "" || scope.Role != d.Role {
		return inputError("scope.role", "This command requires the "+d.Role+" role. A role declaration cannot establish authority.")
	}
	if !authorLabel(scope.Origin) || markdown.EmptyInline(scope.Origin) || !authorPath(scope.Destination) || len(scope.Required) == 0 || scope.Exclude == nil {
		return inputError("scope", "Supply an origin, role, project-relative destination, required effects and an explicit exclude list.")
	}
	return scope.validatePermissions()
}

func (scope authorScope) validatePermissions() error {
	for _, list := range [][]authorPermission{scope.Required, scope.Permitted} {
		for _, p := range list {
			if !authorLabel(p.Op) || !authorLabel(p.Target) || p.Path != "" && !authorPath(p.Path) {
				return inputError("scope.required", "Name the exact operation, target and any additional destination.")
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
	allowed := slices.Concat(s.Required, s.Permitted)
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

func (s authorScope) excluded(e authorEffect) bool {
	for _, name := range s.Exclude {
		if name == e.Op || name == e.Target || name == e.ID || name == e.Path || e.changesCatalogField(name) {
			return true
		}
		if slices.ContainsFunc(e.Links, func(link authorLink) bool { return link.ID == name || link.Relation == name }) {
			return true
		}
	}
	return false
}

func (s authorScope) permission(allowed []authorPermission, used []bool, e authorEffect) (int, error) {
	for i, p := range allowed {
		path := p.Path
		if path == "" {
			path = s.Destination
		}
		if used[i] || p.Op != e.Op || p.Target != e.Target || path != e.Path ||
			!slices.Equal(p.Links, e.Links) {
			continue
		}
		return i, nil
	}
	return -1, inputError("scope", "An operation, target, link or destination differs from the authorized effects.")
}
