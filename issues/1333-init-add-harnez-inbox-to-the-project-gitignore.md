# 1333 — init: add .harnez/inbox/ to the project .gitignore

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Feature
**Related**: 1324, `docs/AgentMessaging.md` (`.harnez/inbox/` is described as git-ignored)

---

## 1. Problem & Motivation
`docs/AgentMessaging.md` says `.harnez/inbox/` is git-ignored, and agents are told to drop
handoff docs there. In the 2026-11-28 fleet run, goself and uman workers wrote
`.harnez/inbox/2026-11-28-handoff.md`, which showed up as an untracked file because those repos do
not ignore the directory. taia and harnez ignore it (`/.harnez/inbox/` in `.gitignore`).

## 2. Technical Specification / Findings
- Verified: `git check-ignore` reports the taia rule `.gitignore:16:/.harnez/inbox/`. goself and uman
  workers reported their handoff file as "not ignored".
- Unverified: which other managed repos lack the rule (check with `git check-ignore -q .harnez/inbox/x`).

## 3. Implementation & Verification Plan
- `harnez init` adds `/.harnez/inbox/` to `.gitignore` when missing (idempotent, like other
  managed lines); `harnez doctor` reports a repo where it is missing.
- Test: init on a temp repo without the line adds it once; a second init changes nothing.
