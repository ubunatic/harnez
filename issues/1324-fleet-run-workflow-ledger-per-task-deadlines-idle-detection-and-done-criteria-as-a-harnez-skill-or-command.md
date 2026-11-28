# 1324 — Fleet run workflow: ledger, per-task deadlines, idle detection and done criteria as a harnez skill or command

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 1316 (server tests fail on socket paths > 107 bytes under a long TMPDIR; hit by the
same run), 1323 (repo.yaml vs reuse lint; a run failure), 378 (uman fleet git history; different
scope). Taia issues on the broker reply path and session state, and uman issues on the repo
list and order, are referenced by the spec but not numbered here (unverified).

---

## 1. Problem & Motivation
The 2026-11-28 fleet update run updated about 25 repos under `~/projects`, one taia worker
session per repo (haiku by default, sonnet or opus for harder cases), coordinated through a
forwarder session. The orchestrator did the bookkeeping by hand:
- a ledger, one line per task: id, worker, repo, model tier, state (`open|ok|failed|blocked:<decision>`);
- a per-task deadline (about 15 min for haiku, 30 min for sonnet; unmeasured), then: check the
  worker's own log for its done line, check broker registration and log activity, nudge once,
  then flag `IDLE` to the owner or relaunch one tier up;
- a done check: no open tasks, every blocked task decided by the owner, plus a final read-only
  verify sweep (HEAD == origin/<branch>, clean tree, installed version matches the build);
- standard briefs: update (fetch with backoff, ff-only, test gate, install, verify, report),
  follow-up (grant fixes), and a strict rule "never write to another repo or run
  `uman website`" (one worker half-synced ubunatic.com via `uman website sync`).

## 2. Technical Specification / Findings
- Wanted: a harnez skill or command (for example `harnez fleet`) that owns the ledger, the
  deadlines, the nudges and the done check.
- Workers start through taia; the repo list and order come from uman (see the taia and uman
  issues named in Related).
- Deadlines are unmeasured. Treat 15 and 30 minutes as starting values, not facts.
- Tests with Unix socket paths > 107 bytes under a long sandbox TMPDIR (1316): three
  `internal/server` tests failed in this run for that reason only.

## 3. Implementation & Verification Plan
- Decide the form: skill (`docs/commands/`) first, or a `harnez fleet` subcommand. Decision open.
- Ledger format and the done check are the first deliverables. Verify on a small fixed list of
  repos with a scripted dry run before any live run.
- Deadlines: measure from the first live run and set them in `spec/`, not in Go code.
