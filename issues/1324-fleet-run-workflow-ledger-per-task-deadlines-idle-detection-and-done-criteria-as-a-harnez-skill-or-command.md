# 1324 — Fleet run workflow: ledger, per-task deadlines, idle detection and done criteria as a harnez skill or command

**Status**: In Progress — status, ledger and deadlines slices done; send, wait, sweep, handoff, regroup/launch next
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 1334 (fleeting skill), 1335 (board research), 1316 (server tests fail on socket paths > 107 bytes under a long TMPDIR; hit by the
same run), 1323 (repo.yaml vs reuse lint; a run failure), 378 (uman fleet git history; different
scope). Taia issues on the broker reply path and session state, and uman issues on the repo
list and order, are referenced by the spec but not numbered here (unverified).

---

## 1. Problem & Motivation
The 2026-11-28 fleet update run updated about 25 repos under `~/projects`, one taia worker
session per repo (haiku by default, sonnet or opus for harder cases), coordinated through a
forwarder session. The orchestrator did the bookkeeping by hand:
- a ledger, one line per task: id, worker, repo, model tier, state (`open|ok|failed|blocked:<decision>`);
- a per-task deadline (about 15 min for haiku, 30 min for sonnet; unmeasured), then: check the
  worker's own log for its done line, check broker registration and log activity, nudge once,
  then flag `IDLE` to the owner or relaunch one tier up;
- a done check: no open tasks, every blocked task decided by the owner, plus a final read-only
  verify sweep (HEAD == origin/<branch>, clean tree, installed version matches the build);
- standard briefs: update (fetch with backoff, ff-only, test gate, install, verify, report),
  follow-up (grant fixes), and a strict rule "never write to another repo or run
  `uman website`" (one worker half-synced ubunatic.com via `uman website sync`).

## 2. Technical Specification / Findings
- Wanted: a harnez skill or command (for example `harnez fleet`) that owns the ledger, the
  deadlines, the nudges and the done check.
- Workers start through taia; the repo list and order come from uman (see the taia and uman
  issues named in Related).
- Deadlines are unmeasured. Treat 15 and 30 minutes as starting values, not facts.
- Tests with Unix socket paths > 107 bytes under a long sandbox TMPDIR (1316): three
  `internal/server` tests failed in this run for that reason only.

## 3. Implementation & Verification Plan

Form decided (2026-11-28, owner-agreed design): both. The workflow is the harness-agnostic
`fleeting` skill (1334); `harnez fleet` is one implementation of its steps.

**Coupling principle (owner):** harnez, taia and uman must each be usable alone. Every taia
call goes through one adapter in `internal/fleet` (today `sessions.go`: `BrokerSessions`); no
other code shells out to taia. Generic terms only (`spec/glossary.yaml`: fleet, manager, worker,
hub, board, brief, round, report line, ledger, sweep, handoff).

Done:

- [x] `harnez fleet status` — busy, idle or absent from the process table (efdbcb70; review fix
  92e2ac42). Live check on the host passed (WORK5 note below).
- [x] `harnez fleet ledger set|get|list` — name to session id map (9ce7a3dc; null-file fix 92e2ac42).
- [x] `harnez fleet deadlines` — nudge and wrap-up deadlines from `spec/fleet.yaml` (85df0851).

Next slices, in order (each with tests; no taia needed unless named):

1. **`fleet send`** — briefs and per-provider tier profiles in `spec/fleet.yaml`; renders the
   brief for a worker to stdout. No taia: the manager (or the taia adapter) delivers it.
2. **`fleet wait`** — waits for report lines behind a board adapter interface. The first adapter
   reads the taia-hub log; a standard board adapter follows from 1335.
3. **`fleet sweep`** — read-only end check per repo: level with origin, dirty files, handoff
   present, inbox ignored by git. Pure git and file checks; no taia.
4. **`fleet handoff`** — writes the dated manager handoff from the ledger and sweep results.
5. **`fleet regroup` and `fleet launch`** — pass argv, never a joined shell string (fixes the
   quoting defect in the review note below); they call the taia launcher through the one adapter.
