package fleet

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestParseSessionNamesTakesFirstField checks the broker-output parse without
// calling the broker: first field per non-blank line, blanks skipped.
func TestParseSessionNamesTakesFirstField(t *testing.T) {
	out := "w1  running  12s\n\n  w2 idle\nw3\n"
	got := ParseSessionNames(out)
	want := []string{"w1", "w2", "w3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseSessionNames = %q, want %q", got, want)
	}
}

func TestParseSessionNamesEmpty(t *testing.T) {
	if got := ParseSessionNames(""); len(got) != 0 {
		t.Fatalf("ParseSessionNames(\"\") = %q, want none", got)
	}
}

// TestBrokerSessionsIgnoresStderr runs the default BrokerSessions against a
// fake taia on PATH. A warning on stderr must not become a session name, as
// busy.sh drops stderr with 2>/dev/null.
func TestBrokerSessionsIgnoresStderr(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf 'warning: stale socket\\n' >&2\nprintf 'w1 running\\nw2 idle\\n'\n"
	if err := os.WriteFile(filepath.Join(dir, "taia"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	got, err := ListBrokerSessions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"w1", "w2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ListBrokerSessions = %q, want %q", got, want)
	}
}
