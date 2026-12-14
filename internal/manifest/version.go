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

// devBuild is the version of a binary built outside a release. It names no release.
const devBuild = "dev"

func releaseTag(v string) string {
	return "v" + strings.TrimPrefix(v, "v")
}

// ValidateVersion ensures a binary can write a readable manifest.
func ValidateVersion(v string) error {
	if v != devBuild && !semver.IsValid(releaseTag(v)) {
		return fmt.Errorf("invalid faber_version: expected dev or a semantic version, got %q", v)
	}
	return nil
}

// SameRelease reports whether two versions name one release, however each spells it:
// a build from a tag is v0.2.0 and a published binary is 0.2.0. A dev build names none.
func SameRelease(a, b string) bool {
	if a == devBuild || b == devBuild || ValidateVersion(a) != nil || ValidateVersion(b) != nil {
		return false
	}
	return semver.Compare(releaseTag(a), releaseTag(b)) == 0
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
	if previous == devBuild {
		return nil
	}
	if target == devBuild {
		return ErrDevelopmentBuild
	}
	if semver.Compare(releaseTag(previous), releaseTag(target)) > 0 {
		return fmt.Errorf("%w from %s to %s", ErrDowngrade, previous, target)
	}
	return nil
}
