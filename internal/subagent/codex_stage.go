package subagent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func (s *FileSessionStore) codexStagePath(id string) string {
	return filepath.Join(s.dir, "codex-homes", id)
}

// PrepareCodexHome returns a private, persistent worker home when the original
// is read-only. Reuse it for that session's later turns, including refreshed
// credentials and provider transcripts. An unstaged resume must not silently
// switch homes, since its original transcript is not in the stage.
func (s *FileSessionStore) PrepareCodexHome(id string, resume bool) (string, error) {
	return s.prepareCodexHome(id, resume, checkCodexRuntime)
}

func (s *FileSessionStore) prepareCodexHome(id string, resume bool, probe func(string) error) (string, error) {
	if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
		return "", fmt.Errorf("invalid Codex stage session ID %q", id)
	}
	stage, err := filepath.Abs(s.codexStagePath(id))
	if err != nil {
		return "", err
	}
	if st, err := os.Lstat(stage); err == nil {
		if !st.IsDir() || st.Mode().Perm() != 0700 {
			return "", fmt.Errorf("Codex stage %q must be a private directory", stage)
		}
		return stage, probe(stage)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	home, err := codexPreflightHome()
	if err != nil {
		return "", err
	}
	runtimeErr := probe(home)
	if runtimeErr == nil || resume || (!errors.Is(runtimeErr, os.ErrPermission) && !errors.Is(runtimeErr, syscall.EROFS)) {
		return "", runtimeErr
	}
	if err := s.requireWritable(); err != nil {
		return "", err
	}
	if err := seedCodexHome(home, stage); err != nil {
		return "", fmt.Errorf("%w; cannot stage a private Codex home at %q: %w", runtimeErr, stage, err)
	}
	return stage, nil
}

// RemoveCodexStage discards a stage created for a launch that was never registered.
func (s *FileSessionStore) RemoveCodexStage(id string) error {
	if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
		return fmt.Errorf("invalid Codex stage session ID %q", id)
	}
	if err := s.requireWritable(); err != nil {
		return err
	}
	stage := s.codexStagePath(id)
	parent := filepath.Dir(stage)
	root, err := os.OpenRoot(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return root.RemoveAll(filepath.Join(filepath.Base(parent), id))
}

func seedCodexHome(source, stage string) error {
	parent := filepath.Dir(stage)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	st, err := os.Lstat(parent)
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode().Perm() != 0700 {
		return fmt.Errorf("Codex stage parent %q must be a private directory", parent)
	}
	tmp, err := os.MkdirTemp(parent, ".stage-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	for _, name := range []string{"auth.json", "config.toml", "installation_id"} {
		data, err := os.ReadFile(filepath.Join(source, name))
		if name != "auth.json" && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tmp, name), data, 0600); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Join(tmp, "tmp", "arg0-linux"), 0700); err != nil {
		return err
	}
	if err := checkCodexRuntime(tmp); err != nil {
		return err
	}
	return os.Rename(tmp, stage)
}
