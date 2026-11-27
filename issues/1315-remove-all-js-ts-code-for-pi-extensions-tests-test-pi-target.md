# 1315 — Remove all JS/TS code for Pi (extensions, tests, test-pi target)

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Refactor
**Related**: #1254 (kept the Pi extensions as product; this ticket reverses that), #1314 (test-pi.sh hang), #1277 (taia instead of pi for local models), Pi tickets 1003, 1009, 1011, 1021

---

## 1. Problem & Motivation
Owner request (2026-11-27): remove all JS/TS code for Pi from harnez. The Node-based Pi tests
are the only non-Go part of `make test`/`check`/`test-short`. They need node 22.18+, and on
2026-11-27 they hung for over 2h inside a worker sandbox (#1314), which blocked the Go suite.

## 2. Technical Specification / Findings
Tracked JS/TS files (2026-11-27, `git ls-files`):
- Extensions: `.pi/extensions/background-tasks.ts`, `.pi/lib/background-task-{capture,runner,store}.ts`,
  `internal/subagent/tool-call-limit.ts`.
- Tests: `test/pi/*.test.ts`, `test/pi/{register,typebox-hook,typebox-stub,width-stub}.mjs`.
- Build: `scripts/test-pi.sh` and the Makefile `test-pi` target, which is a prerequisite of
  `check` and `test-short` (`Makefile:119-130`). Check the CI workflow as well.
- Go code that embeds or installs them: `embed.go`, `internal/subagent/toollimit_embed.go`,
  `internal/claude/pi_background.go` and its tests (`pi_background_*_test.go`,
  `pi_background_embed_test.go`). Probably also the `config.yaml` entries that `apply`
  installs.

Out of scope unless the owner says otherwise:
- `internal/claude/jevcompaction/hook.ts.tmpl`, a Claude Code hook (not Pi).
- The Pi driver itself (`harnez agent start` on pi models), which is Go.

Open questions for the owner, to record under `## Decision`:
- Does the Pi background-task feature go away entirely, or is it ported to Go?
- Should `apply` remove the extensions it has already installed in users' Pi config dirs?
  Retired-file handling already exists in `pi_background_retired_test.go`.

## Decision

- 2026-11-27, owner: the Pi background-task feature goes away entirely. It is not ported to
  Go.
- 2026-11-27, owner: taia replaces Pi for everything Pi did here. Anything that used Pi in
  harnez (local models, background tasks, the driver) moves to taia; #1277 covers the driver.
- 2026-11-27, host (decide mode, low risk): `apply` removes the Pi extension files it
  installed earlier, using the existing retired-file handling. It removes only files whose
  content matches what harnez installed, never user edits. This ticket stays scoped to the
  JS/TS removal; replacing the Pi driver with taia is #1277.

## 3. Implementation & Verification Plan
/goal No JS/TS/MJS file for Pi remains in the repo (`git ls-files '*.ts' '*.mjs' '*.js'` lists only
non-Pi files such as the Claude hook template). `make test` no longer needs node, `apply` no
longer installs Pi extensions and removes the ones it installed earlier, and docs and tickets
are in sync. Or stop and report when blocked on an owner decision or a denied permission.
Circuit breaker: on a loop or no progress, clear the goal and write a failure report here.

- Check live code first; this list may be stale.
- Remove the files, the embeds and their Go wiring. Add retired-file cleanup to `apply`.
- Update the docs that mention the Pi extensions or `make test-pi` (AGENTS.md, copyable docs
  plus `harnez init` copies, `docs/TestTiers.md` if it applies).
- Triage the Pi feature tickets (1003, 1009, 1011, 1021 and any others) and close #1314 as
  superseded, with evidence.
- Verify: `make test` passes without node on PATH. On a fake HOME, `apply` removes previously
  installed Pi extension files.
