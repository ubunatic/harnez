package fleet

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLedgerMissingFileIsEmpty(t *testing.T) {
	l, err := LoadLedger(filepath.Join(t.TempDir(), "none.json"))
	if err != nil {
		t.Fatalf("missing ledger should load empty, got %v", err)
	}
	if len(l) != 0 {
		t.Fatalf("missing ledger = %v, want empty", l)
	}
}

func TestLedgerSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	l := Ledger{"w2": "peer-b", "w1": "peer-a"}
	if err := l.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := LoadLedger(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, l) {
		t.Fatalf("round trip = %v, want %v", got, l)
	}
	if want := []string{"w1", "w2"}; !reflect.DeepEqual(got.Names(), want) {
		t.Fatalf("Names = %v, want %v", got.Names(), want)
	}
}

func TestLedgerSaveLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ledger.json")
	if err := (Ledger{"w1": "x"}).Save(path); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "ledger.json" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("directory after Save = %v, want only ledger.json", names)
	}
}

func TestLedgerCorruptFileIsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadLedger(path)
	if err == nil || !strings.Contains(err.Error(), "parse ledger") {
		t.Fatalf("corrupt ledger should fail naming the step, got %v", err)
	}
}

// A ledger file holding JSON null decodes to a nil map; set must still work
// instead of panicking on assignment to a nil map.
func TestLedgerNullFileLoadsWritable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	if err := os.WriteFile(path, []byte("null\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l, err := LoadLedger(path)
	if err != nil {
		t.Fatal(err)
	}
	if l == nil {
		t.Fatal("LoadLedger returned a nil map for a null file")
	}
	l["w1"] = "peer-a"
}
