# 1321 — Respect spec: rate-gap idle and session inactivity thresholds are hardcoded, with an env override

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Refactor
**Related**: #1319, `spec/reminders.yaml` (rate-gap reminders, line 13 names the env var), `docs/Spec.md`

---

## 1. Problem & Motivation
The rate-gap reminder and the session inactivity window decide when harnez nags the agent and when
it treats a session as idle. Both are behaviour, and both are Go literals. The rate-gap idle
threshold also has an environment override, `HARNEZ_RATE_GAP_IDLE_MINUTES`. `spec/reminders.yaml`
mentions that variable in a comment, so the spec and code disagree about where the value lives.
The spec rules say runtime configuration is not a substitute for spec values, so the env override
needs an owner decision before any move.

## 2. Technical Specification / Findings
- `internal/sessionstate/sessionstate.go:208` `rateGapIdle = 20 * time.Minute`.
- `internal/sessionstate/sessionstate.go:214` `rateGapIdleEnv = "HARNEZ_RATE_GAP_IDLE_MINUTES"`,
  read in `rateGapIdleDuration()` (lines 220-226).
- `spec/reminders.yaml:13` documents `HARNEZ_RATE_GAP_IDLE_MINUTES` next to the
  `threshold_multiplier` wording; the spec does not hold the 20-minute value itself.
- `internal/resolve/resolve.go:21` `SessionInactivityWindow = 30 * time.Minute`, used at line 108 to
  decide whether a lock file is still live.

Owner decision needed: keep the env override as a documented exception, or remove it and make the
spec the only source? Do not add a new env var or flag in either case.

## 3. Implementation & Verification Plan
1. Owner decides on the env override (see section 2).
2. Add `rate_gap_idle` and `session_inactivity_window` to `spec/reminders.yaml` (or a session block
   in the spec that fits the owner's answer); declare them in `spec/schemas/reminders.schema.json`.
3. Load them in `internal/sessionstate` and `internal/resolve`; remove the literals. If the env
   override is kept, it overrides the loaded value, and the spec comment stays accurate.
4. Test: load the embedded spec, assert the keys are present and consumed; keep the existing
   rate-gap tests green, updating them to read the spec value.
5. Run `make test-pkg` for `internal/sessionstate` and `internal/resolve`, then `make install`.
   Report results; do not commit unless asked.
