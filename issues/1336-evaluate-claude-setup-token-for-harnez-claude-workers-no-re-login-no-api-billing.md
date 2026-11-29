# 1336 — Evaluate claude setup-token for harnez Claude workers (no re-login, no API billing)

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Enhancement
**Related**:

---

## Goal

/goal Decide, with a canary, whether a `claude setup-token` token bills against the owner's Pro plan; if yes, document and wire it into harnez so Claude sessions and workers need no re-login. Stop and report when blocked on a user decision or denied permission; on a loop or no progress, clear the goal and write a failure report here.

## 1. Problem & Motivation

Claude logins expire and force an interactive re-login. `claude setup-token` creates a long-lived OAuth token (set via `CLAUDE_CODE_OAUTH_TOKEN`) that could replace it. It is only acceptable if usage stays on the Pro plan quota and never falls to API (per-token) prices.

## 2. Technical Specification / Findings

Unverified, from a web search (not primary sources); re-check against the official English Claude Code authentication docs:

- Docs describe `setup-token` as a ~1 year OAuth token for CI/scripts; it is printed, not stored, and is exported as `CLAUDE_CODE_OAUTH_TOKEN`.
- Billing: only a third-party guide calls it subscription-backed. No official statement was found. **Open fact, decides the ticket.**
- Several user reports (claude-code issues, e.g. 65320, 40860, 78181) describe `401 Invalid bearer token` on Max plans, one for long-running `--channels` processes while `claude -p` worked. Harnez runs both patterns.
- Open: precedence versus `ANTHROPIC_API_KEY` or an existing `/login`; scope limits (e.g. usage endpoint, which `internal/usage/claude.go` reads for quota); whether `harnez usage` still works with the env token; token storage (never in the repo or logs).
- Owner setup to confirm: which plan (Pro assumed from the request), and where harnez launches Claude (`harnez agent`, channel sessions).

## 3. Implementation & Verification Plan

M1 Canary (no code): in a scratch shell, run `claude setup-token`, export the token, run one `claude -p` call. Confirm via the Claude usage page/`/usage` that the plan quota moved and no API credit or Console charge appeared. Repeat with a long-running channel session. Record results here. Abort if any API billing shows.

M2 (only if M1 passes): document setup in the relevant doc; have `harnez agent`/channel launch pass the token from the owner's environment or secret store; make `harnez usage` degrade clearly if the token lacks scope. Spec values go in `spec/` per `docs/Spec.md`.

Re-verify live code and recent history before starting; this ticket may sit for a while.
