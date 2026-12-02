package usage

import (
	"bytes"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
	"ubunatic.com/harnez"
	"ubunatic.com/harnez/internal/usagestore"
)

const usageSpecPath = "spec/usage.yaml"

type usageSpec struct {
	ClaudeConfigDirs         []string           `yaml:"claude_config_dirs"`
	DebugLabels              usageDebugLabels   `yaml:"debug_labels"`
	AGYQuota                 agyQuotaSpec       `yaml:"agy_quota"`
	WatchLoadingLabel        string             `yaml:"watch_loading_label"`
	AGYMeterMaxAge           string             `yaml:"agy_meter_max_age"`
	CollectorCadence         string             `yaml:"collector_cadence"`
	CacheStalenessMultiplier yaml.Node          `yaml:"cache_staleness_multiplier"`
	DisplayStaleness         string             `yaml:"display_staleness"`
	AgentQuotaWarnPercent    float64            `yaml:"agent_quota_warn_percent"`
	AgentQuotaMaxReadingAge  string             `yaml:"agent_quota_max_reading_age"`
	TurnQuotaPairing         quotaPairSpec      `yaml:"turn_quota_pairing"`
	TurnQuota                turnQuotaSpec      `yaml:"turn_quota"`
	Providers                usageProvidersSpec `yaml:"providers"`
	Windows                  usageWindowsSpec   `yaml:"windows"`
	UsageReport              usageReportSpec    `yaml:"usage_report"`
	CollectorTimeout         string             `yaml:"collector_timeout"`
	PassiveDedupeInterval    string             `yaml:"passive_dedupe_interval"`
	PassiveUpdatePath        string             `yaml:"passive_update_path"`
	UsageStoreBusyTimeout    string             `yaml:"usage_store_busy_timeout"`
	HistorySnapshotEvery     string             `yaml:"history_snapshot_interval"`
	ExportHostKey            string             `yaml:"export_host_key"`
	ClientHeartbeatInterval  string             `yaml:"client_heartbeat_interval"`
	ClientTimeout            string             `yaml:"client_timeout"`
	CatchupFetchThreshold    string             `yaml:"catchup_fetch_threshold"`
	NVIDIASMITimeout         string             `yaml:"nvidia_smi_timeout"`
	NVIDIASMICacheTTL        string             `yaml:"nvidia_smi_cache_ttl"`
	RemoteCommandTimeout     string             `yaml:"remote_command_timeout"`
	SSHConnectTimeout        string             `yaml:"ssh_connect_timeout"`
	RemoteLoadPollAttached   string             `yaml:"remote_load_poll_interval_attached"`
	RemoteLoadPollDetached   string             `yaml:"remote_load_poll_interval_detached"`
	RemoteLoadLiveThreshold  string             `yaml:"remote_load_live_threshold"`
	RemoteLoadStaleness      string             `yaml:"remote_load_staleness"`
	PowerPeakSaveInterval    string             `yaml:"power_peak_save_interval"`
	StrataEndpoints          []string           `yaml:"strata_endpoints"`
	StrataTimeout            string             `yaml:"strata_timeout"`
	StrataCacheTTL           string             `yaml:"strata_cache_ttl"`
	UsageKillLog             usageKillLogSpec   `yaml:"usage_kill_log"`
	ViewModes                usageViewModesSpec `yaml:"view_modes"`
}

type turnQuotaSpec struct {
	Timeout            string `yaml:"timeout"`
	CompactCacheMaxAge string `yaml:"compact_cache_max_age"`
}

// turnQuotaSpecValues loads turn_quota from spec/usage.yaml (issue 1303 M2): the
// turn-quota fetch timeout and the compaction sample's cache age. Nothing here
// defaults them: a missing or invalid value is an error.
func turnQuotaSpecValues() (timeout, compactCacheMaxAge time.Duration, err error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return 0, 0, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return 0, 0, err
	}
	timeout, err = time.ParseDuration(spec.TurnQuota.Timeout)
	if err != nil {
		return 0, 0, fmt.Errorf("turn_quota.timeout: %w", err)
	}
	compactCacheMaxAge, err = time.ParseDuration(spec.TurnQuota.CompactCacheMaxAge)
	if err != nil {
		return 0, 0, fmt.Errorf("turn_quota.compact_cache_max_age: %w", err)
	}
	if timeout <= 0 || compactCacheMaxAge <= 0 {
		return 0, 0, fmt.Errorf("turn_quota values must be positive")
	}
	return timeout, compactCacheMaxAge, nil
}

type quotaPairSpec struct {
	ResetTolerance    string `yaml:"reset_tolerance"`
	SnapshotTolerance string `yaml:"snapshot_tolerance"`
}

