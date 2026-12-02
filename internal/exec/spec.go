package exec

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"gopkg.in/yaml.v3"

	"ubunatic.com/harnez"
)

// ExecSpec holds the settings from spec/exec.yaml. Issue 771.
type ExecSpec struct {
	Truncate TruncateSpec `yaml:"truncate"`
	Timeouts TimeoutSpec  `yaml:"timeouts"`
}

// TimeoutSpec is the timeouts block: the exec defaults that Go code must not hardcode (issue 1320).
type TimeoutSpec struct {
	DefaultMS             int64 `yaml:"default_ms"`
	InsertMS              int64 `yaml:"insert_ms"`
	StoppedGroupGraceMS   int64 `yaml:"stopped_group_grace_ms"`
	AgyAttributionSlackMS int64 `yaml:"agy_attribution_slack_ms"`
}

// Default is the command timeout when no flag, environment or config value sets one.
func (t TimeoutSpec) Default() time.Duration { return time.Duration(t.DefaultMS) * time.Millisecond }

// Insert bounds the wait for the best-effort telemetry write.
func (t TimeoutSpec) Insert() time.Duration { return time.Duration(t.InsertMS) * time.Millisecond }

// StoppedGroupGrace is how long a stopped process group may stay stopped before it is killed.
func (t TimeoutSpec) StoppedGroupGrace() time.Duration {
	return time.Duration(t.StoppedGroupGraceMS) * time.Millisecond
}

// AgyAttributionWindow is the span after an AGY shim observation in which its exec row may land:
// the default timeout plus the spec slack, because the row is written when the command exits.
func (t TimeoutSpec) AgyAttributionWindow() time.Duration {
	return t.Default() + time.Duration(t.AgyAttributionSlackMS)*time.Millisecond
}

// TruncateSpec is the truncate block: the shown-output cap for harnez exec.
type TruncateSpec struct {
	Enabled        bool   `yaml:"enabled"`
	MaxOutputBytes int64  `yaml:"max_output_bytes"`
	MaxOutputLines int    `yaml:"max_output_lines"`
	SpillDir       string `yaml:"spill_dir"`
	SpillPrefix    string `yaml:"spill_prefix"`
}

// LoadExecSpec reads and validates spec/exec.yaml from the embedded spec FS.
func LoadExecSpec() (ExecSpec, error) {
	return loadExecSpecFrom(harnez.DefaultFS, "spec/exec.yaml", "spec/schemas/exec.schema.json")
}

func loadExecSpecFrom(fsys fs.FS, specPath, schemaPath string) (ExecSpec, error) {
	data, err := fs.ReadFile(fsys, specPath)
	if err != nil {
		return ExecSpec{}, fmt.Errorf("read %s: %w", specPath, err)
	}
	schemaData, err := fs.ReadFile(fsys, schemaPath)
	if err != nil {
		return ExecSpec{}, fmt.Errorf("read %s: %w", schemaPath, err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		return ExecSpec{}, fmt.Errorf("parse %s: %w", specPath, err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		return ExecSpec{}, fmt.Errorf("parse %s: %w", schemaPath, err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		return ExecSpec{}, fmt.Errorf("resolve %s: %w", schemaPath, err)
	}
	if err := resolved.Validate(document); err != nil {
		return ExecSpec{}, fmt.Errorf("validate %s: %w", specPath, err)
	}
	var s ExecSpec
	if err := yaml.Unmarshal(data, &s); err != nil {
		return ExecSpec{}, fmt.Errorf("decode %s: %w", specPath, err)
	}
	return s, nil
}
