---
title: Telemetry and Evolution Architecture
weight: 32
---

# Telemetry and Evolution Architecture

Documents the multi-layered telemetry, usage tracking, and Git artifact evolution architecture in `harnez`.

## Image-view attribution limits

The [2026-10-06 screenshot study](studies/2026-10-06-webpage-screenshot-inspection-telemetry-study.md)
found identifiable generic image-view events, but could not isolate webpage screenshots,
capture frequency, image-view latency, or per-image token cost. Issue 737 remains open.
Tool token columns in that sample repeated session/context snapshots; summing them across
view events double-counts context. A recorded zero duration can mean missing measurement.

Before making cost claims, establish whether a field is an event increment or a cumulative
snapshot, check duplicate/replayed events, and separate capture from delivery to the model.
Keyword matches in logs can be pasted instructions rather than executed captures. Document-card
benchmarks do not establish the cost of repeated webpage inspection. Any further instrumentation
should make attribution and unavailable measurements explicit; this research changed no schema
or screenshot guidance.

---

## 1. System Overview & Sourcing Layers

`harnez` gathers developer and agent telemetry across four distinct layers without impacting active agent context windows:

```mermaid
flowchart TD
    subgraph Upstream AI Providers
        ANTHROPIC["Anthropic OAuth / Quota API"]
        OPENAI["OpenAI Wham Quota API"]
        GEMINI["Antigravity LanguageServer RPC"]
    end

    subgraph Agent Client Stores
        CL_SESS["~/.claude/projects/*/*.jsonl"]
        CL_STAT["~/.claude/stats-cache.json"]
        CX_SESS["~/.codex/sessions/*.json"]
        AGY_HIST["~/.gemini/antigravity-cli/brain/*/transcript.jsonl"]
    end

    subgraph Git Repository Plumbing
        GIT_TREE["Git Tree Objects (git cat-file --batch)"]
        GIT_LOG["Commit Headers (git log --raw)"]
    end

    subgraph Harnez Core Engines
        USAGE_ENG["internal/usage (Quota & Tokens)"]
        ASSESS_ENG["internal/assess (Multi-Track Git Sparks)"]
        HOOKS_ENG["internal/telemetry & hooks (Tool Catalog)"]
    end

    subgraph CLI & Dashboards
        CLI_USAGE["harnez usage (--watch, --project, --host)"]
        CLI_HIST["harnez dochistory / repo-history (--diff, --tracks)"]
        CLI_LOG["harnez log / stats"]
        UMAN["uman status / uman tui"]
    end

    ANTHROPIC --> USAGE_ENG
    OPENAI --> USAGE_ENG
    GEMINI --> USAGE_ENG

    CL_SESS --> USAGE_ENG
    CL_STAT --> USAGE_ENG
    CX_SESS --> USAGE_ENG
    AGY_HIST --> USAGE_ENG

    GIT_TREE --> ASSESS_ENG
    GIT_LOG --> ASSESS_ENG

    USAGE_ENG --> CLI_USAGE
    ASSESS_ENG --> CLI_HIST
    HOOKS_ENG --> CLI_LOG
    USAGE_ENG --> UMAN
    ASSESS_ENG --> UMAN
```

---

## 2. Multi-Agent Usage & Quota Telemetry (`internal/usage/`)

### 2.1 Live Quotas vs. Raw Token Accounting
1. **Live Quotas (Rolling Capacity Windows)**:
   - Polled periodically from upstream endpoints and cached separately as `$XDG_CACHE_HOME/harnez/quota-cache-<provider>.json` (`~/.cache/harnez/` by default).
   - Upstream providers disclose **utilization percentages** and `reset_at` timestamps (e.g. 5-hour session burst and 7-day rolling window).
   - Providers conceal raw capacity denominators (absolute token ceilings).
2. **Time-Series Quota Snapshotter (`quota-history.jsonl`)**:
   - `AppendQuotaHistoryForAgent` records timestamped quota states upon cache refresh.
   - Enforces a 15-minute cross-process file lock (`flock`) and deduplication interval to prevent log spam during rapid `--watch` intervals.
