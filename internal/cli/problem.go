package cli

import (
	"strings"
	"unicode"

	"github.com/opus-domini/faber/pkg/faber"
)

const badInput = "invalid_input"

// problem says which part of a call or of the project stopped a command.
type problem struct {
	Reason  string   `json:"reason"`
	Field   string   `json:"field,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Detail  string   `json:"-"`
}

func (p *problem) Error() string {
	return strings.TrimSpace(p.Field + " " + p.Reason + " — " + p.Detail)
}

func (p *problem) Unwrap() error {
	if p.Reason == badInput {
		return faber.ErrUsage
	}
	return nil
}

func inputError(field, why string) *problem {
	return &problem{Reason: badInput, Field: field, Detail: why}
}

// Never reflect an arbitrary payload as a field name.
func diagnosticLabel(s string) string {
	if len(s) > 512 || strings.IndexFunc(s, unicode.IsControl) >= 0 || strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, unicode.Bidi_Control) }) {
		return "[omitted]"
	}
	return s
}