type usageReportSpec struct {
	UnexplainedTolerancePct *float64 `yaml:"unexplained_tolerance_pct"`
	MinSessionQuotaPct      *float64 `yaml:"min_session_quota_pct"`
	MinLocalFactor          *float64 `yaml:"min_local_factor"`
	MinRatioWeeklyPct       *float64 `yaml:"min_ratio_weekly_pct"`
	MinSessionFiveHourPct   *float64 `yaml:"min_session_five_hour_pct"`
}

// ClaudeConfigDirs returns the Claude config directories from spec/usage.yaml,
// replaced by ~/.config/harnez/local.yaml usage.claude_config_dirs when non-empty.
// Leading ~ is expanded against os.UserHomeDir(). An empty list falls back to
// the spec default.
func ClaudeConfigDirs() ([]string, error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return nil, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, err
	}
	if len(spec.ClaudeConfigDirs) == 0 {
		return nil, fmt.Errorf("claude_config_dirs is missing from %s", usageSpecPath)
	}
	raw := spec.ClaudeConfigDirs
	cfg, _, err := LoadLocalConfig("")
	if err != nil {
		return nil, err
	}
	if cfg != nil && len(cfg.Usage.ClaudeConfigDirs) > 0 {
		raw = cfg.Usage.ClaudeConfigDirs
	}
	home, homeErr := os.UserHomeDir()
	expand := func(list []string) []string {
		out := make([]string, 0, len(list))
		for _, p := range list {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if p == "~" && homeErr == nil {
				p = home
			} else if strings.HasPrefix(p, "~/") && homeErr == nil {
				p = filepath.Join(home, p[2:])
			}
			out = append(out, filepath.Clean(p))
		}
		return out
	}
	out := expand(raw)
	if len(out) == 0 {
		out = expand(spec.ClaudeConfigDirs)
	}
	return out, nil
}

// ReportFiveHourSpec returns usage_report.min_ratio_weekly_pct and
// usage_report.min_session_five_hour_pct from spec/usage.yaml (ticket 1308 M2).
// A missing value is an error.
func ReportFiveHourSpec() (minRatioWeeklyPct, minSessionFiveHourPct float64, err error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return 0, 0, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return 0, 0, err
	}
	if spec.UsageReport.MinRatioWeeklyPct == nil {
		return 0, 0, fmt.Errorf("usage_report.min_ratio_weekly_pct is missing")
	}
	if spec.UsageReport.MinSessionFiveHourPct == nil {
		return 0, 0, fmt.Errorf("usage_report.min_session_five_hour_pct is missing")
	}
	return *spec.UsageReport.MinRatioWeeklyPct, *spec.UsageReport.MinSessionFiveHourPct, nil
}

// ReportMinLocalFactor returns usage_report.min_local_factor from
// spec/usage.yaml (ticket 1302 M4): a rise whose local API cost over its plan
// cost is below this is quiet, not explained locally. A missing value is an error.
func ReportMinLocalFactor() (float64, error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return 0, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return 0, err
	}
	if spec.UsageReport.MinLocalFactor == nil {
		return 0, fmt.Errorf("usage_report.min_local_factor is missing")
	}
	return *spec.UsageReport.MinLocalFactor, nil
}

// ReportMinSessionQuotaPct returns usage_report.min_session_quota_pct from
// spec/usage.yaml (ticket 1302 M3): a session with less attributed quota gets
// no factor. A missing value is an error.
func ReportMinSessionQuotaPct() (float64, error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return 0, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return 0, err
	}
	if spec.UsageReport.MinSessionQuotaPct == nil {
		return 0, fmt.Errorf("usage_report.min_session_quota_pct is missing")
	}
	return *spec.UsageReport.MinSessionQuotaPct, nil
}

// ReportUnexplainedTolerancePct returns usage_report.unexplained_tolerance_pct
// from spec/usage.yaml (ticket 1302 M1). Nothing here defaults it: a missing
// value is an error.
func ReportUnexplainedTolerancePct() (float64, error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return 0, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return 0, err
	}
	if spec.UsageReport.UnexplainedTolerancePct == nil {
		return 0, fmt.Errorf("usage_report.unexplained_tolerance_pct is missing")
	}
	return *spec.UsageReport.UnexplainedTolerancePct, nil
}

// TurnQuotaResetTolerance returns turn_quota_pairing.reset_tolerance from
// spec/usage.yaml (ticket 1302 M1), the jitter allowed between two reset_at
// values of one window.
func TurnQuotaResetTolerance() (time.Duration, error) {
	tol, err := turnQuotaPairTolerance()
	return tol.Reset, err
}

