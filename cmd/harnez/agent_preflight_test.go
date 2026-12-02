package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"ubunatic.com/harnez/internal/subagent"
)

func TestPreflightCodexBypassesOtherProviders(t *testing.T) {
	calls := 0
	check := func(context.Context) error { calls++; return errors.New("unexpected probe") }
	if err := preflightCodex(context.Background(), "claude", nil, check); err != nil {
		t.Fatalf("claude preflight error = %v, want nil", err)
	}
	if err := preflightCodex(context.Background(), "agy", nil, check); err != nil {
		t.Fatalf("agy preflight error = %v, want nil", err)
	}
	if calls != 0 {
		t.Fatalf("probe calls = %d, want 0 for non-Codex providers", calls)
	}
}

func TestPreflightCodexCallsChecker(t *testing.T) {
	want := errors.New("rejected")
	calls := 0
	err := preflightCodex(context.Background(), "codex", nil, func(context.Context) error { calls++; return want })
	if !errors.Is(err, want) || calls != 1 {
		t.Fatalf("preflight = (%v, calls %d), want (%v, 1)", err, calls, want)
	}
}

func TestCodexDryRunDoesNotCreateStage(t *testing.T) {
	dir := t.TempDir()
	store, err := subagent.NewSessionStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", filepath.Join(dir, "missing-codex-home"))
	cmd := &cobra.Command{}
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	deps := agentDeps{store: func() (*subagent.FileSessionStore, error) { return store, nil }}
	if err := runStart(context.Background(), cmd, deps, startRequest{DryRun: true, ModelSpec: "cheap", Role: "advisor", Name: "preview", Dir: dir, Prompt: "preview", StreamMode: "full"}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("dry-run wrote to the store: %v, %v", entries, err)
	}
}