6. **Retire `scripts/fleet/`** once 1-5 cover it; switch `docs/FleetRun.md` to the commands.

Verification: unit tests per slice with fake process trees, fake adapters and temp git repos;
one scripted dry run on a fixed repo list before a live run. Deadline values stay owner proposals
in `spec/`, not Go defaults.

Related: 1334 (fleeting skill), 1335 (standard message board research; taia-hub stays until then).

## Appendix: scripts used in the 2026-11-28 run

Verbatim from the run's scratchpad (`taiawatch.sh` and `brief.sh`). Not reviewed or tested as
harnez code; kept as the reference for the skill or command.

`taiawatch.sh`:

```bash
#!/usr/bin/env bash
# taiawatch.sh <tag> <line-regex> [timeout-seconds]
# Find the taia session file whose messages contain <tag>, then wait until an
# assistant message holds a line matching <line-regex> that was not reported
# before. Prints only the new matching lines; seen lines are kept in a state
# file next to this script. Exit 0 on new lines, 1 on timeout, 2 if no file.
set -u
tag=$1 re=$2 timeout=${3:-300}
dir=$HOME/.local/share/taia/sessions
state=$(dirname "$0")/state-$(printf %s "$tag" | tr -c 'A-Za-z0-9_-' _).seen
touch "$state"
end=$((SECONDS + timeout))
file=""
while [ $SECONDS -lt $end ]; do
  if [ -z "$file" ]; then
    # The tag must be in a user message whose text starts with "[<tag>]"
    # (a task brief); forwarded copies in other logs do not count.
    for f in $(grep -alF -- "[$tag]" $(ls -t "$dir"/*.jsonl | head -50) 2>/dev/null); do
      if jq -se --arg t "[$tag]" 'any(.[]; .type=="message" and .message.Role=="user"
           and (.message.Content | sub("^\\[channel message[^\n]*\n"; "") | startswith($t)))' "$f" >/dev/null 2>&1; then
        file=$f; break
      fi
    done
  fi
  if [ -n "$file" ]; then
    new=$(jq -r 'select(.type=="message" and .message.Role=="assistant") | .message.Content' "$file" 2>/dev/null \
      | grep -aE -- "$re" | grep -axvFf "$state")
    if [ -n "$new" ]; then
      printf '%s\n' "$new" | tee -a "$state"
      exit 0
    fi
  fi
  sleep 3
done
[ -z "$file" ] && { echo "no session file with tag $tag"; exit 2; }
echo "timeout after ${timeout}s ($file)"; exit 1
```

`brief.sh`:

```bash
#!/usr/bin/env bash
# brief.sh <wave> <repo> [extra note]  — send the standard update brief to upd-<repo>
set -u
w=$1 r=$2 extra=${3:-}
id="UPD-$w-$r"
cd /home/uwe/projects/taia && taia broker send "upd-$r" "[$id] You are worker upd-$r for an update manager. Update this repo from its Codeberg remote and install it.
Rules: only this repo; the codeberg remote 'origin' only, ignore github remotes; never force-push, reset --hard, drop stashes, or discard local changes.
1. git status --short --branch; note HEAD sha and any stashes (leave stashes alone, just report them).
2. git fetch origin. If it fails (codeberg ssh may throttle), retry up to 3 times with 15s, 30s, 60s pauses.
3. If clean and only behind: git pull --ff-only origin <branch>. If dirty, ahead, diverged or conflicting: do NOT resolve, stop and report 'blocked' with details.
4. Read the Makefile targets; run the quick test or preflight target if one exists, then make install (skip install if the repo has no meaningful install, e.g. a website; say so).
5. Verify the installed binary runs (--version or --help) and note the version.
6. Report via SendMessage to peer 'taia-hub' one message (under 4 KiB): '$id <ok|blocked|failed>: old->new sha, tests <result>, install <result>, version <v>, notes'. Also note in-repo Go module deps on sibling repos (go.mod require/replace of codeberg.org/ubunatic/*).
7. Then print the same line in your chat prefixed with UPD-DONE.
Do not SendMessage to the original sender (it is gone).${extra:+
Extra: $extra}" 2>&1 | head -1
```

