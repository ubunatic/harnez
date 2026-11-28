package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"ubunatic.com/harnez/internal/fleet"
)

// useFakeBroker replaces the broker listing for one test. The fake never
// contacts the real broker, so the test does not depend on the host.
func useFakeBroker(t *testing.T, out string, err error) {
	t.Helper()
	prev := fleet.BrokerSessions
	fleet.BrokerSessions = func(context.Context) (string, error) { return out, err }
	t.Cleanup(func() { fleet.BrokerSessions = prev })
}

func TestFleetStatusNoNamesUsesBrokerListing(t *testing.T) {
	useFakeProc(t)
	// w2 idle, w1 busy, w9 has no process; the listing has a blank line and a
	// trailing column that must be ignored.
	useFakeBroker(t, "w1  running\n\nw2 idle\nw9 gone\n", nil)
	got, err := runFleet(t, "status")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, got)
	}
	want := "w1 busy\nw2 idle\nw9 absent\n"
	if got != want {
		t.Fatalf("status output = %q, want %q", got, want)
	}
}

func TestFleetStatusNoNamesSurfacesBrokerError(t *testing.T) {
	useFakeProc(t)
	useFakeBroker(t, "", errors.New("taia broker sessions: invalid broker request"))
	_, err := runFleet(t, "status")
	if err == nil {
		t.Fatal("expected the broker error to be returned")
	}
	if !strings.Contains(err.Error(), "invalid broker request") {
		t.Fatalf("error should carry the broker message: %v", err)
	}
}

func TestFleetLedgerSetGetList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	if _, err := runFleet(t, "ledger", "--ledger", path, "set", "w2", "peer-b"); err != nil {
		t.Fatal(err)
	}
	if _, err := runFleet(t, "ledger", "--ledger", path, "set", "w1", "peer-a"); err != nil {
		t.Fatal(err)
	}
	// Setting again replaces the id: a restarted session keeps its name.
	if _, err := runFleet(t, "ledger", "--ledger", path, "set", "w1", "peer-a2"); err != nil {
		t.Fatal(err)
	}
	got, err := runFleet(t, "ledger", "--ledger", path, "get", "w1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "peer-a2\n" {
		t.Fatalf("get w1 = %q, want peer-a2", got)
	}
	list, err := runFleet(t, "ledger", "--ledger", path, "list")
	if err != nil {
		t.Fatal(err)
	}
	if want := "w1 peer-a2\nw2 peer-b\n"; list != want {
		t.Fatalf("list = %q, want %q", list, want)
	}
}

func TestFleetLedgerGetMissingIsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	_, err := runFleet(t, "ledger", "--ledger", path, "get", "nobody")
	if err == nil || !strings.Contains(err.Error(), `no session recorded for "nobody"`) {
		t.Fatalf("get of an unknown name should fail naming it, got %v", err)
	}
}

func TestFleetLedgerRequiresPath(t *testing.T) {
	_, err := runFleet(t, "ledger", "list")
	if err == nil || !strings.Contains(err.Error(), "ledger") {
		t.Fatalf("ledger without --ledger should be refused, got %v", err)
	}
}
