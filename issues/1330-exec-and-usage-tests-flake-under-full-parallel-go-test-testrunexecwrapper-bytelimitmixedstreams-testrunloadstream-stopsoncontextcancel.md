# 1330 — exec and usage tests flake under full parallel go test ./... (TestRunExecWrapper_ByteLimitMixedStreams, TestRunLoadStream_StopsOnContextCancel)

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: 793, 796, 951 (earlier timing and race flakes, closed)

---

## 1. Problem & Motivation
Under a full parallel `go test ./...` run, two tests fail on timing. Both pass when their package is run alone. The full gate (`make check` path) is therefore red for reasons unrelated to the code under test, and the fleet relies on this gate. The failures are intermittent, so the gate cannot be trusted as a pass/fail signal under load.

## 2. Technical Specification / Findings
Observed in a full parallel run (2026-11-28, gate output):

- `TestRunExecWrapper_ByteLimitMixedStreams` (`internal/exec/truncate_test.go`, package `internal/exec`):
  ```
  --- FAIL: TestRunExecWrapper_ByteLimitMixedStreams (0.10s)
      truncate_test.go:527: shown 4097 bytes exceeds the shared byte cap 4096
  FAIL	ubunatic.com/harnez/internal/exec	10.400s
  ```
- `TestRunLoadStream_StopsOnContextCancel` (`internal/usage/loadstream_test.go`, package `internal/usage`):
  ```
  --- FAIL: TestRunLoadStream_StopsOnContextCancel (2.02s)
      loadstream_test.go:53: RunLoadStream did not return after context cancellation
  FAIL	ubunatic.com/harnez/internal/usage	11.471s
  ```

Both packages pass when run alone. The exec failure is a byte-cap assertion that sees one extra byte under mixed stream timing. The usage failure is a deadline wait that expires when the cancel path is slow under load. Neither is confirmed as a product bug; the cause is not established.

## 3. Implementation & Verification Plan
- Reproduce: `go test ./...` at repo root several times; also `go test -count=20 ./internal/exec -run TestRunExecWrapper_ByteLimitMixedStreams` and `go test -count=20 ./internal/usage -run TestRunLoadStream_StopsOnContextCancel` under `stress` or CPU load.
- Decide per test whether the assertion or the product is wrong. Replace sleeps and wall-clock budgets with explicit synchronisation (see `docs/TestTiers.md`: no sleeps, no raceFactor budgets).
- Verify: both tests pass at `-count=50` under load, and the full `go test ./...` is green three runs in a row.
- Out of scope here: `make test-pi` hang (issue 1314).

## Progress 2026-11-28 (worker upd-harnez)

- Exec cause (test bug, not product): `outputCap.notice` (`internal/exec/truncate.go`, about lines 387-399) writes a leading separator newline before the truncation notice. The test counted that separator as shown content, so it saw 4097 bytes against a 4096 cap. Fix: the check allows `maxBytes+1` for the separator, and the OutputBytes check requires the shown count to match `OutputBytes` within one byte. The product cap is unchanged.
- Usage cause (test bug): the first `CollectLoadSnapshot` call on a cold cache took about 3 s (measured), past the 2 s test budget. Fix: `loadStreamSample` is a package var (default `CollectLoadSnapshot`); both `RunLoadStream` tests stub it and wait on a `sampled` channel instead of sleeping. The 10 s hang guard remains and only fires on a real hang.
- Verified: `-count=30` passes for the targeted tests; `-count=50` passes for `TestRunExecWrapper_ByteLimitMixedStreams` and the two `TestRunLoadStream_StopsOn*` tests (idle machine, no added CPU load).
- Full suite `HTO=0 harnez exec --quota-1 -- go test ./... -count=1`: runs 2 and 3 exit 0 (checked on the go test exit status). Run 1 was piped through `tail`, so its visible output was all `ok` but its exit status is not a record of `go test`.
- Not yet done: the 50-run stress under CPU load, which the ticket asks for. Status stays Open until that is recorded.
