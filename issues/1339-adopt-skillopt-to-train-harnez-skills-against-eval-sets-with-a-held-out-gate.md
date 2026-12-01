# 1339 — Adopt SkillOpt to train harnez skills against eval sets with a held-out gate

**Status**: Open — research filed from owner request; canary not started
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Agentic Ergonomics
**Related**: [[366-automated-doc-compression-command-skill-with-llm-canary-evaluation-loop]] (same pattern: rewrite a text artifact, keep it only if an LLM canary scores no worse), [[362-llm-invocation-canary-harness-to-automate-lite-doc-behavioral-scoring]], [[1006-consolidate-shared-skills-and-project-local-guidance-patterns]], [[241-session-tree-tool-call-efficiency-audit-command-and-agent-skill]] (transcript mining), `docs/Canary.md`, `docs/commands/*.md` (harnez skill sources)

---

## 1. Problem & Motivation

The owner asked to "add/use/adopt skillopt", via a Better Stack short
(https://youtube.com/shorts/jjze-8Wia38, "Microsoft Just Open-Sourced a Cheat Code for AI
Agents (SkillOpt)").

harnez ships about 30 skills (`docs/commands/*.md`) that are hand-written and tuned by
retros. No harnez skill is measured against a task set, so we cannot tell whether an edit
helps or hurts. SkillOpt is a tool that does exactly this measuring and editing.

## 2. Technical Specification / Findings

What SkillOpt is (primary sources, read 2026-12-01):

- Repo: https://github.com/microsoft/SkillOpt (MIT, Python 3.10+, PyPI `skillopt`, v0.2.0
  released 2026-07-02). Paper: https://arxiv.org/abs/2605.23904, "SkillOpt: Executive
  Strategy for Self-Evolving Agent Skills". The README says it was accepted to NeurIPS 2026
  as a spotlight (not checked against the NeurIPS site). Project page:
  https://microsoft.github.io/SkillOpt/.
- Method: the model stays frozen. The skill document is what gets trained. An optimizer
  model reads scored rollouts and proposes bounded add/delete/replace edits to one skill
  file. An edit is kept only if it strictly improves a held-out validation score. The
  output is a `best_skill.md` of about 300 to 2,000 tokens, so it adds no extra model
  calls at run time.
- Claimed results (from the README, not reproduced here): best or tied-best on 52 of 52
  (model, benchmark, harness) cells. On GPT-5.5 inside Claude Code, average accuracy went
  up by 19.1 points over no skill. Skills are said to transfer between Codex and Claude
  Code.
- Backends include `claude_code_exec`, `codex_exec`, `openai_compatible` (which would cover
  a local lmcoder `llama-server`; unverified) and others. Each benchmark is a Python
  package containing an adapter, a data loader and a scored rollout.
- SkillOpt-Sleep (`docs/sleep/README.md`, preview) is a nightly job. It harvests Claude
  Code, Codex, Pi and OpenCode transcripts, mines recurring tasks, replays them and stages
  gated skill or memory edits for review. The repo also ships a Claude Code plugin under
  `plugins/claude-code/`, with a SessionEnd hook, cron install and `/skillopt-sleep`
  commands. Its `/skillopt-sleep-handoff` mode runs the model calls inside the current
  session, which the README calls subscription-friendly (unverified). The README states
  that with a real backend, outbound prompts "are not currently guaranteed to be
  secret-free".

What adopting it would mean for harnez, from least to most invasive:

1. **Offline skill training (recommended start).** Pick one harnez skill and write a small
   benchmark package for it. The scoring must be mechanical: `harnez issues lint` passes,
   the metadata header is valid, the ticket landed at the right path, and so on. Run
   SkillOpt outside the repo, then review `best_skill.md` and port it back into
   `docs/commands/<skill>.md` by hand. harnez gains no runtime or Go dependency, because
   SkillOpt stays an external Python tool.
2. **Keep the eval sets in the repo.** Commit the task sets and scorers so skill edits can
   be re-gated later. This overlaps with 366 and 362, which already want an LLM canary
   gate for docs, so build one shared harness rather than two.
3. **SkillOpt-Sleep or its plugin.** Do not install this through `harnez apply` by
   default. It writes skill edits from harvested transcripts, which conflicts with harnez
   owning the skill sources, and it sends transcript excerpts to a provider. At most,
   offer it as an explicit opt-in external skill (`harnez skill install`; external skills
   are explicit-only).

Open questions:

- Which skill should go first? `issue` and `tui-check` have mechanically checkable
  outcomes. Sprint skills such as `lean-sprint` are long-horizon and expensive to score.
- What is the cost per run? The paper's runs use epochs, batches and validation replays.
  We need a token or dollar budget before any real backend run (unknown).
- Does `claude_code_exec` work on the owner's subscription or only with an API key?
  (unverified; ask the owner which plan to use)
- Can a skill trained against one harness or model be kept for all the agents harnez
  targets (Claude Code, Codex, Pi, OpenCode), or does each need its own variant?
- Should a trained skill be stored as a `*.lite.md`-style variant, or replace the source
  outright?

## 3. Implementation & Verification Plan

Goal: decide with evidence whether SkillOpt improves at least one harnez skill enough to
adopt it as a repeatable practice.

Cheap first step (canary, per `docs/Canary.md`):

1. In a throwaway venv outside the repo, run `uv tool install skillopt` (or `pip install
   skillopt==0.2.0`). Run the bundled SearchQA example with a budget cap, to prove that
   install and backend wiring work on this host.
2. Write a 10 to 20 task set for the `issue` skill, scored mechanically and split into
   train and held-out sets. Run SkillOpt with the `claude_code_exec` backend at a capped
   budget.
3. Compare held-out scores for three versions: no skill, the current `issue` skill, and
   `best_skill.md`. Record cost, wall time and the diff in a study.

Acceptance: a study under `docs/studies/` with the numbers and a go or no-go. If go, file
follow-up tickets that pick the skills to train and decide where the eval sets live
(merge with 366/362 where possible). No harnez Go code changes in this ticket.
