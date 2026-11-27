---
kind: sprint
tickets: [1310, 1311]
date: 2026-11-27
---

# Lean sprint: 1310 collector usage board (then 1311)

Host: harnez pm (Claude Code, opus), taken over from harnez-07 via
`.harnez/inbox/2026-11-27-harnez-pm-handoff-1310-usage-board.md`.

## Models (owner, 2026-11-27)

- Searcher and simple work: `agy:hydrogen:low`.
- Developer: `agy:hydrogen:med`.
- Code review: the host itself.
- Data check: `claude:haiku:med`, read-only, after each milestone that changes board data.

## Log

- Searcher `pm-1310-searcher` (hydrogen:low) dispatched for the M1 audit: server listener and
  mux, usagereport per-call types, text fields to exclude, quota timelines, spec and local.yaml,
  test patterns.
- Searcher result (80s, 514k tokens incl. cached): the per-call cost, the cache 5m/1h split and
  the dedupe already exist in `usagereport`. Context, compaction marks, session name and
  project are missing. No text fields. No scan cache. Recorded as M1 Pre-Work in the ticket
  (ef811679).
- Developer `pm-1310-dev` (hydrogen:med) dispatched for a read-only M1 plan.
