# 1325 — harnez read in worker sessions: absent Local.md errors with usage text, long output gets cut by head, rules read skipped

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Agentic Ergonomics
**Related**: 1324 (fleet run workflow), 1326 (rule conflicts), uman 054 (runtime errors print usage)

---

## 1. Problem & Motivation
Feedback from the 2026-11-28 fleet update run (35 worker sessions). AGENTS.md tells workers to run one
`harnez read` of six rule files and never cut the output. Observed:
- upd-pdf-doctor and upd-uman: the call failed on the absent `Local.md` and printed the full usage text
  (~3 KB). Other sessions (goself, lmcoder, harnez.org, taia) saw absent optional files skipped.
  Locally (harnez checkout, current build) an absent `Local.md` is skipped with rc 0, so the cause is
  unverified: possibly an older installed harnez in those repos.
- upd-books, gokay, spriteview, venile.de, voxi-sd, vimconf, wayreel, voxi cut the output with
  `head -c 3000..6000` and did not read the rest (Local.md overrides the other rules).
- upd-webman: the output is ~150 lines, mostly agent/subagent rules irrelevant to an update-only worker.
- upd-goself and upd-taia: a trailing "harnez tip: Summary: 202 tool calls..." line reads as noise.
- Skipped the read entirely (narrow task): loom-i, loom-s, settings, voxi, psync, spriteview-s, taia.
  Late (third task): gokay, harnez.
- upd-splitty: Quota.md seemed to repeat bullets in two overlapping versions (old and lean-sprint wording).
  The Quota.md in this checkout has no duplicate, so this is unverified for splitty's copy (stale copy?).

## 2. Technical Specification / Findings
Wanted, each unverified as to feasibility:
- Absent optional files never fail the call, and an error never prints the full usage (cf. uman 054).
- Print a size line at the start ("N lines, read it whole") so a cut is visible, or offer a short worker variant.
- Make tips opt-out in worker sessions.

## 3. Implementation & Verification Plan
Reproduce the Local.md failure with the harnez version installed in pdf-doctor and uman first. Add a test for
an absent optional file with rc 0 and no usage text.

## Progress 2026-11-28 (worker upd-harnez)
- Root cause of the usage dump: `harnez read` returned the absent-file error for a lone optional rules file (`Local.md`/`Quota.md`), and cobra printed usage. Only multi-path calls skipped it. Fixed in cmd/harnez/read.go: a lone absent optional file prints the `(absent, optional)` line with rc 0; a lone missing required file still errors. Test: TestReadMultipleFilesTreatsMissingLocalRulesAsOptional (commit 942b8179).
- Not done: the size line ("N lines, read it whole") and opt-out for the "harnez tip" line in worker sessions; a worker-only short rules variant (webman). Left open.
- Not verified: the older installed harnez in pdf-doctor/uman (the cause there may be a stale build).
