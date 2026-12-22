package workspace

import (
	"testing"
	"time"
)

// LimitGit shortens the limit of one Git call for the rest of a test.
func LimitGit(t *testing.T, limit time.Duration) {
	t.Helper()
	before := gitLimit
	gitLimit = limit
	t.Cleanup(func() { gitLimit = before })
}
