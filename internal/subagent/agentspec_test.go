package subagent

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"gopkg.in/yaml.v3"
	"ubunatic.com/harnez"
	"ubunatic.com/harnez/internal/pickdocs"
)

func TestRoleModelsValidatedWithoutTraits(t *testing.T) {
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/agent.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec map[string]any
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	delete(spec, "model_traits")
	data, err = yaml.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	_, err = parseAgentSpec(data)
	if err == nil || !strings.Contains(err.Error(), "trait") {
		t.Fatalf("missing trait validation: %v", err)
	}
}

func TestPickDocsMatchAgentSpec(t *testing.T) {
	spec, err := agentSpecOnce()
	if err != nil {
		t.Fatal(err)
	}
	md, err := pickdocs.Markdown(harnez.DefaultFS)
	if err != nil {
		t.Fatal(err)
	}
	for name, role := range spec.Roles {
		for trait, chain := range role.Models {
			value := strings.Join(chain, ", ")
			if value == "" {
				value = "unset"
			}
			def := ""
			if role.DefaultModel == trait {
				def = "yes"
			}
			row := "| " + name + " | " + trait + " | " + spec.ModelTraits[trait] + " | " + value + " | " + def + " |"
			if !strings.Contains(md, row) {
				t.Errorf("missing row %q", row)
			}
		}
	}
}

// guidanceModelRef matches model:tier specs such as sol:med or claude:haiku:high in guidance text.
var guidanceModelRef = regexp.MustCompile(`\b[a-z][a-z0-9]*(?::[a-z][a-z0-9]*)?:(?:low|med|high|xhigh|max)\b`)

func TestModelGuidanceAndLeanSprintDefaults(t *testing.T) {
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/agent.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Models map[string]ModelGuide `yaml:"models"`
	}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	// Roles are owner picks that change with the catalog; test only that each
	// listed role exists (mechanical is a listing label, not a spawnable role).
	roles := shippedSpec(t).Roles
	for name, model := range spec.Models {
		for _, role := range strings.Split(model.Roles, ",") {
			role = strings.TrimSpace(role)
			if _, ok := roles[role]; !ok && role != "mechanical" && role != "" {
				t.Errorf("%s lists unknown role %q", name, role)
			}
		}
	}
	// Guidance wording is owner prose and changes with every reassessment; test
	// only that it exists and that the model:tier specs it names still resolve.
	for name, model := range spec.Models {
		if strings.TrimSpace(model.Use) == "" {
			t.Errorf("%s has no use guidance", name)
		}
		for _, text := range []string{model.Use, model.UseMed} {
			for _, ref := range guidanceModelRef.FindAllString(text, -1) {
				if _, err := ResolveModel(ref); err != nil {
					t.Errorf("%s guidance names %q, which does not resolve: %v", name, ref, err)
				}
			}
		}
		if model.GuidanceSourceURL == "" {
			continue
		}
		if u, err := url.Parse(model.GuidanceSourceURL); err != nil || u.Scheme != "https" || u.Host == "" {
			t.Errorf("%s guidance_source_url = %q, want an https URL", name, model.GuidanceSourceURL)
		}
	}
	skill, err := fs.ReadFile(harnez.DefaultFS, "docs/commands/lean-sprint.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{"`--role dev --model lean` for standard work", "`--role dev --model std` for moderate work", "`--role dev --model smart` for complex work", "`--role dev --model fast` for easy work", "`--role dev --model cheap` for low-cost work", "exceeds 100k tokens costs 5x on every rate", "harnez compacts Haiku at 100k by default; override via `agent.compact_thresholds`"} {
		if !strings.Contains(string(skill), phrase) {
			t.Errorf("lean-sprint skill missing %q", phrase)
		}
	}
	if strings.Contains(string(skill), "Prefer `luna` first") {
		t.Error("lean-sprint skill still prefers Luna first")
	}
}

// Every leaf role resolves the core traits, so a trait that works for one role never fails for
// another (issue 1241: --role reviewer --model lean was rejected).
func TestLeafRolesDefineCoreTraits(t *testing.T) {
	spec, err := agentSpecOnce()
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"developer", "advisor", "reviewer"} {
		for _, trait := range []string{"cheap", "lean", "smart"} {
			if len(spec.Roles[role].Models[trait]) == 0 {
				t.Errorf("role %s lacks core trait %s", role, trait)
			}
		}
	}
}

