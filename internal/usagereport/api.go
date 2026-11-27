package usagereport

import (
	"sort"
	"sync"
	"time"

	"ubunatic.com/harnez/internal/telemetry"
	"ubunatic.com/harnez/internal/usage"
)

const claudeProviderName = "claude"

// SessionsResponse is the JSON payload returned by GET /api/usage/sessions.
type SessionsResponse struct {
	GeneratedAt string       `json:"generated_at"`
	Sessions    []APISession `json:"sessions"`
}

// APISession summarizes one Claude session for the usage dashboard API.
// Costs are integer micros USD and null when any call in the session is unpriced.
type APISession struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Project       string   `json:"project"`
	Source        string   `json:"source,omitempty"`
	Provider      string   `json:"provider"`
	Models        []string `json:"models"`
	Calls         int      `json:"calls"`
	FirstAt       string   `json:"first_at"`
	LastAt        string   `json:"last_at"`
	Input         int64    `json:"input_tokens"`
	Output        int64    `json:"output_tokens"`
	CacheRead     int64    `json:"cache_read_tokens"`
	CacheWrite    int64    `json:"cache_write_tokens"`
	APICostMicros *int64   `json:"api_cost_micros_usd"`
	UnpricedCalls int      `json:"unpriced_calls"`
	Compactions   int      `json:"compactions"`
}

// SessionCallsResponse is the JSON payload returned by GET /api/usage/sessions/<id>/calls.
type SessionCallsResponse struct {
	ID            string              `json:"id"`
	Name          string              `json:"name"`
	Project       string              `json:"project"`
	Source        string              `json:"source,omitempty"`
	Provider      string              `json:"provider"`
	APICostMicros *int64              `json:"api_cost_micros_usd"`
	UnpricedCalls int                 `json:"unpriced_calls"`
	Calls         []APISessionCall    `json:"calls"`
	Compactions   []APICompactionMark `json:"compactions"`
}

// APISessionCall is one API call in a session's time series.
// Both prompt_size and context equal input_tokens + cache_read_tokens + cache_write_tokens.
type APISessionCall struct {
	T                    string `json:"t"`
	MessageID            string `json:"message_id"`
	Model                string `json:"model"`
	Input                int    `json:"input_tokens"`
	Output               int    `json:"output_tokens"`
	CacheRead            int    `json:"cache_read_tokens"`
	CacheWrite5m         int    `json:"cache_write_5m_tokens"`
	CacheWrite1h         int    `json:"cache_write_1h_tokens"`
	PromptSize           int64  `json:"prompt_size"`
	Context              int64  `json:"context"`
	CostMicros           *int64 `json:"cost_micros"`
	CumulativeCostMicros *int64 `json:"cumulative_cost_micros"`
}

// APICompactionMark records the UTC timestamp of one compact_boundary event.
type APICompactionMark struct {
	T string `json:"t"`
}

// SessionFilter narrows GET /api/usage/sessions results.
type SessionFilter struct {
	Source  string
	Model   string
	Project string
	Since   time.Time
	Until   time.Time
}

// UsageCacheOption configures a UsageCache instance.
type UsageCacheOption func(*UsageCache)

// WithClock overrides the clock used for cache TTL, lookback, and generated_at.
func WithClock(now func() time.Time) UsageCacheOption {
	return func(c *UsageCache) {
		if now != nil {
			c.now = now
		}
	}
}

// WithDirsFn overrides Claude config directory discovery.
func WithDirsFn(fn func() ([]string, error)) UsageCacheOption {
	return func(c *UsageCache) {
		if fn != nil {
			c.dirsFn = fn
		}
	}
}

// WithCatalogFn overrides pricing catalog loading.
func WithCatalogFn(fn func() (telemetry.PricingCatalog, error)) UsageCacheOption {
	return func(c *UsageCache) {
		if fn != nil {
			c.catalogFn = fn
		}
	}
}

// UsageCache caches scanned Claude transcripts and pricing in memory for refreshInterval.
type UsageCache struct {
	refreshInterval time.Duration
	lookback        time.Duration
	now             func() time.Time
	dirsFn          func() ([]string, error)
	catalogFn       func() (telemetry.PricingCatalog, error)

	mu       sync.Mutex
	lastScan time.Time
	calls    []Call
	metas    map[string]SessionMeta
	catalog  telemetry.PricingCatalog
}

