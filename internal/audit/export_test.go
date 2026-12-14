package audit

import "os"

// CheckAs audits root as the binary of one release would. A test build is always dev,
// and what a release accepts from its own manifest differs from what it accepts from an
// earlier one.
func CheckAs(root, version string) (Report, error) {
	rootFS, err := os.OpenRoot(root)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = rootFS.Close() }()
	return checkRoot(rootFS, version)
}
