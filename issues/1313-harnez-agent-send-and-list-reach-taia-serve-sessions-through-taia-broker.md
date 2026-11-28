# 1313 — harnez agent send and list reach taia serve sessions through taia broker

**Status**: Backlog — P3 agent send via taia broker; 1324 one-adapter plan covers the fleet need, after the 50 cap triage
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Feature
**Related**: docs/AgentMessaging.md (Routes, Pitfalls), #758 (AGY route), #740 (Claude route)

---

## 1. Problem & Motivation

On 2026-11-27 the host handed #1310 to a headless taia session named `harnez`. Neither
Claude's `ListAgents` nor `harnez agent list --all-sessions` showed it. The route was found by
trial: `taia broker sessions` lists name, id and dir; `taia broker send <name> "<prompt>"`
prints `sent <id> -> <name>` on delivery. harnez's messaging table has no taia row, so every
agent rediscovers this by hand.

## 2. Technical Specification / Findings

- Add a route row "CLI, Claude, Codex, AGY → taia serve" in `harnez agent send`, delegating to
  `taia broker send`, and list `taia broker sessions` in `harnez agent list` (source `taia`).
- Optional dependency: when `taia` is not on PATH or the broker fails, skip with a note; no taia
  import in Go code (exec only). Command name and args in `spec/`, not Go defaults.
- Status mapping: the broker confirms delivery only (`sent`), not receipt or reply; report
  `queued`/`sent` honestly.
- Unverified: does `taia broker sessions` have machine-readable output (tab-separated today);
  does `send` work from inside a confined session.

## 3. Implementation & Verification Plan

/goal `harnez agent list` shows running taia serve sessions and `harnez agent send <name>`
delivers to them through the taia broker, with taia optional; or stop and report when blocked on
an owner decision, a denied permission, or no progress (circuit breaker: clear the goal and
write a failure report here).

Check live code and `taia broker --help` first; this ticket may be stale.
- Tests with a fake `taia` script on PATH: list parse, send args, taia absent, broker error.
- Live: list shows the `harnez` and `taia` serve sessions; a send to a test session arrives.
- Update the route table and pitfall in docs/AgentMessaging.md.
