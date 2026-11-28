# Roadmap

Working roadmap for the open backlog (updated 2026-11-28, reconciled against 6e776fa9 and the 64
active tickets; previous full pass 2026-09-27 at 8a0b95f, read it with
`git show 8a0b95f:docs/Roadmap.md`). Scope calls come from each ticket's plan, decision and
progress sections. Parked tickets (`status:backlog`, `issues/BACKLOG.md`) are not scheduled here.

**Value axis.** harnez is the single source of truth for everything a coding agent reads:
`config.yaml` drives settings, hooks, instructions, skills and doc copies across Claude Code,
Codex, AGY and Prime Agent, and `apply` stays idempotent and never touches user-managed keys
(README). On that core sit the surfaces used every day: `harnez agent` dispatch, the issue
tracker (local and forge), the usage collector, and now the **fleet workflow**, where one manager
session drives many cheap taia workers across repos. Work that keeps those loops correct and
cheap per session outranks new surface.

**What changed the axis since 2026-09-27:**

1. **The whole old Now bucket closed.** 594, 539, 557, 515, 556, 843, 555, 531 shipped; 560 was
   superseded by `harnez server`; of the TUI epic, 775 and 777 shipped and 776 and 778 are parked; the tracker went from ~190 open tickets to 64 active
   plus a parked backlog (843's Backlog status). The September tables were dropped instead of
   edited line by line.
2. **taia replaces Pi** (1315 decision, 2026-11-27). Pi's JS/TS goes; taia becomes the local
   model driver (1277) and the session broker (1313). The fleet runs on taia today.
3. **Fleet runs became a daily mode** (1324). The 2026-11-28 run filed 1325-1333 from worker
   friction; `harnez fleet status|ledger|deadlines` replaced the first scripts. Cheap workers
   need a test gate they can trust and rules that do not contradict their briefs.
4. **"Respect spec" audit** (1317-1322) found timeouts and endpoints hardcoded in Go, against
   `docs/Spec.md`.

Buckets: **Now** — actionable, unblocked, high daily-loop value or a prerequisite. **Next** —
larger, lower daily value, or behind a Now item. **Later** — speculative or waiting on a
decision. **Close / Park** — see §8.

---

## 0. Shipped recently

- **2026-11-28:** 1316 (socktest runtime dir in server tests), 1323 (init warns when REUSE does
  not cover `.harnez/repo.yaml`; SPDX header left to the owner), 1331 (four golangci-lint
  findings), fleet slices of 1324 (`fleet status`, `ledger`, `deadlines`; review fixes 92e2ac42),
  1325 part 1 (lone absent optional `harnez read`), 1330 test fixes (stress run still owed).
- **2026-11 (earlier):** 1293, 1295 and the 1298-1304 work (agent spool, session pricing,
  Claude fill timer, apply hooks); 1288 merged into 1291.
- **Since the September pass:** the September **Now** tickets above, 775 and 777 of the TUI
  epic, and the usage store migration. Details per ticket in `issues/CLOSED.md`.

## 1. Test gates workers can trust — **Now**

A fleet of cheap workers is only as good as the gate it runs. Today `make test` can hang for
hours (1314), so workers skip it or report "not run", and reviewers cannot tell good commits
from bad ones.

| Ticket | Scope | Bucket |
|---|---|---|
| 1315 — remove all Pi JS/TS (extensions, tests, `test-pi`) | M — owner decided 2026-11-27; `apply` retires installed files by content match. Removing `test-pi` also removes 1314's hang | **Now** (first) |
| 1314 — `test-pi.sh` hangs inside `make test` | S — close with 1315 if the target is gone; otherwise add a timeout | **Now** (with 1315) |
| 1330 — exec and usage tests flake under full parallel run | S — fixes landed (8751c36e); only the 50-run stress under CPU load is left | **Now** (verify, close) |
| 1291 — test suite too slow; split fast and full tiers | M — after 1315 removes the Pi tier, measure again before cutting | **Next** (high) |
| 1327 — repos lack the documented test tier targets | S/M — `init` template work; feeds 1326 | **Next** (high) |
| 1260 — tests leak model blocks into the shared test state dir | S | **Next** |
| 1258 — `make promote` writes GOBIN, `make install` writes `~/.local/bin` | S | **Next** |

## 2. Fleet and taia workflow — **Now**

| Ticket | Scope | Bucket |
|---|---|---|
| 1324 — fleet run workflow: ledger, deadlines, idle detection, done criteria | L — slices 1-2 shipped; next: nudge and done check (slice 3), standard briefs, then replace `scripts/fleet/regroup.sh` (its unquoted command rebuild is noted in the ticket) | **Now** |
| 1326 — update-run rules conflict with worker briefs | S/M — owner options are written in the ticket; one decision unblocks many workers | **Now** (owner decision) |
| 1332 — decide skill: sandbox grants that let code run outside the sandbox are owner questions | S — docs, matches the fleet brief rule already in use | **Now** |
| 1325 — `harnez read` friction in worker sessions | S — part 1 shipped; left: size line, tip opt-out, short worker rules variant | **Next** |
| 1328 — tracker and push noise seen by workers | S — batch with 1272 | **Next** |
| 1333 — `init` adds `.harnez/inbox/` to `.gitignore` | S | **Next** |
| 1313 — `agent send`/`list` reach taia sessions through the broker | M — would let `fleet` and `agent` share one session view | **Next** |
| 1277 — taia as the local-model driver instead of Pi | M — follows 1315 | **Next** (after 1315) |
| 1280 — document narrow taia sandbox state and runtime access | S | **Next** |
| 1311 — taia session data as a usage source plugin | M | **Later** (after 1310 M1) |

Rationale: 1315 before 1277 because the driver swap is easier once no Pi code remains to keep
working. 1326 is a decision, not code, so it goes first in its row.

## 3. Dispatch and agent lifecycle

| Ticket | Scope | Bucket |
|---|---|---|
| 1262 — leaf developers cannot start their own reviewer | M — role guard change; touches the review step of every sprint | **Next** (high) |
| 1263 — costly-model gate refuses `agy:neon:high` headless, no approval path | S/M — same family as 1262 | **Next** (high) |
| 1267 — `agent start` admits a provider at 98% of its 5h quota | S — threshold belongs in `spec/` | **Next** |
| 1031 — autocompact flag for providers other than Claude/Codex | S/M — 1305 shipped the main part; lmcoder is unverified | **Next** |
| 992 — per-provider plan preference | M | **Next** |
| 965 — closure records a stale inherited model and session | S — `cmd/harnez/issues.go` still reads inherited env vars | **Next** |
| 1008, 1312, 1268 | self-test, `--dry-run` without prompt, headless Claude defaults | **Later** |
| 1232, 1244 | add Gemini and Neon orchestrator models | **Later** (spec entries when needed) |

## 4. Spec hygiene ("Respect spec", 1317-1322)

All six move hardcoded values into `spec/` per `docs/Spec.md`. They are mechanical, low risk and
well suited to cheap workers, one ticket per worker. Order by blast radius: 1320 (exec
timeouts) and 1319 (agent stream timings) first, as workers hit those daily; then 1318, 1321,
1317; 1322 last (P3, many packages). **Next**, parallel.

## 5. Tracker and forge

| Ticket | Scope | Bucket |
|---|---|---|
| 1202 — edit a forge issue body | waits on the owner's write-token live check | **Park** (owner) |
| 1281 — show forge issue comments to workers | S/M | **Next** |
| 1255 — `issues index` skips indexes under `tracker: none` | S — bug | **Next** |
| 1261 — `pr wait` keeps polling a conflicted PR | S | **Next** |
| 1276 / 1062 — `pr create` falls back to AGit; safe push/pull for AGit repos | M together | **Next** |
| 1286 — detect unpushed work on a rewritten main | S/M | **Next** |
| 1271, 1272, 1256, 1102, 1251 | small CLI and skill fixes; batch | **Next** |
| 1067, 1129 | export to forge; global config with attribution | **Later** |

## 6. `init` / `apply` core and instructions

| Ticket | Scope | Bucket |
|---|---|---|
| 1287 — `rules.quota: false` still bundles Quota-1 text | S — wrong output in every opted-out repo | **Next** (high) |
| 1284 — `EnsureGitExclude` walks past the target into an ancestor repo | S — half fixed by c6cf2219 | **Next** (high) |
| 1077 — Go summary drops Cobra; Quota-1 merge duplicates a section | S | **Next** |
| 1112 — auto mode refuses Bash calls the gear-shim rewrote | S/M | **Next** |
| 1257 — native Read guard denies re-reading a changed file | S | **Next** |
| 1289 — retire the runner contract after runner-mode removal | M refactor | **Next** |
| 1296, 1191, 1265 | decide skill, website skill, harnez-land cleanup plan (1265 needs only its live check) | **Next** |
| 1274 — `/rewind` command | L | **Later** |
| 1229 — 993 shipped without the 2026-11-07 owner decisions | needs the owner | **Park** (owner) |

## 7. Usage and telemetry

| Ticket | Scope | Bucket |
|---|---|---|
| 1310 — collector web server, usage dashboards | L — In Progress, M1 data API | **Now** (finish M1) |
| 1329 — Codex and AGY Claude rows show gray again | S/M — staleness bug, visible every day | **Next** (high) |
| 1238 — statusline lacks model and effort | S | **Next** |
| 1137 — non-blocking power-peak lock, corrupt-file tests | S/M | **Next** |
| 1219 — Intel iGPU load and memory | S | **Later** |

## 8. Close, park, split

Read-only against the tracker; these are recommendations for a tracker pass.

- **Close soon:** 1330 once the stress run is recorded; 1314 when 1315 removes `test-pi`; 1265
  after its live check.
- **Park (owner):** 1202 (write-token live check), 1229 (owner decisions), 1323's SPDX header
  choice (ticket closed, decision open).
- **Watch the cap:** 64 active against a cap of 50 (`.harnez/repo.yaml`). The P3 tickets in §3,
  §5 and §7 are the first candidates for `status:backlog`.
- **788** (GitHub CI, P1) stays Resolved; the remote CI run is still unverified from sandboxed
  sessions.

## Suggested order of attack

1. **Trustworthy gate:** 1315 → close 1314 → 1330 stress → 1291 measure → 1327.
2. **Fleet:** owner decides 1326; 1332 docs; 1324 slice 3 (nudge and done check); 1333, 1328.
3. **Spec hygiene:** 1320, 1319, then 1318, 1321, 1317, 1322, one cheap worker each.
4. **Wrong output in other repos:** 1287, 1284, 1077.
5. **Dispatch guards:** 1262, 1263, 1267.
6. **Usage:** 1310 M1, then 1329.
7. **taia convergence:** 1277, 1313, 1280, then 1311.
8. **Tracker and forge batch:** 1255, 1261, 1281, 1276 + 1062, 1286, then the small fixes.
