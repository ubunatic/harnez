package prfixup

import (
	"os"
	"testing"

	"ubunatic.com/harnez/internal/gittest"
)

// TestMain hides the host's git config, so the git-backed tests never pick up a remote rewrite
// or a signing setting from the developer's machine.
func TestMain(m *testing.M) {
	cleanup := gittest.MustIsolate()
	code := m.Run()
	cleanup()
	os.Exit(code)
}
