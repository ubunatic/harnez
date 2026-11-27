# 1310 — Collector web server: interactive usage dashboards per session and time range

**Status**: In Progress — lean sprint M1 (data API), harnez pm host
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: #1309 (claude_config_dirs, per-call pricing), #1311 (taia source plugin), #720 (datavis split, see Decision), #687 (TUI dashboard), #204 (sanitized export)

---

## 1. Problem & Motivation

To understand one session (example: d957448b, Haiku 5.5, $2.47, context peak 413k, two
compactions, 109 of 168 calls above the 100k price tier) we read report tables and recompute by
hand. The owner wants one interactive board: cost, context, prompt size and in/out/cache tokens on
a shared time axis, with filters per session and more.

taia's `usage-export` board was assessed (2026-11-27) and has the wrong granularity (one point
per turn, not per API call) and no prices for Claude Code sessions. harnez already has per-call
data, correct prices (Haiku 100k tier, `spec/pricing.yaml`), both Claude dirs via
`usage.claude_config_dirs`, and the quota timelines. The collector (`harnez server`) runs
permanently, so it can serve the board.

## 2. Technical Specification / Findings

- Collector today: HTTP over a unix socket, mode 0600 (`internal/server/server.go:80`), routes
  `GET /status`, `POST /shutdown`. A browser needs a TCP listener.
- Data: `internal/usagereport` (per-call usage, pricing, dedupe across config dirs) and the quota
  timelines used by `harnez usage report`.
- Board content (owner request):
  - per session and for a selected time range: cost (per call and cumulative), context (with the
    100k tier line and compaction markers), prompt size (input + cache read + cache write),
    input / output / cache read / cache write;
  - stacked charts on one shared time axis, draggable range, quota (weekly %, 5h %) aligned below;
  - filters: session, source (config dir), model, repo, provider; search; sort.
- Rules: static, no CDN, assets embedded in the binary (`docs/Website.md` spirit), vanilla JS/SVG.
  Read-only. Never serve prompt text, `compact_summary` or `custom_instructions`; numbers and ids only.
- New values (bind address, port, enable flag, refresh interval) go in `spec/` with a schema
  (`docs/Spec.md`), not as Go defaults.

## Decision

- 2026-11-27, owner: start a web server in the collector for interactive dashboards. This
  supersedes #720's "datavis leaves harnez" for usage dashboards; #720 keeps the rest.
- 2026-11-27, owner (security): full read access from the local network by default, no token.
  Nothing to hide from other local machines. The listen address and port live in `spec/` (default
  all interfaces), and the user's local.yaml can narrow them (for example to 127.0.0.1).
  - Allowed: session names and ids, numbers (tokens, cost, context, quota), project and repo
    names, models, sources, timestamps, compaction marks and similar metadata.
  - Never served: full session logs, meaning prompt and response text, tool inputs and outputs,
    `compact_summary` and `custom_instructions`. A test asserts the API payloads have no such fields.
  - The API stays read-only: no write or shutdown routes on the TCP listener.
- 2026-11-27, owner (sprint models): lean sprint. hydrogen:low does simple work (Searcher,
  mechanical steps) and hydrogen:med does the rest (developer). The host (harnez pm) does the
  code review itself. After each milestone that changes board data, haiku:med runs a second,
  read-only "data check": do the API and board show the correct numbers (compared with
  `harnez usage report` and hand sums)? Its findings become pre-work. Claude quota: pause
  haiku:med at 97% of the weekly limit.
- 2026-11-27, host (M1 plan review, low risk, reversible):
  - The spec keys are grouped as `usage_api: {refresh_interval, lookback}` in `spec/server.yaml`,
    so that M2's listen keys can sit beside them.
  - The cache scans with `since = now - lookback`, default `720h`.
  - Costs are integer micros USD, and `null` when unpriced.
  - `context` and `prompt_size` both mean input + cache read + cache write, and the docs say so.
  - The name comes from `customTitle`, then `slug`, then the first 8 characters of the id.
  - The project comes from `cwd`'s base name, then the encoded project dir.
  - Summary-type lines and message content are never parsed.
- 2026-11-27, host: commit to main and fast-forward push to origin and github (owner rule,
  `git.protected_main: false`); no sprint branch or PR.

## 3. Implementation & Verification Plan

/goal The collector serves a local interactive usage board with per-call charts and filters,
verified live against d957448b ($2.47, 168 calls, two compactions); or stop and report when
blocked on an owner decision, a denied permission, or no progress (circuit breaker:
clear the goal and write a failure report here).

Check live code first; this ticket may be stale.

- **M1 (data API):** `GET /api/usage/sessions` (list + filters) and
  `GET /api/usage/sessions/<id>/calls` (per-call series: t, model, input, output, cache read,
  cache write 5m/1h, prompt size, cost, cumulative cost, context, compaction marks) from
  usagereport, plus session name and project. Tests on fake transcripts in t.TempDir; golden JSON; the sum of call costs equals
  the report's session cost; no text fields in the payload (test).
