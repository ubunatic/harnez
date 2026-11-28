#!/usr/bin/env bash
set -euo pipefail
# send.sh ROUND WORKER [REPO] [EXTRA]: render briefs/ROUND.txt and send it to WORKER.
# Placeholders: {ID} {REPO} {WORKER} {HUB}. The tag [ID] is recorded in map.txt so the
# worker's session file (and resume id) can be found later.
source "$(dirname "$0")/lib.sh"

round="${1:?Usage: send.sh ROUND WORKER [REPO] [EXTRA]}"
worker="${2:?Usage: send.sh ROUND WORKER [REPO] [EXTRA]}"
repo="${3:-${worker#upd-}}"
extra="${4:-}"
tpl="$FLEET_DIR/briefs/$round.txt"
test -f "$tpl" || fail "no brief $tpl"

id="$(printf '%s' "$round" | tr '[:lower:]' '[:upper:]')-$repo"
text=$(cat "$tpl")
text="${text//\{ID\}/$id}"
text="${text//\{REPO\}/$repo}"
text="${text//\{WORKER\}/$worker}"
text="${text//\{HUB\}/$FLEET_HUB}"
if test -n "$extra"
then text="$text
Extra: $extra"
fi

out=$(taia broker send "$worker" "[$id] $text" 2>&1) || fail "send to $worker failed: ${out%%$'\n'*}"
printf '%s\n' "${out:0:80}"
printf '%s %s\n' "$worker" "$id" >> "$FLEET_STATE/map.txt"
