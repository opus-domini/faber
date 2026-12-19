//go:build !linux && !darwin

package safefs

import (
	"errors"
	"os"
)

func checkAccess(*os.File, os.FileInfo) error {
	return errors.New("cannot inspect access permissions on this platform")
}
