#!/usr/bin/env bash
set -euo pipefail
# watch.sh TAG REGEX [SECONDS]: wait until the session briefed with [TAG] writes an assistant
# line matching REGEX that was not printed before. Prints the new lines.
# Exit 0 on new lines, 1 on timeout, 2 when no session file has the tag.
source "$(dirname "$0")/lib.sh"

tag="${1:?Usage: watch.sh TAG REGEX [SECONDS]}"
re="${2:?Usage: watch.sh TAG REGEX [SECONDS]}"
end=$((SECONDS + ${3:-300}))
state="$FLEET_STATE/seen-$(printf '%s' "$tag" | tr -c 'A-Za-z0-9_-' _)"
touch "$state"
file=""

new_lines() {
   jq -r 'select(.type=="message" and .message.Role=="assistant") | .message.Content' "$1" 2>/dev/null |
   grep -aE -- "$re" |
   grep -axvFf "$state" || true
}

while test $SECONDS -lt $end
do if test -z "$file"
   then file=$(session_file "$tag" || true)
   fi
   if test -n "$file"
   then new=$(new_lines "$file")
        if test -n "$new"
        then printf '%s\n' "$new" | tee -a "$state"
             exit 0
        fi
   fi
   sleep 3
done
if test -z "$file"
then log "no session file with tag $tag"
     exit 2
fi
log "timeout ($file)"
exit 1
