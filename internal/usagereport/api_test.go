package usagereport

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ubunatic.com/harnez/internal/telemetry"
)

var updateGolden = flag.Bool("update", false, "update golden JSON files")

func assertGoldenJSON(t *testing.T, name string, got any) {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(got); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("testdata", name)
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s: %v (run with -update)", path, err)
	}
	if buf.String() != string(want) {
		t.Fatalf("golden mismatch for %s:\ngot:\n%s\nwant:\n%s", name, buf.String(), string(want))
	}
}

func pricedLine(id, model, at, cwd string, in, out, cacheRead, cache5m, cache1h int) string {
	b, _ := json.Marshal(map[string]any{
		"type":      "assistant",
		"timestamp": at,
		"cwd":       cwd,
		"message": map[string]any{
			"id":    id,
			"model": model,
			"usage": map[string]any{
				"input_tokens":                in,
				"output_tokens":               out,
				"cache_read_input_tokens":     cacheRead,
				"cache_creation_input_tokens": cache5m + cache1h,
				"cache_creation": map[string]any{
					"ephemeral_5m_input_tokens": cache5m,
					"ephemeral_1h_input_tokens": cache1h,
				},
			},
		},
	})
	return string(b) + "\n"
}

func writeFakeLocalConfig(t *testing.T, dirs []string) {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	var b strings.Builder
	b.WriteString("usage:\n  claude_config_dirs:\n")
	for _, d := range dirs {
		b.WriteString("    - " + d + "\n")
	}
	writeFile(t, filepath.Join(xdg, "harnez", "local.yaml"), b.String())
}

