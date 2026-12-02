# 1341 — "Always make install" installs feature-branch and dirty builds over the tools a machine runs

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Agentic Ergonomics
**Related**: 1326 (rule conflicts in worker briefs), 1258, 016 (`make smoke`); hub issues 030 (deploy epic) and 031, plan `docs/Deploy.md` in the owner's hub repo

---

/goal The Tools.md rule no longer makes agents replace a machine's installed tools with builds from a feature branch or a dirty tree: on a branch other than the default branch, or with uncommitted changes, an agent builds and tests but does not `make install` unless the user or brief asks for it, and says so in its report; a project or machine that deploys through another path (the hub's `hub deploy`) can turn the rule off. Shown by the regenerated rule text and a `harnez init` run in one sibling project. Stop and report if the owner wants the guard in each project's `make install` instead of in the rule.

## 1. Problem & Motivation
`config.yaml` (Setup section of the Tools rules, around line 746) says "**Always `make install`**: where a project has a `make install` target, run it after every change, before reporting or committing." Agents follow it on whatever is checked out. On the owner's hub machine (Esprimo, 2026-12-01) several core repos sit on feature branches (harnez `sprint/1045`, taia `no-tools-flag`, lmcoder `feat/devices-cpu`), and the installed `hub` and `lmcoder` binaries report `vcs.modified=true` in `go version -m`, i.e. they were installed from dirty trees. Those binaries are what the owner's services and the hub run.

The hub now plans to install the core tools only from exact commits on the forge, in a clean worktree, with a smoke test (hub `docs/Deploy.md`, hub issue 031). The rule above works against that.

## 2. Technical Specification / Findings
- Rule text source: `config.yaml` "Always `make install`"; generated into `.harnez/rules/Tools.md` of every project.
- 1326 already lists conflicts of this rule with worker briefs (failed gate vs install); this ticket is a different case: the branch and tree state, not the test gate. Decide both together.
- What a build installs is checkable afterwards without code changes: `go version -m <binary>` shows `vcs.revision` and `vcs.modified`.

## 3. Implementation & Verification Plan
Options:

- (a) Rule text only: "Run `make install` after a change only on the default branch with a clean tree; on another branch or with uncommitted changes, build and test, and install only when the user or brief asks; report which." Recommended: smallest change, no project edits.
- (b) A project or user setting (for example a `repo.yaml` or user config key) that turns the install rule off where a deploy tool owns installs; the hub machines would set it. Can follow (a).
- (c) A guard in each project's `make install` that refuses on a branch or dirty tree unless `DEV=1`. More robust, but touches every project and its developers' flow.

Verification: regenerated `.harnez/rules/Tools.md` shows the new text; `harnez lint --check`; one sibling project re-initialised and its diff reviewed.