// turnQuotaPairTolerance loads the turn quota pairing tolerances from
// spec/usage.yaml (ticket 1301 M4). Nothing here defaults them: a missing or
// invalid value is an error.
func turnQuotaPairTolerance() (usagestore.PairTolerance, error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return usagestore.PairTolerance{}, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return usagestore.PairTolerance{}, err
	}
	reset, err := time.ParseDuration(spec.TurnQuotaPairing.ResetTolerance)
	if err != nil {
		return usagestore.PairTolerance{}, fmt.Errorf("turn_quota_pairing.reset_tolerance: %w", err)
	}
	snapshot, err := time.ParseDuration(spec.TurnQuotaPairing.SnapshotTolerance)
	if err != nil {
		return usagestore.PairTolerance{}, fmt.Errorf("turn_quota_pairing.snapshot_tolerance: %w", err)
	}
	if reset <= 0 || snapshot <= 0 {
		return usagestore.PairTolerance{}, fmt.Errorf("turn_quota_pairing tolerances must be positive")
	}
	return usagestore.PairTolerance{Reset: reset, Snapshot: snapshot}, nil
}

type usageProvidersSpec struct {
	ClaudeUsageURL         string `yaml:"claude_usage_url"`
	ClaudeUsageTimeout     string `yaml:"claude_usage_timeout"`
	CodexUsageURL          string `yaml:"codex_usage_url"`
	AGYUsageTimeout        string `yaml:"agy_usage_timeout"`
	AGYTurnQuotaTimeout    string `yaml:"agy_turn_quota_timeout"`
	AGYAuthBackoffCooldown string `yaml:"agy_auth_backoff_cooldown"`
	AGYLiveFetch           *bool  `yaml:"agy_live_fetch"`
}

type usageWindowsSpec struct {
	ClaudeWeeklyName   string `yaml:"claude_weekly_name"`
	ClaudeFiveHourName string `yaml:"claude_five_hour_name"`
	WeeklyLength       string `yaml:"weekly_length"`
	FiveHourLength     string `yaml:"five_hour_length"`
}

// usageEndpoints is the parsed providers and windows block (issue 1317).
type usageEndpoints struct {
	ClaudeUsageURL, CodexUsageURL                                                    string
	ClaudeWeeklyName, ClaudeFiveHourName                                             string
	ClaudeUsageTimeout, AGYUsageTimeout, AGYTurnQuotaTimeout, AGYAuthBackoffCooldown time.Duration
	WeeklyLength, FiveHourLength                                                     time.Duration
	AGYLiveFetch                                                                     bool
}

// endpoints parses and validates providers and windows. Nothing defaults them:
// a missing or invalid value is an error, because the embedded spec is code.
func (s usageSpec) endpoints() (usageEndpoints, error) {
	var e usageEndpoints
	for _, u := range []struct {
		key, val string
		dst      *string
	}{
		{"providers.claude_usage_url", s.Providers.ClaudeUsageURL, &e.ClaudeUsageURL},
		{"providers.codex_usage_url", s.Providers.CodexUsageURL, &e.CodexUsageURL},
	} {
		if !strings.HasPrefix(u.val, "https://") {
			return usageEndpoints{}, fmt.Errorf("%s: %s must be an https URL", usageSpecPath, u.key)
		}
		*u.dst = u.val
	}
	for _, n := range []struct {
		key, val string
		dst      *string
	}{
		{"windows.claude_weekly_name", s.Windows.ClaudeWeeklyName, &e.ClaudeWeeklyName},
		{"windows.claude_five_hour_name", s.Windows.ClaudeFiveHourName, &e.ClaudeFiveHourName},
	} {
		if n.val == "" {
			return usageEndpoints{}, fmt.Errorf("%s: %s must not be empty", usageSpecPath, n.key)
		}
		*n.dst = n.val
	}
	for _, d := range []struct {
		key, raw string
		dst      *time.Duration
	}{
		{"providers.claude_usage_timeout", s.Providers.ClaudeUsageTimeout, &e.ClaudeUsageTimeout},
		{"providers.agy_usage_timeout", s.Providers.AGYUsageTimeout, &e.AGYUsageTimeout},
		{"providers.agy_turn_quota_timeout", s.Providers.AGYTurnQuotaTimeout, &e.AGYTurnQuotaTimeout},
		{"providers.agy_auth_backoff_cooldown", s.Providers.AGYAuthBackoffCooldown, &e.AGYAuthBackoffCooldown},
		{"windows.weekly_length", s.Windows.WeeklyLength, &e.WeeklyLength},
		{"windows.five_hour_length", s.Windows.FiveHourLength, &e.FiveHourLength},
	} {
		v, err := time.ParseDuration(d.raw)
		if err != nil || v <= 0 {
			return usageEndpoints{}, fmt.Errorf("%s: %s must be a positive duration", usageSpecPath, d.key)
		}
		*d.dst = v
	}
	if e.AGYTurnQuotaTimeout <= e.AGYUsageTimeout {
		return usageEndpoints{}, fmt.Errorf("%s: providers.agy_turn_quota_timeout must exceed providers.agy_usage_timeout", usageSpecPath)
	}
	if s.Providers.AGYLiveFetch == nil {
		return usageEndpoints{}, fmt.Errorf("%s: providers.agy_live_fetch is required", usageSpecPath)
	}
	e.AGYLiveFetch = *s.Providers.AGYLiveFetch
	return e, nil
}

