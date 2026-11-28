package fleet

import (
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