3. **Multi-Node Fleet Federation**:
   - Per-host snapshot logs (`t14.jsonl`, `x600.jsonl`, `um760.jsonl`) in `$XDG_DATA_HOME/harnez/usage-history/` (`~/.local/share/harnez/usage-history/` by default).
   - Remote fetch via `harnez usage history fetch <host>` merges fleet-wide timelines and computing unified burn velocity.

### 2.2 Project-Level Token Attribution & Cost-of-Change
- `CollectProjectUsage(repoPath)` scans Claude Code, AGY, and Codex session stores and filters sessions matching the target working directory (`cwd` / `workspacePaths`).
- Correlates cumulative token spend against repository changes to compute:
  - **Tokens / Net Code LOC Added**: Generative throughput ratio.
  - **Tokens / Shipped Ticket**: Average AI compute cost per sprint task.
  - **Prompt Cache Leverage Ratio**: Cache read vs. raw write efficiency.

### 2.3 Agent Turn Statistics (`harnez stats --agents`)

`harnez stats --agents --days N [--json]` joins harnez agent session JSON in
`~/.harnez/agents/`, turn token/quota rows in `telemetry.sqlite` (with an idempotent
compatibility import from the retained `quota-readings.jsonl` spool), the database's
`tool_calls` rows, and provider quota history in `$XDG_DATA_HOME/harnez/usage-history/
quota-history.jsonl`. Deleted harnez sessions remain in the session store's `deleted/`
archive for reporting. Codex host model
names are recovered from `~/.codex/sessions/**/rollout-*.jsonl` where the rollout
contains a `turn_context` model for that session.

Harnez-launched turns use paired fresh quota readings and are labelled
`measured`. Host sessions have no per-turn readings: quota-history change is
fitted to the observed session interval and labelled `fitted`. When sessions
overlap, the fitted value is apportioned by their new-input token totals (or
equally when token counts are unavailable) and labelled `fitted/shared`; it is
an estimate, not a per-session measurement. Provider quota utilization is
reported in whole percentage points, so short turns can appear as 0 or 1 point
and a single-turn drain-per-token comparison is too coarse for proof.

Per-model `5H DRAIN` sums only complete, fresh, non-reset measured turn pairs.
`PTS/100K NEW` divides those summed points by the corresponding measured new
input tokens and scales to 100,000 tokens; it is `—` until at least five turns
are measured. Host fitted drain is excluded from both figures. By default the
report shows per-model totals and the newest 20 sessions; `--all` includes every
session. `harnez agent rate --name <session> <1-5> "<reason>"` records a rating
on that session's latest turn, and the QUALITY column and per-model average
show recorded ratings.

---

## 3. Git Artifact Evolution & Braille Sparklines (`internal/assess/`)

### 3.1 Multi-Track Git Classification
The Git evolution engine inspects commit trees via `git cat-file --batch` in sub-100ms runtime (zero disk checkouts), classifying blobs into five functional tracks:
- **`Code`**: Source code files (`*.go`, `*.rs`, `*.py`, `*.c`, `*.sh`, `*.ts`) excluding tests.
- **`Tests`**: Test files (`*_test.go`, `test_*.py`, `tests/**`) calculating test/code ratio.
- **`Docs`**: Markdown documentation (`docs/**/*.md`, `README.md`, `AGENTS.md`) excluding tickets.
- **`Skills`**: Agent skill declarations (`skills/**/SKILL.md`, `commands/*.md`).
- **`Issues`**: Issue tracker tickets (`issues/*.md`), tracking open vs. closed velocity.