// mustUsageEndpoints returns the validated providers and windows block. Invalid
// embedded values are a build defect, so this panics like the other accessors.
func mustUsageEndpoints() usageEndpoints {
	if _, _, _, _, _, err := usageDurations(); err != nil {
		panic(err)
	}
	return usageSpecEndpoints
}

// ClaudeUsageURL is the Claude OAuth usage endpoint (providers.claude_usage_url).
func ClaudeUsageURL() string { return mustUsageEndpoints().ClaudeUsageURL }

// CodexUsageURL is the Codex usage endpoint (providers.codex_usage_url).
func CodexUsageURL() string { return mustUsageEndpoints().CodexUsageURL }

// ClaudeWeeklyWindowName is the quota-history window name of Claude's all-models
// weekly window (windows.claude_weekly_name). Quota-history rows copy it.
func ClaudeWeeklyWindowName() string { return mustUsageEndpoints().ClaudeWeeklyName }

// ClaudeFiveHourWindowName is the quota-history window name of Claude's 5-hour
// session window (windows.claude_five_hour_name, ticket 1308 M1).
func ClaudeFiveHourWindowName() string { return mustUsageEndpoints().ClaudeFiveHourName }

// WeeklyWindowLength is the length of the all-models weekly quota window.
func WeeklyWindowLength() time.Duration { return mustUsageEndpoints().WeeklyLength }

// FiveHourWindowLength is the length of Claude's 5-hour session window.
func FiveHourWindowLength() time.Duration { return mustUsageEndpoints().FiveHourLength }

// AGYTurnQuotaTimeout bounds one AGY turn-quota reading: one /usage probe plus margin.
func AGYTurnQuotaTimeout() time.Duration { return mustUsageEndpoints().AGYTurnQuotaTimeout }

func claudeUsageTimeout() time.Duration { return mustUsageEndpoints().ClaudeUsageTimeout }

func agyUsageTimeout() time.Duration { return mustUsageEndpoints().AGYUsageTimeout }

func agyAuthBackoffCooldown() time.Duration { return mustUsageEndpoints().AGYAuthBackoffCooldown }

// AGYLiveFetchDefault reports whether providers.agy_live_fetch is enabled in
// spec/usage.yaml.
func AGYLiveFetchDefault() bool { return mustUsageEndpoints().AGYLiveFetch }

// agyLiveFetchEnabled reports whether live `agy -p "/usage"` polling is
// enabled for homeDir: local.yaml usage.agy_live_fetch overrides spec/usage.yaml
// when present.
func agyLiveFetchEnabled(homeDir string) bool {
	if cfg, _, err := LoadLocalConfig(homeDir); err == nil && cfg != nil && cfg.Usage.AGYLiveFetch != nil {
		return *cfg.Usage.AGYLiveFetch
	}
	return AGYLiveFetchDefault()
}

type usageKillLogSpec struct {
	Path        string `yaml:"path"`
	MaxBytes    int64  `yaml:"max_bytes"`
	Backups     int    `yaml:"backups"`
	CheckBudget string `yaml:"check_budget"`
}

func usageKillLogSettings() (usageKillLogSpec, time.Duration, error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return usageKillLogSpec{}, 0, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return usageKillLogSpec{}, 0, err
	}
	killLog := spec.UsageKillLog
	if killLog.Path == "" || killLog.MaxBytes <= 0 || killLog.Backups < 0 {
		return usageKillLogSpec{}, 0, fmt.Errorf("%s: usage_kill_log path, positive max_bytes, and non-negative backups are required", usageSpecPath)
	}
	budget, err := time.ParseDuration(killLog.CheckBudget)
	if err != nil || budget <= 0 {
		return usageKillLogSpec{}, 0, fmt.Errorf("%s: usage_kill_log.check_budget must be a positive duration", usageSpecPath)
	}
	return killLog, budget, nil
}

