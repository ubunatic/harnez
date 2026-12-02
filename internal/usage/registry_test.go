package usage

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ubunatic.com/harnez/internal/agymeter"
)

func TestUsageRegistryRunsIndependentCollectorsAndReportsDiagnostics(t *testing.T) {
	started := make(chan struct{})
	registry, err := NewRegistry(
		Collector{ID: "slow", Provider: "slow", Cadence: time.Minute, Timeout: time.Second, Collect: func(ctx context.Context) (AgentUsage, error) {
			close(started)
			<-ctx.Done()
			return AgentUsage{AgentID: "slow"}, ctx.Err()
		}},
		Collector{ID: "fast", Provider: "fast", Cadence: time.Minute, Timeout: time.Second, Collect: func(context.Context) (AgentUsage, error) {
			<-started
			return AgentUsage{AgentID: "fast", Session: &QuotaWindow{Name: "quota", UsedPercent: 25}}, nil
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	var diagnostics []CollectorDiagnostic
	got := registry.Collect(context.Background(), nil, func(d CollectorDiagnostic) { diagnostics = append(diagnostics, d) })
	if len(got) != 2 || len(diagnostics) != 2 {
		t.Fatalf("collectors=%d diagnostics=%d", len(got), len(diagnostics))
	}
	seen := map[string]CollectorDiagnostic{}
	for _, d := range diagnostics {
		seen[d.ID] = d
	}
	if seen["slow"].Duration <= 0 || seen["slow"].Error == "" {
		t.Errorf("slow diagnostic = %+v", seen["slow"])
	}
	if seen["fast"].Duration <= 0 || seen["fast"].Error != "" {
		t.Errorf("fast diagnostic = %+v", seen["fast"])
	}
}

func TestUsageNewRegistryDeclaresProviderCapabilitiesAndSpecPolicy(t *testing.T) {
	home := t.TempDir()
	registry, err := newUsageRegistry(home, http.DefaultClient, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.collectors) != 4 {
		t.Fatalf("collectors = %d, want Claude/Codex/AGY/AGY-meter", len(registry.collectors))
	}
	for _, c := range registry.collectors {
		if c.Cadence != 5*time.Minute || c.Timeout != 2*time.Minute || len(c.Capabilities) == 0 {
			t.Errorf("collector policy = %+v", c)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini")); !os.IsNotExist(err) {
		t.Fatalf("registry construction unexpectedly accessed AGY home: %v", err)
	}
}

func TestUsageRegistryKeepsAGYMeterSeparateAndMergesOnce(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	geminiDir := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(geminiDir, 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	remaining := .75
	writeTestAGYMeterRows(t, home, []agymeter.Record{{Time: now, Kind: "quota", Bucket: "gemini-weekly", Remaining: &remaining, Reset: now.Add(time.Hour).Format(time.RFC3339)}})
	registry, err := newUsageRegistry(home, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	var meterRegistered bool
	for _, c := range registry.collectors {
		if c.ID == "agy-meter" && c.Provider == "agy" && c.Capabilities[1] == "passive" {
			meterRegistered = true
		}
	}
	if !meterRegistered {
		t.Fatal("AGY meter collector not registered separately")
	}
	agents := registry.Collect(context.Background(), nil, nil)
	if len(agents) != 3 {
		t.Fatalf("agents = %d, want meter merged into AGY", len(agents))
	}
	var agy AgentUsage
	for _, a := range agents {
		if a.AgentID == "agy" {
			agy = a
		}
	}
	if len(agy.ModelGroups) != 1 || len(agy.ModelGroups[0].Windows) != 1 || agy.ModelGroups[0].Windows[0].Source != "agy-meter" {
		t.Fatalf("AGY meter reading = %+v", agy.ModelGroups)
	}
}

// TestMergeCollectorUsageKeepsOneCopyOfSharedModelGroup covers AGY's live CLI
// and meter reporting the same model groups at different precision and reading
// times. The usage box showed each shared group twice. Each group must appear
// once, from the newer reading; a group only one collector reports is kept.
func TestMergeCollectorUsageKeepsOneCopyOfSharedModelGroup(t *testing.T) {
	t0 := time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)
	group := func(name, source string, pct float64) ModelGroup {
		return ModelGroup{Name: name, Windows: []QuotaWindow{{Name: "Weekly", Source: source, UsedPercent: pct}}}
	}
	findGroup := func(t *testing.T, groups []ModelGroup, name string) ModelGroup {
		t.Helper()
		var found []ModelGroup
		for _, g := range groups {
			if g.Name == name {
				found = append(found, g)
			}
		}
		if len(found) != 1 {
			t.Fatalf("%q appears %d times, want once in %+v", name, len(found), groups)
		}
		return found[0]
	}
	live := AgentUsage{AgentID: "agy", Name: "Antigravity (AGY)", LastRefreshed: t0, ModelGroups: []ModelGroup{
		group("Gemini Models", "agy", 76),
		group("Claude and GPT models", "agy", 100),
	}}

	newer := AgentUsage{AgentID: "agy", LastRefreshed: t0.Add(time.Minute), ModelGroups: []ModelGroup{
		group("Gemini Models", "agy-meter", 75.96),
		group("Claude and GPT models", "agy-meter", 100),
		group("Only Meter", "agy-meter", 5),
	}}
	merged := mergeCollectorUsage(live, newer)
	if len(merged.ModelGroups) != 3 {
		t.Fatalf("merged groups = %d, want 3: %+v", len(merged.ModelGroups), merged.ModelGroups)
	}
	if got := findGroup(t, merged.ModelGroups, "Gemini Models").Windows[0]; got.Source != "agy-meter" || got.UsedPercent != 75.96 {
		t.Errorf("newer reading not kept for Gemini Models: %+v", got)
	}
	findGroup(t, merged.ModelGroups, "Only Meter")

	older := AgentUsage{AgentID: "agy", LastRefreshed: t0.Add(-time.Minute), ModelGroups: []ModelGroup{
		group("Gemini Models", "agy-meter", 50),
	}}
	merged = mergeCollectorUsage(live, older)
	if len(merged.ModelGroups) != 2 {
		t.Fatalf("merged groups = %d, want 2: %+v", len(merged.ModelGroups), merged.ModelGroups)
	}
	if got := findGroup(t, merged.ModelGroups, "Gemini Models").Windows[0]; got.Source != "agy" || got.UsedPercent != 76 {
		t.Errorf("older reading replaced the newer one: %+v", got)
	}
	if live.ModelGroups[0].Windows[0].UsedPercent != 76 {
		t.Errorf("merge changed the primary's groups: %+v", live.ModelGroups)
	}
}

func TestUsageRegistryWritesRemoteLoadObservation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	snapshot := &LoadSnapshot{CPU: CPULoad{NumCPU: 8, CPUPercent: 12.5, CPUPercentOk: true}}
	registry, err := NewRegistry(Collector{ID: "remote-load", Provider: "remote-load", Capabilities: []string{"load", "remote"}, Cadence: time.Minute, Timeout: time.Second, CollectLoad: func(context.Context) (*LoadSnapshot, error) { return snapshot, nil }})
	if err != nil {
		t.Fatal(err)
	}
	got, err := registry.CollectLoad(context.Background(), "remote-load")
	if err != nil || got == nil || got.CPU.CPUPercent != 12.5 {
		t.Fatalf("load snapshot = %+v, err=%v", got, err)
	}
	if registry.collectors[0].Capabilities[0] != "load" {
		t.Fatalf("load capability missing: %+v", registry.collectors[0])
	}
}

func TestUsageRegistryKeepsLastGoodReadingStaleAfterError(t *testing.T) {
	failed := false
	registry, err := NewRegistry(Collector{ID: "source", Provider: "source", Cadence: time.Minute, Timeout: time.Second, Collect: func(context.Context) (AgentUsage, error) {
		if failed {
			return AgentUsage{AgentID: "source"}, errors.New("offline")
		}
		return AgentUsage{AgentID: "source", LastRefreshed: time.Now(), Session: &QuotaWindow{Name: "quota", UsedPercent: 37}}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	registry.Collect(context.Background(), nil, nil)
	failed = true
	got := registry.Collect(context.Background(), nil, nil)
	if len(got) != 1 || got[0].Session == nil || got[0].Session.UsedPercent != 37 || got[0].QuotaFetchError != "offline" || got[0].Session.Name != "quota (stale)" {
		t.Fatalf("stale fallback = %+v", got)
	}
}

func TestUsageNewRegistryRejectsMissingPolicyAndDuplicateIDs(t *testing.T) {
	c := Collector{ID: "x", Provider: "x", Cadence: time.Minute, Timeout: time.Second, Collect: func(context.Context) (AgentUsage, error) { return AgentUsage{}, nil }}
	if _, err := NewRegistry(c, c); err == nil {
		t.Fatal("duplicate id accepted")
	}
	if _, err := NewRegistry(Collector{ID: "bad"}); err == nil {
		t.Fatal("incomplete collector accepted")
	}
}

func TestUsageRegistryLogsFetchFailureWithDetails(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	var logged []string
	logFn := func(msg string) {
		logged = append(logged, msg)
	}

	// Case 1: context deadline exceeded (our context timeout via sleep exceeding timeout)
	r1, err := NewRegistry(Collector{
		ID:       "agy",
		Provider: "agy",
		Command:  AGYUsageCommand,
		Cadence:  time.Minute,
		Timeout:  10 * time.Millisecond,
		Collect: func(ctx context.Context) (AgentUsage, error) {
			time.Sleep(30 * time.Millisecond)
			return AgentUsage{}, ctx.Err()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r1.logFetchFailure = logFn
	r1.Collect(context.Background(), nil, nil)

	if len(logged) != 1 {
		t.Fatalf("logged count = %d, want 1", len(logged))
	}
	if !strings.Contains(logged[0], "provider: agy") ||
		!strings.Contains(logged[0], `command: "agy -p \"/usage\""`) ||
		!strings.Contains(logged[0], "our context timeout") {
		t.Fatalf("logged[0] = %q, want provider, command, and context timeout cause", logged[0])
	}

	// Case 2: exec.CommandContext killed child with SIGKILL due to context timeout ("signal: killed" + expired ctx)
	logged = nil
	r2, err := NewRegistry(Collector{
		ID:       "agy",
		Provider: "agy",
		Command:  AGYUsageCommand,
		Cadence:  time.Minute,
		Timeout:  10 * time.Millisecond,
		Collect: func(ctx context.Context) (AgentUsage, error) {
			time.Sleep(30 * time.Millisecond)
			// simulate exec.CommandContext returning "signal: killed" when ctx expired
			return AgentUsage{QuotaFetchError: "signal: killed"}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r2.logFetchFailure = logFn
	r2.Collect(context.Background(), nil, nil)
	r2.waitKillDiagnostics()

	if len(logged) != 1 {
		t.Fatalf("logged count = %d, want 1", len(logged))
	}
	if !strings.Contains(logged[0], "provider: agy") ||
		!strings.Contains(logged[0], "our context timeout") {
		t.Fatalf("logged[0] = %q, want provider and our context timeout cause", logged[0])
	}

	// Case 3: unattributed signal while context is still live
	logged = nil
	r3, err := NewRegistry(Collector{
		ID:       "agy",
		Provider: "agy",
		Command:  AGYUsageCommand,
		Cadence:  time.Minute,
		Timeout:  2 * time.Minute,
		Collect: func(ctx context.Context) (AgentUsage, error) {
			return AgentUsage{QuotaFetchError: "signal: killed"}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r3.logFetchFailure = logFn
	r3.Collect(context.Background(), nil, nil)
	r3.waitKillDiagnostics()

	if len(logged) != 1 {
		t.Fatalf("logged count = %d, want 1", len(logged))
	}
	if !strings.Contains(logged[0], "provider: agy") ||
		!strings.Contains(logged[0], "cause: unknown") {
		t.Fatalf("logged[0] = %q, want provider and unknown cause without evidence", logged[0])
	}

	// Case 4: collector returning AgentUsage with QuotaFetchError and nil error
	logged = nil
	r4, err := NewRegistry(Collector{
		ID:       "claude",
		Provider: "claude",
		Command:  ClaudeUsageURL(),
		Cadence:  time.Minute,
		Timeout:  time.Minute,
		Collect: func(ctx context.Context) (AgentUsage, error) {
			return AgentUsage{AgentID: "claude", QuotaFetchError: "HTTP 429"}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r4.logFetchFailure = logFn
	r4.Collect(context.Background(), nil, nil)

	if len(logged) != 1 {
		t.Fatalf("logged count = %d, want 1", len(logged))
	}
	if !strings.Contains(logged[0], "provider: claude") ||
		!strings.Contains(logged[0], ClaudeUsageURL()) ||
		!strings.Contains(logged[0], "HTTP 429") {
		t.Fatalf("logged[0] = %q, want provider, command, and HTTP 429 cause", logged[0])
	}
}

func TestFetchFailureCauseDoesNotGuessTimeoutOrSender(t *testing.T) {
	c := Collector{Timeout: time.Second}
	if got := fetchFailureCause(c, 2*time.Second, errors.New("signal: killed"), nil); got != "unknown" {
		t.Fatalf("late signal cause = %q, want unknown without context evidence", got)
	}
	if got := fetchFailureCause(c, 0, errors.New("signal: killed"), context.Canceled); got != "context canceled" {
		t.Fatalf("canceled signal cause = %q, want context canceled", got)
	}
}

func TestUsageRegistryKillCheckDoesNotDelayFetchAndLogsRotationRecord(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)
	started := make(chan struct{})
	release := make(chan struct{})
	r, err := NewRegistry(Collector{
		ID: "provider", Provider: "provider", Command: "provider fetch", Cadence: time.Minute, Timeout: time.Minute,
		Collect: func(context.Context) (AgentUsage, error) {
			return AgentUsage{}, errors.New("signal: killed")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r.logFetchFailure = func(string) {}
	r.killCheck = func(context.Context, Collector, error, error) map[string]string {
		close(started)
		<-release
		return map[string]string{"sender": "unknown", "pid": "unknown"}
	}
	collected := make(chan struct{})
	go func() {
		r.Collect(context.Background(), nil, nil)
		close(collected)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second * raceFactor):
		t.Fatal("kill check did not start")
	}
	select {
	case <-collected:
	case <-time.After(50 * time.Millisecond * raceFactor):
		close(release)
		r.waitKillDiagnostics()
		t.Fatal("slow kill check delayed collector fetch")
	}
	close(release)
	r.waitKillDiagnostics()
	path := filepath.Join(stateHome, "harnez", "usage-kills.jsonl")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"command":"provider fetch"`, `"pid":null`, `"signal":"SIGKILL"`, `"cause":"unknown"`, `"sender":"unknown"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("kill log %q missing %s", data, want)
		}
	}
}

func TestAGYLiveFetchKillSwitchSkipsLiveCollectorAndExec(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	cfgDir := LocalConfigDir(home)
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "local.yaml"), []byte("usage:\n  agy_live_fetch: false\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	orig := runAGYUsageCmdFn
	runAGYUsageCmdFn = func(context.Context) ([]byte, error) {
		t.Fatal("runAGYUsageCmdFn must not run when agy_live_fetch is false")
		return nil, nil
	}
	t.Cleanup(func() { runAGYUsageCmdFn = orig })

	registry, err := newUsageRegistry(home, http.DefaultClient, true)
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool, len(registry.collectors))
	for _, c := range registry.collectors {
		ids[c.ID] = true
	}
	if ids["agy"] {
		t.Fatalf("live agy collector should be skipped when agy_live_fetch is false; got %v", ids)
	}
	for _, want := range []string{"claude", "agy-meter", "codex"} {
		if !ids[want] {
			t.Errorf("collector %q missing when agy_live_fetch is false; got %v", want, ids)
		}
	}

	geminiDir := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(geminiDir, 0o700); err != nil {
		t.Fatal(err)
	}
	_ = collectAGYWithHome(context.Background(), geminiDir, home, http.DefaultClient)
}
