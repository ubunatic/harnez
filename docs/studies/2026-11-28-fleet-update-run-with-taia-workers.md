# Fleet update run with taia workers (2026-11-28)

One orchestrator (Claude Code under `/decide`, outside any repo in `~/projects`) updated, tested
and installed about 25 repos from their Codeberg remotes, ignoring GitHub. Each repo got its own
interactive taia worker (`taia --driver claude --model haiku:med -a +host --name upd-<repo>`) in
an alacritty window. A forwarder session, `taia-hub`, carried worker replies back. Later rounds:
feedback collection, one P1 per repo, a "TOP" round (gokay check, P1, stale issues, roadmap) in
8 core repos, and a wrap-up when the Claude 5h quota passed 88 %. The run was handed to a Codex
`sol:low` session `proj-manager`. Workflow ticket: 1324. Handoff with session IDs:
`~/projects/.harnez/inbox/2026-11-28-fleet-run-handoff.md` (not tracked in git).
Rerun runbook and scripts: `docs/FleetRun.md`, `scripts/fleet/`.

## Outcome

- All repos were updated and installed. taia ended at v0.21.6.225 (clean build, with the worktree
  `{parent}`/`{root}` grant fixes).
- TOP round: every repo ended partial. Fixes landed and were pushed in gokay (045 closed, 049),
  goself (P1 051), splitty, loom, uman, lmcoder, harnez (1323) and taia. golangci-lint, previously
  a snap that fails under bwrap, became a plain binary in `~/go/bin`.
- Issues filed for automation: harnez 1323 to 1331, taia inbox drafts (broker reply path, session
  state, install denials, launch helper), uman 054 to 057.

## What worked

- **One worker per repo, in its own session.** Parallel across repos and never two writers in one
  repo. A worker's log stayed small enough to read.
- **Standard briefs as scripts.** `brief.sh`, `topbrief.sh` and `p1dispatch.sh` send one fixed
  prompt per wave with a tagged id (`[UPD-<wave>-<repo>]`) and a fixed report line. Tags let the
  orchestrator find a worker's session file (`grep -alF "[FB-REQ-<name>]"`).
- **An advisor before each P1.** A shared `taia-advisor` (opus:high) answered PICK, NONE, OWNER or
  ESCALATE. It turned several "P1" candidates into owner questions instead of risky edits.
- **splitty, 4 panes per window.** The host's estimate: an idle session costs about 44 MB in its
  own alacritty against about 7 MB per splitty pane. 38 idle sessions ran 280 processes and used
  about 1.33 GB of estimated PSS, half of it from the 6 plugin processes each session starts.
- **Delta-only wrap-up.** Under quota pressure the orchestrator messaged only the sessions that were
  busy. Every message to an idle session costs a model turn.

## Pitfalls

| Pitfall | Effect | Safeguard |
|---|---|---|
| Inherited `SPLITTY`/`SPLITTY_SOCK` | A new splitty joined the owner's splitty instead of opening a window | Launch with `env -u SPLITTY -u SPLITTY_SOCK alacritty … -e splitty …` |
| Placeholder lines in the name-to-id map | Three resumes asked for session `age=-m` | Keep the map to `<name> <32-hex id>` lines only |
| Idle check on direct children | claude runs under bwrap, so the check saw no child and called busy workers idle | Busy = any descendant whose comm is not `taia-*` |
| `taia broker send` from a script | A peer's reply to the temporary `cli-<n>` sender fails | `taia-hub` forwarder plus log scraping; taia T1 asks for `send --wait` or `broker listen` |
| Write grants decided by the orchestrator | An Exec= escape grant (desktop dirs) was approved under `/decide` | Rule in §7 of `docs/OrchestratedAgentFlow.md`; proposed for the `docs/Decide.md` critical list (owner decision) |
| `~/go/pkg` write requests | Module-cache writes would run later outside the sandbox | Install Go tools with a temporary `GOPATH`/`GOCACHE` under an allowed `/tmp` path and `GOBIN=~/go/bin` |
| Snap tools under bwrap | snap-confine fails, so lint failed in every repo | Use non-snap binaries for tools that sandboxed sessions run |
| Removing a worktree from its own session | taia-codex lost its cwd and could not run commands afterwards | Remove a session's worktree from another session, or after the session stops |
| `uman website sync` by a worker | ubunatic.com was left half-synced when a hook failed | Brief rule: never run `uman website`; uman U2 asks for rollback |

## Efficiency notes

- Haiku workers were enough for ff-only updates and installs. Grant puzzles and P1 picks needed
  the advisor. Typical worker turn times were 5 to 20 minutes (not measured systematically).
- The forwarder plus the scraped session logs worked, but each report cost two model turns: the
  worker's and the hub's.
- Most of the orchestrator's context went into relaying and process bookkeeping, not decisions.
  1324 (`harnez fleet`) would move the ledger, deadlines and done check into a tool.
- Quota: the Claude 5h window ran out first. The next run uses Codex tiers. Dev workers escalate
  terra:low → sol:low → sol:med. Scouts use luna:med or terra:low. The advisor uses sol:low or sol:med.

## Open owner decisions at handoff

goself 052 (refuse or warn on a shadowed self-install); agy confinement Option A (Landlock-only)
or B (refuse until `taia login agy` plus bwrap); the /dev/shm default grant, decided but not yet
implemented in taia `spec/profiles.yaml`; loom P1 090/095 (need a human TTY); the 17 half-synced
ubunatic.com files.
