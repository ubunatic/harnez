package subagent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCodexLaunchReportsBlockedRuntimeBeforeAuth(t *testing.T) {
	for _, tc := range []struct {
		path string
		kind string
	}{
		{filepath.Join("tmp", "arg0-linux"), "PATH alias runtime"},
		{"installation_id", "app-server installation ID"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("CODEX_HOME", home)
			path := filepath.Join(home, tc.path)
			if tc.path == "installation_id" {
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			err := CheckCodexLaunch(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.kind) || !strings.Contains(err.Error(), path) {
				t.Fatalf("preflight = %v, want diagnostic for %s at %s", err, tc.kind, path)
			}
		})
	}
}

func TestCodexRuntimeProbeLeavesFreshHomeUntouched(t *testing.T) {
	home := t.TempDir()
	if err := checkCodexRuntime(home); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(home)
	if err != nil || len(entries) != 0 {
		t.Fatalf("after probe: %v, %v; want empty home", entries, err)
	}
}
