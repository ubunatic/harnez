# 1316 — server tests put XDG_RUNTIME_DIR under t.TempDir; socket path exceeds 107 bytes under a long TMPDIR

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: #1310 (M1 review, where this was seen)

---

## 1. Problem & Motivation
During the #1310 M1 review (2026-11-27), five `internal/server` tests failed under the taia
sandbox's `TMPDIR` (`/tmp/taia-<n>/tmp`) with "Unix socket path exceeds 107 bytes". With
`TMPDIR=/tmp/harnez/t` they passed. The tests are not hermetic (`docs/Testing.md`, Hermetic
tests): they fail for any caller whose `TMPDIR` is long.

## 2. Technical Specification / Findings
- `isolateCompactEnv` (`internal/server/compact_diag_test.go:31`) sets
  `XDG_RUNTIME_DIR=filepath.Join(t.TempDir(), "run")`, then calls `LoadConfig()`. The
  collector socket path then sits under the long TempDir path.
- Every other server test sets `XDG_RUNTIME_DIR` from `socktest.Dir(t)` (for example
  `server_test.go:27`, `runner_channel_test.go:31`). `isolateCompactEnv` is the only one that
  doesn't.
- `TestNoRawUnixListen` catches raw `net.Listen("unix", …)` only. It does not catch a runtime
  dir under `t.TempDir()` that production code later turns into a socket path.

## 3. Implementation & Verification Plan
- `isolateCompactEnv`: use `socktest.Dir(t)` for `XDG_RUNTIME_DIR`. Keep HOME and the rest
  under `t.TempDir()`.
- Optional guard: extend `TestNoRawUnixListen` (or add a sibling) to flag
  `Setenv("XDG_RUNTIME_DIR", …)` whose value isn't from `socktest`.
- Verify: `TMPDIR=$(mktemp -d /tmp/<a 60+ char dir name>) go test ./internal/server/` passes.

**Note 2026-11-28 (fleet update run, UPD-W1/W1b)**: `make check-fast` in this repo failed with the
same error in three more tests: `TestPrepareClaudePostCompactReadsOnceAndArmsNothing`,
`TestClaudeFillRollsBackPartialWriteAndNextAttemptFills` and
`TestClaudeFillOnEventSkipsWhileTimerAttemptRuns` (`claude_compact_fill_test.go`,
`claude_compact_lifecycle_test.go`). With `TMPDIR=/tmp/harnez/t` the three pass
(`go test ./internal/server/ -run ... -count=1`). Their socket paths also sit under `t.TempDir()`.
Unverified: that they share the `isolateCompactEnv` cause; the same fix may cover them, or they
may need their own `socktest.Dir` change.
