<!-- managed by harnez index: only the studies table is generated; evergreen documentation and other tables are hand-written -->
# Docs — Evergreen Project Docs

In-depth references for decisions, architecture, and pitfalls specific to this codebase.
Not needed for routine coding; reach for these during investigations or design work.

> [!TIP]
> **Context Discipline**: see `docs/practices/AgenticLoop.md` Invariant 6 (Context Discipline & Range-Bounded Ingestion) for the canonical rule.

| File | Topic & Consultation Trigger |
|------|------------------------------|
| [CLIDesign.md](CLIDesign.md) | apply vs init separation: scope, rationale, footgun avoided, design evolution (consult before modifying CLI command flags) |
| [AgentMessaging.md](AgentMessaging.md) | How sessions message each other: tickets-first rule, routes per provider, Claude channel design and pitfalls |
| [AgentStatusLines.md](AgentStatusLines.md) | Claude Code and Antigravity CLI status-line payload fields and the subset Harnez renders |
| [CodexSettings.md](CodexSettings.md) | Codex config ownership, spec-driven debloat, status/revert, and isolation limits (consult before changing Codex settings management) |
| [CommandsPipeline.md](CommandsPipeline.md) | Claude commands and Prime prompts plus shared skills for Gemini, Codex, and Prime Agent; skill resources and spec-rendered skill bodies (consult when changing command pipelines or adding a skill) |
| [HarnezComponents.md](HarnezComponents.md) | Component coupling analysis: subsystem map, package and runtime-contract coupling, use-case coverage, proposed separation boundaries, migration notes, and the component-selection design (§8: paths A–E, presets, removal semantics, dispatch modes, token capture; MVP in `internal/components`) (consult before splitting harnez or adding component selection) |
| [ClaudeFunctionHooks.md](ClaudeFunctionHooks.md) | Claude Code function-hook plugins: loader rules that silently register zero hooks, available runtime (`$.process.run` only), probing practice (read before writing any hook plugin) |
| [JevCompaction.md](JevCompaction.md) | Replacing agent compaction with `harnez compact`: per-harness hook support (Claude yes, Codex/agy no), embedded Claude plugin, function-hook runtime pitfalls, canaries (consult before touching compaction hooks) |
| [HarnezAgentArchitecture.md](HarnezAgentArchitecture.md) | `harnez agent`: command forms, prompt assembly, session attribution, roles, stream output protocol, compaction, dispatch policy (consult before changing agent dispatch or its output) |
| [HarnezServerArchitecture.md](HarnezServerArchitecture.md) | Proposed `harnez serve`: any-client adapters, durable execution ledger, scheduler, level-3 goal policy, roadmap and Pi Durable/Pi Pocket prior art |
| [OrchestratedAgentFlow.md](OrchestratedAgentFlow.md) | Orchestrator + leaf developer sprint flow: roles, interactive-host provenance, live dispatch verification, tracked background jobs, review checklist and pitfalls (consult before an orchestrated run or when an agent misuses `harnez agent`) |
| [CodexEvents.md](CodexEvents.md) | Codex event shapes used by the analytics adapter (consult when changing Codex telemetry parsing) |
| [CodexHooks.md](CodexHooks.md) | Codex lifecycle hook reference schema (consult when changing Codex hook wiring) |
| [TokenMeasurementArchitecture.md](TokenMeasurementArchitecture.md) | Lifecycle-hook token measurement across AGY, Claude Code and Codex (consult when changing hooks or token accounting) |
| [MultimodalContextDelivery.md](MultimodalContextDelivery.md) | Context-delivery architecture and token-economics roadmap (consult when changing how docs and context reach agents) |
| [AntigravityDebloatAssessment.md](AntigravityDebloatAssessment.md) | AGY context usage and how `apply --debloat` ports to it (consult when changing AGY debloat) |
| [BrailleDot8.md](BrailleDot8.md) | Braille 8 text convention (Dot8 card experiment on hold, see issue 444) |
| [InitialRAMPAssessment.md](InitialRAMPAssessment.md) | Sibling-repository assessment of 2026-09-17 |
| [HookRewritePattern.md](HookRewritePattern.md) | Per-agent routing into `harnez exec` (agy: quiet shim via `harnez-agy`, hook fallback, coverage view; command output size and agy truncation) and the two-stage PreToolUse hook pattern (rewrite now, capture later): `<feature> hook` vs. `<feature>` wrapper, `harnez distill hook` as reference implementation, plus two hard-won constraints — hooks on the same matcher don't compose (last-to-finish wins) and a rewritten command must stay one shell token (consult before adding any new agent-hook-driven feature) |
| [AgentShell.md](AgentShell.md) | Which shell runs an agent's Bash command: Claude Code's zsh/bash choice (`CLAUDE_CODE_SHELL`, fish unsupported), the harnez exec hook's `bash -c`, bash vs zsh pitfalls, other agents (consult before changing exec routing or shell settings) |
| [ProcessHygiene.md](ProcessHygiene.md) | Process hygiene for agent-launched commands: `harnez exec` process groups, timeouts and stopped-child recovery, quota-1 run records, `harnez clean procs q1`, the no-turn-limit decision, and pitfalls (stopped timers, /proc polling CPU, descendant stops) (consult before touching exec, quota-1 or clean) |
| [LanguagePipeline.md](LanguagePipeline.md) | Language pipeline: docs install, template scaffolding, targets injection, Markers abstraction, lint |
| [MacOSPortability.md](MacOSPortability.md) | macOS/Darwin portability architecture: OS-gating, CI, dev-deps, and the standalone podmac boundary (consult before platform-specific code, CI, or guest tooling changes) |
| [MicIndicators.md](MicIndicators.md) | Linux desktop microphone privacy-indicator survey (consult when building mic-activity detection or indicators) |
| [PixelFont5x8Glyphs.md](PixelFont5x8Glyphs.md) | Design notes for the hand-tuned non-trivial 5x8 glyphs (grid rules, per-glyph tables) |
| [PixelFontArchitecture.md](PixelFontArchitecture.md) | Bitmap font pipeline in readcard: single glyph spec, embedded upstream BDFs, lazy loading, goldens, lessons learned |
| [Models.md](Models.md) | Model assessment: 2026-09-23 web-research snapshot per configured model (Go, TUI, agent tooling, CLI, cost) plus earlier comparison notes; operational guidance is `harnez agent models` (consult when picking a model tier for a subagent or workflow) |
| [ModelResearch.md](ModelResearch.md) | Repeatable web-research plan for model guidance: triggers, id check, one researcher per model family plus one price/efficiency researcher, claim ledger, reconcile, spec/snapshot update, cleanup (consult when a new model arrives or prices change) |
| [ModelTrials.md](ModelTrials.md) | Cheap repo-local model trials (Go/TUI/SQLite canaries, EFF from the same runs, seeded-bug reviewer test) for cells web research leaves open; budget rules and what is not worth running |
| [ModelAdvisoryEval.md](ModelAdvisoryEval.md) | Historical five-model advisory eval (luna:low/med, retired Codex model, haiku, sonnet) on one sprint plan: fact checks against the repo, cost, judgment, role takeaways, 491 sprint data; generic copyable version: `practices/ModelRoles.md` |
| [Permissions.md](Permissions.md) | Claude Code permission model; Bash vs Read layers; grow-only caveat (consult when updating permission schemas) |
| [PiAgent.md](PiAgent.md) | Pi 1.0+ batch driver: model selection, JSON events, session lifecycle and known limitations; local small-window lmcoder models (compaction overrides, why they need rails) |
| [Roadmap.md](Roadmap.md) | Working roadmap synthesized from the open issue backlog (consult before prioritizing new work; regenerate via `/roadmap`) |
| [SessionIsolation.md](SessionIsolation.md) | Current session-store model after runner-mode removal: no caller-keyed behaviour, `--store-dir` / `HARNEZ_STORE_DIR` precedence and model access under the store, spool pointers (`HARNEZ_SPOOL_DIR`), advisory Quota-1, and the leftover ownership contract and broker transport (ticket 1289) (consult before changing the agent store or install paths) |
| [Telemetry.md](Telemetry.md) | Telemetry and evolution architecture: multi-agent usage tracking, quota history snapshotting, multi-track Git artifact evolution, and project token attribution, and the store (serialized migration, spec-defined SQL, `stats --quality`) (consult when modifying analytics or usage pipelines) |
| [UsageCollection.md](UsageCollection.md) | Canonical usage, quota, token and session collection architecture; collector registry, normalized observations, SQLite migration and milestones (consult when changing `harnez usage` or agent usage accounting) |
| [TUIDesign.md](TUIDesign.md) | Single-cell indicator semantics, panel visibility model invariants, and raw-mode hotkey contracts (consult when changing gauges, multi-panel layouts, or key dispatch) |
| [HarnezTUI.md](HarnezTUI.md) | `harnez tui` architecture and decision log: drivers, streaming, sessions, keys, jobs, escape policy (consult before changing the tui) |
| [ReviewLearnings.md](ReviewLearnings.md) | Recurring review findings: terminal safety, shared state, test rigor, inherited host identity and search-evidence attribution (check before review) |
| [Databases.md](Databases.md) | Every place harnez stores data: SQLite DBs, JSONL logs, state, caches, config, temp and leftovers | Read before touching or cleaning `~/.harnez` or adding a new store |
| [ExternalSkills.md](ExternalSkills.md) | Third-party skills: registry installs, bundled (vendored) skills, explicit-only mode, updates with moved/gone detection | Read before touching `harnez skill`, `bundled_skills`, or onboarding a skills repo (issue 636) |
| [Decide.md](Decide.md) | `harnez decide`: typed decisions (noul, choice, score) via Jev; backends from `spec/decide.yaml`; adding local models | Read before touching `internal/decide`, `spec/decide.yaml`, or hooks that call a decision model (issues 633-635) |
| [Bench.md](Bench.md) | Optional `harnez bench` harness: specced agent tasks under lite/full docs and PNG cards, own DB | Read when benchmarking doc delivery across agents |
| [EnvironmentSetup.md](EnvironmentSetup.md) | Environment setup runbook: developer/agent setup, build, test, and run runbook for harnez CLI |
| [ExternalAgentSessions.md](ExternalAgentSessions.md) | External agent session discovery: provider session metadata discovery and spec-driven extraction |
| [NeusIntegration.md](NeusIntegration.md) | Optional Neus integration: bootstrapping and verifying local Neus tools |
| [PrototypingFeatures.md](PrototypingFeatures.md) | Feature prototyping practices: validating early feature implementations |
| [Testing.md](Testing.md) | Test layers and verification entry points for package, integration, static, smoke, canary, and live checks (harnez-specific; generic tiers in [TestTiers.md](TestTiers.md)) |


