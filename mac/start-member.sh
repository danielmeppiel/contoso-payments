#!/bin/bash
# start-member.sh <folder of the run>: start one apmx member, once, in the background.
# The folder was prepared by prepare.sh. The token file is read and deleted here; its value
# goes only into the variable that Copilot needs. Nothing prints it.
set -u
RUN=$(cd "${1:?folder of the run}" && pwd -P) || exit 2
FILE=$HOME/.apmx-run-token
GUARD=$(cat "$RUN/guard") && [ -f "$GUARD" ] || { echo "No guard. Nothing was started."; exit 2; }
[ -f "$RUN/team/members/api/member.md" ] || { echo "The page is missing. Nothing was started."; exit 2; }
[ ! -e "$RUN/member.pid" ] || { echo "It was started before."; exit 2; }
mkdir -p "$RUN/home" "$RUN/go" "$RUN/tmp"
TOOLS="$RUN/copilot-cli/node_modules/.bin:$(cat "$RUN/tools")"
GOROOT=$(env -i PATH="$TOOLS:/usr/bin:/bin" HOME="$RUN/home" go env GOROOT) && [ -d "$GOROOT" ] || { echo "Go is missing. Nothing was started."; exit 2; }
cd "$RUN/work" || exit 2
# Everything else is in place, so the token is read last.
[ -f "$FILE" ] && [ ! -L "$FILE" ] || { echo "No token file. Nothing was started."; exit 3; }
[ "$(stat -f '%Lp %Su' "$FILE")" = "600 $(id -un)" ] || { echo "The token file must be readable by you only (chmod 600). Nothing was started."; exit 3; }
IFS= read -r COPILOT_GITHUB_TOKEN < "$FILE" || [ -n "$COPILOT_GITHUB_TOKEN" ]; rm -f "$FILE"
[ -n "$COPILOT_GITHUB_TOKEN" ] && [ ! -e "$FILE" ] || { echo "The token file was empty or could not be deleted. Nothing was started."; exit 3; }
# A new environment: nothing of the caller's reaches the member.
exec 3< <(printf '%s' "$COPILOT_GITHUB_TOKEN"); unset COPILOT_GITHUB_TOKEN
env -i PATH="$RUN/venv/bin:$TOOLS:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin" USER="$USER" LANG=en_US.UTF-8 \
  HOME="$RUN/home" TMPDIR="$RUN/tmp" COPILOT_CACHE_HOME="$RUN/home/cache" COPILOT_AUTO_UPDATE=false \
  GOROOT="$GOROOT" GOCACHE="$RUN/go/cache" GOPATH="$RUN/go/path" GOMODCACHE="$RUN/go/mod" GOTOOLCHAIN=local \
  GIT_AUTHOR_NAME=api GIT_AUTHOR_EMAIL=api@example.invalid GIT_COMMITTER_NAME=api GIT_COMMITTER_EMAIL=api@example.invalid \
  APMX_APM_BACKEND="$RUN/apm-backend/apm" GUARD="$GUARD" RUN="$RUN" FACTORY="$(cat "$RUN/factory-ref")" \
  /bin/bash -c '
    COPILOT_GITHUB_TOKEN=$(cat <&3); export COPILOT_GITHUB_TOKEN; exec 3<&-
    exec bash "$GUARD" env PR=5820 apmx --from "$FACTORY" --member "$RUN/team/members/api/member.md" \
      --allow-host-access --allow-unproven-inputs
  ' > "$RUN/member-output.txt" 2>&1 < /dev/null &
PID=$!; disown; exec 3<&-
echo "$PID" > "$RUN/member.pid"
echo "Started. Process $PID. Output: $RUN/member-output.txt"
