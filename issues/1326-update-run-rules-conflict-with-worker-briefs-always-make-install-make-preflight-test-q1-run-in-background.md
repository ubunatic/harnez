# 1326 — Update-run rules conflict with worker briefs: always make install, make preflight, test-q1, run_in_background

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Agentic Ergonomics
**Related**: 1324 (fleet run workflow), 1325, 1327, docs/TestTiers.md

---

## 1. Problem & Motivation
Workers in the 2026-11-28 fleet update run met rules that contradict their brief, and each decided alone:
- Tools.md "Always `make install` after every change" vs a failed test gate: gokay installed despite a failing
  test (judgment call), loom ran install after `make test-short` failed, wayreel and pdf-doctor skipped install,
  spriteview-s reported blocked.
- AGENTS.md "run `make preflight`" vs brief "quick test gate": books, emojig (preflight runs `gofmt -w` and
  rewrites tracked files, so used `make test`), voxi (test-short vs make test), webman (preflight printed nothing).
- Quota.md "all tests through `make test-q1`" vs brief: loom ran `HTO=0 make test-short` directly, harnez
  ran `make check-fast` directly.
- Tools.md "background workers with `run_in_background: true`" vs taia's note that it is not allowed
  (trafficsim; goself used the taia tool). Tools.md names the taia tool, but only in a later bullet.
- Tools.md, "make install" is a no-op in books, harnez.org, venile.de ("nothing to install").
- Brief said codeberg.org/ubunatic/* sibling modules; go.mod uses ubunatic.com/* (gokay, voxi, lmcoder, loom, taia).
  That is a brief problem, listed for the fleet run (1324).

## 2. Technical Specification / Findings
Unverified which side should win in each case. Wanted: one decision per conflict, written into the rule text
(for example "a failed gate blocks install unless the failure is environment-only and the brief says so").

## 3. Implementation & Verification Plan
Decide each conflict, edit config.yaml rule text, regenerate the rules, update 1324's worker policy.

## Options 2026-11-28 (owner question, worker upd-harnez)
Per conflict, one side has to win in the rule text:
- Failed gate vs install: (a) a failed gate blocks install; (b) install proceeds when the failure is
  environment-only and the brief says so. Recommendation: (a), with (b) as an explicit brief exception.
- Quota-1 vs background run: (a) the run stays in the foreground under the quota wrapper; (b) background
  runs are allowed and the quota check moves to the caller. Recommendation: (a) until the wrapper supports
  background.
- Pipe to `tail` vs exit status: (a) record the `go test` exit status, never a pipe's; (b) accept piped output.
  Recommendation: (a), already the practice in 1330.
- Not decided by the worker. Stays Open; each choice needs one line in config.yaml rule text.