func TestKnownModelEntriesCostByTierAndEffortRows(t *testing.T) {
	guides := shippedGuides(t)
	entries := KnownModelEntries()
	if len(entries) == 0 {
		t.Fatal("no model entries")
	}
	for _, entry := range entries {
		i := strings.LastIndex(entry.Spec, ":")
		guide, ok := guides[entry.Spec[:i]]
		if !ok {
			t.Errorf("%s has no spec model entry", entry.Spec)
			continue
		}
		if want := expectedCost(guide, entry.Model.Tier); entry.Cost != want || want < 0 {
			t.Errorf("%s cost = %d, want spec cost %d", entry.Spec, entry.Cost, want)
		}
	}
}

func TestEmbeddedAgentSpecLoadsAndResolves(t *testing.T) {
	spec, err := loadAgentSpec()
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/agent.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		DefaultModel string `yaml:"default_model"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if raw.DefaultModel == "" || spec.DefaultModel != raw.DefaultModel {
		t.Fatalf("default=%q, spec/agent.yaml has %q", spec.DefaultModel, raw.DefaultModel)
	}
	model, err := DefaultModel()
	if err != nil || model.Provider != "claude" {
		t.Fatalf("model=%#v err=%v", model, err)
	}
	if spec.ExternalSessions["codex"].Format != "jsonl" {
		t.Fatalf("Codex external session spec = %#v", spec.ExternalSessions["codex"])
	}
	if spec.ReplyHistoryLimit != 20 {
		t.Fatalf("reply history limit = %d, want 20", spec.ReplyHistoryLimit)
	}
	if spec.CompactThreshold != 200000 {
		t.Fatalf("compact threshold = %d, want spec/agent.yaml compact_threshold_tokens 200000", spec.CompactThreshold)
	}
	if spec.AutoCompact.CodexOnDemandLimitTokens != 50000 || spec.AutoCompact.CodexStatusPrompt != "summarise your known status in one line" {
		t.Fatalf("Codex on-demand settings = %#v", spec.AutoCompact)
	}
}

func TestKnownErrorChecksMatchAgentSchema(t *testing.T) {
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/agent.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	schemaData, err := fs.ReadFile(harnez.DefaultFS, "spec/schemas/agent.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		t.Fatal(err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolved.Validate(document); err != nil {
		t.Fatalf("agent spec does not match schema: %v", err)
	}
	for _, invalid := range []any{0, -1, "80000"} {
		document["compact_thresholds"] = map[string]any{"claude:haiku:low": invalid}
		if err := resolved.Validate(document); err == nil {
			t.Errorf("schema accepted invalid compact threshold %#v", invalid)
		}
	}
	document["compact_thresholds"] = map[string]any{"claude:haiku:low": 80000}
	validAuto := document["auto_compact"].(map[string]any)
	for key, invalid := range map[string]any{"codex_on_demand_limit_tokens": 0, "codex_status_prompt": " "} {
		original := validAuto[key]
		validAuto[key] = invalid
		if err := resolved.Validate(document); err == nil {
			t.Errorf("schema accepted invalid %s", key)
		}
		validAuto[key] = original
	}
	for _, invalid := range []any{true, 42, "unexpected"} {
		validAuto["default_mode"] = invalid
		if err := resolved.Validate(document); err == nil {
			t.Errorf("schema accepted invalid compaction mode %#v", invalid)
		}
	}
	validAuto["default_mode"] = "manual"
	validAuto["provider_modes"] = map[string]any{"agy": false}
	if err := resolved.Validate(document); err == nil {
		t.Error("schema accepted a boolean provider mode")
	}
	validAuto["provider_modes"] = map[string]any{}
	validAuto["watchdog_grace_ms"] = "20000"
	if err := resolved.Validate(document); err == nil {
		t.Error("schema accepted a string watchdog grace")
	}
	checks, err := KnownErrorChecks()
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) == 0 || checks[0].Provider != "agy" || checks[0].MatchText != "Individual quota reached" {
		t.Fatalf("first known error check = %#v", checks)
	}
}

func TestExternalSessionSchemaDeclaresRuntimeFields(t *testing.T) {
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/schemas/agent.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	type schemaNode struct {
		MinProperties        int                    `json:"minProperties"`
		Required             []string               `json:"required"`
		Properties           map[string]*schemaNode `json:"properties"`
		AdditionalProperties json.RawMessage        `json:"additionalProperties"`
	}
	var schema struct {
		Required   []string               `json:"required"`
		Properties map[string]*schemaNode `json:"properties"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	contains := func(values []string, target string) bool {
		for _, value := range values {
			if value == target {
				return true
			}
		}
		return false
	}
	if !contains(schema.Required, "external_sessions") {
		t.Fatal("agent schema does not require external_sessions")
	}
	external := schema.Properties["external_sessions"]
	if external == nil {
		t.Fatal("agent schema is missing external_sessions")
	}
	if external.MinProperties < 1 {
		t.Fatal("external_sessions schema must require at least one provider")
	}
	var provider schemaNode
	if err := json.Unmarshal(external.AdditionalProperties, &provider); err != nil {
		t.Fatal("external_sessions schema must define provider entries")
	}
	for _, field := range []string{"root", "pattern", "format", "record_type_path", "record_type", "max_record_bytes", "name_prefix", "available_status", "fields"} {
		if _, ok := provider.Properties[field]; !ok {
			t.Errorf("external provider schema is missing %q", field)
		}
	}
	fields := provider.Properties["fields"]
	if fields == nil {
		t.Fatal("external provider schema is missing fields")
	}
	for _, field := range []string{"id", "working_dir", "model_provider", "source", "created_at"} {
		if !contains(fields.Required, field) {
			t.Errorf("external field mapping schema does not require %q", field)
		}
	}
}