// NewUsageCache constructs a UsageCache with the given spec-driven refresh interval and lookback.
func NewUsageCache(refreshInterval, lookback time.Duration, opts ...UsageCacheOption) *UsageCache {
	c := &UsageCache{
		refreshInterval: refreshInterval,
		lookback:        lookback,
		now:             time.Now,
		dirsFn:          usage.ClaudeConfigDirs,
		catalogFn: func() (telemetry.PricingCatalog, error) {
			return telemetry.LoadPricingCatalog("")
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *UsageCache) snapshot() (time.Time, []Call, map[string]SessionMeta, telemetry.PricingCatalog, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now().UTC()
	if c.lastScan.IsZero() || now.Sub(c.lastScan) >= c.refreshInterval {
		dirs, err := c.dirsFn()
		if err != nil {
			return time.Time{}, nil, nil, telemetry.PricingCatalog{}, err
		}
		catalog, err := c.catalogFn()
		if err != nil {
			return time.Time{}, nil, nil, telemetry.PricingCatalog{}, err
		}
		var since time.Time
		if c.lookback > 0 {
			since = now.Add(-c.lookback)
		}
		calls, metas, _, err := ScanDirsWithMeta(dirs, since)
		if err != nil {
			return time.Time{}, nil, nil, telemetry.PricingCatalog{}, err
		}
		c.calls = calls
		c.metas = metas
		c.catalog = catalog
		c.lastScan = now
	}
	return now, c.calls, c.metas, c.catalog, nil
}

// Sessions returns the filtered list of Claude sessions.
func (c *UsageCache) Sessions(filter SessionFilter) (SessionsResponse, error) {
	now, calls, metas, catalog, err := c.snapshot()
	if err != nil {
		return SessionsResponse{}, err
	}

	type acc struct {
		row     APISession
		models  map[string]bool
		firstAt time.Time
		lastAt  time.Time
		costSum int64
	}
	byID := map[string]*acc{}
	for _, call := range calls {
		if call.At.IsZero() {
			continue
		}
		if !filter.Since.IsZero() && call.At.Before(filter.Since) {
			continue
		}
		if !filter.Until.IsZero() && call.At.After(filter.Until) {
			continue
		}
		if filter.Model != "" && call.Usage.Model != filter.Model {
			continue
		}
		meta := metas[call.Session]
		if filter.Source != "" && meta.Source != filter.Source {
			continue
		}
		if filter.Project != "" && meta.Project != filter.Project {
			continue
		}
		a, ok := byID[call.Session]
		if !ok {
			a = &acc{
				row: APISession{
					ID:          call.Session,
					Name:        meta.Name,
					Project:     meta.Project,
					Source:      meta.Source,
					Provider:    claudeProviderName,
					Compactions: len(meta.CompactionMarkers),
				},
				models: map[string]bool{},
			}
			byID[call.Session] = a
		}
		a.row.Calls++
		a.row.Input += int64(call.Usage.Input)
		a.row.Output += int64(call.Usage.Output)
		a.row.CacheRead += int64(call.Usage.CacheRead)
		a.row.CacheWrite += int64(call.Usage.CacheWriteTotal)
		if call.Usage.Model != "" {
			a.models[call.Usage.Model] = true
		}
		if a.firstAt.IsZero() || call.At.Before(a.firstAt) {
			a.firstAt = call.At
		}
		if a.lastAt.IsZero() || call.At.After(a.lastAt) {
			a.lastAt = call.At
		}
		if priced := priceCall(catalog, call); priced == nil {
			a.row.UnpricedCalls++
		} else {
			a.costSum += *priced
		}
	}

	sessions := make([]APISession, 0, len(byID))
	for _, a := range byID {
		a.row.Models = make([]string, 0, len(a.models))
		for m := range a.models {
			a.row.Models = append(a.row.Models, m)
		}
		sort.Strings(a.row.Models)
		a.row.FirstAt = a.firstAt.UTC().Format(time.RFC3339)
		a.row.LastAt = a.lastAt.UTC().Format(time.RFC3339)
		if a.row.UnpricedCalls == 0 {
			cost := a.costSum
			a.row.APICostMicros = &cost
		}
		sessions = append(sessions, a.row)
	}
	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].LastAt != sessions[j].LastAt {
			return sessions[i].LastAt > sessions[j].LastAt
		}
		return sessions[i].ID < sessions[j].ID
	})
	return SessionsResponse{
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Sessions:    sessions,
	}, nil
}

// SessionCalls returns the per-call time series and compaction marks for one session.
func (c *UsageCache) SessionCalls(id string) (SessionCallsResponse, bool, error) {
	_, calls, metas, catalog, err := c.snapshot()
	if err != nil {
		return SessionCallsResponse{}, false, err
	}
	meta, hasMeta := metas[id]
	var sessionCalls []Call
	for _, call := range calls {
		if call.Session == id && !call.At.IsZero() {
			sessionCalls = append(sessionCalls, call)
		}
	}
	if !hasMeta && len(sessionCalls) == 0 {
		return SessionCallsResponse{}, false, nil
	}

	sort.Slice(sessionCalls, func(i, j int) bool {
		if !sessionCalls[i].At.Equal(sessionCalls[j].At) {
			return sessionCalls[i].At.Before(sessionCalls[j].At)
		}
		return sessionCalls[i].MessageID < sessionCalls[j].MessageID
	})

	outCalls := make([]APISessionCall, 0, len(sessionCalls))
	var cumCost int64
	allPriced := true
	var unpriced int
	for _, call := range sessionCalls {
		promptSize := int64(call.Usage.Input + call.Usage.CacheRead + call.Usage.CacheWriteTotal)
		cost := priceCall(catalog, call)
		var cumPtr *int64
		if cost == nil {
			allPriced = false
			unpriced++
		} else {
			cumCost += *cost
			if allPriced {
				v := cumCost
				cumPtr = &v
			}
		}
		outCalls = append(outCalls, APISessionCall{
			T:                    call.At.UTC().Format(time.RFC3339),
			MessageID:            call.MessageID,
			Model:                call.Usage.Model,
			Input:                call.Usage.Input,
			Output:               call.Usage.Output,
			CacheRead:            call.Usage.CacheRead,
			CacheWrite5m:         call.Usage.CacheWrite5m,
			CacheWrite1h:         call.Usage.CacheWrite1h,
			PromptSize:           promptSize,
			Context:              promptSize,
			CostMicros:           cost,
			CumulativeCostMicros: cumPtr,
		})
	}

	compactions := make([]APICompactionMark, 0, len(meta.CompactionMarkers))
	for _, t := range meta.CompactionMarkers {
		compactions = append(compactions, APICompactionMark{T: t.UTC().Format(time.RFC3339)})
	}

	resp := SessionCallsResponse{
		ID:            id,
		Name:          meta.Name,
		Project:       meta.Project,
		Source:        meta.Source,
		Provider:      claudeProviderName,
		UnpricedCalls: unpriced,
		Calls:         outCalls,
		Compactions:   compactions,
	}
	if allPriced {
		total := cumCost
		resp.APICostMicros = &total
	}
	return resp, true, nil
}
