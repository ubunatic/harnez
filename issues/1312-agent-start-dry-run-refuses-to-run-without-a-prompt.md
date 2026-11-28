# 1312 — agent start --dry-run refuses to run without a prompt

**Status**: Backlog — P3 dry-run needs a prompt; trivial workaround, after the 50 cap triage
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Bug
**Related**: #1270 (dry-run in runner mode)

---

## 1. Problem & Motivation
`harnez agent start --dry-run` fails with `Error: no prompt given` when no `-p`/`-f` is passed.
A dry run only shows the resolved model, cost gate and argv, so it should not need a prompt.
The sprint skills tell hosts to check model picks with `--dry-run`, and hosts work around the
error by passing a dummy `-p x`.

Reported 2026-11-27 by the splitty session (sprint 037), via a peer channel message:
`cd /home/alfiz/projects/splitty && harnez agent start --dry-run --role developer --model hydrogen:med`.
The harnez pm host hits the same error and uses the same workaround.

## 2. Technical Specification / Findings
- The prompt check runs before the dry-run branch. Locate it in the `agent start` command
  (cmd/harnez or internal agent start code).
- Expected: with `--dry-run` and no prompt, print the usual preview with the prompt shown as
  `<no prompt>` (or `<prompt: 0 bytes>`) and exit 0. Without `--dry-run`, a missing prompt still
  errors.

## 3. Implementation & Verification Plan
- Tests:
  - `--dry-run` without a prompt exits 0, and its argv preview has a prompt placeholder.
  - A real start (no dry run) without a prompt still fails with `no prompt given`.
  - `--dry-run -p x` output is unchanged.
- Update the `agent start --help` text if it says that dry-run needs a prompt.
