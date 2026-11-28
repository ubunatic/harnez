#!/usr/bin/env bash
set -euo pipefail
# launch.sh TITLE DRIVER MODEL REPO...: open one terminal with a splitty pane per repo, each
# running a fresh taia worker upd-<repo>, and wait until all are registered.
# Example: launch.sh "fleet 1" openai-codex terra:low uman harnez goself gokay
source "$(dirname "$0")/lib.sh"

title="${1:?Usage: launch.sh TITLE DRIVER MODEL REPO...}"
driver="${2:?Usage: launch.sh TITLE DRIVER MODEL REPO...}"
model="${3:?Usage: launch.sh TITLE DRIVER MODEL REPO...}"
shift 3
test $# -gt 0 || fail "no repos"

cmds=()
for repo in "$@"
do test -d "$FLEET_PROJECTS/$repo" || fail "no repo $FLEET_PROJECTS/$repo"
   if registered "upd-$repo"
   then fail "upd-$repo is already running"
   fi
   cmds+=("cd $FLEET_PROJECTS/$repo && taia --driver $driver --model $model -a +host --name upd-$repo")
done

joined=$(IFS=, && printf '%s' "${cmds[*]}")
setsid -f env -u SPLITTY -u SPLITTY_SOCK "$FLEET_TERM" --title "$title" --working-directory "$FLEET_PROJECTS" \
       -e splitty --panes "${#cmds[@]}" --cmd "$joined" >/dev/null 2>&1

for repo in "$@"
do if wait_registered "upd-$repo" 90
   then printf 'upd-%s registered\n' "$repo"
   else printf 'upd-%s NOT registered\n' "$repo"
   fi
done