- **M1 Pre-Work (Searcher pm-1310-searcher, hydrogen:low, 2026-11-27; verify against live code):**
  - Collector: unix listener `internal/server/server.go:80`, chmod 0600 `:85`, mux `:88`, routes
    `/status` `:107-131`, `/shutdown` `:133-139`, `RouteRegistrar` `:140-144`, serve `:145-147`.
    M1 adds no TCP listener (that is M2). Put the handlers in their own type with no write
    routes, so M2 can mount it on a read-only mux as is.
  - Data: `usagereport.ScanDirs` (`scan.go:40-63`) and `Build` (`report.go:217-392`). `Call`
    (`report.go:31-38`) has Session, Source, MessageID, At, `subagent.RequestUsage` (input, output,
    cache read, cache write 5m/1h) and per-call `CostMicros` from `priceCall`
    (`report.go:537-556`). Session cost is `SessionRow.APICostMicros`. Dedupe across config dirs
    happens in `scan.go:42-60,109-111`, and dedupe by message id in `subagent/transcript.go:57-62`.
  - Gaps M1 must close (none exist on `Call`/`SessionRow` today):
    - Context per call: the prompt size, input + cache read + cache write (state it in the
      payload doc).
    - Compaction marks: read the compact-boundary entries' type and timestamp only, never their
      text.
    - Session name and project/repo: `scan.go:101` drops the project dir. The plan must name
      the source of the name.
    - Provider: `claude` for these sources.
  - The parser (`subagent/transcript.go:20-56`) reads only type, timestamp, message.id, model and
    usage. Any new field must keep that rule: never unmarshal message content,
    `compact_summary` or `custom_instructions`.
  - Cost: `ScanDirs` reads every changed `.jsonl` and caches nothing. Decision (host, low risk):
    the API caches in memory and rescans at most once per refresh interval. The interval is a
    `spec/server.yaml` value with a schema, not a Go default.
  - Tests: fake transcripts follow `internal/usagereport/scan_test.go:12-82` (`writeFile`,
    `line`). There is no golden-JSON helper yet; add a small one in the package.
- **M1 delivered: data API** (29e4ea96 spec, d1690e78 data layer + tests, 92ad6d09 server
  routes).
  - Host review:
    - Build, vet and `go test` pass for usagereport, server and subagent. The server tests need
      a short `TMPDIR`, because unix-socket paths over 107 bytes fail under the sandbox's
      temp dir; that is environmental.
    - The dev's final `make test-q1` hung for over 2h in `scripts/test-pi.sh`, the Node Pi
      tests, before it reached the Go tests. The worker was stopped and the hang is filed
      separately.
  - Live check, `GET /api/usage/sessions` on the collector: 471 sessions. d957448b shows
    $2.470913, 2 compactions (15:25:13Z and 16:07:12Z), context peak 412,967, and 109 calls above
    100k. The sum of call costs equals the session cost. **Calls: 167, but the report has
    168.**
- **M2 Pre-Work / Required Refinements (from M1 review):**
  1. Find the 168 vs 167 call gap for d957448b. Compare with `Build`'s call count for that
     session. Is it a zero-timestamp call (skipped by `call.At.IsZero()` in api.go), the
     lookback, or a dedupe difference? Fix it so that both agree, and add a test for the
     cause.
  2. Session name: live d957448b shows
     `groovy-yawning-tome-of-d957448b-55f1-4928-9302-8569ac248bc0`, because the slug repeats the
     id. Take the slug from the main session file only, never from `subagents/*.jsonl`, and strip
     a trailing `-of-<id>` or `<id>` suffix. Test it.
  3. Compaction marks and `cwd`: read them from the main session file only. Subagent
     transcripts have their own compactions and must not count toward the session. Test it with
     a subagent file that has a compact_boundary line.
  4. Session cost with unpriced calls: keep the priced sum in `api_cost_micros_usd` and count
     the rest in `unpriced_calls`, matching `Build`'s `SessionRow.APICostMicros` semantics.
     Return null only when no call is priced. Apply the same rule to `cumulative_cost_micros`.
  5. Timestamps: use millisecond RFC3339 (`2006-01-02T15:04:05.000Z07:00`), so calls within
     the same second keep their order on the chart.
- **M2 (listener + board shell):** spec-driven TCP listener per the Decision (LAN, read-only); embedded board
  page with session table and filters; one chart (cost). Tests: spec address used, local.yaml
  override narrows it, no write routes on TCP, no log text in payloads.
- **M3 (stacked charts):** context, prompt size, token types on a shared axis; draggable range
  that filters all charts and the table.
- **M4 (quota):** weekly and 5h quota lines aligned under the charts; range covers several sessions.
- Acceptance: host opens the board in a real browser (light and dark scheme, phone width) and
  checks d957448b against the report numbers above.
