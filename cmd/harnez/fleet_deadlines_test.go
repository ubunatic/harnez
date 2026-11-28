package main

import (
	"strings"
	"testing"

	"ubunatic.com/harnez/internal/fleet"
)

func TestFleetDeadlinesPrintsSpecValues(t *testing.T) {
	d, err := fleet.LoadDeadlines()
	if err != nil {
		t.Fatal(err)
	}
	got, err := runFleet(t, "deadlines")
	if err != nil {
		t.Fatalf("deadlines: %v\n%s", err, got)
	}
	// The expected values come from the embedded spec, not a literal copy.
	want := "nudge " + d.Nudge.String() + "\nwrap-up " + d.WrapUp.String() + "\n"
	if got != want {
		t.Fatalf("deadlines output = %q, want %q", got, want)
	}
	if !strings.Contains(got, "nudge ") {
		t.Fatalf("output should name the nudge deadline: %q", got)
	}
}
