# 1317 — Respect spec: move usage endpoints, window names and durations into spec/usage.yaml

**Status**: Closed — Done in 61e2b011: providers and windows blocks in spec/usage.yaml, schema entries, validated loader, Go constants removed. TestProvidersAndWindowsComeFromSpec and internal/usage, internal/usagereport tests pass. Session (5-hour) display label unchanged.
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Refactor
**Related**: #1318, #1322, #351, `docs/Spec.md` (Section 4, "No code shadowing"), `spec/usage.yaml`

---

## 1. Problem & Motivation
`internal/usage` and `internal/usagereport` hardcode values that describe usage behaviour: the
Claude and Codex usage endpoints, the Claude 5-hour and weekly window labels and lengths, and a
command timeout. `spec/usage.yaml` already owns the usage behaviour and user-visible window labels
(for example `Five Hour Limit Remaining` in its bucket definitions), so the Go copies can drift from
it silently. This is the `/respect` audit scope for the usage package.

## 2. Technical Specification / Findings
- `internal/usage/claude.go:19` `ClaudeOAuthUsageURL = "https://api.anthropic.com/api/oauth/usage"`
- `internal/usage/codex.go:58` `CodexWhamUsageURL = "https://chatgpt.com/backend-api/wham/usage"`
- `internal/usage/claude.go:18` `claudeUsageCmdTimeout = 20 * time.Second`
- `internal/usage/claude.go:119` `ClaudeFiveHourWindowName = "Session (5-hour)"`, used at lines 166 and 248
- `internal/usagereport/report.go:25-26` `weeklySel` (7 * 24h) and `fiveHourSel` (5h) window lengths
- `internal/usage/codex.go:217` `left > 7*24*time.Hour` weekly-window threshold
- `internal/usage/turnquota.go:29` `AGYTurnQuotaTimeout = agyUsageCmdTimeout + 2*time.Second`
- Open question: the Go window name `Session (5-hour)` and the spec label `Five Hour Limit Remaining`
  are both user-visible. Decide which is the display label and whether the Go side may match on the
  spec label instead of its own copy.

Classification: endpoints, durations, timeouts and window labels belong in `spec/usage.yaml`
(with a schema entry in `spec/schemas/usage.schema.json`). Pure arithmetic (`* time.Second`,
unit conversions) stays in code.

## 3. Implementation & Verification Plan
1. Add keys for the two endpoints, the command timeouts, the window labels and the window lengths to
   `spec/usage.yaml`; declare them in `spec/schemas/usage.schema.json`.
2. Load them through the existing `internal/usage/spec.go` loader; delete the Go constants.
3. Add a test that loads the embedded spec and asserts each moved key is present and consumed
   (the usage spec test is the natural home).
4. Run `make test-pkg` for `internal/usage` and `internal/usagereport`, then `make test-short`,
   then `make install`. Report results; do not commit unless asked.