type agyQuotaSpec struct {
	DefaultPool string `yaml:"default_pool"`
	ModelPools  []struct {
		Contains []string `yaml:"contains"`
		Pool     string   `yaml:"pool"`
	} `yaml:"model_pools"`
	MeterBuckets []struct {
		Bucket string `yaml:"bucket"`
		Group  string `yaml:"group"`
		Window string `yaml:"window"`
	} `yaml:"meter_buckets"`
}

func agyQuotaSettings() (agyQuotaSpec, error) {
	data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
	if err != nil {
		return agyQuotaSpec{}, err
	}
	var spec usageSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return agyQuotaSpec{}, err
	}
	if spec.AGYQuota.DefaultPool == "" || len(spec.AGYQuota.ModelPools) == 0 || len(spec.AGYQuota.MeterBuckets) == 0 {
		return agyQuotaSpec{}, fmt.Errorf("%s: agy_quota settings are required", usageSpecPath)
	}
	return spec.AGYQuota, nil
}

type usageViewModesSpec struct {
	Default      string                       `yaml:"default"`
	WatchDefault string                       `yaml:"watch_default"`
	Modes        map[string]usageViewModeSpec `yaml:"modes"`
}

type usageViewModeSpec struct {
	Panels       []string `yaml:"panels"`
	TokenDetails *bool    `yaml:"token_details"`
	TitleBar     *bool    `yaml:"title_bar"`
	StatusBar    *bool    `yaml:"status_bar"`
	HiddenList   *bool    `yaml:"hidden_list"`
	OverflowHint *bool    `yaml:"overflow_hint"`
}

func (s usageViewModeSpec) tokenDetails() bool { return s.TokenDetails != nil && *s.TokenDetails }
func (s usageViewModeSpec) titleBar() bool     { return s.TitleBar != nil && *s.TitleBar }
func (s usageViewModeSpec) statusBar() bool    { return s.StatusBar != nil && *s.StatusBar }
func (s usageViewModeSpec) hiddenList() bool   { return s.HiddenList != nil && *s.HiddenList }
func (s usageViewModeSpec) overflowHint() bool { return s.OverflowHint != nil && *s.OverflowHint }

var (
	usageSpecOnce                 sync.Once
	usageSpecAge                  time.Duration
	usageSpecCadence              time.Duration
	usageSpecTimeout              time.Duration
	usageSpecDedupe               time.Duration
	usageSpecPassivePath          string
	usageSpecStoreBusyTimeout     time.Duration
	usageSpecErr                  error
	usageSpecLoadingLabel         string
	usageSpecHistoryEvery         time.Duration
	usageSpecHostKey              string
	usageSpecHeartbeatEvery       time.Duration
	usageSpecClientTimeout        time.Duration
	usageSpecCatchupThreshold     time.Duration
	usageSpecViewModes            usageViewModesSpec
	usageSpecNVTimeout            time.Duration
	usageSpecNVCacheTTL           time.Duration
	usageSpecRemoteCommandTimeout time.Duration
	usageSpecSSHConnectTimeout    time.Duration
	usageSpecRemotePollAttached   time.Duration
	usageSpecRemotePollDetached   time.Duration
	usageSpecRemoteLiveThreshold  time.Duration
	usageSpecRemoteStaleness      time.Duration
	usageSpecStrata               strataPolicy
	usageSpecCachePolicy          cacheFreshnessPolicy
	usageSpecEndpoints            usageEndpoints
)

type cacheFreshnessPolicy struct {
	cadence, cacheStaleness, displayStaleness time.Duration
}

func (s usageSpec) cachePolicy() (cacheFreshnessPolicy, error) {
	cadence, err := time.ParseDuration(s.CollectorCadence)
	if err != nil || cadence <= 0 {
		return cacheFreshnessPolicy{}, fmt.Errorf("%s: collector_cadence must be a positive duration", usageSpecPath)
	}
	var multiplier int64
	if s.CacheStalenessMultiplier.Tag != "!!int" || s.CacheStalenessMultiplier.Decode(&multiplier) != nil || multiplier <= 0 || multiplier > math.MaxInt64/int64(cadence) {
		return cacheFreshnessPolicy{}, fmt.Errorf("%s: cache_staleness_multiplier must be positive and fit within a duration", usageSpecPath)
	}
	display, err := time.ParseDuration(s.DisplayStaleness)
	if err != nil || display <= 0 {
		return cacheFreshnessPolicy{}, fmt.Errorf("%s: display_staleness must be a positive duration", usageSpecPath)
	}
	return cacheFreshnessPolicy{cadence, cadence * time.Duration(multiplier), display}, nil
}

// Embedded specs are application code: invalid policy is a build defect,
// never a reason to silently substitute different freshness thresholds.
func mustCacheFreshnessPolicy() cacheFreshnessPolicy {
	if _, _, _, _, _, err := usageDurations(); err != nil {
		panic(err)
	}
	return usageSpecCachePolicy
}

