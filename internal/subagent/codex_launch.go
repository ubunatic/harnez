package subagent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func codexPreflightHome() (string, error) {
	if home := os.Getenv("CODEX_HOME"); home != "" {
		return home, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex"), nil
}

// CheckCodexLaunch checks local startup requirements before contacting the
// auth service. Unlike authentication, filesystem access is never cached.
func CheckCodexLaunch(ctx context.Context) error {
	home, err := codexPreflightHome()
	if err != nil {
		return fmt.Errorf("resolve Codex home: %w", err)
	}
	if err := checkCodexRuntime(home); err != nil {
		return err
	}
	return CheckCodexAuth(ctx)
}

func checkCodexRuntime(home string) error {
	aliases := filepath.Join(home, "tmp", "arg0-linux")
	if err := probeCodexDirectory(aliases); err != nil {
		return codexRuntimeError("PATH alias runtime", aliases, err)
	}
	// Codex opens the installation ID read/write even when it already exists.
	// Do not create or change the ID during preflight.
	id := filepath.Join(home, "installation_id")
	f, err := os.OpenFile(id, os.O_RDWR, 0)
	if errors.Is(err, os.ErrNotExist) {
		err = probeCodexDirectory(home)
	} else if err == nil {
		err = f.Close()
	}
	if err != nil {
		return codexRuntimeError("app-server installation ID", id, err)
	}
	return nil
}

func codexRuntimeError(kind, path string, err error) error {
	return fmt.Errorf("Codex runtime preflight: %s requires write access at %q: %w. Taia +host grants SSH identity, not Codex writes; use a worker-enabled host or select another provider (do not grant writes to the whole credential store)", kind, path, err)
}

// Probe mkdir rather than mode bits: confinement can deny the actual operation
// even when the directory is owned by this user. For an uninitialized tree,
// probe the nearest existing parent without creating Codex state.
func probeCodexDirectory(path string) error {
	for {
		probe, err := os.MkdirTemp(path, ".harnez-probe-")
		if err == nil {
			return os.Remove(probe)
		}
		parent := filepath.Dir(path)
		if !errors.Is(err, os.ErrNotExist) || parent == path {
			return err
		}
		path = parent
	}
}
