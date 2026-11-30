package claude

import (
	"reflect"
	"testing"
)

func TestTargetPathsAreDeduplicated(t *testing.T) {
	cfg := &Config{
		SkillsTarget:       "/shared",
		CodexSkillsTarget:  "/shared",
		ClaudeSkillsTarget: "/shared",
	}
	want := []string{"/shared"}
	if got := skillTargets(cfg); !reflect.DeepEqual(got, want) {
		t.Fatalf("skillTargets() = %#v, want %#v", got, want)
	}
}
