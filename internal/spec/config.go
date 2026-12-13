// Package spec validates the languages used for project records.
package spec

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/opus-domini/faber/pkg/faber"
)

// DefaultLang selects English when a repository omits its language.
const DefaultLang = "en"

var langTagRe = regexp.MustCompile(`^[a-zA-Z]{2,3}(?:-[a-zA-Z0-9]{2,8})*$`)

// NormalizeLang trims whitespace and canonicalizes BCP-47 tag casing
// (lowercase primary language subtag, title-case 4-letter script, uppercase 2-letter region).
func NormalizeLang(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "-")
	parts[0] = strings.ToLower(parts[0])
	for i := 1; i < len(parts); i++ {
		p := parts[i]
		switch {
		case len(p) == 2 && isASCIIAlpha(p):
			parts[i] = strings.ToUpper(p)
		case i == 1 && len(p) == 4 && isASCIIAlpha(p):
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		default:
			parts[i] = strings.ToLower(p)
		}
	}
	return strings.Join(parts, "-")
}

// ValidateLang verifies that s is a valid BCP-47 language tag (e.g. en, pt-BR, es).
func ValidateLang(s string) error {
	if s == "" {
		return fmt.Errorf("%w: language tag is required (expected BCP-47, e.g. en, pt-BR)", faber.ErrUsage)
	}
	if !langTagRe.MatchString(s) {
		return fmt.Errorf("%w: invalid BCP-47 language tag %q (expected e.g. en, pt-BR, es)", faber.ErrUsage, s)
	}
	return nil
}

func isASCIIAlpha(s string) bool {
	for i := range len(s) {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return len(s) > 0
}

// TemplateLanguage identifies the actual headings supplied by the bundled templates.
func TemplateLanguage(language string) string {
	if language == "pt-BR" {
		return language
	}
	return DefaultLang
}
