# 1328 — Tracker CLI and git push noise seen by fleet workers: PR check 404 note, inbox hint, find caps, active-cap warning, LFS lock hint

**Status**: Backlog — P3 worker noise batch; revisit with 1334 skill, after the 50 cap triage
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Agentic Ergonomics
**Related**: 1324, IssueTracking.md

---

## 1. Problem & Motivation
Small frictions reported by workers in the 2026-11-28 fleet update run:
- upd-uman: every `harnez find ... issues next` and `issues new` prints "open PRs not checked on github (forge
  API request failed: HTTP 404)" with a collision warning; impact unverified. `issues new` leaves placeholder
  "Describe the problem..." text. `find issues "--fetch"` was rejected as a negation query.
- upd-taia: `issues new --inbox` prints a host-filing hint on success that confuses a worker; `find issues` says it
  searched the newest 200 only; the fuzzy duplicate check needed grep to confirm.
- upd-harnez: `harnez find issues "reuse"` returned 223 matches; every commit warns "58 active tickets exceeds
  configured cap 50".
- upd-spriteview-s, uman, wayreel-s: pushes print the git-lfs "Locking support detected on remote origin" hint.
- Two workers (taia, taia-plugins-i) lost exit codes by piping `harnez issues lint | tail`; their own slip.

## 2. Technical Specification / Findings
Unverified beyond the reports. Candidate: skip the PR check silently when the remote is Codeberg and the github
API is not applicable; cap output of broad finds; document the LFS hint (`lfs.<url>.locksverify false`).

## 3. Implementation & Verification Plan
Reproduce each in a scratch clone, then fix individually; low priority.