Copyable docs (installed to Claude and Prime Agent global dirs on `apply`, copied to projects via `--docs`) live in subdirs.
Generated copies land here (root) after `apply` / `init`.

**`docs/lang/`** — language/SDK/framework docs *(High-level rule summaries are already bundled in AGENTS.md; read files only for detailed templates or syntax nuances)*

| File | Topic | Read Trigger / Scope |
|------|-------|----------------------|
| [lang/Go.md](lang/Go.md) | Go conventions | Bounded read only for Cobra flag idioms, error wrapping conventions, or test templates |
| [lang/ManPages.md](lang/ManPages.md) | Man pages for Go/Cobra CLIs | Read when wiring `<cmd> man`/`--install`, `cobra/doc` generation, or GoReleaser/NFPM man page packaging |
| [lang/Bash.md](lang/Bash.md) | Bash/Shell conventions | Read for exact `if test` construct syntax, formatting rules, or directory-flag scoping (`git -C`/`make -C` over `cd`) |
| [lang/Make.md](lang/Make.md) | Makefile conventions | Read for ⚙️ sentinel phony mechanics and help-target recipes |
| [lang/Git.md](lang/Git.md) | Git conventions | Read for commit message format and worktree workflows |
| [lang/Rust.md](lang/Rust.md) | Rust conventions | Read for safe Rust conventions and clippy guidelines |
| [lang/Zig.md](lang/Zig.md) | Zig conventions | Read for Zig 0.16.0 allocator idioms and build.zig patterns |
| [lang/Cpp.md](lang/Cpp.md) | C/C++ conventions | Read for ccache setup and modern C++17 conventions |
| [lang/Markdown.md](lang/Markdown.md) | Markdown conventions | Read for naming guidelines (PascalCase evergreen vs kebab-case ephemeral) |
| [lang/GTK4.md](lang/GTK4.md) | GTK4/PyGObject conventions | Read for PyGObject signal handling and UI patterns |

**`docs/practices/`** — copyable practice and engineering workflow docs

| File | Topic | Read Trigger / Scope |
|------|-------|----------------------|
| [practices/AgenticLoop.md](practices/AgenticLoop.md) | Agentic Loop Practices: 5-phase sprint workflow (Advisory -> Dev -> Review -> Hygiene -> Retro), zero zombie guarantee | Summary active in AGENTS.md. Read for phase invariants, review checklists, and anti-patterns |
| [practices/IssueTracking.md](practices/IssueTracking.md) | Issue Tracking Practices: Standardized issue priority schema (P0–P3), metadata headers, and tracker lifecycle | Summary active in AGENTS.md. Read for priority definitions, severity vs priority distinctions, and ticket schemas |
| [practices/Search.md](practices/Search.md) | Search Practice: Harnez code/docs finders, safe configuration, result status, and `rg` fallback | Summary active in AGENTS.md. Read before broad shell searches |
| [practices/ConciseMode.md](practices/ConciseMode.md) | ConciseMode: 3 graded output-terseness tiers (Lite, Standard, Ultra) for slow/local-inference pairing | Opt-in (`init --docs concise-mode`). Read when tuning agent verbosity for low-TPS hardware |
| [practices/GoRelease.md](practices/GoRelease.md) | Release Pipeline (language-agnostic): `harnez release`, `version.yaml`, GoReleaser v2, non-interactive minisign (-W), Forgejo `has_releases` | Copyable doc (`init --docs gorelease`). Read when setting up or troubleshooting release automation, Go or not |
| [practices/TestTiers.md](practices/TestTiers.md) | Test Tiers: shared `make lint` / `test-pkg` / `test-short` / `test` / `container-test` / CI vocabulary, no-sleep timing rules, PTY tests in the full tier | Summary active in AGENTS.md. Read before choosing which tests to run or adding Makefile test targets |
| [practices/DeploymentTransparency.md](practices/DeploymentTransparency.md) | Deployment Transparency: 3-state grounding rule (Local / Deployed Artifact / Active Daemon state) for remote deployment pairing | Copyable doc. Read before declaring remote deployment/scheduling status, or when pairing on live infra provisioning |

**`docs/other/`** — practice docs (no category yet)

| File | Topic | Read Trigger / Scope |
|------|-------|----------------------|
| [other/Canary.md](other/Canary.md) | Canary-first development: probe external mechanisms before building | Read when designing external CLI or tool probing canaries |
| [other/Spec.md](other/Spec.md) | Spec-driven architecture: YAML spec files as single source of truth | Read when modifying YAML specs or generator pipelines |
| [other/SharedDiskCache.md](other/SharedDiskCache.md) | Shared disk cache for local processes: TTL cache-aside + flock-guarded write | Read when implementing cross-process caching or file locks |
| [other/Website.md](other/Website.md) | Website Building Rules: hosting/branding, sibling-project inspiration, content honesty, subpage/relative-links, static/no-CDN, opt-in JS demos | Real Claude Code Agent Skill (`~/.claude/skills/website/SKILL.md`, description-matched — issue 130 item 8), no longer baked into every project's baseline AGENTS.md. `/website` slash command still works too. Copyable via `init --docs website` |
| [other/Containerfile.md](other/Containerfile.md) | Containerfile build efficiency: static-first/dynamic-last layer ordering, mandatory git/git-lfs for agent-facing images, worked example from `Containerfile.app` | Summary active in AGENTS.md. Read in full when writing or reviewing a Containerfile/Dockerfile |

**`docs/studies/`** — case studies & background reports (reference material for future generic docs)

This table is regenerated by `harnez index` (issue 148) from `docs/studies/*.md`, in
filename order. The Topic column comes from, in priority order: an explicit
`<!-- harnez:topic: ... -->` comment in the study file, else its `**Scope**:` field
(joined across wrapped lines), else its H1 title with common prefixes stripped. Add a
`harnez:topic` comment to a study when the derived text is too long or generic for the
table — don't hand-edit the row here, it will be overwritten on the next run.

