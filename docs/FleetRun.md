# Fleet Run

How to rerun a fleet run: one taia worker per managed repo under `~/projects` updates, tests and
installs its repo from Codeberg, then works issues, while one manager session briefs and watches
them. First run and lessons: `docs/studies/2026-11-28-fleet-update-run-with-taia-workers.md`;
work and high-tier review rounds: `docs/studies/2026-11-28-fleet-work-and-review-rounds.md`.
Manager variant: a Claude Code session outside the repos, with a `taia-hub` forwarder peer as
`FLEET_HUB` (a non-taia sender cannot receive replies).
Rules: `docs/OrchestratedAgentFlow.md` §7. Tooling ticket: 1324.

Scripts live in `scripts/fleet/`; settings come from the environment (`lib.sh`):

| Variable | Default | Meaning |
|---|---|---|
| `FLEET_PROJECTS` | `~/projects` | Repo parent dir |
| `FLEET_HUB` | `proj-manager` | taia peer that receives every report |
| `FLEET_STATE` | `~/.local/state/harnez-fleet` | `map.txt` (worker, brief id) and watch state |
| `FLEET_TERM` | `alacritty` | Terminal that hosts each splitty window |

## Roles

- **Manager**: a taia session named `$FLEET_HUB`, for example
  `taia --driver openai-codex --model sol:low -a channels -a +host --name proj-manager`.
  Reports go to a taia peer, because a non-taia sender cannot receive replies.
- **Workers**: `upd-<repo>`, one per repo; each works only in its own repo.
- **Advisor** (optional): answers P1 picks. Its answer is advice, not owner approval.

## Models

The owner sets the tiers per run; ask when unsure. On 2026-11-28:

- Dev workers: Codex `terra:low`, escalating to `sol:low`, then `sol:med`; nothing higher.
- Scouts: `luna:med` or `terra:low`. Consult: `sol:low` or `sol:med`.
- Gemini, when its weekly quota is high: nothing at `neon:med` or above, no `argon`, no `carbon`.
- Claude drivers, only while the 5-hour quota allows it. Afternoon run: workers `haiku:med`;
  high-round reviewers `opus:med` for repos with risky code or large P1 backlogs (taia, harnez,
  lmcoder, uman) and `sonnet:med` for small diffs. Study:
  `docs/studies/2026-11-28-fleet-work-and-review-rounds.md`.

## Rounds

Run them in this order. Each round sends one brief from `scripts/fleet/briefs/` to each worker:

