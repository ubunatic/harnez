# 1344 — Sprint skills check for taia and its live agents before dispatching harnez agent

**Status**: Closed — Landed concise Dispatch Route preflight in lean-sprint, lean-sprint-v1, factory-sprint, and Tools.md (checks SessionInfo/ListAgents for idle leaf peers, SendMessage dispatch, harnez agent start fallback) with unit test in internal/claude/dispatch_route_skill_test.go.
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Agentic Ergonomics
**Related**: 1262 (leaf developers cannot start a reviewer), 1279 (runner-mode errors name the taia background task route), 1277 (taia as driver for local models)

---

/goal The sprint skills (`lean-sprint`, `lean-sprint-v1`, `factory-sprint`) no longer treat `harnez agent start` as the only dispatch route. Before dispatching, the host agent checks whether it runs inside taia and can use taia channels (the taia MCP tools `ListAgents` and `SendMessage`). When it can, it first looks for a live taia agent in the same repository, then for a parent generic taia agent, and uses that agent when one fits; otherwise it falls back to `harnez agent start`. The report names the route taken. Stop and report if the owner must choose the routing order, or if the taia check cannot be verified on this host.

## 1. Problem & Motivation
The three sprint skills name `harnez agent start`, `resume`, `compact` and `delete` as the only way to dispatch helpers and developers (`lean-sprint` lines 21, 44, 59, 69-71; `lean-sprint-v1` lines 23, 55-56; `factory-sprint` lines 66-86 and 106). They never mention taia. A host that already runs inside taia, with live agents in the same repository, therefore starts new harnez sessions instead of using the agents it already has.

## 2. Technical Specification / Findings
- `.harnez/rules/Tools.md` (Harnez Agent) already says that under taia the background jobs go through taia's `background_task` tool. It says nothing about taia channels or live agents, so the skills and the rule disagree on routing.
- `ListAgents` returns the reachable local sessions (`self`, `peers`). Peer IDs change on every start, so match agents by name across restarts and use the ID only within one run.
- `SendMessage` is the channel route to a live agent. Its messages are limited to 4096 bytes, so a long milestone brief needs a prompt file path, not inline text.
- Open question: a reused live agent may be a host orchestrator. The One-Level Delegation rule (`lean-sprint` line 21) forbids starting another orchestrator, so reuse must be limited to leaf roles (advisor, developer, reviewer), or the rule must say so.
- Checking the route belongs in one place. Repeating the check in each skill can let the three drift apart, as the current wording already has.

## 3. Implementation & Verification Plan
Options:

- (a) A "Dispatch Route" preflight step in each of the three skills, before the first dispatch: detect taia (taia MCP tools exposed, or `TAIA_SESSION_DIR` set), call `ListAgents`, reuse a live leaf agent whose name or working directory matches the repository, then a parent generic taia agent, else `harnez agent start`. Recommended: smallest change, in the skills only.
- (b) A note in the skills that says a live taia agent is preferred when one exists. Shorter, but gives no matching rule and no fallback.
- (c) A `harnez` command that reports the route (`harnez agent route --json`) so the skills call one tool. More robust, but it adds a verb and a spec entry.

Verification: each of the three skills has the preflight step and names the route it chose in its report. Run `/lean-sprint` once inside taia with a live same-repo developer agent, and once outside taia; both reports name the route used. Test the no-taia fallback on a host where the taia tools are absent.
