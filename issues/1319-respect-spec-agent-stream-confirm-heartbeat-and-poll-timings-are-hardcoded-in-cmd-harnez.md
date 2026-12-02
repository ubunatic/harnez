# 1319 — Respect spec: agent stream confirm, heartbeat and poll timings are hardcoded in cmd/harnez

**Status**: Closed — Done in cb77c836: stream block in spec/agent.yaml (confirm_timeout_ms, heartbeat_schedule_ms, heartbeat_repeat_ms, async_deadline_ms, jules_create_poll_ms, wait_poll_ms), schema entries, validated subagent.StreamSettings loader; literals removed from cmd/harnez agent_stream, agent_async and agent_selftest (selftest fallback now reads selftest.background_duration_ms). internal/subagent and cmd/harnez tests pass.
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Refactor
**Related**: #1322, `spec/agent.yaml` (existing `wait_timeout_ms`, `request_timeout_ms`, `sync_timeout_ms` around lines 400-413), `docs/Spec.md`

---

## 1. Problem & Motivation
The agent start, stream and selftest paths in `cmd/harnez` carry behaviour-defining timings as Go
literals: when to warn about silence, the heartbeat cadence, the async deadline and the selftest
wait. These are user-facing (the warning text tells callers when to stop an agent). `spec/agent.yaml`
already owns agent timeouts, so these belong next to them.

## 2. Technical Specification / Findings
- `cmd/harnez/agent_stream.go:25` `var confirmTimeout = 10 * time.Second`; the warning at line 184
  tells callers to stop the agent. `confirmTimeout` is a `var`, so tests override it. Moving it to
  the spec needs a test seam that does not reintroduce a Go default.
- `cmd/harnez/agent_stream.go:34-35` `heartbeatSchedule` (30s, 1m, 2m, 4m, 6m, 10m) and
  `heartbeatRepeat = 5 * time.Minute`.
- `cmd/harnez/agent_async.go:68` `min(outerTimeout, 60*time.Second)` deadline.
- `cmd/harnez/agent_async.go:383` ticker 50ms, `:528` ticker 100ms.
- `cmd/harnez/agent_selftest.go:224` `dur = 10 * time.Second`.
- Mechanics, stays in code: `time.Sleep(10 * time.Millisecond)` retry pauses in `agent_async.go:427`
  and `:474`.

## 3. Implementation & Verification Plan
1. Add a block (for example `stream:`) to `spec/agent.yaml` with `confirm_timeout`,
   `heartbeat_schedule` and `heartbeat_repeat`, the async deadline and the selftest wait; declare
   them in `spec/schemas/agent.schema.json`.
2. Load them through the agent spec loader; remove the literals and the `var` defaults. Keep a
   test seam by passing the loaded value, not by a Go fallback.
3. Test: load the embedded agent spec, assert the keys are present and consumed by the stream
   warning and heartbeat code.
4. Run `make test-pkg` for `cmd/harnez` (agent tests) and `make test-short`, then `make install`.
   Report results; do not commit unless asked.
