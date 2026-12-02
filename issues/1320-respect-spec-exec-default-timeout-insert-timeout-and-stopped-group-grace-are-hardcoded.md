# 1320 — Respect spec: exec default timeout, insert timeout and stopped-group grace are hardcoded

**Status**: Closed — Done in ad814932: default_timeout, insert_timeout, stopped_group_grace, and agy_attribution_slack moved to spec/exec.yaml and exec.schema.json; loaded via internal/exec/spec.go. internal/exec and cmd/harnez tests pass.
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Refactor
**Related**: #1319, `spec/exec.yaml` (`truncate` block), `internal/exec/spec.go`, `docs/Spec.md`

---

## 1. Problem & Motivation
`spec/exec.yaml` owns the output truncation settings, and `internal/exec/spec.go` loads them. The
exec timing values that decide how long `harnez exec` runs and waits sit in Go as constants. They
change the observable behaviour of every wrapped command, so they should be spec-owned too.

## 2. Technical Specification / Findings
- `internal/exec/exec.go:65` `const defaultExecTimeout = 60 * time.Second` (exported as
  `DefaultExecTimeout`, re-exported in `cmd/harnez/exec.go:15`).
- `internal/exec/exec.go:64` `const defaultExecInsertTimeout = 200 * time.Millisecond`: bound on
  waiting for the telemetry write (`exec.go:1078`, `:334`, `:569`).
- `internal/exec/stopped.go:13` `stoppedGroupGrace = 300 * time.Millisecond`.
- Dependent value: `cmd/harnez/stats_agents.go:56`
  `agyShimAttributionWindow = defaultExecTimeout + 15*time.Second`. The `15s` is a second hardcoded
  policy number; it should move with the others or be derived from the spec.
- Mechanics, stays in code: poll intervals used only to pace loops.

## 3. Implementation & Verification Plan
1. Add `default_timeout`, `insert_timeout`, `stopped_group_grace` (and the attribution slack if it
   is kept as policy) to `spec/exec.yaml`; declare them in `spec/schemas/exec.schema.json`.
2. Load them through `internal/exec/spec.go`. Keep the existing precedence for per-call flags
   (`--timeout`, environment) unchanged; this ticket only moves the defaults.
3. Test: load the embedded exec spec, assert each key is present and consumed; keep the existing
   truncation precedence tests green.
4. Run `make test-pkg` for `internal/exec` and `cmd/harnez`, then `make test-short`, then
   `make install`. Report results; do not commit unless asked.
