# Fleet work and review rounds (2026-11-28, afternoon)

Follows `2026-11-28-fleet-update-run-with-taia-workers.md`. The Codex `proj-manager` handover from
that run did not follow through, so a Claude Code manager (under `/decide`, in `~/projects`) took
the fleet back. It ran a **work** round on 8 focus repos (lmcoder, taia, harnez, goself, splitty,
uman, sitegen, harnez.org) with the existing `upd-<repo>` haiku:med workers. Then, 20 minutes
before the weekly quota reset, it ran a **high** round with 8 fresh `rev-<repo>` reviewers on
opus:med and sonnet:med. Runbook: `docs/FleetRun.md`. Ticket: 1324. The manager's handoff with all
resume ids is in `~/projects/.harnez/inbox/2026-11-28-fleet-work-round-handoff.md`, outside git.

## Outcome

- **Work round:** follow-ups WORK2 to WORK9 went to each worker. The main results:
  - taia: broker compatibility (fd9cdbd) and `taia launch` (f79a337, 712136c);
  - harnez: `harnez fleet status` and `fleet ledger`;
  - uman: `update-projects`;
  - sitegen: JSON-LD, og tags and the fail-fast for suite-only commands;
  - harnez.org: the skills pages.
- **High round:** brief `scripts/fleet/briefs/high.txt` asks for three things:
  - review the day's commits;
  - refine the P1s, each with an implementation plan;
  - run `/roadmap`.

  All 8 repos reported `done`.
  - Real defects fixed test-first:
    - taia 0027a8c: `launch` returned an older peer with the same name;
    - taia 74b3a67: `sessions --json` scanned the session files once per peer;
    - harnez 92e2ac42: broker stderr ended up in session names, and a null ledger caused a panic;
    - goself e90228b: shell-special characters in PATH directories were accepted unchecked;
    - uman b222209: `--apply` pulled from a different remote than the one the planner checked.
  - lmcoder: 8 P1 tickets refined and 1 closed. taia: 8 refined and 1 closed.
- Every focus repo ended level with `origin/main` and got a new or updated `docs/Roadmap.md`.

## What worked

- **Choosing the tier by risk.**
  - opus:med went to taia, harnez, lmcoder and uman, which have risky code (sandbox, broker, git
    automation) or large P1 backlogs. Every one of them found something.
  - sonnet:med went to the repos with small diffs (splitty, sitegen, harnez.org, goself). Only
    goself found a defect.
  - Lesson: use high tier only where the day's diff or the P1 backlog is substantial.
- **Host-side checks by the manager.** Workers cannot reach the abstract broker socket
  `@taia.channels.*` from bwrap. The manager therefore checked `taia broker sessions`, `harnez fleet
  status` and `taia launch` live on the host and fed the results back. That closed loops the
  workers could not close themselves.
- **Owner questions answered in place.** For uman 056, the manager chose the remote under `/decide`,
  and the reviewer fixed it within the same quota window.
- **Host-side state check before wrap-up.** One loop of `git status`, `git fetch` and a look at the
  newest handoff file per repo found three things:
  - dirty files the reviewers had not made;
  - a stray local branch in goself;
  - `.harnez/inbox/` not being ignored in 5 repos.

  The manager then gave each leftover to the repo's own worker instead of committing it itself.

## Pitfalls

| Pitfall | Effect | Safeguard |
|---|---|---|
| New taia client against the long-running old broker | Its strict decoder rejected the new request field, so every send failed | taia fd9cdbd (omitempty) plus a protocol rule: new request fields stay optional |
| `taia launch` ran `taia serve`, which rejects `--driver` | Launch failed silently | taia f79a337 (fleet argv, fail fast), 712136c (stderr tee) |
| Same-named peers in the broker | `launch` returned the older peer | taia 0027a8c |
| `make install` from a dirty tree | `vcs.modified=true` broke sitegen check-shared downstream | Install only from a clean committed tree (`docs/FleetRun.md`, Pitfalls) |
| sitegen suite-only commands without `--site` | A misleading error about a missing schema | sitegen c1f7342 (019): fail fast |
| Hook rewrites background watcher calls | The auto-mode classifier gives no verdict | Reissue the rewritten call alone in its own response (`docs/FleetRun.md`, Pitfalls) |
| `.harnez/inbox/` not git-ignored | Handoff files show up as untracked in most repos | harnez 1333; at wrap-up each worker added `/.harnez/inbox/` to its own `.gitignore` |
| launch's root TUI writes no channel record | `session_file` is always empty, so resume ids come from grepping for the tag | Noted in the rev-taia report; no ticket confirmed yet |
| Fleet scripts rebuild commands unquoted; `regroup.sh` kills a worker before its new window is up | Risk of losing a worker or mangling its args | 1324 note 6e776fa9 |
| Shared Claude login hit its 5-hour limit (18:44Z) | taia retried every failed channel wake with no cap (35 times); each retry resent the whole resumed session, so one brief arrived about 30 times at 3 of 3 workers | taia #443 (driver maps the limit to ErrRateLimited, no wake retry on a rate limit, retry cap, dedupe by post id); pause the fleet at the limit (`docs/FleetRun.md`, Pitfalls) |

## Efficiency notes

- With the weekly quota about to expire, high tier was close to free. Spending it on review and
  P1 refinement, rather than on new features, left behind plans and roadmaps that cheaper models
  can carry out.
- Each high-tier reviewer used a single brief plus at most one follow-up. The report line format,
  `<ID> <state>: review …, p1 …, roadmap …, owner …`, made it possible to relay results without
  reading worker logs.
- Watching the hub log for `FWD .*HIGH` with `watch.sh` meant one background job per report. Each
  match ends the watch, so the next one needs a restart; 1324 (`harnez fleet` wait) would remove
  that step.

## Open owner decisions

All are listed in the manager's handoff. The main groups:
- the sandbox grants (`/dev/shm`, `~/go/pkg/sumdb`, libpod, auto-created grant dirs), which let
  confined code reach outside its sandbox;
- taia known-hosts and agy confinement;
- goself 052 (recommended option: a), 050, 053;
- lmcoder 333, 130, 107, 052;
- harnez 1326, 1323 and the active-ticket cap (64 against 50);
- uman 055, 029, 044, 031;
- splitty 038; sitegen 016 and 010;
- publishing the release public keys on harnez.org (tied to sitegen 016).
