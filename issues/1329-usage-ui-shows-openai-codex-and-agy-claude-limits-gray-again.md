# 1329 — usage UI shows OpenAI codex and agy Claude limits gray again

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**: 952 (per-window staleness), 714 (staleness grace), 710 (AGY gray rows), 107 (dimming)

---

## 1. Problem & Motivation

Two observations relayed by taia-hub (unverified, from the owner's view of `harnez usage`):

- OpenAI codex rows are shown gray.
- agy's Claude limits are shown gray.

Gray means the row is treated as stale. 710 and 952 closed earlier gray-row causes, so this may be a regression or a new cause (collector not running, codex window mapping per 1105, or agy Claude windows missing from statusline renders). No evidence beyond the two messages yet.

## 2. Technical Specification / Findings

Unverified. First check: `harnez usage --json` for the codex and agy-Claude windows (age, source, expiry), then which staleness rule from 714/952 dims them.

## 3. Implementation & Verification Plan

Repro with a concrete baseline (window age vs. staleness threshold), fix the cause, re-run the real `harnez usage` view.
