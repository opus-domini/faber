package spec_test

import (
	"errors"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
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
		if got := spec.NormalizeLang(tc.in); got != tc.want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	for _, valid := range []string{"en", "pt-BR", "pt", "es", "es-419", "zh-Hans-CN", "fra"} {
		if err := spec.ValidateLang(valid); err != nil {
			t.Errorf("ValidateLang(%q) unexpected error: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", " ", "e", "english", "en_US", "pt--BR", "pt-", "-br", "123", "en/us", "en-1"} {
		if err := spec.ValidateLang(invalid); !errors.Is(err, faber.ErrUsage) {
			t.Errorf("ValidateLang(%q) = %v, want ErrUsage", invalid, err)
		}
	}
}
func FuzzNormalizeLang(f *testing.F) {
	for _, v := range []string{"PT-br", "zh-hans-CN", "x", "", "EN-419"} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, v string) {
		n := spec.NormalizeLang(v)
		if spec.ValidateLang(n) == nil && spec.NormalizeLang(n) != n {
			t.Fatalf("unstable tag %q", n)
		}
	})
}