func TestUsageAPIGoldenAndBuildCostSum(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir1 := filepath.Join(home, ".claude")
	dir2 := filepath.Join(home, ".local", "state", "taia", "claude")
	writeFakeLocalConfig(t, []string{dir1, dir2})

	s1 := "11111111-aaaa-bbbb-cccc-000000000001"
	s2 := "22222222-aaaa-bbbb-cccc-000000000002"

	// s1 in dir1 has customTitle, compaction boundary, two priced calls, and a duplicate in dir2.
	writeFile(t, filepath.Join(dir1, "projects", "-work-alpha", s1+".jsonl"),
		`{"type":"user","timestamp":"2026-11-27T10:00:00Z","cwd":"/work/alpha","customTitle":"alpha-run","message":{"role":"user","content":"secret prompt"}}`+"\n"+
			pricedLine("m1", "claude-haiku-5-5", "2026-11-27T10:01:00Z", "/work/alpha", 1000, 200, 5000, 500, 0)+
			`{"type":"system","subtype":"compact_boundary","timestamp":"2026-11-27T10:02:00Z"}`+"\n"+
			pricedLine("m2", "claude-haiku-5-5", "2026-11-27T10:03:00Z", "/work/alpha", 2000, 400, 120000, 1000, 0))
	// Duplicate s1 in dir2 must be ignored.
	writeFile(t, filepath.Join(dir2, "projects", "-work-alpha", s1+".jsonl"),
		pricedLine("m99", "claude-haiku-5-5", "2026-11-27T10:04:00Z", "/work/alpha", 9999, 999, 0, 0, 0))
	// s2 in dir2 has slug only, no cwd (falls back to encoded project dir).
	writeFile(t, filepath.Join(dir2, "projects", "-work-beta", s2+".jsonl"),
		`{"type":"assistant","timestamp":"2026-11-27T11:00:00Z","slug":"beta-slug","message":{"id":"m3","model":"claude-opus-5-5","usage":{"input_tokens":500,"output_tokens":100,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}`+"\n")

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	cache := NewUsageCache(30*time.Second, 720*time.Hour, WithClock(func() time.Time { return fixedNow }))

	sessions, err := cache.Sessions(SessionFilter{})
	if err != nil {
		t.Fatal(err)
	}
	assertGoldenJSON(t, "usage_sessions.golden.json", sessions)

	callsResp, found, err := cache.SessionCalls(s1)
	if err != nil || !found {
		t.Fatalf("SessionCalls(%s): found=%v err=%v", s1, found, err)
	}
	assertGoldenJSON(t, "usage_session_calls.golden.json", callsResp)

	// Verify sum of call costs equals Build().Sessions cost.
	scanned, _, err := ScanDirs([]string{dir1, dir2}, fixedNow.Add(-720*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := telemetry.LoadPricingCatalog("")
	if err != nil {
		t.Fatal(err)
	}
	rep := Build(scanned, nil, Options{
		Since:   fixedNow.Add(-720 * time.Hour),
		Until:   fixedNow,
		Catalog: catalog,
	})
	var buildS1Cost int64
	for _, row := range rep.Sessions {
		if row.Session == s1 && row.APICostMicros != nil {
			buildS1Cost = *row.APICostMicros
		}
	}
	var sumCalls int64
	for _, c := range callsResp.Calls {
		if c.CostMicros == nil {
			t.Fatalf("expected priced call for %s", c.MessageID)
		}
		sumCalls += *c.CostMicros
	}
	if sumCalls != buildS1Cost {
		t.Fatalf("sum(call costs)=%d != Build session cost=%d", sumCalls, buildS1Cost)
	}
	if callsResp.APICostMicros == nil || *callsResp.APICostMicros != buildS1Cost {
		t.Fatalf("APICostMicros=%v, want %d", callsResp.APICostMicros, buildS1Cost)
	}
	if _, ok, err := cache.SessionCalls("unknown-session-id"); err != nil || ok {
		t.Fatalf("unknown session: ok=%v err=%v, want false, nil", ok, err)
	}
}

func TestUsageAPIFiltersAndNearMisses(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".claude")
	writeFakeLocalConfig(t, []string{dir})

	writeFile(t, filepath.Join(dir, "projects", "-work-proj", "sess-a.jsonl"),
		pricedLine("a1", "claude-haiku-5-5", "2026-11-27T09:00:00Z", "/work/proj", 10, 5, 0, 0, 0)+
			pricedLine("a2", "claude-opus-5-5", "2026-11-27T11:00:00Z", "/work/proj", 10, 5, 0, 0, 0))
	writeFile(t, filepath.Join(dir, "projects", "-work-proj2", "sess-b.jsonl"),
		pricedLine("b1", "claude-haiku-5-5-other", "2026-11-27T10:00:00Z", "/work/proj2", 10, 5, 0, 0, 0))

	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	cache := NewUsageCache(30*time.Second, 720*time.Hour, WithClock(func() time.Time { return now }))

	// Near-miss project: "proj" must not match "proj2"; "pro" must not match "proj".
	res, err := cache.Sessions(SessionFilter{Project: "proj"})
	if err != nil || len(res.Sessions) != 1 || res.Sessions[0].ID != "sess-a" {
		t.Fatalf("project=proj: got %+v, err=%v", res.Sessions, err)
	}
	if res, err := cache.Sessions(SessionFilter{Project: "pro"}); err != nil || len(res.Sessions) != 0 {
		t.Fatalf("near-miss project=pro: got %+v, err=%v", res.Sessions, err)
	}
	// Near-miss model: "claude-haiku-5-5" must not match "claude-haiku-5-5-other".
	res, err = cache.Sessions(SessionFilter{Model: "claude-haiku-5-5"})
	if err != nil || len(res.Sessions) != 1 || res.Sessions[0].ID != "sess-a" {
		t.Fatalf("model=claude-haiku-5-5: got %+v, err=%v", res.Sessions, err)
	}
	// Time range [09:30, 10:30] matches only sess-b.
	res, err = cache.Sessions(SessionFilter{
		Since: time.Date(2026, 11, 27, 9, 30, 0, 0, time.UTC),
		Until: time.Date(2026, 11, 27, 10, 30, 0, 0, time.UTC),
	})
	if err != nil || len(res.Sessions) != 1 || res.Sessions[0].ID != "sess-b" {
		t.Fatalf("time filter: got %+v, err=%v", res.Sessions, err)
	}
	// Source filter near-miss.
	if res, err := cache.Sessions(SessionFilter{Source: "~/.claud"}); err != nil || len(res.Sessions) != 0 {
		t.Fatalf("near-miss source: got %+v, err=%v", res.Sessions, err)
	}
}

func TestUsageAPINeverLeaksTextMarkers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".claude")
	writeFakeLocalConfig(t, []string{dir})

	markers := []string{
		"MARKER_PROMPT_TEXT_SECRET",
		"MARKER_TOOL_OUTPUT_SECRET",
		"MARKER_COMPACT_SUMMARY_SECRET",
		"MARKER_CUSTOM_INSTRUCTIONS_SECRET",
		"MARKER_SUMMARY_LINE_SECRET",
		"MARKER_BOUNDARY_TEXT_SECRET",
	}
	transcript := strings.Join([]string{
		`{"type":"user","timestamp":"2026-11-27T10:00:00Z","cwd":"/work/sec","message":{"role":"user","content":"` + markers[0] + `"}}`,
		`{"type":"user","timestamp":"2026-11-27T10:00:01Z","cwd":"/work/sec","message":{"role":"user","content":[{"type":"tool_result","content":"` + markers[1] + `"}]}}`,
		`{"type":"user","isCompactSummary":true,"timestamp":"2026-11-27T10:00:02Z","compact_summary":"` + markers[2] + `","custom_instructions":"` + markers[3] + `","message":{"role":"user","content":"` + markers[2] + `"}}`,
		`{"type":"summary","summary":"` + markers[4] + `","customTitle":"` + markers[4] + `","slug":"` + markers[4] + `","timestamp":"2026-11-27T10:00:03Z"}`,
		`{"type":"system","subtype":"compact_boundary","timestamp":"2026-11-27T10:00:04Z","content":"` + markers[5] + `","compact_summary":"` + markers[5] + `","compactMetadata":{"summary":"` + markers[5] + `"}}`,
		`{"type":"assistant","timestamp":"2026-11-27T10:01:00Z","cwd":"/work/sec","message":{"id":"m1","model":"claude-haiku-5-5","content":[{"type":"text","text":"` + markers[0] + `"}],"usage":{"input_tokens":10,"output_tokens":5,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}`,
	}, "\n") + "\n"
	writeFile(t, filepath.Join(dir, "projects", "-work-sec", "sec-sess.jsonl"), transcript)

	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	cache := NewUsageCache(30*time.Second, 720*time.Hour, WithClock(func() time.Time { return now }))

	sessResp, err := cache.Sessions(SessionFilter{})
	if err != nil {
		t.Fatal(err)
	}
	callsResp, ok, err := cache.SessionCalls("sec-sess")
	if err != nil || !ok {
		t.Fatalf("SessionCalls: ok=%v err=%v", ok, err)
	}
	b1, _ := json.Marshal(sessResp)
	b2, _ := json.Marshal(callsResp)
	combined := string(b1) + "\n" + string(b2)
	for _, m := range markers {
		if strings.Contains(combined, m) {
			t.Fatalf("API payload leaked forbidden marker %q:\n%s", m, combined)
		}
	}
}

