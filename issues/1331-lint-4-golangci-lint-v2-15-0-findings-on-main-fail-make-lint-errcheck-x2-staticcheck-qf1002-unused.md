# 1331 — lint: 4 golangci-lint v2.15.0 findings on main fail make lint (errcheck x2, staticcheck QF1002, unused)

**Status**: Closed — fixed in 2674657b: the four findings are cleared; make lint exits 0 (warnings only), make check-fast exits 0, and go test passes for hookdispatch, server and subagent. The edits had been left uncommitted by an earlier session; the manager adopted them as this fix (decide mode).
**Priority**: P1 (High)
**Severity**: Minor
**Category**: Bug
**Related**: 1193, 927 (earlier lint cleanups, closed); 1316 (server test env, unrelated)

---

## 1. Problem & Motivation
`make lint` runs `golangci-lint run ./...` (Makefile:88-90) and fails on main with four findings. CI runs the same lint step (`.github/workflows/ci.yaml`, lint job). `docs/GoRelease.md` requires a passing `make lint` before any release, so these findings block the release procedure. This is why the priority is P1 rather than P2. `make release` itself depends only on `check`, so the gate is procedural and not enforced by the target.

## 2. Technical Specification / Findings
Reproduced on main with `golangci-lint` v2.15.0 (`GOWORK=off golangci-lint run ./...`), "4 issues: errcheck 2, staticcheck 1, unused 1":

- `internal/server/claude_compact_fill.go:176:17` errcheck: `defer os.Remove(tmp.Name())` return value not checked.
- `internal/subagent/spool_store_read_test.go:210:2` errcheck: `<-done` return value not checked.
- `internal/hookdispatch/runsharnez.go:51:3` staticcheck QF1002: `switch {` could be a tagged switch on `r`.
- `internal/hookdispatch/merge.go:13:6` unused: `type claudeReply is unused`.

Not covered by 1304 (its RunsHarnez finding is a different quoting issue at runsharnez.go:14-26).

## 3. Implementation & Verification Plan
- One commit per finding, each referencing 1331. Errcheck: handle the error explicitly (log or `_ =` with a comment where removal of a temp file is best-effort). Staticcheck: convert to tagged switch. Unused: delete the type after confirming no references.
- Do not add lint exclusions to hide these; do not change `.golangci.yml` to pass.
- Verify: `make lint` exits 0; `make check-fast` passes; `go test ./internal/server ./internal/subagent ./internal/hookdispatch` passes.
