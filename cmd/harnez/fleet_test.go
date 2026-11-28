package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// writeFleetProc writes one fake process entry (stat and cmdline) under root.
func writeFleetProc(t *testing.T, root string, pid, ppid int, comm string, argv ...string) {
	t.Helper()
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	stat := strconv.Itoa(pid) + " (" + comm + ") S " + strconv.Itoa(ppid) + " 0 0 0\n"
	if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(stat), 0o600); err != nil {
		t.Fatal(err)
	}
	cmdline := ""
	for _, a := range argv {
		cmdline += a + "\x00"
	}
	if err := os.WriteFile(filepath.Join(dir, "cmdline"), []byte(cmdline), 0o600); err != nil {
		t.Fatal(err)
	}
}

// useFakeProc points the fleet commands at a fake process table for one test.
func useFakeProc(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	prev := fleetProcRoot
	fleetProcRoot = root
	t.Cleanup(func() { fleetProcRoot = prev })
	writeFleetProc(t, root, 100, 1, "taia", "/usr/bin/taia", "--name", "w1")
	writeFleetProc(t, root, 101, 100, "claude", "claude", "-p")
	writeFleetProc(t, root, 200, 1, "taia", "taia", "--name", "w2")
	writeFleetProc(t, root, 201, 200, "taia-claude", "taia-claude")
	return root
}

// runFleet runs `harnez fleet ARGS...` in-process and returns its stdout.
func runFleet(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newFleetCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestFleetStatusPrintsStatePerName(t *testing.T) {
	useFakeProc(t)
	got, err := runFleet(t, "status", "w1", "w2", "w3")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, got)
	}
	want := "w1 busy\nw2 idle\nw3 absent\n"
	if got != want {
		t.Fatalf("status output = %q, want %q", got, want)
	}
}

func TestFleetStatusMissingProcRootIsError(t *testing.T) {
	prev := fleetProcRoot
	fleetProcRoot = filepath.Join(t.TempDir(), "no-proc")
	t.Cleanup(func() { fleetProcRoot = prev })
	_, err := runFleet(t, "status", "w1")
	if err == nil {
		t.Fatal("expected an error for a missing process table")
	}
	if !strings.Contains(err.Error(), "read process table") {
		t.Fatalf("error should name the failing step: %v", err)
	}
}
