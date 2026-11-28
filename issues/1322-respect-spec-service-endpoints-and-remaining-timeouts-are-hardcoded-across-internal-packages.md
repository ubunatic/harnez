# 1322 — Respect spec: service endpoints and remaining timeouts are hardcoded across internal packages

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Refactor
**Related**: #1317, #1319, #1320, #1321, `spec/pr.yaml` (forge hosts), `spec/tools.yaml`, `spec/agent.yaml`, `docs/Spec.md`

---

## 1. Problem & Motivation
Several packages hold endpoints and timeouts as Go literals with no spec entry. Each one is small,
but together they are the bulk of the `/respect` drift outside usage, agent and exec. A spec file
for them needs an owner decision first (see section 2).

## 2. Technical Specification / Findings
Endpoints and timeouts found by `rg` for `time.Second`/`time.Minute` and URL literals (excluding
tests):
- `internal/telemetry/classify.go:435` `defaultClassifierBaseURL = "http://localhost:8734/v1"`;
  `classify.go:515` `timeout = 45 * time.Second`.
- `internal/telemetry/telemetry.go:675` `context.WithTimeout(..., 10*time.Second)`.
- `internal/privacy/sanitizer.go:106` `timeout = 90 * time.Second`.
- `internal/assess/tracks.go:196` and `multidoc.go:178` 30s; `internal/assess/dochistory.go:118` 10s.
- `internal/finder/search.go:291` `timeout := 10 * time.Second`.
- `internal/mcp/server.go:238` 30s.
- `internal/companion/companion.go:189` `installTimeout = 15 * time.Minute`; `:200` `WaitDelay` 5s.
- `internal/bench/runner.go:26` `taskTimeout = 5 * time.Minute`.
- `internal/agymeter/meter.go:202` `ReadHeaderTimeout` 10s; `:314` dial timeout 5s.
- `internal/selfinstall/install.go:25` `releaseBaseURL = "https://codeberg.org/ubunatic/harnez/releases/download/v{version}"`.
  The Codeberg host is already in `spec/pr.yaml:21-23` and `spec/tools.yaml:30`, so this is a
  duplicate.

Stays in code (mechanics): `10ms`/`50ms` retry and poll pauses, `WaitDelay` grace values used only
to wait out a child process, and URL path templates built from a spec host.

Owner decision needed: one new spec file (for example `spec/timeouts.yaml`) or extend the matching
domain files (`agent`, `usage`, `exec`, `telemetry`). Per the skill workflow, a new spec file needs
owner approval before it is created.

## 3. Implementation & Verification Plan
1. Owner picks the spec layout (section 2).
2. Move each accepted value to its spec file and schema; have the loaders read them. Point
   `selfinstall` at the spec forge host instead of a copy of the URL.
3. Test: one test per spec file that loads the embedded spec and asserts every moved key is present
   and consumed.
4. Run `make test-pkg` for each touched package, then `make test-short`, then `make install`.
   Report results; do not commit unless asked.