func agyMeterMaxAge() (time.Duration, error) {
	age, _, _, _, _, err := usageDurations()
	return age, err
}

func collectorPolicy() (time.Duration, time.Duration, error) {
	_, cadence, timeout, _, _, err := usageDurations()
	return cadence, timeout, err
}

// historySnapshotInterval is the minimum gap between two usage-history
// snapshots that live collection records for one host (issue 735).
func historySnapshotInterval() (time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecHistoryEvery, err
}

// nvidiaSMIPolicy returns the nvidia-smi call timeout and how long one
// reading is reused before nvidia-smi runs again (issue 765).
func nvidiaSMIPolicy() (time.Duration, time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecNVTimeout, usageSpecNVCacheTTL, err
}

// ExportHostKeyRelativePath returns the relative path from spec/usage.yaml
// where the export host HMAC key is stored (issue 735).
func ExportHostKeyRelativePath() (string, error) {
	_, _, _, _, _, err := usageDurations()
	if err != nil {
		return "", err
	}
	if usageSpecHostKey == "" {
		return "export-host-key", nil
	}
	return usageSpecHostKey, nil
}

// PassiveDedupeInterval returns the collector's duplicate suppression interval.
func PassiveDedupeInterval() (time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecDedupe, err
}

func PassiveUpdatePath() (string, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecPassivePath, err
}

// UsageStoreBusyTimeout bounds best-effort writes during compact projection.
func UsageStoreBusyTimeout() (time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecStoreBusyTimeout, err
}

// ClientHeartbeatPolicy returns the client heartbeat interval, client expiry timeout,
// and catch-up fetch threshold from spec/usage.yaml (issue 714 M3).
func ClientHeartbeatPolicy() (time.Duration, time.Duration, time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecHeartbeatEvery, usageSpecClientTimeout, usageSpecCatchupThreshold, err
}

// RemoteCommandTimeouts returns the maximum remote command duration and SSH
// connection timeout from spec/usage.yaml.
func RemoteCommandTimeouts() (time.Duration, time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecRemoteCommandTimeout, usageSpecSSHConnectTimeout, err
}

// RemoteLoadPolicy returns the attached/detached polling intervals and how old
// a cached remote load reading may be before it is shown as stale (issues 879, 920).
func RemoteLoadPolicy() (time.Duration, time.Duration, time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecRemotePollAttached, usageSpecRemotePollDetached, usageSpecRemoteStaleness, err
}

// RemoteLoadLiveThreshold returns the configured age at which a sample stops being live.
func RemoteLoadLiveThreshold() (time.Duration, error) {
	_, _, _, _, _, err := usageDurations()
	return usageSpecRemoteLiveThreshold, err
}

func usageDurations() (time.Duration, time.Duration, time.Duration, time.Duration, time.Duration, error) {
	usageSpecOnce.Do(func() {
		data, err := fs.ReadFile(harnez.DefaultFS, usageSpecPath)
		if err != nil {
			usageSpecErr = fmt.Errorf("read embedded %s: %w", usageSpecPath, err)
			return
		}
		usageSpecAge, usageSpecCadence, usageSpecTimeout, usageSpecDedupe, usageSpecStoreBusyTimeout, usageSpecErr = parseUsageSpec(data)
		if usageSpecErr != nil {
			return
		}
		var spec usageSpec
		if err := yaml.Unmarshal(data, &spec); err == nil {
			usageSpecCachePolicy, _ = spec.cachePolicy() // Validated by parseUsageSpec.
			usageSpecPassivePath = spec.PassiveUpdatePath
			usageSpecLoadingLabel = spec.WatchLoadingLabel
			usageSpecHistoryEvery, _ = time.ParseDuration(spec.HistorySnapshotEvery)
			usageSpecHostKey = spec.ExportHostKey
			usageSpecHeartbeatEvery, _ = time.ParseDuration(spec.ClientHeartbeatInterval)
			usageSpecClientTimeout, _ = time.ParseDuration(spec.ClientTimeout)
			usageSpecCatchupThreshold, _ = time.ParseDuration(spec.CatchupFetchThreshold)
			usageSpecViewModes = spec.ViewModes
			usageSpecNVTimeout, _ = time.ParseDuration(spec.NVIDIASMITimeout)
			usageSpecNVCacheTTL, _ = time.ParseDuration(spec.NVIDIASMICacheTTL)
			usageSpecRemoteCommandTimeout, _ = time.ParseDuration(spec.RemoteCommandTimeout)
			usageSpecSSHConnectTimeout, _ = time.ParseDuration(spec.SSHConnectTimeout)
			usageSpecRemotePollAttached, _ = time.ParseDuration(spec.RemoteLoadPollAttached)
			usageSpecRemotePollDetached, _ = time.ParseDuration(spec.RemoteLoadPollDetached)
			usageSpecRemoteLiveThreshold, _ = time.ParseDuration(spec.RemoteLoadLiveThreshold)
			usageSpecRemoteStaleness, _ = time.ParseDuration(spec.RemoteLoadStaleness)
			usageSpecStrata.endpoints = spec.StrataEndpoints
			usageSpecStrata.timeout, _ = time.ParseDuration(spec.StrataTimeout)
			usageSpecStrata.ttl, _ = time.ParseDuration(spec.StrataCacheTTL)
			usageSpecEndpoints, _ = spec.endpoints() // Validated by parseUsageSpec.
		}
	})
	return usageSpecAge, usageSpecCadence, usageSpecTimeout, usageSpecDedupe, usageSpecStoreBusyTimeout, usageSpecErr
}

