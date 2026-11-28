// Package fleet reports the state of taia worker sessions for the fleet
// workflow (issue 1324). The first slice is read-only: it replaces
// scripts/fleet/busy.sh and reads only the process table.
package fleet

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Session states, as printed by `harnez fleet status`.
const (
	StateBusy   = "busy"
	StateIdle   = "idle"
	StateAbsent = "absent"
)

// taiaBinary is the argv[0] basename of a taia session process, and
// taiaPluginPrefix marks the taia-* plugin processes that do not count as work.
const (
	taiaBinary       = "taia"
	taiaPluginPrefix = "taia-"
)

type proc struct {
	pid  int
	ppid int
	comm string
	argv []string
}

// ProcTable is a snapshot of processes read from a procfs-style root.
type ProcTable struct {
	procs    map[int]proc
	children map[int][]int
}

// ReadProcTable snapshots root (normally "/proc"). Entries that vanish or
// cannot be read during the scan are skipped: a process exiting mid-scan is
// normal, not an error.
func ReadProcTable(root string) (ProcTable, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return ProcTable{}, fmt.Errorf("read process table %s: %w", root, err)
	}
	t := ProcTable{procs: map[int]proc{}, children: map[int][]int{}}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		p, ok := readProc(filepath.Join(root, e.Name()), pid)
		if !ok {
			continue
		}
		t.procs[pid] = p
		t.children[p.ppid] = append(t.children[p.ppid], pid)
	}
	return t, nil
}

func readProc(dir string, pid int) (proc, bool) {
	stat, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return proc{}, false
	}
	// comm is wrapped in parentheses and may contain spaces, so parse after the last ')'.
	open := bytes.IndexByte(stat, '(')
	end := bytes.LastIndexByte(stat, ')')
	if open < 0 || end < open {
		return proc{}, false
	}
	fields := strings.Fields(string(stat[end+1:]))
	if len(fields) < 2 {
		return proc{}, false
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return proc{}, false
	}
	raw, err := os.ReadFile(filepath.Join(dir, "cmdline"))
	if err != nil {
		return proc{}, false
	}
	var argv []string
	for _, a := range strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00") {
		if a != "" {
			argv = append(argv, a)
		}
	}
	return proc{pid: pid, ppid: ppid, comm: string(stat[open+1 : end]), argv: argv}, true
}

// SessionPID returns the pid of the taia process started with --name name.
// It matches the first taia process whose arguments carry "--name <name>",
// as busy.sh does.
func (t ProcTable) SessionPID(name string) (int, bool) {
	pids := make([]int, 0, len(t.procs))
	for pid := range t.procs {
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	for _, pid := range pids {
		p := t.procs[pid]
		if len(p.argv) == 0 || filepath.Base(p.argv[0]) != taiaBinary {
			continue
		}
		for i := 1; i+1 < len(p.argv); i++ {
			if p.argv[i] == "--name" && p.argv[i+1] == name {
				return pid, true
			}
		}
	}
	return 0, false
}

// Busy reports whether pid has any descendant that is not a taia-* plugin.
// The driver runs under bwrap, so a worker doing work always has a non-plugin
// descendant; a session with only plugin children, or none, is idle.
func (t ProcTable) Busy(pid int) bool {
	for _, d := range t.descendants(pid) {
		if !strings.HasPrefix(t.procs[d].comm, taiaPluginPrefix) {
			return true
		}
	}
	return false
}

// descendants lists every process below pid, breadth-first.
func (t ProcTable) descendants(pid int) []int {
	var out []int
	queue := []int{pid}
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		for _, c := range t.children[next] {
			out = append(out, c)
			queue = append(queue, c)
		}
	}
	return out
}

// Entry is one session's state.
type Entry struct {
	Name  string
	State string
}

// Status reports busy, idle or absent for each name, in the order given.
func (t ProcTable) Status(names []string) []Entry {
	out := make([]Entry, 0, len(names))
	for _, name := range names {
		state := StateAbsent
		if pid, ok := t.SessionPID(name); ok {
			state = StateIdle
			if t.Busy(pid) {
				state = StateBusy
			}
		}
		out = append(out, Entry{Name: name, State: state})
	}
	return out
}
