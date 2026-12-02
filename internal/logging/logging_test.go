package logging

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// debugLine matches one entry: a bracketed RFC 3339 timestamp, then the message.
var debugLine = regexp.MustCompile(`^\[([^\]]+)\] (.*)\n$`)

// setupHome points HOME at a fresh temp dir and creates ~/.harnez unless mkdir is false.
// It returns the path of debug.log inside that home.
func setupHome(t *testing.T, mkdir bool) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".harnez")
	if mkdir {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "debug.log")
}

func TestDebugfGate(t *testing.T) {
	tests := []struct {
		name    string
		debug   string
		wantLog bool
	}{
		{name: "unset", debug: "", wantLog: false},
		{name: "zero", debug: "0", wantLog: false},
		{name: "word yes", debug: "yes", wantLog: false},
		{name: "false", debug: "false", wantLog: false},
		{name: "digit 2", debug: "2", wantLog: false},
		{name: "one", debug: "1", wantLog: true},
		{name: "true", debug: "true", wantLog: true},
		{name: "TRUE", debug: "TRUE", wantLog: true},
		{name: "mixed case True", debug: "True", wantLog: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logPath := setupHome(t, true)
			t.Setenv("DEBUG", tc.debug)

			Debugf("hello %d", 42)

			data, err := os.ReadFile(logPath)
			if !tc.wantLog {
				if !os.IsNotExist(err) {
					t.Fatalf("DEBUG=%q: want no debug.log, got err=%v content=%q", tc.debug, err, data)
				}
				return
			}
			if err != nil {
				t.Fatalf("DEBUG=%q: read debug.log: %v", tc.debug, err)
			}
			m := debugLine.FindStringSubmatch(string(data))
			if m == nil {
				t.Fatalf("DEBUG=%q: line %q does not match the entry format", tc.debug, data)
			}
			if _, err := time.Parse(time.RFC3339Nano, m[1]); err != nil {
				t.Errorf("timestamp %q is not RFC 3339: %v", m[1], err)
			}
			if want := "hello 42"; m[2] != want {
				t.Errorf("message = %q, want %q", m[2], want)
			}
		})
	}
}

func TestDebugfAppends(t *testing.T) {
	logPath := setupHome(t, true)
	t.Setenv("DEBUG", "1")

	Debugf("first %s", "a")
	Debugf("second %s", "b")

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(lines), data)
	}
	for i, want := range []string{"first a", "second b"} {
		m := debugLine.FindStringSubmatch(lines[i] + "\n")
		if m == nil || m[2] != want {
			t.Errorf("line %d = %q, want message %q", i, lines[i], want)
		}
	}
}

// Logging is best effort: each failure below must return without panicking or failing the caller.
func TestDebugfBestEffort(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T) string
	}{
		{
			name: "missing .harnez dir",
			setup: func(t *testing.T) string {
				return setupHome(t, false)
			},
		},
		{
			name: "debug.log is a directory",
			setup: func(t *testing.T) string {
				logPath := setupHome(t, true)
				if err := os.Mkdir(logPath, 0o755); err != nil {
					t.Fatal(err)
				}
				return logPath
			},
		},
		{
			name: "HOME unset",
			setup: func(t *testing.T) string {
				t.Setenv("HOME", "")
				return ""
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logPath := tc.setup(t)
			t.Setenv("DEBUG", "1")

			Debugf("must not panic %s", "here")

			if logPath == "" {
				return
			}
			info, err := os.Stat(logPath)
			if err == nil && info.Mode().IsRegular() {
				t.Errorf("debug.log was created at %s, want no file", logPath)
			}
		})
	}
}
