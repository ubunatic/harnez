# 1335 — Research: standard message board for fleet reports (IRC, Matrix, Zulip, Mattermost, ntfy, NATS)

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Research
**Related**: 1324 (fleet tooling, `fleet wait` board adapter), 1334 (fleeting skill), docs/FleetRun.md

---

## 1. Problem & Motivation

Fleet report lines travel today through the taia-hub forwarder: workers send one line to the
hub peer, the manager reads the hub log. That works, but it is taia-only, has no UI for the owner
to inspect the chatter, and cannot run on a remote server.

Owner direction (2026-11-28): the long-term report path is a **standard, already existing
message board** (IRC, Matrix, an OSS Slack-like chat ...) with a GUI or web UI, possibly remote,
needing very little taia or harnez code. Loose coupling: harnez, taia and uman each stay usable
alone; the board is reached through one small adapter (1324 `fleet wait`). **taia-hub stays
until this research ends in a recommendation and a passing canary.**

## 2. Technical Specification / Findings

Criteria:

1. Self-hosted, local first (one binary or one container on the owner's machine); remote later.
2. GUI or web UI where the owner reads rounds and report lines.
3. A CLI or bot API simple enough for a tiny adapter: post one line, read lines since a marker.
4. A channel or thread per round (or per fleet run).
5. Auth: per-worker or per-fleet tokens; no shared owner credentials in workers.
6. OSS license.
7. Reachable from bwrap/Landlock workers. TCP on localhost versus a Unix socket is a sandbox
   grant question: **owner decision**, not to be granted by a worker.

Candidates. **Every fact below is UNVERIFIED** (model knowledge, not checked against primary
sources; `web_fetch` was denied in the session that filed this ticket). The research step must
confirm each one from the project's own site, repo or license file, and record the URL.

- **IRC: ergo** (single Go binary, IRCv3, built-in history; MIT license — unverified) or
  **ngircd** (C, GPL — unverified), plus a web client such as The Lounge or gamja (unverified).
  The plain-text protocol makes the adapter a few lines (`PRIVMSG #round-x :line`). Reading
  history needs IRCv3 `chathistory` or a bot that logs (unverified for ngircd).
- **Matrix: conduwuit plus Element.** conduwuit may have been archived in 2025 with forks such as
  continuwuity carrying on (unverified; check before choosing). Rooms per round and threads fit;
  the client-server API is HTTP+JSON. Heavier client; E2EE adds setup a bot must handle.
- **Zulip:** topics per stream fit "thread per round" well; good REST and bot API; Apache-2.0
  (unverified). Server is heavy (Postgres, several services) for a local-first setup.
- **Mattermost:** Slack-like, REST API and incoming webhooks; Team Edition license terms need a
  check (unverified). Heavy for local use.
- **ntfy:** HTTP pub-sub with a web UI; posting is one `curl` (unverified); topics per round; no
  real threads; Apache-2.0/GPL dual (unverified). Very small adapter, weaker as a "board".
- **NATS:** message bus, not a board; no human UI by itself (unverified). Only a fit as transport
  under another UI.

Provisional leaning, to be confirmed or overturned by the research: **ergo plus a web client** for
local-first simplicity and the smallest adapter, with Zulip as the choice if threading and
search matter more than footprint.

## 3. Implementation & Verification Plan

Research steps:

1. For each candidate, verify license, install footprint, API for post and read-since, history
   retention, auth model and web UI from primary sources; record URLs. Mark anything not
   verified.
2. Score against the criteria above; write a recommendation into this ticket.
3. List the sandbox needs per candidate (localhost TCP port vs Unix socket path) as owner
   questions.

Canary plan (after the recommendation, before any adapter code):

1. Owner runs the chosen server locally outside the sandbox.
2. From a sandboxed worker, post one report line with the CLI or `curl`; from the manager, read
   it back since a marker. Record what grant, if any, the worker needed.
3. Open the web UI and confirm the owner can see the round channel or thread.
4. Pass = all three work without new code in taia or harnez. Then 1324 adds a second
   `fleet wait` board adapter next to the taia-hub log adapter; taia-hub retires only after a
   full fleet run on the board.

Owner questions: which candidate to canary first; localhost TCP versus a socket grant for workers.

## Decision 2026-11-28 (manager under /decide, owner asked for it)

- Canary candidate: **ergo (IRC) first**; a web client is optional. Zulip is the fallback if
  per-round threads prove necessary.
- The canary must verify every UNVERIFIED fact above from primary sources (record the URL)
  **before any adapter code** is written.
- **No new sandbox grant for workers**, neither localhost TCP nor a socket. Workers keep sending
  report lines over taia channels; only the host-side taia bridge plugin or the manager talks to
  the board. Canary step 2 changes accordingly: post from the manager or the host-side bridge,
  not from a sandboxed worker. The "localhost TCP vs socket" owner question is closed by this.