func TestUsageCacheTTLAndLookbackWithInjectedClock(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".claude")
	writeFakeLocalConfig(t, []string{dir})

	writeFile(t, filepath.Join(dir, "projects", "-work-ttl", "s-ttl.jsonl"),
		pricedLine("m1", "claude-haiku-5-5", "2026-11-27T10:00:00Z", "/work/ttl", 10, 5, 0, 0, 0))

	cur := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	scans := 0
	cache := NewUsageCache(30*time.Second, 24*time.Hour,
		WithClock(func() time.Time { return cur }),
		WithDirsFn(func() ([]string, error) {
			scans++
			return []string{dir}, nil
		}),
	)

	if _, err := cache.Sessions(SessionFilter{}); err != nil {
		t.Fatal(err)
	}
	if scans != 1 {
		t.Fatalf("scans=%d, want 1", scans)
	}
	// Advance 29s (< 30s): cache hit.
	cur = cur.Add(29 * time.Second)
	if _, err := cache.Sessions(SessionFilter{}); err != nil {
		t.Fatal(err)
	}
	if scans != 1 {
		t.Fatalf("scans=%d after 29s, want 1", scans)
	}
	// Advance 1s more (== 30s): rescan.
	cur = cur.Add(1 * time.Second)
	if _, err := cache.Sessions(SessionFilter{}); err != nil {
		t.Fatal(err)
	}
	if scans != 2 {
		t.Fatalf("scans=%d after 30s, want 2", scans)
	}
}
