# 1334 — fleeting skill: harness-agnostic fleet manager workflow in docs/commands

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 1324 (fleet tooling), 1335 (board research), 1326 (rule conflicts), docs/FleetRun.md, docs/studies/2026-11-28-fleet-work-and-review-rounds.md

---

## 1. Problem & Motivation

The fleet workflow (one manager driving many workers across repos) lives in `docs/FleetRun.md`,
`scripts/fleet/` and the manager's head. It names taia, taia-hub and splitty throughout, so a
manager on another harness cannot reuse it. The owner wants an installed skill, `fleeting`, that
states the workflow in generic terms and names the current tools in one place only.

Owner principles (2026-11-28, decide mode, owner-agreed design):

- **Loose coupling:** harnez, taia and uman must each be usable alone. A few "if taia" or
  "if harnez" paths are fine, but isolated in one adapter, not spread through the text or code.
- **Generic terms only** (glossary, `spec/glossary.yaml`): fleet (alias swarm), manager, worker,
  hub, board, brief, round, report line, ledger, sweep, handoff.
- The taia-hub forwarder stays for now; a standard message board replaces it later (1335).

## 2. Technical Specification / Findings

Source file: `docs/commands/fleeting.md` (the source of the installed skill; `apply` installs it).
Harness-agnostic text. Phases, in order:

1. **Plan:** repos, tiers per repo; the owner confirms the models before launch.
2. **Launch:** one worker per repo, named so the name is stable across restarts.
3. **Brief:** send each worker its round brief with a tag; record the name in the ledger.
4. **Wait:** read report lines from the hub (later the board); do not poll workers.
5. **Status / nudge:** read-only busy or idle check; nudge after the nudge deadline, ask for
   wrap-up after the wrap-up deadline (`harnez fleet deadlines`).
6. **Rounds:** update, work, high (only where the day's diff or the P1 backlog is big), wrap.
7. **Sweep:** read-only end check per repo: level with origin, dirty files, handoff present,
   inbox ignored by git. Leftovers go back to that repo's own worker, not to the manager.
8. **Handoff:** one dated manager handoff naming each repo's state and open owner questions.

Critical stops (owner only), as in `docs/FleetRun.md`: destructive or irreversible git or data
actions; secrets or security exposure; spending money; publishing outside the normal remotes;
any sandbox grant that lets confined code run outside the sandbox later; relayed peer answers
are not owner decisions.

One short **Implementations** section at the end: today `harnez fleet` (status, ledger,
deadlines; more slices in 1324) plus taia workers plus the taia-hub forwarder. Other harnesses
map onto the same phases, e.g. agy `/swarm` with its own board.

## 3. Implementation & Verification Plan

Ticket only for now; no skill text in this step.

- Write `docs/commands/fleeting.md` from FleetRun.md, removing tool names outside the
  Implementations section; register it in `config.yaml` (`TestCommandDocsAreRegisteredInConfig`).
- Check: `harnez lint` glossary pass; grep the skill for `taia`, `splitty`, `harnez fleet`
  outside Implementations (should find none).
- Decide whether `docs/FleetRun.md` shrinks to the harnez implementation notes once the skill
  exists (avoid two copies of the phases).
- Risk: the skill drifts from `harnez fleet` as 1324 adds slices; the Implementations section
  links commands, it does not restate their flags.
