package usage

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
	"ubunatic.com/harnez"
)

// The providers and windows accessors read spec/usage.yaml (issue 1317): each
// one equals the embedded document's value, so the code cannot drift from it.
// The 5-hour window name is also the display label, so it is pinned here.
func TestProvidersAndWindowsComeFromSpec(t *testing.T) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		t.Fatal(err)
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	strs := []struct {
		name, got, want string
	}{
		{"ClaudeUsageURL", ClaudeUsageURL(), spec.Providers.ClaudeUsageURL},
		{"CodexUsageURL", CodexUsageURL(), spec.Providers.CodexUsageURL},
		{"ClaudeWeeklyWindowName", ClaudeWeeklyWindowName(), spec.Windows.ClaudeWeeklyName},
		{"ClaudeFiveHourWindowName", ClaudeFiveHourWindowName(), spec.Windows.ClaudeFiveHourName},
	}
	for _, s := range strs {
		if s.got == "" || s.got != s.want {
			t.Errorf("%s() = %q, spec value %q", s.name, s.got, s.want)
		}
	}
	if got := ClaudeFiveHourWindowName(); got != "Session (5-hour)" {
		t.Errorf("ClaudeFiveHourWindowName() = %q, want the display label %q", got, "Session (5-hour)")
	}
	durs := []struct {
		name string
		got  time.Duration
		raw  string
	}{
		{"claudeUsageTimeout", claudeUsageTimeout(), spec.Providers.ClaudeUsageTimeout},
		{"agyUsageTimeout", agyUsageTimeout(), spec.Providers.AGYUsageTimeout},
		{"AGYTurnQuotaTimeout", AGYTurnQuotaTimeout(), spec.Providers.AGYTurnQuotaTimeout},
		{"agyAuthBackoffCooldown", agyAuthBackoffCooldown(), spec.Providers.AGYAuthBackoffCooldown},
		{"WeeklyWindowLength", WeeklyWindowLength(), spec.Windows.WeeklyLength},
		{"FiveHourWindowLength", FiveHourWindowLength(), spec.Windows.FiveHourLength},
	}
	for _, d := range durs {
		want, err := time.ParseDuration(d.raw)
		if err != nil {
			t.Fatalf("%s: spec value %q: %v", d.name, d.raw, err)
		}
		if d.got != want {
			t.Errorf("%s() = %v, spec value %v", d.name, d.got, want)
		}
	}
	if spec.Providers.AGYLiveFetch == nil || AGYLiveFetchDefault() != *spec.Providers.AGYLiveFetch {
		t.Errorf("AGYLiveFetchDefault() = %v, spec value %v", AGYLiveFetchDefault(), spec.Providers.AGYLiveFetch)
	}
}

// The report's quiet-rise threshold comes from the spec (ticket 1302 M4): it
// loads, is non-negative, and the schema requires it, so a missing key is caught
// by the schema and by the loader.
func TestReportMinLocalFactorFromSpec(t *testing.T) {
	v, err := ReportMinLocalFactor()
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 || v < 0 {
		t.Fatalf("usage_report.min_local_factor = %v, want 1 from embedded spec", v)
	}
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/schemas/usage.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]struct {
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	report := schema.Properties["usage_report"]
	if !strings.Contains(strings.Join(report.Required, ","), "min_local_factor") || report.Properties["min_local_factor"] == nil {
		t.Fatalf("schema usage_report does not require min_local_factor: %+v", report)
	}
}

func TestEmbeddedUsageSpec(t *testing.T) {
	age, err := agyMeterMaxAge()
	if err != nil {
		t.Fatal(err)
	}
	if age != 5*time.Minute {
		t.Fatalf("AGY meter max age = %s, want 5m from embedded spec", age)
	}
	mode, err := DefaultUsageViewMode()
	if err != nil {
		t.Fatal(err)
	}
	if mode != "normal" {
		t.Fatalf("default usage view = %q, want normal from embedded spec", mode)
	}
	if watchMode, err := DefaultUsageWatchViewMode(); err != nil || watchMode != "minimal" {
		t.Fatalf("watch default = %q, %v; want minimal", watchMode, err)
	}
	storeBusy, err := UsageStoreBusyTimeout()
	if err != nil {
		t.Fatal(err)
	}
	if storeBusy != 25*time.Millisecond {
		t.Fatalf("usage store busy timeout = %s, want 25ms from embedded spec", storeBusy)
	}
	attached, detached, staleness, err := RemoteLoadPolicy()
	if err != nil {
		t.Fatal(err)
	}
	if attached != 10*time.Second || detached != 5*time.Minute || staleness != 5*time.Minute {
		t.Fatalf("remote load policy = %s/%s/%s, want 10s/5m/5m from embedded spec", attached, detached, staleness)
	}
	if live, err := RemoteLoadLiveThreshold(); err != nil || live != 20*time.Second {
		t.Fatalf("remote load live threshold = %s, %v; want 20s", live, err)
	}
	commandTimeout, connectTimeout, err := RemoteCommandTimeouts()
	if err != nil {
		t.Fatal(err)
	}
	if commandTimeout <= 0 || connectTimeout <= 0 {
		t.Fatalf("remote timeouts = %s/%s, want positive durations from embedded spec", commandTimeout, connectTimeout)
	}
	killLog, checkBudget, err := usageKillLogSettings()
	if err != nil {
		t.Fatal(err)
	}
	if killLog.Path != "harnez/usage-kills.jsonl" || killLog.MaxBytes <= 0 || killLog.Backups != 3 || checkBudget <= 0 {
		t.Fatalf("kill log settings = %+v, budget %s", killLog, checkBudget)
	}
}