func TestRoleSchemaDeclaresDescriptionsAndAliases(t *testing.T) {
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/schemas/agent.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	var roles struct {
		AdditionalProperties struct {
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"additionalProperties"`
	}
	if err := json.Unmarshal(schema.Properties["roles"], &roles); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"description", "aliases", "spawns", "rules", "auto_approve_tools"} {
		if _, ok := roles.AdditionalProperties.Properties[name]; !ok {
			t.Errorf("role schema is missing %q", name)
		}
	}
	if !containsString(roles.AdditionalProperties.Required, "description") {
		t.Fatal("role schema does not require descriptions")
	}
}

func TestRoleAutoApproveToolsFromSpec(t *testing.T) {
	for _, tc := range []struct {
		role string
		want bool
	}{
		{"advisor", true},
		{"reviewer", true},
		{"review", true},
		{"developer", false},
		{"orchestrator", false},
	} {
		got, err := RoleAutoApproveTools(tc.role)
		if err != nil || got != tc.want {
			t.Errorf("RoleAutoApproveTools(%q) = %v, %v; want %v", tc.role, got, err, tc.want)
		}
	}
	if _, err := RoleAutoApproveTools("wizard"); err == nil {
		t.Fatal("unknown role must be an error")
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func TestParseAgentSpecRejectsBadDefault(t *testing.T) {
	for _, data := range []string{"{}", "default_model: codex:missing:low\n"} {
		if _, err := parseAgentSpec([]byte(data)); err == nil {
			t.Fatalf("parse %q unexpectedly succeeded", data)
		}
	}
}

func TestParseAgentSpecRequiresExternalSessionDiscovery(t *testing.T) {
	data := "default_model: codex:luna:low\nrole_classify_timeout_ms: 1500\nreply_history_limit: 20\ncompact_threshold_tokens: 200000\n" + testAutoCompactYAML + "default_role: a\nroles:\n  a: {description: fine, spawns: [], rules: fine}\n"
	if _, err := parseAgentSpec([]byte(data)); err == nil || !strings.Contains(err.Error(), "external_sessions") {
		t.Fatalf("parse without external_sessions = %v, want required provider error", err)
	}
}

func TestResolveModelBareAliases(t *testing.T) {
	for _, alias := range []string{"luna", "sol", "astra", "haiku", "flash38"} {
		if _, err := ResolveModel(alias); err != nil {
			t.Errorf("alias %q: %v", alias, err)
		}
	}
	if _, err := ResolveModel("unknown"); err == nil {
		t.Fatal("unknown alias unexpectedly resolved")
	}
}

func TestCodexModelsResolveToGPT(t *testing.T) {
	checked := 0
	for key, entry := range shippedModels(t) {
		if entry.Model.Provider != "codex" {
			continue
		}
		if !strings.HasPrefix(entry.Model.Name, "gpt-") {
			t.Errorf("%s name = %q, want a gpt- model", key, entry.Model.Name)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no codex models in the spec")
	}
}

func TestResolveModelBareSonnetOpusAmbiguous(t *testing.T) {
	// The spec selects the Claude model as preferred when provider aliases collide.
	for alias, want := range map[string]string{"sonnet": "claude:sonnet", "opus": "claude:opus"} {
		model, err := ResolveModel(alias)
		if err != nil {
			t.Errorf("alias %q: %v", alias, err)
			continue
		}
		if got := model.Provider + ":" + model.Name; got != want {
			t.Errorf("alias %q resolved to %q, want %q", alias, got, want)
		}
	}
	for _, spec := range []string{"claude:sonnet", "claude:opus", "agy:sonnet", "agy:opus"} {
		if _, err := ResolveModel(spec); err != nil {
			t.Errorf("spec %q: %v", spec, err)
		}
	}
}

func TestAgentSpecContextModes(t *testing.T) {
	names, err := ContextModeNames()
	if err != nil {
		t.Fatalf("ContextModeNames() failed: %v", err)
	}
	expected := []string{"default", "no-skills", "plain"}
	for _, exp := range expected {
		found := false
		for _, name := range names {
			if name == exp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected context mode %q not found in %v", exp, names)
		}
	}

	def, err := ResolveContextMode("")
	if err != nil {
		t.Fatalf("ResolveContextMode(\"\") failed: %v", err)
	}
	if def.Skills == nil || !*def.Skills {
		t.Errorf("expected default mode skills to be true")
	}

	noSkills, err := ResolveContextMode("no-skills")
	if err != nil {
		t.Fatalf("ResolveContextMode(\"no-skills\") failed: %v", err)
	}
	if noSkills.Skills == nil || *noSkills.Skills {
		t.Errorf("expected no-skills mode skills to be false")
	}
	if noSkills.MCP == nil || *noSkills.MCP {
		t.Errorf("expected no-skills mode mcp to be false")
	}

	plain, err := ResolveContextMode("plain")
	if err != nil {
		t.Fatalf("ResolveContextMode(\"plain\") failed: %v", err)
	}
	if plain.Skills == nil || *plain.Skills {
		t.Errorf("expected plain mode skills to be false")
	}
	if plain.ContextFiles == nil || *plain.ContextFiles {
		t.Errorf("expected plain mode context_files to be false")
	}
	if len(plain.Tools) != 6 {
		t.Errorf("expected plain mode to have 6 tools, got %v", plain.Tools)
	}

	if _, err := ResolveContextMode("non-existent-mode"); err == nil || !strings.Contains(err.Error(), "unknown context mode") {
		t.Errorf("expected error for non-existent-mode, got %v", err)
	}
}

func TestAgentSpecRolesAndCheckSpawn(t *testing.T) {
	if r, err := DefaultRole(); err != nil || r != "developer" {
		t.Fatalf("default role = %q, %v", r, err)
	}
	names, err := RoleNames()
	if err != nil || strings.Join(names, ",") != "advisor,developer,orchestrator,reviewer" {
		t.Fatalf("roles = %v, %v", names, err)
	}
	for _, tc := range []struct{ caller, target, want string }{
		{"", "orchestrator", ""}, {"", "developer", ""},
		{"orchestrator", "developer", ""}, {"orchestrator", "reviewer", ""}, {"orchestrator", "advisor", ""},
		{"orchestrator", "orchestrator", "may only start developer, reviewer, advisor"},
		{"developer", "developer", "the host runs live harnez agent checks after your commit"}, {"reviewer", "developer", "the host runs live harnez agent checks after your commit"}, {"advisor", "reviewer", "the host runs live harnez agent checks after your commit"},
		{"", "wizard", "unknown agent role"}, {"wizard", "developer", "unknown agent role"},
	} {
		err := CheckSpawn(tc.caller, tc.target)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Fatalf("CheckSpawn(%q, %q) = %v, want %q", tc.caller, tc.target, err, tc.want)
		}
	}
	for role, leaf := range map[string]bool{"developer": true, "reviewer": true, "advisor": true, "orchestrator": false, "": false, "wizard": false} {
		if IsLeafRole(role) != leaf {
			t.Fatalf("IsLeafRole(%q) = %v, want %v", role, !leaf, leaf)
		}
	}
	for _, role := range names {
		if rules, err := RoleRules(role); err != nil || rules == "" {
			t.Fatalf("RoleRules(%q) = %q, %v", role, rules, err)
		}
	}
	for alias, want := range map[string]string{
		"explorer": "advisor", "scout": "advisor", "auditor": "advisor", "planner": "advisor",
		"searcher": "advisor",
		"coder":    "developer", "worker": "developer", "implementer": "developer",
		"critic": "reviewer", "checker": "reviewer", "lead": "orchestrator", "coordinator": "orchestrator",
		"developer": "developer",
	} {
		if got, err := ResolveRole(alias); err != nil || got != want {
			t.Errorf("ResolveRole(%q) = %q, %v; want %q", alias, got, err, want)
		}
	}
	if _, err := ResolveRole("wizard"); err == nil || !strings.Contains(err.Error(), "known roles:") || !strings.Contains(err.Error(), "explorer") {
		t.Fatalf("unknown role error = %v, want role catalog", err)
	}
	for _, nearMiss := range []string{"Searcher", "searchers", " searcher", "searcher "} {
		if got, err := ResolveRole(nearMiss); got != "" || err == nil || !strings.Contains(err.Error(), "unknown agent role") {
			t.Errorf("ResolveRole(%q) = %q, %v; want unknown role error", nearMiss, got, err)
		}
	}
}

func TestResolveRoleDynamicStaticBeforeClassifierAndGracefulFallback(t *testing.T) {
	old := runRoleClassifier
	t.Cleanup(func() { runRoleClassifier = old })
	calls := 0
	runRoleClassifier = func(_ context.Context, input string, _ agentSpec) (string, error) {
		calls++
		if input != "code author" {
			t.Fatalf("classifier input = %q", input)
		}
		return "developer", nil
	}
	if got, classified, err := ResolveRoleDynamic("developer"); err != nil || classified || got != "developer" {
		t.Fatalf("canonical role = %q, classified=%v, err=%v", got, classified, err)
	}
	if got, classified, err := ResolveRoleDynamic("explorer"); err != nil || classified || got != "advisor" {
		t.Fatalf("alias role = %q, classified=%v, err=%v", got, classified, err)
	}
	if got, classified, err := ResolveRoleDynamic("searcher"); err != nil || classified || got != "advisor" {
		t.Fatalf("searcher role = %q, classified=%v, err=%v; want static advisor alias", got, classified, err)
	}
	if got, classified, err := ResolveRoleDynamic("code author"); err != nil || !classified || got != "developer" {
		t.Fatalf("dynamic role = %q, classified=%v, err=%v", got, classified, err)
	}
	if calls != 1 {
		t.Fatalf("classifier calls = %d, want 1", calls)
	}
	runRoleClassifier = func(context.Context, string, agentSpec) (string, error) {
		return "", errors.New("neus unavailable")
	}
	if _, _, err := ResolveRoleDynamic("wizard"); err == nil || !strings.Contains(err.Error(), "known roles:") || !strings.Contains(err.Error(), "explorer") {
		t.Fatalf("fallback error = %v, want role catalog", err)
	}
}

const testAutoCompactYAML = "auto_compact: {default_mode: manual, provider_modes: {}, watchdog_grace_ms: 20000, codex_on_demand_limit_tokens: 50000, codex_status_prompt: status}\n"
const testStreamYAML = "stream: {confirm_timeout_ms: 10000, heartbeat_schedule_ms: [30000, 60000], heartbeat_repeat_ms: 300000, async_deadline_ms: 60000, jules_create_poll_ms: 50, wait_poll_ms: 100}\n"

func TestParseAgentSpecRejectsBrokenRoles(t *testing.T) {
	base := "default_model: codex:luna:low\nrole_classify_timeout_ms: 1500\nreply_history_limit: 20\ncompact_threshold_tokens: 200000\n" + testAutoCompactYAML + testStreamYAML + testExternalSessionSpecYAML
	for name, doc := range map[string]string{
		"default role undefined": base + "default_role: nobody\nroles:\n  a: {description: fine, spawns: [], rules: x}\n",
		"spawns undefined role":  base + "default_role: a\nroles:\n  a: {description: fine, spawns: [b], rules: x}\n",
		"spawns itself":          base + "default_role: a\nroles:\n  a: {description: fine, spawns: [a], rules: x}\n",
		"empty rules":            base + "default_role: a\nroles:\n  a: {description: fine, spawns: [], rules: ' '}\n",
		"empty description":      base + "default_role: a\nroles:\n  a: {spawns: [], rules: x, description: ' '}\n",
		"multiline description":  base + "default_role: a\nroles:\n  a:\n    description: |\n      first\n      second\n    spawns: []\n    rules: x\n",
		"duplicate alias":        base + "default_role: a\nroles:\n  a: {spawns: [], rules: x, description: fine, aliases: [same]}\n  b: {spawns: [], rules: y, description: fine, aliases: [same]}\n",
		"alias shadows role":     base + "default_role: a\nroles:\n  a: {spawns: [], rules: x, description: fine, aliases: [b]}\n  b: {spawns: [], rules: y, description: fine}\n",
	} {
		if _, err := parseAgentSpec([]byte(doc)); err == nil {
			t.Fatalf("%s: want error", name)
		}
	}
	if _, err := parseAgentSpec([]byte(base + "default_role: a\nroles:\n  a: {description: fine, spawns: [], rules: fine}\n")); err != nil {
		t.Fatal(err)
	}
	for _, broken := range []string{strings.Replace(base, "codex_on_demand_limit_tokens: 50000", "codex_on_demand_limit_tokens: 0", 1), strings.Replace(base, "codex_status_prompt: status", "codex_status_prompt: ' '", 1)} {
		if _, err := parseAgentSpec([]byte(broken + "default_role: a\nroles:\n  a: {description: fine, spawns: [], rules: fine}\n")); err == nil {
			t.Error("accepted invalid Codex on-demand setting")
		}
	}
	noThreshold := strings.Replace(base, "compact_threshold_tokens: 200000\n", "", 1)
	if _, err := parseAgentSpec([]byte(noThreshold + "default_role: a\nroles:\n  a: {description: fine, spawns: [], rules: fine}\n")); err == nil || !strings.Contains(err.Error(), "compact_threshold_tokens") {
		t.Fatalf("missing compact_threshold_tokens: err = %v", err)
	}
}

func TestParseAgentSpecDoesNotMutateModelAliases(t *testing.T) {
	before := KnownModels()
	if _, err := parseAgentSpec([]byte("default_model: custom:x:low\nrole_classify_timeout_ms: 1500\nreply_history_limit: 20\ndefault_role: a\ncompact_threshold_tokens: 200000\n" + testAutoCompactYAML + testStreamYAML + testExternalSessionSpecYAML + "models:\n  custom:x: {provider: custom, name: x, tier: low}\nroles:\n  a: {description: fine, spawns: [], rules: fine}\n")); err != nil {
		t.Fatal(err)
	}
	after := KnownModels()
	if len(before) != len(after) {
		t.Fatalf("parse mutated aliases: before=%d after=%d", len(before), len(after))
	}
}

const testExternalSessionSpecYAML = `jules: {base_url: "https://jules.test", config_path: "~/.jules/config.json", poll_interval_ms: 1, wait_timeout_ms: 1, request_timeout_ms: 1, max_poll_errors: 1, completed_pr_polls: 0, sync_remote: origin, sync_branch: main, sync_timeout_ms: 1}
external_sessions:
  fixture:
    root: "{home}/sessions"
    pattern: "*.jsonl"
    format: jsonl
    record_type_path: type
    record_type: session_meta
    max_record_bytes: 1024
    active_match_window_seconds: 120
    name_prefix: fixture
    available_status: available
    fields: {id: payload.id, working_dir: payload.cwd, model_provider: payload.model_provider, source: payload.source, created_at: payload.timestamp}
`

func TestIsCostlyModel(t *testing.T) {
	tests := []struct {
		name      string
		modelSpec string
		want      bool
	}{
		{"cheap model", "codex:luna:low", false},
		{"costly sol", "codex:sol:high", true},
		{"costly argon", "agy:argon:high", true},
		{"costly astra wildcard matches explicitly", "codex:astra:high", true},
		{"costly fable explicitly", "claude:fable:high", true},
		{"alias to costly model", "sol:high", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := IsCostlyModel(tc.modelSpec)
			if err != nil {
				t.Fatalf("IsCostlyModel(%q) unexpected error: %v", tc.modelSpec, err)
			}
			if got != tc.want {
				t.Errorf("IsCostlyModel(%q) = %v, want %v", tc.modelSpec, got, tc.want)
			}
		})
	}
}

func TestModelCost(t *testing.T) {
	guides := shippedGuides(t)
	for _, entry := range KnownModelEntries() {
		i := strings.LastIndex(entry.Spec, ":")
		want := expectedCost(guides[entry.Spec[:i]], entry.Model.Tier)
		for _, spec := range []string{entry.Spec, entry.Model.Provider + ":" + entry.Model.Name + ":" + entry.Model.Tier} {
			got, ok := ModelCost(mustResolve(t, spec))
			if got != want || ok != (want > 0) {
				t.Errorf("ModelCost(%q) = (%d, %v), want (%d, %v)", spec, got, ok, want, want > 0)
			}
		}
	}
}

func TestStreamSettingsComeFromSpec(t *testing.T) {
	tm, err := StreamSettings()
	if err != nil {
		t.Fatal(err)
	}
	if tm.ConfirmTimeout != 10*time.Second || tm.HeartbeatRepeat != 5*time.Minute || tm.AsyncDeadline != time.Minute || tm.JulesCreatePoll != 50*time.Millisecond || tm.WaitPoll != 100*time.Millisecond {
		t.Fatalf("stream timings = %+v", tm)
	}
	if len(tm.HeartbeatSchedule) != 6 || tm.HeartbeatSchedule[0] != 30*time.Second || tm.HeartbeatSchedule[5] != 10*time.Minute {
		t.Fatalf("heartbeat schedule = %v", tm.HeartbeatSchedule)
	}
}

func TestParseAgentSpecRejectsBrokenStream(t *testing.T) {
	base := "default_model: codex:luna:low\nrole_classify_timeout_ms: 1500\nreply_history_limit: 20\ncompact_threshold_tokens: 200000\n" + testAutoCompactYAML + testExternalSessionSpecYAML + "default_role: a\nroles:\n  a: {description: fine, spawns: [], rules: fine}\n"
	for name, stream := range map[string]string{
		"missing stream":        "",
		"zero confirm":          "stream: {confirm_timeout_ms: 0, heartbeat_schedule_ms: [30000], heartbeat_repeat_ms: 300000, async_deadline_ms: 60000, jules_create_poll_ms: 50, wait_poll_ms: 100}\n",
		"empty schedule":        "stream: {confirm_timeout_ms: 1, heartbeat_schedule_ms: [], heartbeat_repeat_ms: 1, async_deadline_ms: 1, jules_create_poll_ms: 1, wait_poll_ms: 1}\n",
		"descending schedule":   "stream: {confirm_timeout_ms: 1, heartbeat_schedule_ms: [60000, 30000], heartbeat_repeat_ms: 1, async_deadline_ms: 1, jules_create_poll_ms: 1, wait_poll_ms: 1}\n",
		"non-positive schedule": "stream: {confirm_timeout_ms: 1, heartbeat_schedule_ms: [0], heartbeat_repeat_ms: 1, async_deadline_ms: 1, jules_create_poll_ms: 1, wait_poll_ms: 1}\n",
	} {
		doc := base
		if stream != "" {
			doc = strings.Replace(base, testAutoCompactYAML, testAutoCompactYAML+stream, 1)
		}
		if _, err := parseAgentSpec([]byte(doc)); err == nil {
			t.Fatalf("%s: want error", name)
		}
	}
}
