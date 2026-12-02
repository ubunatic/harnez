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

func TestCodexStageCopiesAndReusesPrivateHome(t *testing.T) {
	source := t.TempDir()
	store, err := NewSessionStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"auth.json", "config.toml", "installation_id"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(name), 0400); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CODEX_HOME", source)
	stage, err := store.prepareCodexHome("worker", false, func(home string) error {
		if home == source {
			return os.ErrPermission
		}
		return checkCodexRuntime(home)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"auth.json", "config.toml", "installation_id"} {
		path := filepath.Join(stage, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
			t.Fatalf("stage %s: %v, %v", name, info, err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != name {
			t.Fatalf("bad staged %s: %v", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(stage, "auth.json"), []byte("refreshed"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := store.PrepareCodexHome("worker", true); err != nil || got != stage {
		t.Fatalf("resume stage = %q, %v", got, err)
	}
	if data, err := os.ReadFile(filepath.Join(stage, "auth.json")); err != nil || string(data) != "refreshed" {
		t.Fatalf("resume did not preserve refreshed auth: %v", err)
	}
}
