package faber_test

import (
	"errors"
	"testing"

	"github.com/opus-domini/faber/pkg/faber"
)

func TestVersionDefaults(t *testing.T) {
	if got := faber.Version(); got != "dev" {
		t.Fatalf("Version() = %q, want %q", got, "dev")
	}
	if got := faber.Commit(); got != "" {
		t.Fatalf("Commit() = %q, want empty string for unstamped build", got)
	}
}

func TestSentinelErrorsAreDistinct(t *testing.T) {
	if errors.Is(faber.ErrUsage, faber.ErrCheckFailed) {
		t.Fatal("ErrUsage and ErrCheckFailed must be distinct")
	}
}