### 3.2 Double-Resolution Braille Sparkline Engine
Using Unicode Braille patterns (`\u2800`–`\u28FF`):
- **2 Samples per Terminal Cell**: Left column encodes dots 1, 2, 3, 7; right column encodes dots 4, 5, 6, 8.
- A 10-character box displays **20 discrete time points** with 4 vertical levels per sub-column.
- **Baseline Zero**: Renders as `⣀` (`\u28C0` — dots 7 and 8) rather than empty whitespace or mid-height blocks.
- **Delta Velocity Color Tinting**:
  - Green (`\x1b[32m`): Growth / additions dominant ($v_{i+1} > v_i$).
  - Red (`\x1b[31m`): Pruning / removals dominant ($v_{i+1} < v_i$).
  - Muted/Default: Steady state ($v_{i+1} == v_i$).

### 3.3 Additions vs. Removals Breakdown (`--diff`)
- Evaluates consecutive sampled commit deltas to compute separate cumulative addition ($CumA$) and removal ($CumR$) trajectories.
- Allows developers to distinguish clean continuous additive progress from heavy restructuring/refactoring churn.

---

## 4. CLI Invocations & Commands Reference

| Command | Scope | Description |
| :--- | :--- | :--- |
| `harnez usage` | Fleet / Agent | Live multi-agent token counters, active models, and 5h/7d quota windows (`--watch`, `--json`). |
| `harnez usage --project <path>` | Repo / Workspace | Attributed project token spend, model breakdown, and generative cost-of-change metrics. |
| `harnez usage history stats` | Multi-Node | Merged fleet-wide usage statistics, burn rates, and total token lifespan. |
| `harnez dochistory [files...]` | Single File / Glob | Document token growth and per-commit sparklines. |
| `harnez dochistory --tracks` | Repo (All Tracks) | Multi-track evolution card across Code, Tests, Docs, Skills, and Issues (`repo-history`). |
| `harnez repo-history --diff` | Repo (Diff Breakdown) | Expanded multi-track view separating additions ($+$ in green) from removals ($-$ in red). |
| `harnez log` | Invocations | Chronological record of all CLI tool executions and exit codes. |
| `harnez usage export --out=<file>` | Export | Sanitized JSON of tool calls and usage points for external tools; format in §4.1. |

### 4.1 Usage Export Format (issue 720)

`harnez usage export` is the only interface for tools outside harnez that read its telemetry
(e.g. `~/projects/telemetry`). The file it writes has this top-level shape:

```json
{
  "format_version": 2,
  "generated_at": "2026-10-06T12:00:00Z",
  "telemetry": { "generated_at": "...", "tool_calls": [ ... ] },
  "usage": { "generated_at": "...", "points": [ ... ] }
}
```

`format_version` is written once per file and covers the whole file: the envelope,
each `telemetry.tool_calls` row (`telemetry.ExportToolCall`) and each `usage.points` row
(`usage.ExportPoint`). It is the constant `usageExportFormatVersion` in
`cmd/harnez/usageexport.go`, not a spec value, because it describes the Go structs and must change
in the same commit as they do (like `schemaVersion` for the database). Files written before
version 1 have no `format_version`.

Format version 2 (issue 735) changes the semantics of `usage.points[].hostname` from transient
sequential labels (`host-1`, `host-2`, ...) to stable HMAC pseudonyms (`host-` + first 8 hex characters
of HMAC-SHA256(canonical hostname, key)). The 32-byte secret key is stored with `0600` permissions at
`$XDG_DATA_HOME/harnez/export-host-key` (`~/.local/share/harnez/export-host-key` by default, configured via
`export_host_key` in `spec/usage.yaml`). Losing or deleting this key will change generated host labels once.

Bump the version when a reader built for the old version would misread the new file:

- removing or renaming a field;
- changing a field's type or meaning (unit, enum values, what it counts);
- making an optional field required, or moving data to another place in the file.

