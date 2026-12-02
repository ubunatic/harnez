# 1338 — Usage collector: agy auth backoff never arms on browser-login timeouts, and a background poll can open an interactive Google login

**Status**: Closed — done
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**: 082 (usage collector unit), 112 (agy auth backoff mitigation), 104 (agy `/usage` probe)

---

## 1. Problem & Motivation
The usage collector (`harnez server`) polls `agy -p "/usage"` every 5 minutes (`spec/usage.yaml:17`, `collector_cadence: 5m`). When the agy Google login has expired, each call starts the Google OAuth flow in a browser. On the owner's PC (harnez 0.5.11, Linux, user unit `harnez-agent-collector.service`) about 15 Firefox processes with `redirect_uri=antigravity.google/oauth-callback` in their cmdline piled up from 15:24, each "not responding". A background poll should never open an interactive login window.

Journal evidence (user unit, PID 306738), one line per poll, every ~5 min:
```
harnez server: provider agy fetch failed: provider: agy, command: "agy -p \"/usage\"", elapsed: 15.265s vs timeout: 2m0s, cause: unknown
```
(16:11:55 through 16:38:11, +01:00.)

**Why the existing auth backoff does not stop this.** The agy auth backoff (30 min) is armed only when the live call's output matches a known login-required phrase:
- `internal/usage/agy.go:476-482`: `if isAGYAuthRequired(out, err) { ... writeAGYAuthBackoff(...) }`.
- `internal/usage/agy.go:107-123`: `isAGYAuthRequired` checks only stdout and the exit error's stderr against `agyAuthRequiredPatterns`.
- `internal/usage/agy.go:89-105`: the pattern list ("login required", "please log in", ...).
- `internal/usage/agy.go:125-134`: `agyAuthBackoffCooldown = 30 * time.Minute`.

The OAuth flow prints none of those phrases. agy is instead killed by the 15 s command timeout (`internal/usage/agy.go:50` `agyUsageCmdTimeout = 15 * time.Second`; `runAGYUsageCmd` at `agy.go:63-70` uses `cmd.Output()`). The error has no auth text, so the backoff never arms. During the incident no backoff marker existed in `~/.harnez/agymeter/`.

**No way to turn the agy poll off.** Option search, with the source:
- `internal/usage/registry.go:400` registers the `agy` collector and `:403` the `agy-meter` collector, both unconditionally inside the function that calls `NewRegistry` at `registry.go:396`.
- The usage spec is compiled into the binary: `internal/usage/spec.go:16` (`usageSpecPath = "spec/usage.yaml"`), `embed.go:6` (`DefaultFS`). There is no runtime override.
- `harnez server` flags are only `--neus-index` and `--neus-repo` (`harnez server --help`).
- `provider_modes: {agy: disabled}` in `spec/agent.yaml:78` is read only by autocompact (`internal/subagent/agentspec.go:94`). The collector ignores it.
So the only way to stop the poll today is to stop the whole collector, which also silences codex and claude usage.

## 2. Technical Specification / Findings
- Failure log line: `internal/usage/registry.go:266` (`harnez server: provider %s fetch failed ... cause: ...`).
- Cadence and timeout come from the spec: `spec/usage.yaml:17` (`collector_cadence: 5m`) and `:25` (`collector_timeout: 2m`).
- The agy binary is resolved with `exec.LookPath` first, then `~/.local/bin`, `go/bin`, `.cargo/bin` (`internal/usage/lookup.go:10-22`).
- `agy.go:443-482` is the only place the backoff is written. It runs only inside the live-fetch branch (`client != nil`, cache stale).
- **The backoff marker cannot be written under the shipped unit.** `harnez-agent-collector.service` sets `ProtectHome=read-only`, and its `ReadWritePaths=` (`-%t/harnez -%S/harnez -%C/harnez -%h/.local/share/harnez`) does not include `~/.gemini/antigravity-cli`. The marker write therefore fails. Journal, 16:47:55 on the owner's PC (after the stub workaround was installed; `elapsed: 275ms`):
  ```
  harnez server: provider agy fetch failed: ... cause: agy -p "/usage" requires reauthentication (login required); cannot persist backoff: open /home/alfred/.gemini/antigravity-cli/harnez-agy-auth-backoff.json.tmp: read-only file system
  ```
  Consequence: even when the stub's login-required phrase matches, the 30-min backoff does not arm and the agy call repeats every 5 min. The fix must make the marker writable (step 1). A fix that only changes the arming condition would still fail here.
- Browser opening is not in harnez source. It is the agy CLI's OAuth flow, observed here via `xdg-open` and Firefox cmdlines. Mechanism **unverified** in source.
- Codex fails separately on the same host with `HTTP 401` (`provider codex fetch failed ... cause: HTTP 401`). Out of scope here; noted for follow-up.

Workaround applied on the owner's PC only (not in this repo): a systemd drop-in `~/.config/systemd/user/harnez-agent-collector.service.d/agy-stub.conf` puts a stub `agy` first on the collector's PATH. The stub prints `login required: ...` and exits 1, which matches `agyAuthRequiredPatterns` and arms the 30-min backoff without opening a browser. Remove it after an agy re-login or the fix below.

## 3. Implementation & Verification Plan
1. **Arm backoff on any live-fetch failure.** In `collectAGYWithHome` (`internal/usage/agy.go:476`), arm the backoff when the live call fails for any reason, including timeout and signal kill, not only on auth text. Keep the 30-min cooldown, moved to `spec/usage.yaml` with a schema entry (see `docs/Spec.md`; no Go-side default).
   1b. **Make the marker writable under the unit sandbox.** Choose one, owner decides:
   - (a) Add `-%h/.gemini/antigravity-cli` to the unit's `ReadWritePaths=` (in the shipped unit, not only the owner's drop-in). This widens write access to the agy config dir.
   - (b) Move the marker to a path the unit can already write (for example under `~/.local/share/harnez`, which is in `ReadWritePaths=`). This keeps the unit unchanged, but the marker must then be read from the new path by the interactive `harnez usage` too.
   Either way, the verify step below must show the marker file written with no `read-only file system` line in the journal.
2. **A background poll must not start an interactive login.** Canary first (`docs/Canary.md`): with an expired login under a scratch `HOME`/`PATH`, check whether the OAuth flow starts a browser at all and which agy flag or env var stops it. Only then choose the mechanism (non-interactive invocation, or skip live agy while login is needed). Do not run agy against the owner's real login.
3. **Per-provider kill switch.** Add a spec key (for example `providers.agy.live_fetch: false`) in `spec/usage.yaml` with its JSON schema (`spec/schemas/usage.schema.json`). The collector list built at `registry.go:396` skips the live `agy` collector when it is off; cached and `agy-meter` data still show.
4. **Tests.** In `internal/usage`, stub `runAGYUsageCmdFn` (`agy.go:55-56`) to return a timeout error with no auth text. Assert the backoff marker is written and the next poll does not exec. Assert the kill switch skips exec entirely.
5. **Verify.** `make test-q1` green, `make install`. On a host with an expired agy login, the journal shows the backoff armed after the first failure, and no new browser or Firefox process with the OAuth URL appears over 6 minutes of polling.
