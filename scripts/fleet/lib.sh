#!/usr/bin/env bash
set -euo pipefail
# Shared settings and helpers for the fleet scripts (docs/FleetRun.md). Source it, do not run it.
# Override any setting through the environment.

FLEET_PROJECTS="${FLEET_PROJECTS:-$HOME/projects}"
FLEET_HUB="${FLEET_HUB:-proj-manager}"
FLEET_STATE="${FLEET_STATE:-$HOME/.local/state/harnez-fleet}"
FLEET_TERM="${FLEET_TERM:-alacritty}"
FLEET_SESSIONS="${FLEET_SESSIONS:-$HOME/.local/share/taia/sessions}"
FLEET_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
mkdir -p "$FLEET_STATE"
unset SPLITTY SPLITTY_SOCK

fail() {
   printf 'ERROR: %s\n' "$*" >&2
   exit 1
}

log() {
   printf '%s\n' "$*" >&2
}

# taia_pid NAME: pid of the taia process started with --name NAME, empty if none.
taia_pid() {
   local name="$1"
   ps -eo pid,args |
   awk -v n="$name" '$2=="taia" { for (i = 3; i <= NF; i++) if ($i == "--name" && $(i+1) == n) { print $1; exit } }'
}

# descendants PID: comm of every descendant process.
descendants() {
   local child
   for child in $(ps -o pid= --ppid "$1")
   do ps -o comm= -p "$child"
      descendants "$child"
   done
}

# is_busy PID: true while any descendant is not a taia-* plugin (the driver runs under bwrap).
is_busy() {
   local comms
   comms=$(descendants "$1")
   test -n "$comms" || return 1
   grep -qv '^taia-' <<< "$comms"
}

# registered NAME: true when the broker lists NAME.
registered() {
   local list
   list=$(taia broker sessions 2>/dev/null || true)
   awk -v n="$1" '$1 == n {f = 1} END {exit !f}' <<< "$list"
}

# wait_registered NAME [SECONDS]
wait_registered() {
   local name="$1"
   local end=$((SECONDS + ${2:-60}))
   while test $SECONDS -lt $end
   do registered "$name" && return 0
      sleep 2
   done
   return 1
}

# session_file TAG: the session file whose user message starts with "[TAG]" (a brief).
session_file() {
   local tag="$1"
   local f
   for f in $(grep -alF -- "[$tag]" $(ls -t "$FLEET_SESSIONS"/*.jsonl | head -80) 2>/dev/null)
   do if jq -se --arg t "[$tag]" 'any(.[]; .type=="message" and .message.Role=="user"
            and (.message.Content | sub("^\\[channel message[^\n]*\n"; "") | startswith($t)))' "$f" >/dev/null 2>&1
      then printf '%s\n' "$f"
           return 0
      fi
   done
   return 1
}

# session_id NAME: resume id for worker NAME, from the first tag recorded for it in map.txt.
session_id() {
   local name="$1"
   local tag f
   tag=$(awk -v n="$name" '$1 == n {print $2; exit}' "$FLEET_STATE/map.txt" 2>/dev/null)
   test -n "$tag" || return 1
   f=$(session_file "$tag") || return 1
   basename "$f" .jsonl
}
