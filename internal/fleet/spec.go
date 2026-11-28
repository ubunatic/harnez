package fleet

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"gopkg.in/yaml.v3"

	"ubunatic.com/harnez"
)

// Spec is the fleet block of spec/fleet.yaml.
type Spec struct {
	Deadlines DeadlineSpec `yaml:"deadlines"`
}

// DeadlineSpec holds the per-task deadlines for a fleet worker, measured from
// the moment its brief started.
type DeadlineSpec struct {
	NudgeAfter  string `yaml:"nudge_after"`
	WrapUpAfter string `yaml:"wrap_up_after"`
}

// Deadlines is DeadlineSpec with the durations parsed.
type Deadlines struct {
	Nudge  time.Duration
	WrapUp time.Duration
}

// LoadDeadlines reads and validates spec/fleet.yaml from the embedded spec FS.
func LoadDeadlines() (Deadlines, error) {
	s, err := loadFleetSpecFrom(harnez.DefaultFS, "spec/fleet.yaml", "spec/schemas/fleet.schema.json")
	if err != nil {
		return Deadlines{}, err
	}
	return s.Deadlines.parse()
}

func (d DeadlineSpec) parse() (Deadlines, error) {
	nudge, err := time.ParseDuration(d.NudgeAfter)
	if err != nil {
		return Deadlines{}, fmt.Errorf("spec deadlines.nudge_after: %w", err)
	}
	wrap, err := time.ParseDuration(d.WrapUpAfter)
	if err != nil {
		return Deadlines{}, fmt.Errorf("spec deadlines.wrap_up_after: %w", err)
	}
	// JSON Schema cannot compare two sibling values, so the ordering is checked here.
	if wrap <= nudge {
		return Deadlines{}, fmt.Errorf("spec deadlines.wrap_up_after (%s) must be later than nudge_after (%s)", d.WrapUpAfter, d.NudgeAfter)
	}
	return Deadlines{Nudge: nudge, WrapUp: wrap}, nil
}

func loadFleetSpecFrom(fsys fs.FS, specPath, schemaPath string) (Spec, error) {
	data, err := fs.ReadFile(fsys, specPath)
	if err != nil {
		return Spec{}, fmt.Errorf("read %s: %w", specPath, err)
	}
	schemaData, err := fs.ReadFile(fsys, schemaPath)
	if err != nil {
		return Spec{}, fmt.Errorf("read %s: %w", schemaPath, err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		return Spec{}, fmt.Errorf("parse %s: %w", specPath, err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		return Spec{}, fmt.Errorf("parse %s: %w", schemaPath, err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		return Spec{}, fmt.Errorf("resolve %s: %w", schemaPath, err)
	}
	if err := resolved.Validate(document); err != nil {
		return Spec{}, fmt.Errorf("validate %s: %w", specPath, err)
	}
	var s Spec
	if err := yaml.Unmarshal(data, &s); err != nil {
		return Spec{}, fmt.Errorf("decode %s: %w", specPath, err)
	}
	return s, nil
}
