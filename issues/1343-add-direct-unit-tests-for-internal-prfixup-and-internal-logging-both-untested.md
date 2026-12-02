# 1343 — Add direct unit tests for internal/prfixup and internal/logging, both untested

**Status**: Closed — tests added in 4fc5ccc7 (issue 1341): prfixup 0.0% -> 78.5%, logging 0.0% -> 100.0% statement coverage
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Infrastructure
**Related**: `gokay assess` (2026-12-02, `[UNTESTED]` markers), #007 (old no-tests sweep)

---

## 1. Problem & Motivation
`gokay assess` on 2026-12-02 flags two non-canary packages with zero test files:
- `internal/prfixup` (`fixup.go`, 235 lines): the `Fixer.Fixup` path that merges the base,
  regenerates indexes, checks tickets and parses the pushed PR number. Changes here can break
  `harnez pr wait`/AGit fix-ups with no test to catch it.
- `internal/logging` (`logging.go`, 29 lines): `Debugf`, the only debug-log entry point.

## 2. Technical Specification / Findings
- `prfixup.pushedPR(out string) (int, bool)` and `prfixup.outside(files []string)` are pure
  functions: table-test them directly.
- `prfixup.PushDest` takes a `prwait.Target`/`PullInfo`: table-test without git.
- `Fixup`, `mergeAndRegenerate`, `regenerate`, `checkTickets` shell out to git: cover with a
  temp-dir repo fixture (short tier skips it with `testing.Short()`).
- `logging.Debugf`: assert output goes to the log only when debug is enabled (use `t.Setenv`).
- Canary scripts (`scripts/canary-*`) are out of scope per `docs/Canary.md`.

## 3. Implementation & Verification Plan
1. Add `internal/prfixup/fixup_test.go` (pure-function table tests, then a git-fixture test).
2. Add `internal/logging/logging_test.go`.
3. Run `make test-pkg PKG=./internal/prfixup/... ` and `./internal/logging/...`, then `make test-short`.
4. Re-run `gokay assess` and confirm both packages drop the `[UNTESTED]` marker.
