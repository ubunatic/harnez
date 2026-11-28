package fleet

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"ubunatic.com/harnez"
)

// specFS returns a file system holding the given fleet.yaml and the real
// schema from the embedded spec, so tests exercise the shipped schema.
func specFS(t *testing.T, fleetYAML string) fs.FS {
	t.Helper()
	schema, err := fs.ReadFile(harnez.DefaultFS, "spec/schemas/fleet.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{
		"spec/fleet.yaml":                {Data: []byte(fleetYAML)},
		"spec/schemas/fleet.schema.json": {Data: schema},
	}
}

func TestLoadDeadlinesFromEmbeddedSpec(t *testing.T) {
	d, err := LoadDeadlines()
	if err != nil {
		t.Fatalf("embedded spec/fleet.yaml must load: %v", err)
	}
	if d.Nudge <= 0 || d.WrapUp <= d.Nudge {
		t.Fatalf("deadlines = %+v; want 0 < nudge < wrap-up", d)
	}
}

func TestDeadlineParseRejectsWrapUpNotAfterNudge(t *testing.T) {
	spec, err := loadFleetSpecFrom(specFS(t, "deadlines:\n  nudge_after: 2h\n  wrap_up_after: 30m\n"),
		"spec/fleet.yaml", "spec/schemas/fleet.schema.json")
	if err != nil {
		t.Fatalf("schema should accept the shape: %v", err)
	}
	if _, err := spec.Deadlines.parse(); err == nil || !strings.Contains(err.Error(), "must be later than nudge_after") {
		t.Fatalf("parse should reject wrap-up before nudge, got %v", err)
	}
}

func TestFleetSpecSchemaRejectsBadShapes(t *testing.T) {
	cases := map[string]string{
		"unit words":    "deadlines:\n  nudge_after: 30 minutes\n  wrap_up_after: 2h\n",
		"unknown key":   "deadlines:\n  nudge_after: 30m\n  wrap_up_after: 2h\n  extra: 1m\n",
		"missing field": "deadlines:\n  nudge_after: 30m\n",
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := loadFleetSpecFrom(specFS(t, doc), "spec/fleet.yaml", "spec/schemas/fleet.schema.json")
			if err == nil || !strings.Contains(err.Error(), "validate spec/fleet.yaml") {
				t.Fatalf("schema should reject %q, got %v", name, err)
			}
		})
	}
}
