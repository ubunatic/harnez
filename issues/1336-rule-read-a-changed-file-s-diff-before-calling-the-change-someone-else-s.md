# 1336 — Rule: read a changed file's diff before calling the change someone else's

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Agentic Ergonomics
**Related**: Quota.md "Clean Tree First" (`config.yaml:729`, `:877`)

---

## 1. Problem & Motivation

Agents judge a dirty worktree from `git status` alone. A modified file that the
agent did not edit by hand gets reported as "another session's change" and is
left out of the commit or blocks the run. Often the agent's own commands wrote
it: generated indexes, lockfiles, formatter output, `go.sum`.

Seen on 2026-11-29 in a downstream project during a PM session. `harnez index`
had regenerated `docs/README.md` to list that session's own new study reports.
The agent first reported it as a foreign change. The diff showed it was the
agent's own output, so it was committed.

The same judgment decides Quota.md's "Clean Tree First" ("changes that are not
yours"), and every agent makes it before a commit, so the rule applies to all
projects, not one.

## 2. Technical Specification / Findings

Proposed wording: one line in Tools.md "Editing Discipline", source
`config.yaml:749`:

```markdown
- Read a changed file's diff before calling it someone else's; your own commands regenerate files (indexes, lockfiles).
```

- It goes in Tools.md because that file is installed in every harnez project.
  Quota.md only covers quota runs.
- No new behaviour beyond reading the diff. The existing rules on what to do
  with real foreign changes (wait, report, never commit them) are unchanged.

## 3. Implementation & Verification Plan

- Add the line to the Tools.md block in `config.yaml`, regenerate
  `.harnez/rules/Tools.md`, and update the expected rules text in
  `internal/claude/init_test.go` if it is pinned there.
- Verify: `harnez init` in a scratch repo writes the line. `make test` passes.
