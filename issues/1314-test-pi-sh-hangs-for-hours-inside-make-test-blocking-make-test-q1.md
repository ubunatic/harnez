# 1314 — test-pi.sh hangs for hours inside make test, blocking make test-q1

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Bug
**Related**: #1291 (test suite too slow), #1310 (sprint where this was seen)

---

## 1. Problem & Motivation
On 2026-11-27, the #1310 M1 developer worker (agy hydrogen:med, run by the harnez pm host) ran
`make test-q1`, which runs `harnez exec --quota-1 -- make test`. `make test` first runs
`scripts/test-pi.sh`. The Node process
`node --import ./test/pi/register.mjs --test test/pi/background-tasks.test.ts ... tool-call-limit.test.ts`
was still running after 2h20m. The Go tests never ran. The worker's turn waited on that run and
never finished, until the host cancelled the job.

A hung test with no timeout blocks every sprint's single test run without any message and
wastes worker time.

## 2. Technical Specification / Findings
- The process tree was `make test` -> `bash scripts/test-pi.sh` -> `node --test` -> a child
  `node --test-concurrency=0 ...`.
- The run took place inside an agy worker sandbox. The host could not signal it (different
  sandbox domain). Not yet known: whether one test waits on something the sandbox blocks (a
  socket, a fifo, a child process), or the hang happens on the host too.
- `node --test` has no `--test-timeout` in `scripts/test-pi.sh`.

## 3. Implementation & Verification Plan
- Add a per-test `--test-timeout` (a spec or Makefile value, not a magic number in the script)
  and an overall timeout for the script, so a hang fails with the name of the test.
- Reproduce under an agy worker sandbox, find the test that hangs, and fix it or skip it with
  a clear reason when the sandbox cannot support it.
- Verify: `make test` inside a worker sandbox ends in bounded time. A forced hang (a test that
  never resolves) fails with a timeout that names the test.
