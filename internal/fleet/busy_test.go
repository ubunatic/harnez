package fleet

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// fakeProc writes one process entry under root in the procfs layout the
// reader expects: <pid>/stat and <pid>/cmdline.
func fakeProc(t *testing.T, root string, pid, ppid int, comm string, argv ...string) {
	t.Helper()
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Only the fields the reader uses are meaningful: state and ppid after comm.
	stat := strconv.Itoa(pid) + " (" + comm + ") S " + strconv.Itoa(ppid) + " 0 0 0"
	if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(stat+"\n"), 0o600); err != nil {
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

// fleetRoot builds a small process table:
//   - w1: taia 100 runs a bwrap 101 whose child claude 102 is working (busy)
//   - w2: taia 200 with only a taia-claude plugin 201 (idle)
//   - w3: taia 300 with no children (idle)
//   - w10: taia 400, to check that w1 does not match "w10" by prefix
//   - a non-taia process 500 carries "--name w5" and must not count as w5
//   - 600 has no stat file (exits mid-scan) and must be skipped
func fleetRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	fakeProc(t, root, 100, 1, "taia", "/usr/bin/taia", "--name", "w1")
	fakeProc(t, root, 101, 100, "bwrap", "bwrap", "--ro-bind")
	fakeProc(t, root, 102, 101, "claude", "claude", "-p")
	fakeProc(t, root, 200, 1, "taia", "taia", "--name", "w2")
	fakeProc(t, root, 201, 200, "taia-claude", "taia-claude")
	fakeProc(t, root, 300, 1, "taia", "taia", "--name", "w3")
	fakeProc(t, root, 400, 1, "taia", "taia", "--name", "w10")
	fakeProc(t, root, 500, 1, "vim", "vim", "--name", "w5")
	fakeProc(t, root, 600, 1, "gone", "gone")
	if err := os.Remove(filepath.Join(root, "600", "stat")); err != nil {
		t.Fatal(err)
	}
	// A non-numeric entry and a plain file, both ignored by the scan.
	if err := os.MkdirAll(filepath.Join(root, "self"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "version"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestStatusBusyIdleAbsent(t *testing.T) {
	table, err := ReadProcTable(fleetRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	got := table.Status([]string{"w1", "w2", "w3", "w4", "w5"})
	want := []Entry{
		{"w1", StateBusy},
		{"w2", StateIdle},
		{"w3", StateIdle},
		{"w4", StateAbsent},
		{"w5", StateAbsent},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Status = %+v, want %+v", got, want)
	}
}

func TestSessionPIDMatchesExactNameOnly(t *testing.T) {
	table, err := ReadProcTable(fleetRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if pid, ok := table.SessionPID("w1"); !ok || pid != 100 {
		t.Fatalf("SessionPID(w1) = %d,%v; want 100,true", pid, ok)
	}
	if pid, ok := table.SessionPID("w10"); !ok || pid != 400 {
		t.Fatalf("SessionPID(w10) = %d,%v; want 400,true", pid, ok)
	}
	if _, ok := table.SessionPID("w"); ok {
		t.Fatal("SessionPID(w) matched a longer or shorter name")
	}
}

func TestBusyWalksDescendantsRecursively(t *testing.T) {
	root := t.TempDir()
	fakeProc(t, root, 10, 1, "taia", "taia", "--name", "deep")
	fakeProc(t, root, 11, 10, "taia-claude", "taia-claude")
	// A plugin's own non-plugin child still counts as work.
	fakeProc(t, root, 12, 11, "bash", "bash", "-c", "make")
	table, err := ReadProcTable(root)
	if err != nil {
		t.Fatal(err)
	}
	if !table.Busy(10) {
		t.Fatal("a non-plugin grandchild under a plugin must make the session busy")
	}
}

func TestBusyIgnoresPluginOnlyChildren(t *testing.T) {
	root := t.TempDir()
	fakeProc(t, root, 20, 1, "taia", "taia", "--name", "plugins")
	fakeProc(t, root, 21, 20, "taia-claude", "taia-claude")
	fakeProc(t, root, 22, 20, "taia-codex", "taia-codex")
	table, err := ReadProcTable(root)
	if err != nil {
		t.Fatal(err)
	}
	if table.Busy(20) {
		t.Fatal("plugin-only children must leave the session idle")
	}
}

func TestReadProcTableParsesCommWithParentheses(t *testing.T) {
	root := t.TempDir()
	// comm may contain spaces and parentheses; ppid must come from after the last ')'.
	fakeProc(t, root, 30, 7, "my (odd) name", "x")
	table, err := ReadProcTable(root)
	if err != nil {
		t.Fatal(err)
	}
	if p := table.procs[30]; p.ppid != 7 || p.comm != "my (odd) name" {
		t.Fatalf("parsed proc = %+v; want ppid 7 and comm %q", p, "my (odd) name")
	}
}

func TestReadProcTableSkipsUnreadableEntries(t *testing.T) {
	table, err := ReadProcTable(fleetRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := table.procs[600]; ok {
		t.Fatal("pid 600 without a stat file must be skipped")
	}
}

func TestReadProcTableMissingRootIsError(t *testing.T) {
	_, err := ReadProcTable(filepath.Join(t.TempDir(), "absent"))
	if err == nil {
		t.Fatal("expected an error for a missing process table root")
	}
	if !strings.Contains(err.Error(), "read process table") {
		t.Fatalf("error should name the step: %v", err)
	}
}
