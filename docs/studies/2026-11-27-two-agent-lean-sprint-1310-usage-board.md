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
- Dev M1 plan (109s): approved, with host decisions committed in 58ce9e3e (spec keys grouped
  under `usage_api`, 720h lookback, injectable clock, micros USD).
- Dev M1 write turn: three commits (29e4ea96, d1690e78, 92ad6d09) within about 4 min. Its final
  `make test-q1` then hung for over 2h in `scripts/test-pi.sh` (Node Pi tests) inside the agy
  sandbox. The host could not signal it (different sandbox domain). The owner had the worker
  stopped (taia cancel). Filed #1314.
- Host M1 review: diff clean, GET-only routes, the marker guard covers prompt, tool output,
  compact_summary, custom_instructions, summary lines and boundary text. The touched packages
  pass (server needs a short TMPDIR, unix-socket path limit).
- Live check for d957448b: $2.470913, 2 compactions, peak 412,967, 109 calls above 100k, all
  matching. Calls 167 against 168 in the report. Five refinements recorded as M2 Pre-Work.
- Paused 2026-11-27 ~21:00 local: Claude weekly quota at 98%, over the owner's 97% line. The
  haiku:med data check of M1 is still owed. Resume after the reset (2026-11-28 ~10:59 UTC):
  1. Run the haiku:med data check on M1.
  2. Resume `pm-1310-dev` with M2 Pre-Work 1-5, then M2.
