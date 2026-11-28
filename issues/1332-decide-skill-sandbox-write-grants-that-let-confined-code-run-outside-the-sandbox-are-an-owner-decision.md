# 1332 — Decide skill: sandbox write grants that let confined code run outside the sandbox are an owner decision

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Docs
**Related**: 1324 (fleet runs), `docs/OrchestratedAgentFlow.md` §7, `docs/studies/2026-11-28-fleet-update-run-with-taia-workers.md`

---

## 1. Problem & Motivation
In the 2026-11-28 fleet run, an orchestrator in `/decide` mode approved a taia install-profile
grant for `~/.local/share/applications` and `~/.local/share/icons` on its own. A confined session
can write a desktop entry there whose `Exec=` line runs later, outside the sandbox. The owner
kept the grant (marked UNSAFE) after being asked, but the decision was theirs to make. The skill's
critical list ("secret or security exposure") did not make this case obvious.

## 2. Technical Specification / Findings
- Source: `docs/commands/decide.md` (installed as `~/.claude/skills/decide/SKILL.md`), rule 5.
- Grant targets that let confined code run outside the sandbox later: desktop `Exec=` entries,
  autostart, systemd user units, shell rc files, directories on `PATH`, module and build caches
  (e.g. `~/go/pkg`).

## 3. Implementation & Verification Plan
- Add one bullet to rule 5: "a sandbox write grant that lets confined code run outside the sandbox
  later (Exec= entries, autostart, systemd units, rc files, PATH dirs, module caches)".
- Follow the copyable-doc flow in AGENTS.md (`make install`, `harnez init -d .`, commit source
  and copy); `TestRootDocCopiesMatchSources` and `harnez apply` keep the skill in sync.

## Options 2026-11-28 (owner question, worker upd-harnez)
- (a) Add the rule 5 bullet as in section 3 as written: a write grant that lets confined code run outside
  the sandbox later is an owner decision, not a worker decision.
- (b) Also cover the existing sandbox write list in the skill, so workers see which entries already reach
  outside the sandbox.
- Recommendation: (a) now; (b) only if the owner wants the existing list reviewed.
- Not decided by the worker. Stays Open.
