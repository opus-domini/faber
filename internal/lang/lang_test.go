package lang_test

import (
	"errors"
	"testing"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/pkg/faber"
)

func TestLanguageNormalizationValidation(t *testing.T) {
	normCases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"EN", "en"},
		{" pt-br ", "pt-BR"},
		{"PT-BR", "pt-BR"},
		{"en-us", "en-US"},
		{"es-419", "es-419"},
		{"zh-hans-cn", "zh-Hans-CN"},
		{"pt", "pt"},
	}
	for _, tc := range normCases {
		if got := lang.Normalize(tc.in); got != tc.want {
			t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	for _, valid := range []string{"en", "pt-BR", "pt", "es", "es-419", "zh-Hans-CN", "fra"} {
		if err := lang.Validate(valid); err != nil {
			t.Errorf("Validate(%q) unexpected error: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", " ", "e", "english", "en_US", "pt--BR", "pt-", "-br", "123", "en/us", "en-1"} {
		if err := lang.Validate(invalid); !errors.Is(err, faber.ErrUsage) {
			t.Errorf("Validate(%q) = %v, want ErrUsage", invalid, err)
		}
	}
}
func FuzzNormalizeLang(f *testing.F) {
	for _, v := range []string{"PT-br", "zh-hans-CN", "x", "", "EN-419"} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, v string) {
		n := lang.Normalize(v)
		if lang.Validate(n) == nil && lang.Normalize(n) != n {
			t.Fatalf("unstable tag %q", n)
		}
	})
}
