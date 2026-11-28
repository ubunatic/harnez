#!/usr/bin/env bash
set -euo pipefail
# regroup.sh TITLE NAME...: move idle workers into one new splitty window, resuming each by its
# session id. Busy workers and workers without a recorded id are skipped.
source "$(dirname "$0")/lib.sh"

title="${1:?Usage: regroup.sh TITLE NAME...}"
shift
cmds=()
moved=()

wait_gone() {
   local pid="$1"
   local i
   for i in $(seq 1 15)
   do ps -p "$pid" >/dev/null || return 0
      sleep 1
   done
   return 1
}

for name in "$@"
do pid=$(taia_pid "$name")
   if test -z "$pid"
   then log "skip $name: not running"
        continue
   fi
   if is_busy "$pid"
   then log "skip $name: busy"
        continue
   fi
   args=$(tr '\0' ' ' < "/proc/$pid/cmdline" | sed 's/ $//')
   if ! grep -q -- '--resume ' <<< "$args"
   then if ! id=$(session_id "$name")
        then log "skip $name: no session id (not briefed by send.sh?)"
             continue
        fi
        args="$args --resume $id"
   fi
   cwd=$(readlink "/proc/$pid/cwd")
   kill -TERM "$pid"
   wait_gone "$pid" || log "warn: $name pid $pid still running"
   cmds+=("cd $cwd && $args")
   moved+=("$name")
done

if test ${#cmds[@]} -eq 0
then log "nothing to move"
     exit 0
fi

joined=$(IFS=, && printf '%s' "${cmds[*]}")
setsid -f env -u SPLITTY -u SPLITTY_SOCK "$FLEET_TERM" --title "$title" --working-directory "$FLEET_PROJECTS" \
       -e splitty --panes "${#cmds[@]}" --cmd "$joined" >/dev/null 2>&1

for name in "${moved[@]}"
do if wait_registered "$name" 90
   then printf '%s moved\n' "$name"
   else printf '%s NOT registered after move\n' "$name"
   fi
done
