package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ubunatic.com/harnez/internal/readcard"
)

func TestReadAdaptiveOverridesAndStdin(t *testing.T) {
	for _, profile := range []string{"claude", "codex", "gemini"} {
		t.Run(profile, func(t *testing.T) {
			t.Setenv("HARNEZ_AGENT_HARNESS", profile)
			for _, tc := range []struct {
				args  []string
				image bool
			}{
				{[]string{"--auto"}, false},
				{[]string{"--auto", "-I"}, true},
				{[]string{"-I"}, true},
				{[]string{"--auto", "--text"}, false},
				{[]string{"--auto", "--raw"}, false},
				{[]string{"--auto", "-n"}, false},
				{[]string{"--auto", "--image=false"}, false},
			} {
				cmd := newReadCmd()
				var out bytes.Buffer
				cmd.SetOut(&out)
				cmd.SetErr(&out)
				cmd.SetIn(strings.NewReader("123\n"))
				args := append(append([]string{}, tc.args...), "--json", "-o", filepath.Join(t.TempDir(), "out.png"))
				cmd.SetArgs(args)
				if err := cmd.Execute(); err != nil {
					t.Fatal(err)
				}
				var decoded map[string]any
				if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
					t.Fatal(err)
				}
				_, image := decoded["files"]
				if image != tc.image {
					t.Errorf("%v: %s", tc.args, out.String())
				}
			}
		})
	}
}

func TestReadCompressionCLIAndExplicitText(t *testing.T) {
	t.Setenv("HARNEZ_AGENT_HARNESS", "claude")
	dir := t.TempDir()
	file := filepath.Join(dir, "sample.go")
	source := "package sample\n\nvar X = 1\n\nvar Y = 2\n"
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := newReadCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--auto", "--text", "--compress=ws", "--line-numbers=10", file})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "1 │ package sample") || !strings.Contains(out.String(), ". │ var X") {
		t.Fatalf("cadence failed: %s", out.String())
	}
	data, err := os.ReadFile(file)
	if err != nil || string(data) != source {
		t.Fatal("compression changed source file")
	}
	cmd = newReadCmd()
	out.Reset()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"-I", "--compress=ast", "--line-numbers=off", "--json", "-o", filepath.Join(dir, "image.png"), file})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var res readcard.RenderResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.OriginalTokenStats == nil || res.OriginalTokenStats.TextBytes <= res.TokenStats.TextBytes {
		t.Fatalf("missing compaction metrics: %+v", res)
	}
}

func TestReadMultipleFilesKeepsReadableFilesWhenOneIsMissing(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.txt")
	last := filepath.Join(dir, "last.txt")
	missing := filepath.Join(dir, "missing.txt")
	for path, content := range map[string]string{first: "first content\n", last: "last content\n"} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := newReadCmd()
	var out, stderr bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{first, missing, last})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("partial multi-file read failed: %v", err)
	}
	for _, want := range []string{"first content", "last content"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout missing %q: %s", want, out.String())
		}
	}
	lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], "missing.txt") {
		t.Errorf("stderr should report the missing file on one line: %q", stderr.String())
	}
	if strings.Contains(stderr.String(), "Usage:") || strings.Contains(out.String(), "Usage:") {
		t.Errorf("partial success unexpectedly printed usage: stdout=%q stderr=%q", out.String(), stderr.String())
	}
}