func parseUsageSpec(data []byte) (time.Duration, time.Duration, time.Duration, time.Duration, time.Duration, error) {
	var spec usageSpec
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&spec); err != nil {
		return 0, 0, 0, 0, 0, fmt.Errorf("parse embedded %s: %w", usageSpecPath, err)
	}
	if spec.WatchLoadingLabel == "" {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: watch_loading_label must not be empty", usageSpecPath)
	}
	if err := spec.ViewModes.validate(); err != nil {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: %w", usageSpecPath, err)
	}
	age, err := time.ParseDuration(spec.AGYMeterMaxAge)
	if err != nil || age <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: agy_meter_max_age must be a positive duration", usageSpecPath)
	}
	cachePolicy, err := spec.cachePolicy()
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}
	if _, _, err := spec.quotaNoticePolicy(); err != nil {
		return 0, 0, 0, 0, 0, err
	}
	timeout, err := time.ParseDuration(spec.CollectorTimeout)
	if err != nil || timeout <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: collector_timeout must be a positive duration", usageSpecPath)
	}
	dedupe, err := time.ParseDuration(spec.PassiveDedupeInterval)
	if err != nil || dedupe <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: passive_dedupe_interval must be a positive duration", usageSpecPath)
	}
	if !strings.HasPrefix(spec.PassiveUpdatePath, "/") || strings.ContainsAny(spec.PassiveUpdatePath, "?#") {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: passive_update_path must be an absolute route path", usageSpecPath)
	}
	if every, err := time.ParseDuration(spec.HistorySnapshotEvery); err != nil || every <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: history_snapshot_interval must be a positive duration", usageSpecPath)
	}
	if strings.TrimSpace(spec.ExportHostKey) == "" {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: export_host_key must not be empty", usageSpecPath)
	}
	if nvTimeout, err := time.ParseDuration(spec.NVIDIASMITimeout); err != nil || nvTimeout <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: nvidia_smi_timeout must be a positive duration", usageSpecPath)
	}
	if nvTTL, err := time.ParseDuration(spec.NVIDIASMICacheTTL); err != nil || nvTTL <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: nvidia_smi_cache_ttl must be a positive duration", usageSpecPath)
	}
	if remoteTimeout, err := time.ParseDuration(spec.RemoteCommandTimeout); err != nil || remoteTimeout <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: remote_command_timeout must be a positive duration", usageSpecPath)
	}
	if connectTimeout, err := time.ParseDuration(spec.SSHConnectTimeout); err != nil || connectTimeout <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: ssh_connect_timeout must be a positive duration", usageSpecPath)
	}
	remotePollAttached, err := time.ParseDuration(spec.RemoteLoadPollAttached)
	if err != nil || remotePollAttached <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: remote_load_poll_interval_attached must be a positive duration", usageSpecPath)
	}
	remotePollDetached, err := time.ParseDuration(spec.RemoteLoadPollDetached)
	if err != nil || remotePollDetached <= 0 || remotePollDetached < remotePollAttached {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: remote_load_poll_interval_detached must be positive and no shorter than remote_load_poll_interval_attached", usageSpecPath)
	}
	remoteStaleness, err := time.ParseDuration(spec.RemoteLoadStaleness)
	if err != nil || remoteStaleness <= remotePollAttached {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: remote_load_staleness must be longer than the attached poll interval", usageSpecPath)
	}
	remoteLiveThreshold, err := time.ParseDuration(spec.RemoteLoadLiveThreshold)
	if err != nil || remoteLiveThreshold <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: remote_load_live_threshold must be a positive duration", usageSpecPath)
	}
	if len(spec.StrataEndpoints) == 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: strata_endpoints must list at least one URL", usageSpecPath)
	}
	if d, err := time.ParseDuration(spec.StrataTimeout); err != nil || d <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: strata_timeout must be a positive duration", usageSpecPath)
	}
	if d, err := time.ParseDuration(spec.StrataCacheTTL); err != nil || d <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: strata_cache_ttl must be a positive duration", usageSpecPath)
	}
	if hbInterval, err := time.ParseDuration(spec.ClientHeartbeatInterval); err != nil || hbInterval <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: client_heartbeat_interval must be a positive duration", usageSpecPath)
	}
	if clientTimeout, err := time.ParseDuration(spec.ClientTimeout); err != nil || clientTimeout <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: client_timeout must be a positive duration", usageSpecPath)
	}
	if catchup, err := time.ParseDuration(spec.CatchupFetchThreshold); err != nil || catchup <= 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: catchup_fetch_threshold must be a positive duration", usageSpecPath)
	}
	storeBusy, err := time.ParseDuration(spec.UsageStoreBusyTimeout)
	if err != nil || storeBusy <= 0 || storeBusy > time.Second {
		return 0, 0, 0, 0, 0, fmt.Errorf("%s: usage_store_busy_timeout must be between 1ns and 1s", usageSpecPath)
	}
	if _, err := spec.endpoints(); err != nil {
		return 0, 0, 0, 0, 0, err
	}
	return age, cachePolicy.cadence, timeout, dedupe, storeBusy, nil
}