<!-- harnez:begin docs-studies-index -->
| File | Topic |
|------|-------|
| [studies/2026-08-16-harnez-migration-and-workspace-unification.md](studies/2026-08-16-harnez-migration-and-workspace-unification.md) | Spec Generalization, Harnez Migration & Workspace Diagnostics |
| [studies/2026-08-17-multi-agent-quota-and-usage-monitoring.md](studies/2026-08-17-multi-agent-quota-and-usage-monitoring.md) | Token, session, and rate-limit tracking across Claude Code, Antigravity (AGY), and OpenAI Codex CLI |
| [studies/2026-08-18-usage-quota-fetch-robustness-and-shared-cache.md](studies/2026-08-18-usage-quota-fetch-robustness-and-shared-cache.md) | `harnez usage --summary`, three robustness fixes to live quota fetching in `internal/usage/` |
| [studies/2026-08-18-usage-watch-tui-terminal-rendering-postmortem.md](studies/2026-08-18-usage-watch-tui-terminal-rendering-postmortem.md) | Live-refreshing btop-style dashboard for `harnez usage`, and the debugging saga that followed |
| [studies/2026-08-19-agent-telemetry-hooks-proxies-and-log-extraction.md](studies/2026-08-19-agent-telemetry-hooks-proxies-and-log-extraction.md) | Telemetry, token tracking, and quota monitoring across Claude Code, Google Antigravity (AGY), and OpenAI Codex CLI |
| [studies/2026-08-19-subagent-lifecycle-management-and-teardown-friction.md](studies/2026-08-19-subagent-lifecycle-management-and-teardown-friction.md) | Multi-agent orchestration, subagent lifecycle state machines, workspace preservation, and process teardown hygiene across Claude Code and Google Antigravity (AGY) |
| [studies/2026-08-19-the-5-phase-agentic-sprint-and-independent-review-loop.md](studies/2026-08-19-the-5-phase-agentic-sprint-and-independent-review-loop.md) | The 5-Phase Agentic Sprint Loop & The Independent Review Gate |
| [studies/2026-08-23-usage-history-subcommands-process-panel-and-remote-monitoring.md](studies/2026-08-23-usage-history-subcommands-process-panel-and-remote-monitoring.md) | `cmd/harnez/main.go`, `internal/usage/`, `Makefile`, issue tickets 048–051 |
| [studies/2026-08-26-cross-repo-managed-docs-and-agentic-tooling-design.md](studies/2026-08-26-cross-repo-managed-docs-and-agentic-tooling-design.md) | Cross-Repo Managed Docs, Interactive Grounding, and Agent-First Tooling Design |
| [studies/2026-08-28-fresh-sprint-rograph-three-ticket-token-study.md](studies/2026-08-28-fresh-sprint-rograph-three-ticket-token-study.md) | Empirical token/tool accounting for a single `/fresh-sprint` run executing three dependency-ordered tickets (078 → 079 → 080) via sequential subagent handoffs, plus a modeled counterfactual for running the same work in one continuous main-session context. |
| [studies/2026-08-28-kernel-standard-metrics-sourcing-policy.md](studies/2026-08-28-kernel-standard-metrics-sourcing-policy.md) | `internal/usage/load.go` (Load box CPU/GPU collectors); applies to any future device-metrics collector; NVIDIA superseded by issue 765 (`nvidia-smi`) |
| [studies/2026-08-28-load-box-cpu-gpu-kernel-metrics.md](studies/2026-08-28-load-box-cpu-gpu-kernel-metrics.md) | `internal/usage/load.go`, `internal/usage/watch.go` |
| [studies/2026-08-28-usage-collector-daemon-architecture.md](studies/2026-08-28-usage-collector-daemon-architecture.md) | Usage-Collector Daemon Architecture, Omarchy Comparison, and Rejected Alternatives |
| [studies/2026-08-29-a-day-of-fresh-sprints.md](studies/2026-08-29-a-day-of-fresh-sprints.md) | A Day of Fresh Sprints |
| [studies/2026-08-29-harnez-go-release-and-signing.md](studies/2026-08-29-harnez-go-release-and-signing.md) | Harnez Go Release Pipeline & Non-Interactive Signing Case Study |
| [studies/2026-08-30-usage-panel-integration-and-the-agy-collector-cliff.md](studies/2026-08-30-usage-panel-integration-and-the-agy-collector-cliff.md) | Usage Panel Integration and the AGY Collector Cliff |
| [studies/2026-08-31-agy-clean-session-system-prompt-audit.md](studies/2026-08-31-agy-clean-session-system-prompt-audit.md) | Same clean-session method repeated for agy (Antigravity); repetition/prunability findings only — includes the caveat that agy currently runs on Claude models underneath, so this is a harness/prompt-engineering comparison, not a cross-model one |
| [studies/2026-08-31-bar-rendering-visual-debugging-and-spec-bootstrap.md](studies/2026-08-31-bar-rendering-visual-debugging-and-spec-bootstrap.md) | Bar-Rendering Visual Debugging, the `spec/` Bootstrap, and the `rograph` Boundary |
| [studies/2026-08-31-claude-code-clean-session-system-prompt-audit.md](studies/2026-08-31-claude-code-clean-session-system-prompt-audit.md) | Clean-session self-audit method (`claude -p` / `claude -c -p` in an empty scratch dir): Claude Code's own harness-native system prompt measured for repetition and prunability, and why the Tool Feedback Protocol directive gets skipped despite being correctly injected |
| [studies/2026-08-31-harnez-tool-observability-and-the-real-environment-verification-gap.md](studies/2026-08-31-harnez-tool-observability-and-the-real-environment-verification-gap.md) | `harnez-tool-observability` (issues 115–124): eight tickets shipped with green tests while automatic capture was completely non-functional in real usage — four bugs (two found by review, two only by live-restarting a real session), and why the tests didn't catch the live-only two |
| [studies/2026-08-31-instruction-distribution-audit-synthesis.md](studies/2026-08-31-instruction-distribution-audit-synthesis.md) | Product-discovery + technical-advisor synthesis on global/user-home vs. per-project instruction distribution and duplication; prioritized findings table that became [[130]]'s 8-item scope |
| [studies/2026-09-01-usage-watch-startup-splash-and-usage-flag-redesign.md](studies/2026-09-01-usage-watch-startup-splash-and-usage-flag-redesign.md) | issues 164–172; `internal/usage/watch.go`, `internal/usage/usage.go`, `internal/usage/agy.go`, `cmd/harnez/main.go` |
| [studies/2026-09-02-git-history-telemetry-release-generics-and-multi-agent-ergonomics.md](studies/2026-09-02-git-history-telemetry-release-generics-and-multi-agent-ergonomics.md) | Git history telemetry (`harnez dochistory`), WebExtension release generics, load box timeseries alignment, and multi-agent issue reservation |
| [studies/2026-09-03-cross-project-feedback-promotion-and-privacy-level-exports.md](studies/2026-09-03-cross-project-feedback-promotion-and-privacy-level-exports.md) | Cross-project feedback promotion (issues 202/203) and the 4-level privacy-scrubbed usage/telemetry export pipeline (issue 204), plus a second case of independent parallel-session convergence |
| [studies/2026-09-03-taxonomic-telemetry-classification-and-terminal-layout-invariants.md](studies/2026-09-03-taxonomic-telemetry-classification-and-terminal-layout-invariants.md) | Taxonomic telemetry note classification (issue 212), ergonomic issue discovery (issue 217), and visual layout invariant enforcement (issue 218) |
| [studies/2026-09-04-fleet-wide-24h-cross-project-survey.md](studies/2026-09-04-fleet-wide-24h-cross-project-survey.md) | Fleet-wide 24h survey (2026-09-03→04) across harnez, lmcoder, ubunatic.com, voxi, uman, psync — 95 commits, ~15k line delta, six independently-driven sprints observed from git history rather than a single session |
| [studies/2026-09-05-issues-verb-roadmap-discovery-and-index-data-loss.md](studies/2026-09-05-issues-verb-roadmap-discovery-and-index-data-loss.md) | `cmd/harnez/issues.go`, `internal/issues/issues.go`, `internal/index/index.go`, `commands/issue.md`, `commands/roadmap.md`, `commands/discovery.md`, tickets 232–240. |
| [studies/2026-09-08-cross-repo-release-onboarding-and-the-gowork-silent-substitution-trap.md](studies/2026-09-08-cross-repo-release-onboarding-and-the-gowork-silent-substitution-trap.md) | Cross-Repo Release Onboarding and the go.work Silent-Substitution Trap |
| [studies/2026-09-09-external-agent-review-and-dispatch.md](studies/2026-09-09-external-agent-review-and-dispatch.md) | External Agent Review, Artifact-First Completion, and Claude Dispatch Lessons |
| [studies/2026-09-10-advisor-session-reuse-and-cross-agent-dispatch.md](studies/2026-09-10-advisor-session-reuse-and-cross-agent-dispatch.md) | Advisor session reuse, cache evidence, and cross-agent dispatch design |
| [studies/2026-09-10-agent-harness-plugin-systems-and-self-modification.md](studies/2026-09-10-agent-harness-plugin-systems-and-self-modification.md) | Pi, DeepSeek Harness, and Prime Agent plugin systems and self-modification |
| [studies/2026-09-11-first-live-codex-advisor-design-gate-and-a-third-init-drop-recurrence.md](studies/2026-09-11-first-live-codex-advisor-design-gate-and-a-third-init-drop-recurrence.md) | First live harnez-advisor Codex design-review call, and a third live recurrence of the opt-in-doc-drop bug |
| [studies/2026-09-13-cli-invocation-log-exit-code-anti-pattern-and-self-pollution.md](studies/2026-09-13-cli-invocation-log-exit-code-anti-pattern-and-self-pollution.md) | harnez log feature arc (cli_invocations, attribution, log verb), the os.Exit-in-RunE anti-pattern it exposed, and a telemetry self-pollution bug found while dogfooding it |
| [studies/2026-09-15-claude-code-auto-memory-assessment.md](studies/2026-09-15-claude-code-auto-memory-assessment.md) | Claude Code Auto-Memory: Content Assessment & Cleanup Options |
| [studies/2026-09-15-debloat-context-usage-measurement-and-cli-flag-comparison.md](studies/2026-09-15-debloat-context-usage-measurement-and-cli-flag-comparison.md) | measured token-context impact of the settings.json debloat feature (issue 316) presets against claude -p "/context", and how that measurement axis compares to the orthogonal --bare and --safe-mode CLI flags |
| [studies/2026-09-15-websearch-vs-webfetch-comparison.md](studies/2026-09-15-websearch-vs-webfetch-comparison.md) | side-by-side comparison of Claude Code's WebSearch and WebFetch tools via two isolated subagents fetching/searching the same real target (harnez.org/tools/voxi), covering accuracy, token cost, and when each is the right choice |
| [studies/2026-09-16-agent-token-and-quota-trackability-status.md](studies/2026-09-16-agent-token-and-quota-trackability-status.md) | Token accounting, per-step / tool usage breakdown, full session lifecycle metrics, and weekly subscription quota tracking across Google Antigravity (AGY), Anthropic Claude Code, and OpenAI Codex CLI. |
| [studies/2026-09-16-fleet-usage-and-token-history-analysis.md](studies/2026-09-16-fleet-usage-and-token-history-analysis.md) | 100-day fleet usage and token timeseries analysis across x600, t14, um760, and multi-agent harnesses |
| [studies/2026-09-16-quota-1-guardrail-architecture-and-multi-agent-concurrency.md](studies/2026-09-16-quota-1-guardrail-architecture-and-multi-agent-concurrency.md) | Quota-1 Guardrail Architecture, Multi-Agent Concurrency, and Lite Doc Optimization |
| [studies/2026-09-16-ramp-levels-and-go-repository-init.md](studies/2026-09-16-ramp-levels-and-go-repository-init.md) | Go libraries and Go CLI applications; TUI support in the MVP, systemd services as a later extension |
| [studies/2026-09-16-skilloverrides-live-verification.md](studies/2026-09-16-skilloverrides-live-verification.md) | live verification of Claude Code's skillOverrides settings.json field against an installed version, resolving issue 347's unverified GitHub-issue claims |
| [studies/2026-09-17-agenticloop-canary-and-global-doc-deactivation.md](studies/2026-09-17-agenticloop-canary-and-global-doc-deactivation.md) | AgenticLoop Real-Invocation Canary, and Global Doc Deactivation |
| [studies/2026-09-17-doc-screenshots-and-vision-token-efficiency-benchmark.md](studies/2026-09-17-doc-screenshots-and-vision-token-efficiency-benchmark.md) | Claude 3.7 (`claude`), Antigravity / Gemini (`agy`), OpenAI / Codex |
| [studies/2026-09-17-eager-global-doc-include-stripping-and-startup-token-tax.md](studies/2026-09-17-eager-global-doc-include-stripping-and-startup-token-tax.md) | Eager Global Doc Include Stripping, Startup Token Tax, and Prompt Distribution Architecture |
| [studies/2026-09-17-multi-agent-issue-specification-benchmarking-and-remote-inference.md](studies/2026-09-17-multi-agent-issue-specification-benchmarking-and-remote-inference.md) | Multi-Agent Issue Specification Benchmarking & Remote Inference Architecture |
| [studies/2026-09-17-one-shotting-advanced-features-multimodal-context-delivery.md](studies/2026-09-17-one-shotting-advanced-features-multimodal-context-delivery.md) | Case study on rapid, zero-regression one-shot development of multimodal context delivery, ViT benchmarks, canary verification, and retro pixel font engine |
| [studies/2026-09-17-retro-pixel-fonts-and-micro-vit-compression-study.md](studies/2026-09-17-retro-pixel-fonts-and-micro-vit-compression-study.md) | Claude 3.7 (`claude`), Gemini 2.0 / Flash (`agy`), OpenAI / Codex (GPT-4o/o1/o3) |
| [studies/2026-09-17-visual-issue-discovery-and-multimodal-agent-trajectories.md](studies/2026-09-17-visual-issue-discovery-and-multimodal-agent-trajectories.md) | Case study on multimodal issue discovery, token compression via visual cards, and autonomous subagent trajectory verification |
| [studies/2026-09-18-codex-multimodal-context-reading-and-visual-card-economics.md](studies/2026-09-18-codex-multimodal-context-reading-and-visual-card-economics.md) | Codex Multimodal Context Reading, Visual Cards, and Telemetry Economics |
| [studies/2026-09-20-braille-versus-direct-document-reader-token-study.md](studies/2026-09-20-braille-versus-direct-document-reader-token-study.md) | Braille-mediated versus direct-Markdown subagent reading cost |
| [studies/2026-09-20-dot8-braille-vs-markdown-and-multimodal-context-card-token-benchmarks.md](studies/2026-09-20-dot8-braille-vs-markdown-and-multimodal-context-card-token-benchmarks.md) | Dot8 Braille vs. Markdown and Multimodal Context Card Token Benchmarks |
| [studies/2026-09-20-dot8-larger-dot-card-canary.md](studies/2026-09-20-dot8-larger-dot-card-canary.md) | Dot8 Larger-Dot Card Canary (2026-09-20) |
| [studies/2026-09-20-haiku-dot8-card-reading-canary.md](studies/2026-09-20-haiku-dot8-card-reading-canary.md) | Haiku Dot8 card reading canary (2026-09-20) |
| [studies/2026-09-24-model-research-claude.md](studies/2026-09-24-model-research-claude.md) |  |
| [studies/2026-09-24-model-research-gemini.md](studies/2026-09-24-model-research-gemini.md) | Gemini Model Row Audit (2026-09-24) |
| [studies/2026-09-24-model-research-gpt56.md](studies/2026-09-24-model-research-gpt56.md) | GPT-5.6 Terra model row audit |
| [studies/2026-09-24-model-research-gpt6.md](studies/2026-09-24-model-research-gpt6.md) | GPT-6 dispatch table research |
| [studies/2026-09-24-model-research-plan-quota.md](studies/2026-09-24-model-research-plan-quota.md) | Plan quota cost per typical turn (2026-09-24) |
| [studies/2026-09-24-model-research-price.md](studies/2026-09-24-model-research-price.md) | Model price and quota research — 2026-09-24 |
| [studies/2026-09-24-model-research-quota.md](studies/2026-09-24-model-research-quota.md) | Model quota attribution research — 2026-09-24 |
| [studies/2026-09-24-sprint-519-agent-stats.md](studies/2026-09-24-sprint-519-agent-stats.md) | Sprint 519 retro: agent stats, token use and plan-quota drain (2026-09-24) |
| [studies/2026-09-25-bench-read-conditions.md](studies/2026-09-25-bench-read-conditions.md) | Benchmark read conditions and card experiments |
| [studies/2026-09-25-finder-plugin-design.md](studies/2026-09-25-finder-plugin-design.md) | Finder Plugin Design (2026-09-25) |
| [studies/2026-09-25-repo-manager-decisions.md](studies/2026-09-25-repo-manager-decisions.md) | Repo Manager Decisions (2026-09-25) |
| [studies/2026-09-25-search-capabilities.md](studies/2026-09-25-search-capabilities.md) | inventory of user-facing search, lookup, indexing, and read surfaces present in this checkout. “Search” here means locating content or records; generated indexes and file readers are included where they are commonly used for discovery. |
| [studies/2026-09-25-usage-system-advisor-handoff.md](studies/2026-09-25-usage-system-advisor-handoff.md) | Usage System: Advisor Handoff and Workflow Friction (2026-09-25) |
| [studies/2026-09-26-neus-lean-sprint-and-agentic-loop-retrospective.md](studies/2026-09-26-neus-lean-sprint-and-agentic-loop-retrospective.md) | Neus Lean Sprint & Agentic Loop Retrospective (2026-09-26) |
| [studies/2026-10-01-claude-resume-compaction.md](studies/2026-10-01-claude-resume-compaction.md) | Claude Resume Compaction (Issue 673) |
| [studies/2026-10-03-multi-repo-agentic-workflows-and-guardrails.md](studies/2026-10-03-multi-repo-agentic-workflows-and-guardrails.md) | Exploration, empirical benchmarking, cross-repo API contracts, and iterative milestone execution across `neus`, `lmcoder`, and `harnez`. |
| [studies/2026-10-04-agent-harness-at-scale-story.md](studies/2026-10-04-agent-harness-at-scale-story.md) | A portfolio review of Harnez's product, recent development, and agent workflow evidence. |
| [studies/2026-10-05-artificial-analysis-cost-report.md](studies/2026-10-05-artificial-analysis-cost-report.md) | Artificial Analysis Cost Report |
| [studies/2026-10-06-webpage-screenshot-inspection-telemetry-study.md](studies/2026-10-06-webpage-screenshot-inspection-telemetry-study.md) | Local telemetry evidence and attribution gaps for webpage screenshot inspection |
| [studies/2026-10-07-claude-cross-session-sendmessage.md](studies/2026-10-07-claude-cross-session-sendmessage.md) | Claude Code cross-session SendMessage canary (656 M3) |
| [studies/2026-10-08-agy-delivery-route-canary.md](studies/2026-10-08-agy-delivery-route-canary.md) | AGY Delivery Route Canary |
| [studies/2026-10-08-bash-heredoc-appends-vs-native-edit-tools.md](studies/2026-10-08-bash-heredoc-appends-vs-native-edit-tools.md) | Decision framework, token economics, and ergonomics of bash here-doc (`cat << 'EOF' >> ...`) vs. native structured edit tools (`replace_file_content` / `write_to_file`). |
| [studies/2026-10-08-claude-haiku-5-5-first-insights.md](studies/2026-10-08-claude-haiku-5-5-first-insights.md) | Claude Haiku 5.5: first insights |
| [studies/2026-10-08-two-agent-lean-sprint-codex-send.md](studies/2026-10-08-two-agent-lean-sprint-codex-send.md) | Running Study: Two-Agent Lean Sprint (Luna:low Searcher & Luna:high Dev) |
| [studies/2026-10-09-supervised-agy-prompt-queueing-and-cross-session-messaging.md](studies/2026-10-09-supervised-agy-prompt-queueing-and-cross-session-messaging.md) | Supervised AGY Prompt Queueing and Cross-Session Messaging Case Study |
| [studies/2026-10-10-harnez-tui-interactive-harness-research.md](studies/2026-10-10-harnez-tui-interactive-harness-research.md) | `harnez tui` interactive chat interface design, harness forwarding, subscription routing, and TUI interaction patterns. |
| [studies/2026-10-20-harnez-server-durable-research.md](studies/2026-10-20-harnez-server-durable-research.md) | Harnez Server: Pi Durable and Pi Pocket Research |
| [studies/2026-10-20-two-agent-lean-sprint-usage-client-server.md](studies/2026-10-20-two-agent-lean-sprint-usage-client-server.md) | Two-Agent Lean Sprint: usage client-server split (828-830) |
| [studies/2026-10-21-dbos-sqlite-storage-research.md](studies/2026-10-21-dbos-sqlite-storage-research.md) | DBOS Go + SQLite as Harnez storage — issue 841 M1 |
| [studies/2026-10-21-ticket-hygiene-argon.md](studies/2026-10-21-ticket-hygiene-argon.md) | Research report (argon:low) on ticket hygiene at ~900 tickets: status tiers, directory splits, and pre-flight duplicate promotion |
| [studies/2026-10-21-ticket-hygiene-decision.md](studies/2026-10-21-ticket-hygiene-decision.md) | Ticket Hygiene: Decision Matrix (issue 842) |
| [studies/2026-10-21-ticket-hygiene-opus.md](studies/2026-10-21-ticket-hygiene-opus.md) | read-only research; three solutions within the file-based `issues/*.md` tracker. No code. |
| [studies/2026-10-21-ticket-hygiene-sol.md](studies/2026-10-21-ticket-hygiene-sol.md) | Ticket hygiene: three file-based approaches (sol) |
| [studies/2026-10-21-two-agent-lean-sprint-usage-freshness.md](studies/2026-10-21-two-agent-lean-sprint-usage-freshness.md) | Two-Agent Lean Sprint: usage freshness (issue 839) |
| [studies/2026-10-22-generic-init-repo-yaml-story.md](studies/2026-10-22-generic-init-repo-yaml-story.md) | Generic init: from "any issues/ folder" to `.harnez/repo.yaml` |
| [studies/2026-10-22-two-agent-lean-sprint-bug-hunt.md](studies/2026-10-22-two-agent-lean-sprint-bug-hunt.md) | Two-agent lean sprint: P1/P2 bug hunt (2026-10-22) |
| [studies/2026-10-22-two-agent-lean-sprint-generated-file-markers.md](studies/2026-10-22-two-agent-lean-sprint-generated-file-markers.md) | Two-Agent Lean Sprint: generated-file markers and merge driver (issue 847) |
| [studies/2026-10-22-two-agent-lean-sprint-repo-config.md](studies/2026-10-22-two-agent-lean-sprint-repo-config.md) | Two-agent lean sprint: per-repo config (854) |
| [studies/2026-10-22-two-agent-lean-sprint-ticket-hygiene.md](studies/2026-10-22-two-agent-lean-sprint-ticket-hygiene.md) | Two-Agent Lean Sprint: ticket hygiene (issue 843) |
| [studies/2026-10-23-openai-codex-weekly-quota-resets-and-telemetry-ingestion-study.md](studies/2026-10-23-openai-codex-weekly-quota-resets-and-telemetry-ingestion-study.md) | OpenAI Codex Weekly Quota Resets and Telemetry Ingestion Hypotheses |
| [studies/2026-10-23-session-retro-harnez-host-two-days.md](studies/2026-10-23-session-retro-harnez-host-two-days.md) | Session retro: harnez host session, 2026-10-21 to 2026-10-23 |
| [studies/2026-10-23-two-agent-lean-sprint-usage-never-hangs.md](studies/2026-10-23-two-agent-lean-sprint-usage-never-hangs.md) | Two-agent lean sprint: usage never hangs (issue 873) |
| [studies/2026-10-24-two-agent-lean-sprint-epic-894-vendor-mixed.md](studies/2026-10-24-two-agent-lean-sprint-epic-894-vendor-mixed.md) | Two-agent lean sprint: epic 894, vendor-mixed workers (2026-10-24) |
| [studies/2026-10-24-two-agent-lean-sprint-epic-910.md](studies/2026-10-24-two-agent-lean-sprint-epic-910.md) | Epic 910 — repo setup, tracker, tests and agent guidance (2026-10-24) |
| [studies/2026-10-24-two-agent-lean-sprint-p1-p2-sweep.md](studies/2026-10-24-two-agent-lean-sprint-p1-p2-sweep.md) | Two-agent lean sprint: P1/P2 sweep (2026-10-24) |
| [studies/2026-10-25-canary-model-access-discovery.md](studies/2026-10-25-canary-model-access-discovery.md) | Canary: model access discovery from claude, codex and agy (2026-10-25) |
| [studies/2026-10-25-epic-921-server-monitor-sprint.md](studies/2026-10-25-epic-921-server-monitor-sprint.md) | Epic 921 sprint: harnez server as monitor for local and remote AI hosts |
| [studies/2026-10-25-epic-939-host-workflow-guards.md](studies/2026-10-25-epic-939-host-workflow-guards.md) | Epic 939: host workflow guards (2026-10-25) |
| [studies/2026-10-25-four-days-of-epics-server-monitor-and-skills-story.md](studies/2026-10-25-four-days-of-epics-server-monitor-and-skills-story.md) | Four days of epics: server monitor, skills and a harness that checks itself |
| [studies/2026-10-25-session-retro-harnez-epics-910-911.md](studies/2026-10-25-session-retro-harnez-epics-910-911.md) | Session retro: harnez host session, 2026-10-23 to 2026-10-25 |
| [studies/2026-10-25-two-agent-lean-sprint-938-study-skill-split.md](studies/2026-10-25-two-agent-lean-sprint-938-study-skill-split.md) | Two-agent lean sprint 938: split a small study skill from story (2026-10-25) |
| [studies/2026-10-26-two-agent-lean-sprint-968-skill-and-tool-gating.md](studies/2026-10-26-two-agent-lean-sprint-968-skill-and-tool-gating.md) | Lean sprint 968: skill and tool gating |
| [studies/2026-10-27-codex-sol-terra-luna-comparison.md](studies/2026-10-27-codex-sol-terra-luna-comparison.md) | GPT-6.1 Sol, GPT-6.1 Terra and GPT-6 Luna comparison |
| [studies/2026-10-27-software-factory-pre-planning-and-tiered-subagents-986.md](studies/2026-10-27-software-factory-pre-planning-and-tiered-subagents-986.md) | Software factory pre-planning and tiered subagent allocation (Issue 986) |
| [studies/2026-10-27-two-agent-lean-sprint-973-haiku-tiers-and-compaction-spec.md](studies/2026-10-27-two-agent-lean-sprint-973-haiku-tiers-and-compaction-spec.md) | Two-agent lean sprint: 973, Haiku tiers and compaction spec defaults |
| [studies/2026-10-27-two-agent-lean-sprint-974-terra-onboarding.md](studies/2026-10-27-two-agent-lean-sprint-974-terra-onboarding.md) | Two-agent lean sprint: 974, GPT-6.1 Terra onboarding |
| [studies/2026-10-27-two-agent-lean-sprint-975-find-priority-column.md](studies/2026-10-27-two-agent-lean-sprint-975-find-priority-column.md) | Two-agent lean sprint: 975, Priority column in `harnez find issues` |
| [studies/2026-10-27-two-agent-lean-sprint-983-model-picks.md](studies/2026-10-27-two-agent-lean-sprint-983-model-picks.md) | Two-agent lean sprint: 983, model picks per role as the only source |
| [studies/2026-10-27-two-agent-lean-sprint-987-subagent-compaction.md](studies/2026-10-27-two-agent-lean-sprint-987-subagent-compaction.md) | Two-agent lean sprint: 987, subagent compaction for every provider |
| [studies/2026-10-28-argon-991-refinement-draft.md](studies/2026-10-28-argon-991-refinement-draft.md) | Argon refinement draft for 991 (pending owner go) |
| [studies/2026-10-29-job-qar35we3.md](studies/2026-10-29-job-qar35we3.md) | Job qar35we3 partial report (2026-10-29) |
| [studies/2026-10-29-two-agent-lean-sprint-1023-pi-small-window-compaction.md](studies/2026-10-29-two-agent-lean-sprint-1023-pi-small-window-compaction.md) | Lean sprint 1023: Pi compaction overrides for small-window models |
| [studies/2026-10-29-two-agent-lean-sprint-1029-signal-stops-provider-child.md](studies/2026-10-29-two-agent-lean-sprint-1029-signal-stops-provider-child.md) | Lean sprint 1029: a signal to agent start stops the provider child |
| [studies/2026-10-30-job-emh7ga4j.md](studies/2026-10-30-job-emh7ga4j.md) | Job emh7ga4j partial report (2026-10-30) |
| [studies/2026-10-30-job-zjs57ohd.md](studies/2026-10-30-job-zjs57ohd.md) | Job zjs57ohd partial report (2026-10-30) |
| [studies/2026-10-30-two-agent-lean-sprint-1037-pm-skill-auto-trigger.md](studies/2026-10-30-two-agent-lean-sprint-1037-pm-skill-auto-trigger.md) | Lean sprint 1036/1037: `/pm` skill, auto-trigger for focus and the sprint skills, searcher compaction |
| [studies/2026-10-30-two-agent-lean-sprint-1039-git-workflow-mode.md](studies/2026-10-30-two-agent-lean-sprint-1039-git-workflow-mode.md) | Lean Sprint 1039: Per-Repo Git Workflow Mode |
| [studies/2026-10-31-job-q5wp7x7h.md](studies/2026-10-31-job-q5wp7x7h.md) | Job q5wp7x7h partial report (2026-10-31) |
| [studies/2026-10-31-session-retro-plain-modes-time-overrides-lock-hygiene.md](studies/2026-10-31-session-retro-plain-modes-time-overrides-lock-hygiene.md) | 2026-10-31 Sprint Retrospective: Plain Context Modes, Time-Limited Overrides, Lock Hygiene, and Detached HEAD Protection |
| [studies/2026-11-01-two-agent-lean-sprint-1079-read-guard.md](studies/2026-11-01-two-agent-lean-sprint-1079-read-guard.md) | Lean sprint 1079: read guard message and spec threshold |
| [studies/2026-11-01-two-agent-lean-sprint-jules-resume-by-id.md](studies/2026-11-01-two-agent-lean-sprint-jules-resume-by-id.md) | Lean sprint 1092: resume a Jules session by ID |
| [studies/2026-11-02-two-agent-lean-sprint-jules-resume-reply.md](studies/2026-11-02-two-agent-lean-sprint-jules-resume-reply.md) | Lean sprint 1095: Jules resume waits for the real reply |
| [studies/2026-11-02-two-agent-lean-sprint-pr-wait.md](studies/2026-11-02-two-agent-lean-sprint-pr-wait.md) | Lean sprint 1096: `harnez pr wait` |
| [studies/2026-11-02-two-agent-lean-sprint-ticket-number-collisions.md](studies/2026-11-02-two-agent-lean-sprint-ticket-number-collisions.md) | Lean sprint 1099: ticket numbers claimed by open PRs |
| [studies/2026-11-06-deinvest-candidates.md](studies/2026-11-06-deinvest-candidates.md) | Deinvest candidates from the Jules backlog cleanup (for owner confirmation) |
| [studies/2026-11-06-jules-backlog-cleanup.md](studies/2026-11-06-jules-backlog-cleanup.md) | Jules backlog cleanup, 2026-11-06 (living study) |
| [studies/2026-11-06-taia-background-selftest.md](studies/2026-11-06-taia-background-selftest.md) | Taia background self-test in Harnez |
| [studies/2026-11-06-taia-first-long-session.md](studies/2026-11-06-taia-first-long-session.md) | First longer Taia session in Harnez |
| [studies/2026-11-06-two-agent-lean-sprint-public-packages.md](studies/2026-11-06-two-agent-lean-sprint-public-packages.md) | Lean sprint 1177, 1173, 1138, 1139: public Go packages for taia, then small fixes |
| [studies/2026-11-06-two-agent-lean-sprint-usage-debug-frame.md](studies/2026-11-06-two-agent-lean-sprint-usage-debug-frame.md) | Lean sprint 1175: usage watch debug frame loses lines after a collector refresh |
| [studies/2026-11-09-forge-rough-edges-session.md](studies/2026-11-09-forge-rough-edges-session.md) | Forge rough edges, release v0.5.7, agent shell |
| [studies/2026-11-10-two-agent-lean-sprint-agent-dry-run.md](studies/2026-11-10-two-agent-lean-sprint-agent-dry-run.md) | Lean sprint 1208: agent start/resume --dry-run |
| [studies/2026-11-10-two-agent-lean-sprint-codex-unsupported-models.md](studies/2026-11-10-two-agent-lean-sprint-codex-unsupported-models.md) | Lean sprint 1019: Codex models unsupported for the account |
| [studies/2026-11-10-two-agent-lean-sprint-fable-model.md](studies/2026-11-10-two-agent-lean-sprint-fable-model.md) | Lean sprint 1204: add Claude Fable 5.2 (2026-11-10) |
| [studies/2026-11-10-two-agent-lean-sprint-issues-comment.md](studies/2026-11-10-two-agent-lean-sprint-issues-comment.md) | Lean sprint 1207: harnez issues comment via fj (2026-11-10) |
| [studies/2026-11-10-two-agent-lean-sprint-models-chart.md](studies/2026-11-10-two-agent-lean-sprint-models-chart.md) | Lean sprint 1211: `agent models --chart` cost vs capability |
| [studies/2026-11-10-two-agent-lean-sprint-official-model-names.md](studies/2026-11-10-two-agent-lean-sprint-official-model-names.md) | Lean sprint 1203: accept official model names (2026-11-10) |
| [studies/2026-11-10-two-agent-lean-sprint-push-main-unlock.md](studies/2026-11-10-two-agent-lean-sprint-push-main-unlock.md) | Lean sprint 1205: --push-main and /disable push-main unlock ticket commits (2026-11-10) |
| [studies/2026-11-10-two-agent-lean-sprint-stats-reply.md](studies/2026-11-10-two-agent-lean-sprint-stats-reply.md) | Lean sprint 971: stats stream always prints the final reply (2026-11-10) |
| [studies/2026-11-11-jules-final-sweep-story.md](studies/2026-11-11-jules-final-sweep-story.md) | Story: the last Jules sweep (2026-11-10/11) |
| [studies/2026-11-13-core-docs-trim-and-cleanup-skill.md](studies/2026-11-13-core-docs-trim-and-cleanup-skill.md) | Trimming the core agent docs and turning the run into a skill (2026-11-13) |
| [studies/2026-11-13-docs-trim-and-cleanup-skill-story.md](studies/2026-11-13-docs-trim-and-cleanup-skill-story.md) | Story: trimming the agent docs and making it a skill (2026-11-13) |
| [studies/2026-11-16-two-agent-lean-sprint-1181-session-isolation.md](studies/2026-11-16-two-agent-lean-sprint-1181-session-isolation.md) | Lean sprint 1181: isolate Harnez session state and constrain installation destinations (2026-11-16) |
| [studies/2026-11-16-two-agent-lean-sprint-forge-filing.md](studies/2026-11-16-two-agent-lean-sprint-forge-filing.md) | Lean sprint 1228, 1212, 1202: forge filing through harnez issues (2026-11-16) |
| [studies/2026-11-19-agy-native-swarm-vs-harnez-lean-sprint-cost-and-quality.md](studies/2026-11-19-agy-native-swarm-vs-harnez-lean-sprint-cost-and-quality.md) | Benchmark Study: AGY Native `/swarm` vs. Harnez `/lean-sprint` (`#1192`, `#1236`) |
| [studies/2026-11-19-session-isolation-forge-parity-and-quota-pack-story.md](studies/2026-11-19-session-isolation-forge-parity-and-quota-pack-story.md) | Story: session isolation, forge issue parity, and the taia-harnez sprint pack (2026-11-13 to 2026-11-19) |
| [studies/2026-11-19-two-agent-lean-sprint-1136-release-bump-infer.md](studies/2026-11-19-two-agent-lean-sprint-1136-release-bump-infer.md) | Two-Agent Lean Sprint: 1136 — `harnez release` Bump-Size Inference & Missing Build/Spec Warnings |
| [studies/2026-11-19-two-agent-lean-sprint-1196-forge-similar-gate.md](studies/2026-11-19-two-agent-lean-sprint-1196-forge-similar-gate.md) | Two-Agent Lean Sprint: 1196 — Forge `find issues similar` & `issues new` Duplicate Gate |
| [studies/2026-11-19-two-agent-lean-sprint-1206-agit-pull-ergonomics.md](studies/2026-11-19-two-agent-lean-sprint-1206-agit-pull-ergonomics.md) | Two-Agent Lean Sprint: 1206 — AGit `git pull` Ergonomics & Push-to-Main Policy |
| [studies/2026-11-19-two-agent-lean-sprint-1237-forge-friction.md](studies/2026-11-19-two-agent-lean-sprint-1237-forge-friction.md) | Two-Agent Lean Sprint: 1237 — Forge-Tracker Friction (Private Search, `find next`, Label Warnings) |
| [studies/2026-11-19-two-agent-lean-sprint-1243-neon-costs.md](studies/2026-11-19-two-agent-lean-sprint-1243-neon-costs.md) | Two-Agent Lean Sprint: 1243 — Onboard Gemini 4 Neon & Update Costs/Tiers (FrontierCode 2.0) |
| [studies/2026-11-19-two-agent-lean-sprint-771-exec-truncation.md](studies/2026-11-19-two-agent-lean-sprint-771-exec-truncation.md) | Two-Agent Lean Sprint: 771 — `harnez exec` Spill-File Output Truncation & `spec/exec.yaml` |
| [studies/2026-11-19-two-agent-lean-sprint-944-quota1-gotest.md](studies/2026-11-19-two-agent-lean-sprint-944-quota1-gotest.md) | Two-Agent Lean Sprint: 944 — Count Targeted & Coverage `go test` Runs Under Quota-1 |
| [studies/2026-11-21-headless-signal-assistant-one-day-build-story.md](studies/2026-11-21-headless-signal-assistant-one-day-build-story.md) | Story: one day of a headless Signal assistant building itself (2026-11-21) |
| [studies/2026-11-22-two-agent-lean-sprint-1045-index-drift.md](studies/2026-11-22-two-agent-lean-sprint-1045-index-drift.md) | Two-Agent Lean Sprint: 1045 — Generated Index Drift After Fast-Forward Pulls |
| [studies/2026-11-24-two-agent-lean-sprint-1275-1266-1270-headaches.md](studies/2026-11-24-two-agent-lean-sprint-1275-1266-1270-headaches.md) | Two-Agent Lean Sprint: Three Harnez Headaches (#1275, #1266, #1270/#1279) |
| [studies/2026-11-24-two-agent-lean-sprint-1283-landlock-fallback.md](studies/2026-11-24-two-agent-lean-sprint-1283-landlock-fallback.md) | Two-Agent Lean Sprint: #1283 — Landlock Fallback in `harnez exec --quota-1` |
| [studies/2026-11-26-two-agent-lean-sprint-1298-quota-off-spool-integration.md](studies/2026-11-26-two-agent-lean-sprint-1298-quota-off-spool-integration.md) | Two-Agent Lean Sprint: #1298 — Integrate fix/init-quota-off onto main |
| [studies/2026-11-26-two-agent-lean-sprint-1299-selfinstall-mtime.md](studies/2026-11-26-two-agent-lean-sprint-1299-selfinstall-mtime.md) | Two-Agent Lean Sprint: #1299 — selfinstall mtime-dependent test |
| [studies/2026-11-26-two-agent-lean-sprint-1301-claude-cost-inputs.md](studies/2026-11-26-two-agent-lean-sprint-1301-claude-cost-inputs.md) | Two-Agent Lean Sprint: #1301 — Claude cost inputs for usage analytics |
| [studies/2026-11-26-two-agent-lean-sprint-1302-claude-cost-report.md](studies/2026-11-26-two-agent-lean-sprint-1302-claude-cost-report.md) | Two-Agent Lean Sprint: #1302 — Claude cost report |
| [studies/2026-11-26-two-agent-lean-sprint-1303-claude-compaction-telemetry.md](studies/2026-11-26-two-agent-lean-sprint-1303-claude-compaction-telemetry.md) | Two-Agent Lean Sprint: #1303, Claude compaction telemetry |
| [studies/2026-11-26-two-agent-lean-sprint-1304-one-hook-entry-per-event.md](studies/2026-11-26-two-agent-lean-sprint-1304-one-hook-entry-per-event.md) | Two-Agent Lean Sprint: #1304, one hook entry per agent event |
| [studies/2026-11-27-claude-plan-subsidy-analytics-assessment.md](studies/2026-11-27-claude-plan-subsidy-analytics-assessment.md) | Claude plan-subsidy analytics: how well the six questions are answered now |
| [studies/2026-11-27-two-agent-lean-sprint-1264-claude-token-watchdog.md](studies/2026-11-27-two-agent-lean-sprint-1264-claude-token-watchdog.md) | Two-Agent Lean Sprint: #1264, token watchdog on every Claude turn |
| [studies/2026-11-27-two-agent-lean-sprint-1305-one-compaction-threshold.md](studies/2026-11-27-two-agent-lean-sprint-1305-one-compaction-threshold.md) | Lean sprint 1305: one compaction threshold per model, `--autocompact` on `harnez agent` |
| [studies/2026-11-27-two-agent-lean-sprint-1308-five-hour-session-share.md](studies/2026-11-27-two-agent-lean-sprint-1308-five-hour-session-share.md) | Lean sprint 1308: 5-hour share per session and a per-session factor below 1 weekly pp |
| [studies/2026-11-27-two-agent-lean-sprint-1309-extra-claude-config-dirs.md](studies/2026-11-27-two-agent-lean-sprint-1309-extra-claude-config-dirs.md) | Lean sprint 1309: usage reads Claude transcripts from extra config dirs (taia) |
| [studies/2026-11-27-two-agent-lean-sprint-1310-usage-board.md](studies/2026-11-27-two-agent-lean-sprint-1310-usage-board.md) | Lean sprint: 1310 collector usage board (then 1311) |
| [studies/2026-11-28-fleet-update-run-with-taia-workers.md](studies/2026-11-28-fleet-update-run-with-taia-workers.md) | Fleet update run with taia workers (2026-11-28) |
| [studies/2026-11-28-fleet-work-and-review-rounds.md](studies/2026-11-28-fleet-work-and-review-rounds.md) | Fleet work and review rounds (2026-11-28, afternoon) |
| [studies/AgentSendCommandStatus.md](studies/AgentSendCommandStatus.md) | Status Report: `harnez agent send` Command |
| [studies/CrossHarnessSubagentReport.md](studies/CrossHarnessSubagentReport.md) | Cross-Harness Subagent Dispatch Benchmark: Codex (Luna) vs. Claude Code (Haiku) |
| [studies/DevinCLIStudy.md](studies/DevinCLIStudy.md) | Devin CLI Feature Analysis, Binary Capabilities, and Harnez Comparison |
| [studies/FastJevCompation.md](studies/FastJevCompation.md) | Fast Jev Compaction (tamaratran/fast-jev-compaction) Study |
| [studies/GoRelease.md](studies/GoRelease.md) | Go Release Pipeline Proposal |
| [studies/JulesPeerFeedback.md](studies/JulesPeerFeedback.md) | Jules Through Harnez: Peer Feedback (2026-11-03) |
| [studies/MacOSContainerAMD.md](studies/MacOSContainerAMD.md) | macOS Containers on AMD KVM & Podman: Architecture, Quirks, and Diagnostic Guide |
| [studies/PureGoSound.md](studies/PureGoSound.md) | Pure-Go Audio Playback Assessment for CLI Notifications |
| [studies/Quota1Approach.md](studies/Quota1Approach.md) | Research Study: Quota-1 Guardrails for LLM Agent Loops |
| [studies/RTKShellWrapperHandling.md](studies/RTKShellWrapperHandling.md) | RTK: Shell-Wrapper and Pipe Handling in Command-Rewrite Hooks |
| [studies/TestSuiteSprintSession.md](studies/TestSuiteSprintSession.md) | Test-Suite Sprint Session (2026-10-23) |
| [studies/Worktrees.md](studies/Worktrees.md) | Worktrees — learnings & TODOs |
| [studies/scratch-devin-binary-analysis.md](studies/scratch-devin-binary-analysis.md) | Devin CLI binary analysis (scratch, issue 1063 M2) |
| [studies/scratch-devin-fusion-deep-dive.md](studies/scratch-devin-fusion-deep-dive.md) | Devin Fusion and Multi-Agent Logic: Deep Dive (scratch) |
| [studies/scratch-devin-web-research.md](studies/scratch-devin-web-research.md) | Devin CLI web research (scratch, issue #1063) |
<!-- harnez:end docs-studies-index -->

**`docs/feedback/`** — agentic retrospectives & harness feedback reports

| File | Topic |
|------|-------|
| [feedback/2026-09-24-lean-sprints-clean-agy-exec.md](feedback/2026-09-24-lean-sprints-clean-agy-exec.md) | Lean sprints 533/536/537/541/353: host diff review caught defects tests missed; shipped CPU regression; missed history check (agy hook vs shim); stop-too-late, probe side effects |
| [feedback/2026-09-15-podmac-extraction-and-live-verification.md](feedback/2026-09-15-podmac-extraction-and-live-verification.md) | Podmac extraction, live favicon verification, storage/mount boundaries, and missed physical-directory cleanup |
| [feedback/2026-08-18-agentic-extraction-blindspots-and-harness-gaps.md](feedback/2026-08-18-agentic-extraction-blindspots-and-harness-gaps.md) | Subagent domain extraction blindspots, wrapper traps, and proposed harnez features |
| [feedback/2026-08-19-orchestrated-subagents-process-hygiene-and-review-loops.md](feedback/2026-08-19-orchestrated-subagents-process-hygiene-and-review-loops.md) | Parallel advisors, sequential dev orchestration, background zombie hygiene, and pre-commit review gates |
| [feedback/2026-08-24-repo-assessment-and-managed-docs-effectiveness.md](feedback/2026-08-24-repo-assessment-and-managed-docs-effectiveness.md) | `harnez assess` delivery, token heuristics, managed docs effectiveness, and self-assessment findings |
| [feedback/2026-08-28-iterative-tui-tuning-and-empirical-verification.md](feedback/2026-08-28-iterative-tui-tuning-and-empirical-verification.md) | Iterative visual-tuning retrospective: empirical verification over guessing (taskset core-pinning test, subprocess timing), refusing to fabricate PCI ID data, reflecting back ambiguous scope, live-capturing `--watch` frames instead of trusting a build pass |
| [feedback/2026-08-28-subagent-handoff-responsiveness-and-load-memory.md](feedback/2026-08-28-subagent-handoff-responsiveness-and-load-memory.md) | Session follow-through: subagent handoff must keep the host responsive, Load panel RAM/VRAM/GTT decisions, one-line GPU memory follow-up, and remote Load telemetry cost model |
| [feedback/2026-08-29-harnez-release-engine-remote-prioritization-and-twin-quota.md](feedback/2026-08-29-harnez-release-engine-remote-prioritization-and-twin-quota.md) | Release engine & remote prioritization retrospective: passwordless minisign, Codeberg API releases enablement, URL-based priority cascade, and twin-quota alignment |
| [feedback/2026-08-29-statusline-mvp-cwd-trust-boundary-and-forge-token-fallback.md](feedback/2026-08-29-statusline-mvp-cwd-trust-boundary-and-forge-token-fallback.md) | Status-line cwd MVP retrospective: the directory-trust enforcement gap a doc convention can't close, and root-causing the `has_releases` 401 to `fj`'s `keys.json` token fallback instead of assuming env-var-only |
| [feedback/2026-09-01-time-gauge-ansi-padding-review.md](feedback/2026-09-01-time-gauge-ansi-padding-review.md) | Time-gauge ANSI styling retrospective: apply colors after label padding and test both raw SGR sequences and stripped geometry |
| [feedback/2026-09-22-component-system-design-doc-first.md](feedback/2026-09-22-component-system-design-doc-first.md) | Component system retro (489/490): doc before code for design tickets, MVP in a new package, removal passes expose ownership bugs (Codex hooks), session-env-dependent tests |
| [feedback/2026-09-22-lean-sprint-496-488-497.md](feedback/2026-09-22-lean-sprint-496-488-497.md) | Retro: luna:low lean sprint (496, 488, 497): assertion-hidden bug, interface change needs a higher tier, quota cost measured |
| [feedback/2026-10-02-usage-view-mode-parity.md](feedback/2026-10-02-usage-view-mode-parity.md) | Usage view-mode contract, one-shot/watch parity, short-terminal footer budgeting, and review-driven boundary tests (issue 678) |
| [feedback/2026-10-06-lean-sprints-cost-matrix-terra-apply-env.md](feedback/2026-10-06-lean-sprints-cost-matrix-terra-apply-env.md) | Lean sprints 711/715/717: host chart-zoom checks caught two misreads, Codex apply_patch crash, out-of-scope `harnez init`, apply env idempotency |
| [feedback/2026-10-06-helper-routing-skill-removal-and-codex-hooks.md](feedback/2026-10-06-helper-routing-skill-removal-and-codex-hooks.md) | Direct helper routing, removal of bundled skills and generated routes, Codex no-op hook contract, scoped verification, and proposed workflow improvements |

**`docs/proposed/`** — staging area for docs that may become copyable (no install mechanics yet).