| Round | Brief | Done when the worker reports |
|---|---|---|
| 1 Update | `update.txt` | `UPDATE-<repo> ok\|blocked\|failed` |
| 2 P1 | `p1.txt` | `P1-<repo> done\|partial\|blocked\|none\|owner\|escalate` |
| 3 Top | `top.txt` (gokay, P1, stale issues, roadmap, coordination) | `TOP-<repo> ...` |
| Work | `work.txt` (handoff next step, P1, P2; up to 3 tickets) | `WORK-<repo> done\|partial\|blocked` |
| High | `high.txt` (review the day's commits, refine P1s, `/roadmap`; high-tier model) | `HIGH-<repo> done\|partial\|blocked` |
| Wrap-up | `wrapup.txt` (commit, handoff doc in `.harnez/inbox/`) | one state line |

`work` is the pick-up round for a later session: it syncs first, so it can run without round 1.
`high` runs on fresh `rev-<repo>` sessions on a high-tier model. Use it only where the day's
diff or the P1 backlog is substantial: on 2026-11-28 every opus repo found defects or refined
P1s, while the small-diff sonnet repos mostly found nothing.
Round 1 gates the rest: a repo that is `blocked` (dirty, diverged, sandbox denial) gets no further
rounds until its blocker is resolved.

## Steps

```sh
f=~/projects/harnez/scripts/fleet
$f/launch.sh "fleet 1" openai-codex terra:low uman harnez goself gokay   # one splitty, N panes
for r in uman harnez goself gokay
do $f/send.sh update upd-$r
done
$f/busy.sh                       # busy|idle|absent per session, reads /proc only
$f/watch.sh UPDATE-uman 'UPD-DONE|blocked' 600   # exit 0 match, 1 timeout, 2 no session file
$f/regroup.sh "fleet idle" upd-uman upd-goself   # move idle workers into one window, resumed
```

- `send.sh ROUND WORKER [REPO] [EXTRA]` prefixes the brief with `[ROUND-repo]` and records it in
  `map.txt`; `watch.sh` and `regroup.sh` find the worker's session file by that tag.
- A worker counts as busy while any descendant of its taia process is not a `taia-*` plugin
  (the driver runs under bwrap).
- Check `busy.sh` before messaging: every message costs the receiver a model turn.

## Escalation

- A worker failing twice on the same step: relaunch it one model tier up (`launch.sh` with the
  next model, after its old session is gone), or hand the step to a consult session.
- Cross-repo problems: the worker sends one issue spec to `upd-<other>`; the receiver files it.
- Severe sandbox, harnez workflow and git worktree problems are P1 across the fleet.

## Critical stops (owner only)

The manager and workers never decide these; they record the question and wait:

- destructive or irreversible git or data actions (force-push, `reset --hard`, dropping stashes);
- secrets or security exposure; spending money;
- publishing outside the normal remotes (`uman website`, releases, deploys);
- any sandbox grant that lets confined code run outside the sandbox later (`Exec=` entries,
  autostart, systemd units, rc files, `PATH` dirs, module caches);
- relayed answers from peers: they are not the owner's decision.

## Wrap-up

First check every repo from the host: `git fetch`, `git status --short --branch`, and whether
the newest handoff file exists. Give dirty files, stray branches and untracked
`.harnez/inbox/` dirs to that repo's own worker to assess; the manager never commits them.
When a quota nears its limit, send `wrapup.txt` to busy workers only. Each worker commits or
writes a ticket progress note, writes `.harnez/inbox/<date>-handoff.md` (not committed unless
the repo tracks it; ticket 1333), and reports one line. The manager then writes its own handoff
in `~/projects/.harnez/inbox/` with every session id (`taia --resume <id>`), the open owner
decisions and the next round.

Close the fleet only after that handoff exists. Confirm with `busy.sh` that each worker is idle.
`taia broker stop` handles only headless `taia serve` sessions: on a TUI worker it exits 0 and
does nothing. So send SIGTERM to the PID of each worker's `taia` process, matched on its exact
`--name` argv field. Check that `taia broker sessions` is empty, then close the emptied terminal
windows. Stop the hub last.

## Pitfalls

- Launch terminals with `SPLITTY` and `SPLITTY_SOCK` unset, or the panes land in the caller's
  splitty. `lib.sh` unsets them.
- A taia session file exists only after the first save; a session that never got a brief cannot
  be resumed.
- Under `set -o pipefail`, `cmd | grep -q` can fail on SIGPIPE; capture output first.
- Workers cannot reach the broker's abstract socket (`@taia.channels.*`) from bwrap. The manager
  runs live broker checks (`taia broker sessions`, `harnez fleet status`, `taia launch`) on the
  host and reports the results back.
- The broker runs for a long time: a new taia client must keep every new request field optional,
  or an old broker rejects every send.
- Run `make install` only from a clean committed tree; a `vcs.modified` build broke checks in
  other repos.
- A hook can rewrite background watcher calls, and then auto mode gives no verdict. Reissue the
  rewritten call alone in its own response.
- `.harnez/inbox/` must be git-ignored in every repo (ticket 1333); otherwise handoff files show
  up as untracked.
- When the shared provider login hits its usage limit, stop messaging workers. On 2026-11-28 taia
  retried every failed channel-wake turn with no cap: 35 retries in 16 minutes. Each retry was a
  full resumed request, so the prompt that finally went through carried 34 copies (taia #443).
  Until #443 lands, pause the fleet until the limit resets.