func (s usageViewModesSpec) validate() error {
	if s.WatchDefault != "" && s.WatchDefault != "normal" && s.WatchDefault != "compact" && s.WatchDefault != "minimal" {
		return fmt.Errorf("view_modes.watch_default must be normal, compact, or minimal")
	}
	if s.Default != "normal" && s.Default != "compact" && s.Default != "minimal" {
		return fmt.Errorf("view_modes.default must be normal, compact, or minimal")
	}
	if len(s.Modes) != 3 {
		return fmt.Errorf("view_modes.modes must define normal, compact, and minimal")
	}
	validPanels := map[string]bool{
		"table": true, "all_usage": true, "processes": true, "load": true,
		"power": true, "mic": true, "remote_load": true, "strata": true,
	}
	for _, name := range []string{"normal", "compact", "minimal"} {
		mode, ok := s.Modes[name]
		if !ok || len(mode.Panels) == 0 {
			return fmt.Errorf("view_modes.modes.%s must define at least one panel", name)
		}
		if mode.TokenDetails == nil || mode.TitleBar == nil || mode.StatusBar == nil || mode.HiddenList == nil || mode.OverflowHint == nil {
			return fmt.Errorf("view_modes.modes.%s must define token_details, title_bar, status_bar, hidden_list, and overflow_hint", name)
		}
		seen := make(map[string]bool, len(mode.Panels))
		for _, panel := range mode.Panels {
			if !validPanels[panel] {
				return fmt.Errorf("view_modes.modes.%s contains unknown panel %q", name, panel)
			}
			if seen[panel] {
				return fmt.Errorf("view_modes.modes.%s repeats panel %q", name, panel)
			}
			seen[panel] = true
		}
	}
	return nil
}

func usageViewMode(mode string, compact, minimal bool) usageViewModeSpec {
	mode = usageViewModeName(mode, compact, minimal)
	definition, ok := usageSpecViewModes.Modes[mode]
	if !ok {
		panic(fmt.Sprintf("%s: unknown usage view mode %q", usageSpecPath, mode))
	}
	return definition
}

func usageViewModeName(mode string, compact, minimal bool) string {
	_, _, _, _, _, err := usageDurations()
	if err != nil {
		panic(err)
	}
	if mode == "" {
		switch {
		case minimal:
			mode = "minimal"
		case compact:
			mode = "compact"
		default:
			mode = usageSpecViewModes.Default
		}
	}
	if _, ok := usageSpecViewModes.Modes[mode]; !ok {
		panic(fmt.Sprintf("%s: unknown usage view mode %q", usageSpecPath, mode))
	}
	return mode
}

// DefaultUsageViewMode returns the mode declared by the embedded usage spec.
func DefaultUsageViewMode() (string, error) {
	_, _, _, _, _, err := usageDurations()
	if err != nil {
		return "", err
	}
	return usageSpecViewModes.Default, nil
}

// DefaultUsageWatchViewMode returns the interactive start mode from the spec.
func DefaultUsageWatchViewMode() (string, error) {
	mode, err := DefaultUsageViewMode()
	if err != nil {
		return "", err
	}
	if usageSpecViewModes.WatchDefault == "" {
		return mode, nil
	}
	return usageSpecViewModes.WatchDefault, nil
}
