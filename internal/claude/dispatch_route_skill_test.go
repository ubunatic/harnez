package claude

import "testing"

// Issue 1344: the sprint skills check taia and its live peers before harnez agent dispatch.
func TestSprintSkillsCheckDispatchRouteBeforeHarnezAgent(t *testing.T) {
	cfg, _ := applySkillsForTest(t)
	routeNames := []string{
		"## Dispatch Route",
		"`SessionInfo`",
		"`ListAgents`",
		"`SendMessage`",
		"TAIA_SESSION_DIR",
		"Dispatch route: taia peer <name>",
		"Dispatch route: harnez agent start (<reason>)",
	}
	// Rule stems are matched against normalized (lower-case, single-spaced) text.
	routeRules := []string{"never `pm-*`", "4096", "never poll"}
	for _, c := range []skillCheck{
		{name: "lean-sprint", file: "docs/commands/lean-sprint.md", names: routeNames, rules: routeRules},
		{name: "lean-sprint-v1", file: "docs/commands/lean-sprint-v1.md", names: routeNames, rules: routeRules},
		{
			name:  "factory-sprint",
			file:  "docs/commands/factory-sprint.md",
			names: append([]string{"Developers always use `harnez agent start`"}, routeNames...),
			rules: routeRules,
		},
	} {
		checkInstalledSkill(t, cfg, c)
	}
}
