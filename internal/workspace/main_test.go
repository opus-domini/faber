package workspace_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMain keeps the runner's Git configuration out of every test. The code
// under test passes $HOME and $XDG_CONFIG_HOME to Git and reads the global
// ignore file from them.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "faber-git-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for key, value := range map[string]string{"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config")} {
		if err := os.Setenv(key, value); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	code := m.Run()
	_ = os.RemoveAll(home)
	os.Exit(code)
}