Adding a new optional field does not need a bump: readers must ignore fields they do not know
(Go's `encoding/json` does by default). Privacy levels (`--privacy`) decide which optional fields
are present (e.g. `note`); they do not change the format.

`TestBuildUsageExport_Golden` (`cmd/harnez/usageexport_test.go`) pins the format against
`cmd/harnez/testdata/usage-export.golden.json`. When it fails, decide on a bump first, then
rewrite the file with `go test -run TestBuildUsageExport_Golden ./cmd/harnez -update`.


---

## 5. Architectural Invariants & Pitfalls Avoided

Harnez-owned persistent telemetry lives at `$XDG_DATA_HOME/harnez/telemetry.sqlite`
and usage history at `$XDG_DATA_HOME/harnez/usage-history/`. Quota snapshots use
`$XDG_CACHE_HOME/harnez/quota-cache-<provider>.json`. Empty, relative, or unset XDG variables fall back
to `~/.local/share` and `~/.cache`. A migrated legacy telemetry database is retained as
`~/.harnez/tool_catalog.sqlite.bak-*`; usage history and provider quota cache migration
preserves the source files. `harnez usage export --db` and `--history-dir` continue to
override their respective defaults.

1. **Zero Context Overhead**: Telemetry inspection runs out-of-band; raw logs and large sqlite databases are never dumped into model context.
2. **Plumbing over Checkout**: Git history inspection uses streaming object headers (`git cat-file --batch`), never checking out historical worktrees or disk commits.
3. **Cross-Process Flock Coordination**: All append-only JSONL writers (`quota-history.jsonl`, `t14.jsonl`, `x600.jsonl`) acquire exclusive file locks to prevent multi-agent race corruption.
4. **Baseline Zero Invariant**: Sparklines on absolute zero metrics must render baseline runes (`⣀` for Braille, ` ` for blocks), never mid-level glyphs.
5. **Serialized Store Migration**: `telemetry.Open()` runs schema init and migration inside one `BEGIN IMMEDIATE` transaction on a pinned `sql.Conn`, so concurrent first-openers cannot both see "column missing" and race on `ALTER TABLE` (issue 341: `duplicate column name` and a lost row). Migrations must stay idempotent: "duplicate column" counts as already migrated, and a DB stamped current but missing a column self-heals (issue 424). Every migration ships a legacy-DB fixture test; the 32-process cold-start test guards the race. Verified on Linux only; macOS is unverified.
6. **SQL Lives in the Spec**: schema DDL, every `INSERT` and all `query.go` statements are in `spec/telemetry.yaml` (loaded once via `sync.OnceValues`, validated by `spec/schemas/telemetry.schema.json`). Filters are named `predicates`; grouped queries use one template plus a `group_columns` allowlist. AST tests forbid SQL literals in `schema.go`, `insert.go` and `query.go` and fail on unused spec entries. Not yet moved: migration SQL and SQL in `classify.go`, `sanitize_cache.go`, `issuesnapshot.go`, `export.go`, `economics_query.go` (issue 458).
7. **Data-Quality Checks**: `harnez stats --quality` (`--json`, `--strict`) runs the spec's `quality_checks` read-only (`mode=ro`) against the live store and reports PASS/WARN per check with row counts and percentages. `warn_above_percent` is the only threshold. Odd data is the signal that the model is too thin; findings go into tickets, not inline fixes. Known gap: `tool_calls` has no `model` column (issue 461).

# Compaction economics (issue 423)

`harnez stats` reports recorded Codex compaction economics in both text and
`--json` output. The `compaction_economics` rows retain the model, pricing
revision, component rates, integer micro-USD estimates, and a completeness
status: `complete`, `partial`, or `insufficient_data`. `HARNEZ_PRICING_FILE`
may point to a JSON `model -> {model, revision, rates}` catalog; otherwise the
recorded `harnez-2026-09-18` catalog is used. Unknown models are explicitly
insufficient data.

These are model-price estimates, not provider billing or invoices. Cached,
uncached, output, and reasoning rates are applied to provider-reported token
counters where available; missing counters, missing rates, and counter resets
remain nullable and prevent unsupported savings claims. Reproducibility comes
from the pricing revision and rates stored with every result. A session with
no compaction reports zero compactions and `insufficient_data`, rather than
claiming a saving. Schema version 12 (issue 1215) extends
`compaction_economics` with `effort` plus granular token counts
(`cached_input_tokens`, `uncached_input_tokens`, `output_tokens`,
`reasoning_tokens`).

## Claude Range Report (`harnez usage history report`, issue 1302)

Read-only. Tokens come from the Claude transcripts under `projects/` in each
directory listed by `claude_config_dirs` in `spec/usage.yaml` (default
`["~/.claude"]`; main sessions and nested `<session>/subagents/*.jsonl`), one
call per message id, the final streamed usage kept. Override with
`usage.claude_config_dirs` in `~/.config/harnez/local.yaml`: the override
replaces the spec list, so list `~/.claude` first when keeping it. Sessions
are deduped by session ID across directories (first directory with an in-range
file wins); missing or unreadable directories are skipped with a `note:` line
(`warnings` in `--json`), not an error. Each session row carries its
`~`-contracted directory in the `SOURCE` column (`source` in `--json`). Each call is priced by its own model
(`telemetry.ClaudeCallPricing`). The quota share comes only from Claude's weekly
window in `quota-history.jsonl` (agent `claude`, no group, window
`usage.ClaudeWeeklyWindowName()`), grouped into windows by `reset_at` within
`turn_quota_pairing.reset_tolerance`. A rise is measured from the highest value
seen in its window, so a dip and recovery is not counted twice. A Claude weekly
row without `reset_at` is skipped and counted, never joined or split. Each
rise's interval runs from the previous rise, or from the window's first sample
(the window start when that sample is 0%), up to the rising sample, so calls in
flat stretches count. Intervals are half-open `[Start, End)`; `Start` is clamped
to `--since` for display. Transcripts last modified before `--since` are not read.
The rise is split across the sessions with priced calls in its interval, by API
cost. A rise with no priced call is "not explained locally" when the unexplained
total exceeds `usage_report.unexplained_tolerance_pct`. So is a quiet rise: its
local API cost over its plan cost (`cost / (pp / 100 x weekly plan)`) is below
`usage_report.min_local_factor` (default 1; the measured series is in the spec
comment: rises at 0.05 to 0.19x are quiet, the next is 1.1x). Plan cost is the share times the weekly plan
price (net); gross adds `plan_vat_rate`. Unpriced or unknown values print `n/a`,
never 0; a session with any unpriced call has `n/a` for API, attributed, pending
and factor, and the report counts those calls. Without a plan price the factor
column prints a plain `n/a`.

Every priced in-range call lands in exactly one bucket (`buckets` in `--json`):
`attributed` (inside a rise that got a share), `quiet` (inside a quiet rise),
`before_first_sample` (before a window's first sample, when that sample is not
0%), `after_older_window` (after an older window's last rise), and `pending`
(after the newest window's last rise, or inside a rise that ends after `--until`).
The five sum to the total priced API cost.

Text columns: `API $` is all priced calls of the session; `ATTRIB $` is the API
cost of calls inside a rise; `UNATTRIB $` is the rest of the API cost (`API $ -
ATTRIB $`: quiet rises, calls before the first sample, calls after an older
window, and pending calls after the last rise). Unattributed calls get no share
and are not in any factor, so `ATTRIB $ + UNATTRIB $ = API $`. The bucket line
keeps "pending" for the open tail only. `QUOTA %` is the attributed pp. A session
with less attributed quota than `usage_report.min_session_quota_pct` prints
`n/a (< N pp)` as its factor; its plan cost still prints.

Factor bases (one base throughout): a factor is `ATTRIB $` over the plan net of
the same quota pp (`pp / 100 x weekly plan`). The totals row uses the totals'
attributed cost over the total attributed pp. The `window` line is all local
calls in range over the whole weekly rise (`API $` of all calls / rise pp times
plan). It is an upper bound on local quota, because other machines add to the
same rise. Not explained is the weekly rise minus attributed pp; the sum of
attributed pp and not explained equals the rise.

The text report adds a factor by local hour (24 rows: samples, API $, quota %,
factor). Each call's share goes to the local hour of the call, so an hour's
factor is its API cost over its quota share times the weekly plan. `SAMPLES`
counts attributed rises with a share in that hour. A sparkline shows the factor
of each attributed rise. `--json` carries `hours`, `series` and `window`.

### 5-hour window and weekly-equivalent share (issue 1308)

The report also reads Claude's 5-hour window (`Session (5-hour)`) with the same
rules: rises grouped by `reset_at`, interval attribution, quiet rises and not
explained. A 5-hour reset every five hours is expected, not an error. Text
columns: `QUOTA 5H %` is the session's attributed 5-hour pp; `5H W-EQ %` is its
weekly-equivalent pp (5-hour pp divided by the range ratio); `5H FACTOR` is the cost of
the session's calls inside attributed 5-hour rises, over the plan net of its W-EQ %. The JSON carries the same values as
`five_hour_*` fields on sessions and the totals.

Range ratio: Σ 5-hour pp ÷ Σ weekly pp over the 5-hour windows in range whose
weekly rise is at least `usage_report.min_ratio_weekly_pct` (spec default 4).
A window's weekly rise is the weekly rise between the previous 5-hour boundary and
its last sample, so a weekly reset inside a window counts the old group's rise up
to the reset and the new group's rise from its first reading. The windows add up
to the weekly `rise_pct` of the range. The ratio is a conversion rate over whole
windows, never cut: a window that starts before `--since` brings its pre-`--since`
pp into the ratio, and the open window after `--until` is left out. The text
prints the ratio used and the gap between the weekly-equivalent total and the
weekly attributed pp. Without a qualifying window there is no ratio, and the
W-EQ and 5H FACTOR columns are `n/a` with the reason in the summary line.

Quiet check: a 5-hour rise is quiet when its local API cost over its
weekly-equivalent plan cost is below `usage_report.min_local_factor`; it gets no
share. Without a ratio there is no 5-hour quiet check.

Factor gate: a session gets a 5-hour factor when its 5-hour share is at least
`usage_report.min_session_five_hour_pct` (spec default 1 pp, one quota step).
Below it the factor is `n/a (< N pp)`; at exactly N pp it is shown.

Basis: a factor is `measured` when at least half of the session's share comes
from rises where it was the only session with calls, and `split` otherwise. The
weekly `FACTOR` gets the same basis. The legend line explains both.

Model rows (`models in range`): API $, attributed $, 5-hour pp, W-EQ pp, plan net,
the number of solo rises and the factor. A model's factor uses only its solo
rises (rises where it was the only model with calls), so a model that only shares
rises has no factor. Compare Haiku and Opus on solo rises only.

Acceptance numbers on live data are not written here; they go with the ticket.

### Other cost figures for the same session (issue 1309)

Three sources priced Claude session d957448b (Haiku 5.5, taia-driven) differently:

| Source | Cost | Basis |
| --- | --- | --- |
| taia session log | $1.95 | 13 turns, taia's own per-turn record |
| Claude Code cost state | $2.09 | its counter; records about 880k cache-write tokens |
| this report | $2.47 | 168 calls from the transcript; 1.22M cache-write tokens, Haiku 100k tier |

A hand recompute with this report's rules gives $2.4709, so the report matches the transcript.
The gap comes from the other counters, not from the report. When the figures disagree, recompute
from the transcript before trusting either side. The report showed 167 calls because one message
id is booked to another session by the cross-session dedupe.

## Compaction Quota Sample (issue 1303 M2)

Each Claude PostCompact the collector stores also gets one quota sample: a
`turn_quota_boundaries` row with `boundary = 'compact'`, `turn = 0`, the
compaction record's ID as its import key (a replayed record stores no second
sample), and `captured_at`, `cache_age_ms`, `has_cache`, `source` and `error`.
`source` is `compact-cache` (cache younger than `turn_quota.compact_cache_max_age`,
no fetch), `compact-fetch` (refreshed under the non-blocking live-fetch lock,
bounded by `turn_quota.timeout`) or `compact-locked` (another process held the
lock, so the cached sample is stored with its age). `usage.CaptureCompactQuota`
does the read; `cmd/harnez` schedules it after the record's commit, never in the
hook process. A failed read is stored as the row's `error`; the compaction rows
are not changed. A future pairing must skip rows with an `error`.

Planned consumer (not implemented; a report change, out of scope for M2): the
#1302 Claude range report (`harnez usage history report`) would pair two compact
samples of one session, in `captured_at` order. The API cost of the calls
between the two compactions is then set against the weekly quota rise between
their samples, the same way the report attributes a rise today. It reads the
weekly rows of `quota-history.jsonl` for now, so this would be a second input.
Unverified: the pairing needs the same reuse check as `turn_quota_pairing`
(a sample whose `captured_at - cache_age_ms` equals the other's is a reused
reading and must not pair), and it is not measured how often two compactions
fall inside one weekly window with a usable rise.

## Compaction Boundary Fill Lifecycle (issue 1303 M3)

The hook drops `compact_summary` and `custom_instructions` before the payload
leaves the process, so no compaction text is posted or spooled; only their key
names reach the diagnostic note. Claude's boundary is read from the transcript's
last `claude_compact.max_transcript_bytes` bytes (`spec/hooks.yaml`, unverified
size). The read takes only the session's own non-sidechain boundary.

The fill timers belong to the collector. Each session has at most one timer: a
second PostCompact stops the first. `StopClaudeFills` stops them all on shutdown,
and pending records stay on disk. At start, `PruneClaudeFillPending` removes
records older than the `fill_retry` total and any record that does not decode,
noting each corrupt one as `pending_corrupt` in `compact-diagnostics.jsonl`. A
timer's attempt and an event's attempt never run together: the event gives up
its attempt if a timer holds the lock.

## Per-Turn API Cost & Subscription Share (issue 1215)

Each completed harnez agent turn records its API list-price estimate and
prorated subscription share in the session log (`TurnRecord` in
`~/.harnez/agents/`) and in `internal/usagestore` (`turn_token_usage` and
`turn_quota_deltas`):

- **API cost**: `telemetry.CalculateTurnCost` applies `spec/pricing.yaml` rates
  to the turn's uncached input, cache-read (subtracting `cache_write_tokens`
  when known), output, and reasoning tokens, storing `cost_micros` and
  `pricing_revision` on `TurnRecord` and `turn_token_usage`.
- **Subscription quota share**: `spec/agent.yaml` (`plan_prices`) sets default
  monthly subscription prices in micro-USD per provider, overridable or
  clearable (`null` or `0`) in `~/.harnez/config.yaml` under `agent.plan_prices`
  (`internal/subagent/planprice.go`). `usage.ComputeTurnQuotaShare` converts the
  monthly price to a 7-day weekly pool (`monthly_usd_micros * 12 / 52`) and
  persists `subscription_price_share_micros` across paired `turn_quota_deltas`
  and `TurnRecord` when pre/post weekly quota readings are available.

## Harnez Data Store Map (issue 515)

Start with `harnez stats --where` when locating Harnez telemetry. It lists the
known stores with their paths, byte sizes, newest available timestamp, owning
component, and the question each store can answer. `--json` emits the same
inventory for scripts. Empty files are marked `EMPTY`; missing expected stores
are marked `missing`.

| Store | Default path | Owner and questions answered |
|---|---|---|
| Tool and command telemetry | `$XDG_DATA_HOME/harnez/telemetry.sqlite` | `telemetry`; tool calls, CLI invocations, agent requests, and compactions |
| Quota snapshots and host usage history | `$XDG_DATA_HOME/harnez/usage-history/` | `usage collector`; quota-window changes and per-host token snapshots; view with `harnez usage history timeline` |
| Provider quota cache | `$XDG_CACHE_HOME/harnez/quota-cache-<provider>.json` | `usage collector`; latest cached provider readings |
| Agent usage snapshots | `$XDG_STATE_HOME/harnez/agents/usage/` (default `~/.local/state/harnez/agents/usage/`) | `usage collector`; cached agent usage state |
| Voice history | `$XDG_DATA_HOME/harnez/voice-input/` | `voice input`; recording and transcription history |
| Harnez session counts | `~/.harnez/sessions/` | `sessionstate`; commands run in the current Harnez session and reminders |
| Harnez agent sessions | `~/.harnez/agents/` | `agent`; Harnez-launched agent session records |
| AGY quota measurements | `~/.harnez/agymeter/` | `AGY meter`; Antigravity quota and usage measurements |
| Benchmark results | `~/.harnez/bench/` | `benchmark`; local benchmark runs |

Unset, empty, or relative XDG variables use their standard home defaults:
`~/.local/share`, `~/.cache`, and `~/.local/state`. The legacy
`~/.harnez/tool_catalog.sqlite` is no longer a live writer target. First access
migrates it to the XDG telemetry database when needed, then renames the source
to a timestamped `.bak-*` file so the old database remains recoverable. The
zero-byte `$XDG_DATA_HOME/harnez/telemetry.db` decoy is removed on telemetry
path resolution; a non-empty file is left intact and reported by `--where`.

Before issue 735, the move to the XDG path only copied the legacy database when the new one did
not exist yet; otherwise its rows stayed in the `.bak-*` file. The move now merges legacy
`tool_calls` first, and `harnez stats merge-legacy [file...]` (default:
`~/.harnez/tool_catalog.sqlite.bak-<time>`) recovers rows from older backups in one transaction. It
saves a consistent copy of the live database (`telemetry.sqlite.before-merge-<time>`, via
`VACUUM INTO`) before writing, skips rows whose `(created_at, session_id, agent_id, tool_name,
call_type)` exists, and is safe to rerun. Named backups such as `bak-issue331-*` are not in the
default set: they hold rows a cleanup deleted on purpose. Other tables in those backups
(`cli_invocations`, compaction and token tables) are not merged.

Usage-history snapshots (`usage.points` in the export) are recorded by live collection
(`harnez usage`, `usage --watch`) at most every `history_snapshot_interval` (`spec/usage.yaml`)
per host. From 2026-08-23 to issue 735 nothing recorded them except
`harnez usage history record`, so stores of that period have a gap that cannot be refilled.

Newest times come from `tool_calls.created_at` for the telemetry database and
JSONL record timestamps when available. For other state files, the inventory
uses modification time as the best available indication. Quota history is
included in `harnez usage history timeline` as a separate quota-window section;
its records remain in JSONL rather than being mixed with per-host token
snapshots.

## Sandboxed Transport & Read-Only Store Hardening (#1078, #1181, #1236, #1250)

- **Broker-FD routing without host spool disk writes (#1181, #1250)**:
  `server.DispatchTelemetry` (`internal/server/runner_channel.go`) routes
  telemetry over an inherited `HARNEZ_BROKER_FD` (`SOCK_SEQPACKET` +
  `SCM_RIGHTS`) whenever present—even without a runner session—and never writes
  to host spool paths on disk. If neither broker nor socket accepts a CLI
  invocation record, `sendTelemetryRecord` stays silent by default and logs the
  drop only when `HARNEZ_DEBUG` or `HARNEZ_TELEMETRY_DEBUG` is set.
- **Read-only SQLite concurrency & sandbox fallback (#1078, #1236)**:
  - `telemetry.OpenReadOnly` (`internal/telemetry/telemetry.go`) appends
    `_pragma=busy_timeout(5000)` to `?mode=ro` so read-only queries (`harnez
    stats agents`) wait out collector write/checkpoint locks instead of failing
    with `SQLITE_BUSY`.
  - `usagestore.OpenReadOnly` (`internal/usagestore/store.go`) verifies reads on
    open and falls back to `immutable=1` when WAL `-shm` creation is denied in a
    read-only sandbox directory (trade-off: uncheckpointed WAL frames stay
    invisible until the writer checkpoints).