func TestUsageSpecSchemaDeclaresAgeSetting(t *testing.T) {
	data, err := fs.ReadFile(harnez.DefaultFS, "spec/schemas/usage.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Required    []string       `json:"required"`
		Properties  map[string]any `json:"properties"`
		Definitions map[string]struct {
			Properties map[string]struct {
				MinItems int `json:"minItems"`
			} `json:"properties"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	if len(schema.Required) != 38 || schema.Properties["providers"] == nil || schema.Properties["windows"] == nil || schema.Properties["claude_config_dirs"] == nil || schema.Properties["usage_report"] == nil || schema.Properties["power_peak_save_interval"] == nil || schema.Properties["remote_load_live_threshold"] == nil || schema.Properties["remote_load_poll_interval_attached"] == nil || schema.Properties["remote_load_poll_interval_detached"] == nil || schema.Properties["remote_load_staleness"] == nil || schema.Properties["usage_kill_log"] == nil || schema.Properties["debug_labels"] == nil || schema.Properties["agent_quota_warn_percent"] == nil || schema.Properties["agent_quota_max_reading_age"] == nil || schema.Properties["agy_quota"] == nil || schema.Properties["cache_staleness_multiplier"] == nil || schema.Properties["display_staleness"] == nil || schema.Properties["nvidia_smi_timeout"] == nil || schema.Properties["nvidia_smi_cache_ttl"] == nil || schema.Properties["remote_command_timeout"] == nil || schema.Properties["ssh_connect_timeout"] == nil || schema.Properties["export_host_key"] == nil || schema.Properties["history_snapshot_interval"] == nil || schema.Properties["usage_store_busy_timeout"] == nil || schema.Properties["client_heartbeat_interval"] == nil || schema.Properties["client_timeout"] == nil || schema.Properties["catchup_fetch_threshold"] == nil || schema.Properties["watch_loading_label"] == nil || schema.Properties["agy_meter_max_age"] == nil || schema.Properties["collector_cadence"] == nil || schema.Properties["collector_timeout"] == nil || schema.Properties["passive_dedupe_interval"] == nil || schema.Properties["passive_update_path"] == nil || schema.Properties["view_modes"] == nil || schema.Properties["turn_quota"] == nil {
		t.Fatalf("usage schema does not define required agy_meter_max_age: %+v", schema)
	}
	if schema.Definitions["viewMode"].Properties["panels"].MinItems != 1 {
		t.Fatalf("usage schema must reject empty mode panel lists: %+v", schema.Definitions["viewMode"])
	}
}

func TestParseUsageSpecRejectsInvalidAge(t *testing.T) {
	valid := `agy_meter_max_age: 5m
collector_cadence: 5m
cache_staleness_multiplier: 1
display_staleness: 168h
agent_quota_warn_percent: 80
agent_quota_max_reading_age: 2m
collector_timeout: 2m
passive_dedupe_interval: 30s
passive_update_path: /usage/passive
history_snapshot_interval: 15m
export_host_key: export-host-key
usage_store_busy_timeout: 25ms
client_heartbeat_interval: 10s
client_timeout: 30s
catchup_fetch_threshold: 1m
nvidia_smi_timeout: 1s
nvidia_smi_cache_ttl: 2s
remote_command_timeout: 10s
ssh_connect_timeout: 5s
remote_load_poll_interval_attached: 10s
remote_load_poll_interval_detached: 5m
remote_load_live_threshold: 20s
remote_load_staleness: 5m
strata_endpoints:
  - http://localhost:8080
strata_timeout: 1s
strata_cache_ttl: 2s
watch_loading_label: Collecting usage
providers:
  claude_usage_url: https://api.anthropic.com/api/oauth/usage
  claude_usage_timeout: 20s
  codex_usage_url: https://chatgpt.com/backend-api/wham/usage
  agy_usage_timeout: 15s
  agy_turn_quota_timeout: 17s
  agy_auth_backoff_cooldown: 30m
  agy_live_fetch: true
windows:
  claude_weekly_name: Weekly (7-day)
  claude_five_hour_name: Session (5-hour)
  weekly_length: 168h
  five_hour_length: 5h
view_modes:
  default: normal
  modes:
    normal: &mode
      panels: [table]
      token_details: true
      title_bar: true
      status_bar: true
      hidden_list: true
      overflow_hint: true
    compact: *mode
    minimal: *mode
`
	if _, _, _, _, _, err := parseUsageSpec([]byte(valid)); err != nil {
		t.Fatalf("parseUsageSpec(valid) = %v, want the base fixture to parse", err)
	}
	invalid := []struct {
		name string
		data string
	}{
		{name: "zero age", data: strings.Replace(valid, "agy_meter_max_age: 5m", "agy_meter_max_age: 0s", 1)},
		{name: "invalid age", data: strings.Replace(valid, "agy_meter_max_age: 5m", "agy_meter_max_age: not-a-duration", 1)},
		{name: "unknown field", data: valid + "unknown: true\n"},
		{name: "empty export host key", data: strings.Replace(valid, "export_host_key: export-host-key", "export_host_key: ''", 1)},
		{name: "zero history snapshot interval", data: strings.Replace(valid, "history_snapshot_interval: 15m", "history_snapshot_interval: 0s", 1)},
		{name: "zero cadence", data: strings.Replace(valid, "collector_cadence: 5m", "collector_cadence: 0s", 1)},
		{name: "http claude usage url", data: strings.Replace(valid, "https://api.anthropic.com/api/oauth/usage", "http://api.anthropic.com/api/oauth/usage", 1)},
		{name: "empty claude weekly name", data: strings.Replace(valid, "claude_weekly_name: Weekly (7-day)", "claude_weekly_name: ''", 1)},
		{name: "zero weekly length", data: strings.Replace(valid, "weekly_length: 168h", "weekly_length: 0s", 1)},
		{name: "turn quota not above usage timeout", data: strings.Replace(valid, "agy_turn_quota_timeout: 17s", "agy_turn_quota_timeout: 15s", 1)},
		{name: "zero remote command timeout", data: strings.Replace(valid, "remote_command_timeout: 10s", "remote_command_timeout: 0s", 1)},
		{name: "invalid ssh connect timeout", data: strings.Replace(valid, "ssh_connect_timeout: 5s", "ssh_connect_timeout: invalid", 1)},
		{name: "zero remote load attached poll", data: strings.Replace(valid, "remote_load_poll_interval_attached: 10s", "remote_load_poll_interval_attached: 0s", 1)},
		{name: "invalid remote load detached poll", data: strings.Replace(valid, "remote_load_poll_interval_detached: 5m", "remote_load_poll_interval_detached: soon", 1)},
		{name: "detached poll shorter than attached", data: strings.Replace(valid, "remote_load_poll_interval_detached: 5m", "remote_load_poll_interval_detached: 5s", 1)},
		{name: "remote load staleness not above attached poll", data: strings.Replace(valid, "remote_load_staleness: 5m", "remote_load_staleness: 5s", 1)},
		{name: "missing remote load staleness", data: strings.Replace(valid, "remote_load_staleness: 5m\n", "", 1)},
		{name: "missing cadence", data: strings.Replace(valid, "collector_cadence: 5m\n", "", 1)},
		{name: "missing multiplier", data: strings.Replace(valid, "cache_staleness_multiplier: 1\n", "", 1)},
		{name: "zero multiplier", data: strings.Replace(valid, "cache_staleness_multiplier: 1", "cache_staleness_multiplier: 0", 1)},
		{name: "negative multiplier", data: strings.Replace(valid, "cache_staleness_multiplier: 1", "cache_staleness_multiplier: -1", 1)},
		{name: "fractional multiplier", data: strings.Replace(valid, "cache_staleness_multiplier: 1", "cache_staleness_multiplier: 1.5", 1)},
		{name: "overflowing cache age", data: strings.Replace(valid, "cache_staleness_multiplier: 1", "cache_staleness_multiplier: 9223372036854775807", 1)},
		{name: "missing display age", data: strings.Replace(valid, "display_staleness: 168h\n", "", 1)},
		{name: "zero display age", data: strings.Replace(valid, "display_staleness: 168h", "display_staleness: 0s", 1)},
		{name: "negative display age", data: strings.Replace(valid, "display_staleness: 168h", "display_staleness: -1h", 1)},
		{name: "invalid display age", data: strings.Replace(valid, "display_staleness: 168h", "display_staleness: nope", 1)},
		{name: "missing passive update path", data: strings.Replace(valid, "passive_update_path: /usage/passive\n", "", 1)},
		{name: "missing mode field", data: strings.Replace(valid, "      token_details: true\n", "", 1)},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, _, _, err := parseUsageSpec([]byte(tc.data)); err == nil {
				t.Fatalf("parseUsageSpec() succeeded, want validation error")
			}
		})
	}
}