func TestReadMultipleFilesTreatsMissingLocalRulesAsOptional(t *testing.T) {
	dir := t.TempDir()
	local := filepath.Join(".harnez", "rules", "Local.md")
	tools := filepath.Join(".harnez", "rules", "Tools.md")
	read := func(paths ...string) (string, string, error) {
		t.Helper()
		cmd := newReadCmd()
		var out, stderr bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&stderr)
		cmd.SetArgs(paths)
		err := cmd.Execute()
		return out.String(), stderr.String(), err
	}

	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Dir(tools), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "present.txt"), []byte("present\n"), 0600); err != nil {
		t.Fatal(err)
	}
	quota := filepath.Join(".harnez", "rules", "Quota.md")

	out, stderr, err := read("present.txt", local)
	if err != nil || stderr != "" || !strings.Contains(out, "=== .harnez/rules/Local.md (absent, optional) ===") {
		t.Fatalf("missing optional Local.md: err=%v stdout=%q stderr=%q", err, out, stderr)
	}
	out, stderr, err = read("present.txt", quota)
	if err != nil || stderr != "" || !strings.Contains(out, "=== .harnez/rules/Quota.md (absent, optional) ===") {
		t.Fatalf("missing optional Quota.md: err=%v stdout=%q stderr=%q", err, out, stderr)
	}
	out, stderr, err = read("present.txt", tools)
	if err != nil || !strings.Contains(stderr, "Tools.md") || !strings.Contains(stderr, "no such file") {
		t.Fatalf("missing Tools.md should remain an error: err=%v stdout=%q stderr=%q", err, out, stderr)
	}
	// A lone absent optional file (the worker's single-file call) must not fail or print usage.
	out, stderr, err = read(local)
	if err != nil || stderr != "" || strings.Contains(out, "Usage:") || !strings.Contains(out, "=== .harnez/rules/Local.md (absent, optional) ===") {
		t.Fatalf("lone missing Local.md should be skipped with rc 0: err=%v stdout=%q stderr=%q", err, out, stderr)
	}
	// Only absent optional files: nothing to read, still not an error.
	_, _, err = read(local, quota)
	if err != nil {
		t.Fatalf("all-absent optional files should not error: %v", err)
	}
	// A lone missing required file still errors.
	_, stderr, err = read(tools)
	if err == nil || strings.Contains(stderr, "absent, optional") {
		t.Fatalf("lone missing Tools.md should error: err=%v stderr=%q", err, stderr)
	}
}

func TestReadHookNativeProtocolAndRepeat(t *testing.T) {
	enforceRead := true
	dir := t.TempDir()
	path := filepath.Join(dir, "file ' $x.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("line\n", 110)), 0600); err != nil {
		t.Fatal(err)
	}
	invoke := func(session string, input map[string]any) map[string]any {
		t.Helper()
		payload, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": session, "tool_name": "Read", "tool_input": input, "cwd": dir})
		var out bytes.Buffer
		if err := runClaudeReadHook(bytes.NewReader(payload), &out, readHookOptions{StateDir: filepath.Join(dir, "state"), EnforceRead: &enforceRead}); err != nil {
			t.Fatal(err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatal(err)
		}
		return decoded
	}
	resp := invoke("large", map[string]any{"file_path": path, "offset": 10, "limit": 100})
	hook, ok := resp["hookSpecificOutput"].(map[string]any)
	if !ok {
		t.Fatalf("missing hookSpecificOutput in denied response: %v", resp)
	}
	if hook["hookEventName"] != "PreToolUse" || hook["permissionDecision"] != "deny" {
		t.Fatalf("invalid hook contract %v", resp)
	}
	reason, ok := hook["permissionDecisionReason"].(string)
	if !ok {
		t.Fatalf("missing permissionDecisionReason in denied response: %v", hook)
	}
	if !strings.Contains(reason, "harnez read -n -L 10:109 -- '") || !strings.Contains(reason, "'\"'\"'") {
		t.Fatalf("unsafe/missing redirect: %s", reason)
	}
	if err := os.WriteFile(path, []byte("short\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if first := invoke("new-session", map[string]any{"file_path": path}); len(first) != 0 {
		t.Fatalf("pass-through must leave permission decision to harness: %v", first)
	}
	if second := invoke("new-session", map[string]any{"file_path": path}); second["hookSpecificOutput"] == nil {
		t.Fatal("second read not detected")
	}
	if separate := invoke("other-session", map[string]any{"file_path": path}); len(separate) != 0 {
		t.Fatal("session state leaked")
	}
}

func TestSubagentCLIStagesAndLaunches(t *testing.T) {
	dir := t.TempDir()
	cmd := newSubagentCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--doc-mode=auto", "--provider=local", "--dir", dir, "--task", "Check output", "--", "cat"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Check output") || !strings.Contains(out.String(), "Concise development rules") || !strings.Contains(out.String(), "harnez read <file>") || strings.Contains(out.String(), "--auto") || strings.Contains(out.String(), "PNG") {
		t.Fatalf("launcher did not receive staged prompt: %s", out.String())
	}
}
