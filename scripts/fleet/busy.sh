#!/usr/bin/env bash
set -euo pipefail
# busy.sh [NAME...]: print "NAME busy|idle|absent" for the given workers, or for every
# session the broker lists. Reads only /proc; sends nothing.
source "$(dirname "$0")/lib.sh"

names=("$@")
if test ${#names[@]} -eq 0
then mapfile -t names < <(taia broker sessions 2>/dev/null | awk '{print $1}')
fi

for name in "${names[@]}"
do pid=$(taia_pid "$name")
   if test -z "$pid"
   then printf '%s absent\n' "$name"
   elif is_busy "$pid"
   then printf '%s busy\n' "$name"
   else printf '%s idle\n' "$name"
   fi
done
