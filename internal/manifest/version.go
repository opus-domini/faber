package manifest

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/mod/semver"
)

// ErrDowngrade protects an adopted project even during a forced replacement.
var ErrDowngrade = errors.New("refusing faber downgrade")

// ErrDevelopmentBuild prevents promoting an unversioned binary over a release.
var ErrDevelopmentBuild = errors.New("a dev build cannot write to a harness installed by a release")

func releaseTag(v string) string {
	return "v" + strings.TrimPrefix(v, "v")
}

// ValidateVersion ensures a binary can write a readable manifest.
func ValidateVersion(v string) error {
	if v != "dev" && !semver.IsValid(releaseTag(v)) {
		return fmt.Errorf("invalid faber_version: expected dev or a semantic version, got %q", v)
	}
	return nil
}

// CheckTransition checks release precedence, including prereleases. A dev
// baseline may graduate to a release. Only a released binary can replace one.
func CheckTransition(previous, target string) error {
	if err := ValidateVersion(previous); err != nil {
		return err
	}
	if err := ValidateVersion(target); err != nil {
		return err
	}
	if previous == "dev" {
		return nil
	}
	if target == "dev" {
		return ErrDevelopmentBuild
	}
	if semver.Compare(releaseTag(previous), releaseTag(target)) > 0 {
		return fmt.Errorf("%w from %s to %s", ErrDowngrade, previous, target)
	}
	return nil
}