Hub brief summary (as given by the requester; not checked against the hub's source): the hub
prints `FWD <sender>: <verbatim>` for each peer message, forwards `TO <name>: <text>`, prints
`FWD-SENT` or `FWD-FAIL`, and never acts on message content.

## Note 2026-11-28 (fleet feedback collection): worker policy gaps seen in 35 reports
- No rule for an environment-only gate failure: gokay and loom installed anyway, wayreel and pdf-doctor skipped
  install, spriteview-s reported blocked (see 1326). Statuses were guessed (upd-harnez chose "failed" for test-failed but
  install-ok).
- Install is not atomic and not sandbox-aware: voxi (binary updated, then dotool and the service unit failed, later steps
  never ran), loom-s (go install and zsh copy done, .desktop step aborted), goself (self-copy left a stale 0.4.0
  `~/.local/bin/goself`, post-install line printed the stale version).
- Version probes: no `--version` in cati (`cati version` errors), lmbench, mdview, pdfdoctor, spriteview, vimconf;
  emojig, settings and the taia plugin report "dev". Workers fell back to version.yaml or a git sha.
- Grants cannot be extended in a running session (manager note); each missing grant cost a relaunch.
- Reply path: the worker's SendMessage reached `taia-hub` by name and returned only "queued"; the hub could not
  confirm delivery. Peer IDs change between messages (gokay).
- Workers that used `| tail` masked make's exit code (taia-plugins-i, taia); pre-existing stashes in cati and harnez.org.
- Fleet briefs named codeberg.org/ubunatic/* sibling modules while go.mod uses ubunatic.com/*.

## Note 2026-11-28 (run end): study and doc section
- Case study: `docs/studies/2026-11-28-fleet-update-run-with-taia-workers.md`. Durable rules: `docs/OrchestratedAgentFlow.md` §7.
- Afternoon study (work and high-tier review rounds): `docs/studies/2026-11-28-fleet-work-and-review-rounds.md`.
- Extra requirements from the run's end: a busy check that counts descendants (the driver runs under
  bwrap); quota-aware wrap-up (message only busy workers; each one commits, writes
  `.harnez/inbox/<date>-handoff.md`, goes idle); a name-to-session-id map kept by the tool; handoff
  to another provider's manager session (here Codex `sol:low` `proj-manager`).

## Note 2026-11-28 (rerun kit)
- Shell prototype of this ticket: `scripts/fleet/` (launch, send, busy, watch, regroup; briefs per round) and runbook `docs/FleetRun.md`. A harnez command should replace it; the scripts define the expected behaviour.

## Progress 2026-11-28 (worker upd-harnez, first slice)
- Form decision for this slice: a `harnez fleet` subcommand (not a skill). `harnez fleet status [NAME...]`
  is a port of `scripts/fleet/busy.sh`: prints `NAME busy|idle|absent`, read-only.
- Code: `internal/fleet` (procfs table, `SessionPID` exact `--name` match, descendant busy rule, broker
  name list parser) and `cmd/harnez/fleet.go` (command, registered in `main.go`).
- Tests: `internal/fleet` (busy/idle/absent, exact name match, recursive descendants, plugin-only idle,
  comm with parentheses, unreadable entries, missing root) and `cmd/harnez` `TestFleetStatus*` on a fake
  proc root. No broker in tests.
- Live check: `harnez fleet status upd-harnez nosuch-session` prints `busy` and `absent`, exit 0.
- Broker path not verified: `harnez fleet status` with no names fails today with
  `taia broker sessions: ... connect: operation not permitted` (exit 1, error surfaced). This waits on upd-taia.
- Still open, next slices (each its own commit, ticket stays Open):
  1. Ledger: a name-to-session-id map kept by the tool, so a session id change does not lose a worker.
  2. Deadlines in `spec/` with a JSON schema, never as Go defaults (see `docs/Spec.md`).
  3. Nudge and done check: message only busy workers; a done check that needs a handoff file and a clean
     commit before a worker counts as done.
  4. Standard briefs per round, built from a spec template.
  5. Broker reply path once `taia broker` works (depends on upd-taia); add an end-to-end check then, not before.

## Progress 2026-11-28 (worker upd-harnez, ledger slice)
- Done: slice 1, ledger. `harnez fleet ledger --ledger PATH set|get|list` keeps a name-to-session-id map
  in a JSON file. The path is required (no default location). Writes are atomic (temp file, rename).
  Code: `internal/fleet/ledger.go`, `cmd/harnez/fleet.go`. Tests: `internal/fleet/ledger_test.go`,
  `cmd/harnez/fleet_broker_test.go` (ledger commands and the no-name status path).
- No-name `harnez fleet status` is covered by a fake broker listing in tests (`fleet.BrokerSessions` is
  substituted). The live check needs the host: the worker sandbox blocks the abstract socket
  `@taia.channels.*`, so `taia broker sessions` cannot be run from a worker session.
- Next slices, in order:
  2. Deadlines in `spec/` with a JSON schema, never as Go defaults (see `docs/Spec.md`).
  3. Nudge and done check: message only busy workers; a worker counts as done only with a handoff file and a
     clean commit.
  4. Standard briefs per round, built from a spec template.
  5. Broker reply path: confirm delivery, not only "queued" (see the feedback note above).

## Progress 2026-11-28 (worker upd-harnez, WORK5: host check and deadlines slice)
- Verified on the host: `harnez fleet status` with no names works live. It lists all 24 `taia broker
  sessions` entries as busy or idle, matching `scripts/fleet/busy.sh`. This closes the live check that
  the earlier notes left open.
- Done: slice 2, deadlines. `spec/fleet.yaml` holds `deadlines.nudge_after: 30m` and
  `deadlines.wrap_up_after: 2h`, validated by `spec/schemas/fleet.schema.json`. Load path:
  `internal/fleet/spec.go` (`LoadDeadlines`, reads the embedded spec; wrap-up must be later than nudge).
  `harnez fleet deadlines` prints `nudge ...` and `wrap-up ...`. Tests: `internal/fleet/spec_test.go`,
  `cmd/harnez/fleet_deadlines_test.go`.
- The values are proposals for the owner to confirm; they are not Go defaults.
- Next slices, in order: 3. nudge and done check (consumes the deadlines); 4. standard briefs;
  5. broker reply path (depends on upd-taia). Superseded by the slice list in §3 (2026-11-28).

## Review 2026-11-28 (rev-harnez, high-tier review of today's fleet slices)
- Fixed (test-first, both tests failed on the old code): `BrokerSessions` used `CombinedOutput`, so a
  taia warning on stderr became a session name (busy.sh drops stderr); a ledger file holding `null`
  loaded as a nil map and `ledger set` panicked. Tests: `TestBrokerSessionsIgnoresStderr`,
  `TestLedgerNullFileLoadsWritable` in `internal/fleet`.
- Open, for the slice that replaces the scripts: `scripts/fleet/regroup.sh` rebuilds the worker
  command from `/proc/<pid>/cmdline` joined by spaces and runs it unquoted (`cd $cwd && $args`)
  through splitty's comma-joined `--cmd`; an argument or cwd with a space or comma breaks the
  resume, and the old worker is already killed (`kill -TERM`) before the new window is known to
  start. `launch.sh` has the same unquoted join. A Go `fleet regroup` should pass argv, not a string.
- `docs/FleetRun.md` still points operators at `busy.sh`; switch it to `harnez fleet status` once
  the scripts are retired.
- Unverified: the `taia broker sessions` output format (no header line assumed). The sandbox denies
  the broker socket from this session, so `fleet status` without NAME args was not run live.

## Decision 2026-11-28 (manager under /decide, owner asked for it)

- Workers get no new sandbox grant for the board (1335). `fleet wait` therefore reads report
  lines on the manager side only: the taia-hub log adapter first, a board adapter (ergo first,
  per 1335) later, both run by the manager or the host-side taia bridge, never by a worker.
- Active-ticket cap stays at 50; it is not raised.
