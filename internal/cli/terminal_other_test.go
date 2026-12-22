//go:build !linux

package cli

import "testing"

// Only the Linux tests open a pseudo-terminal. The skip shows in the output of
// the other systems which half of a test did not run there.
func refusedAtATerminal(t *testing.T, _ []string) { atTerminalOnLinux(t) }

func seenAtATerminal(t *testing.T, _ []string) { atTerminalOnLinux(t) }

func atTerminalOnLinux(t *testing.T) {
	t.Helper()
	t.Run("at a terminal", func(t *testing.T) { t.Skip("tested on Linux") })
}
