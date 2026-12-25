#!/bin/bash
# start-member.sh <folder of the run>: start one apmx member, once, in the background.
# The folder was prepared by prepare.sh. The token file is read and deleted here; its value
# goes only into the variable that Copilot needs. Nothing prints it.
# Stop the run with: kill -INT -- -"$(cat <folder>/member.pid)"
set -u
unset COPILOT_GITHUB_TOKEN; COPILOT_GITHUB_TOKEN=
no() { echo "$1 Nothing was started."; exit 2; }
RUN=$(cd "${1:?folder of the run}" && pwd -P) || exit 2
FILE=$HOME/.apmx-run-token
PAGE=$RUN/team/members/api/member.md
GUARD=$(cat "$RUN/guard" 2>/dev/null)
case "$GUARD" in /*) ;; *) no "The guard needs a full path." ;; esac
[ -f "$GUARD" ] || no "The guard is missing."
[ -s "$RUN/factory-ref" ] || no "The factory is not named."
[ -f "$PAGE" ] || no "The page is missing."
[ ! -e "$RUN/started" ] || no "It was started before."
CHANGES=$(git -C "$RUN/work" status --porcelain) && [ -z "$CHANGES" ] || no "The worktree is missing or has changes."
mkdir -p "$RUN/home" "$RUN/go" "$RUN/tmp"
TOOLS="$RUN/copilot-cli/node_modules/.bin:$(cat "$RUN/tools")"
GOROOT=$(env -i PATH="$TOOLS:/usr/bin:/bin" HOME="$RUN/home" go env GOROOT) && [ -d "$GOROOT" ] || no "Go is missing."

# A new environment: nothing of the caller's reaches the member.
ENV=(PATH="$RUN/venv/bin:$TOOLS:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
  USER="$(id -un)" LANG=en_US.UTF-8 HOME="$RUN/home" TMPDIR="$RUN/tmp"
  COPILOT_CACHE_HOME="$RUN/home/cache" COPILOT_AUTO_UPDATE=false
  GOROOT="$GOROOT" GOCACHE="$RUN/go/cache" GOPATH="$RUN/go/path" GOMODCACHE="$RUN/go/mod" GOTOOLCHAIN=local
  GIT_AUTHOR_NAME=api GIT_AUTHOR_EMAIL=api@example.invalid GIT_COMMITTER_NAME=api GIT_COMMITTER_EMAIL=api@example.invalid
  APMX_APM_BACKEND="$RUN/apm-backend/apm" GUARD="$GUARD" PAGE="$PAGE" FACTORY="$(cat "$RUN/factory-ref")")

# Try everything that can fail without the token first: the tools, the factory and the page.
rm -rf "$RUN/tmp/plan"; mkdir "$RUN/tmp/plan" && git -C "$RUN/work" archive HEAD | tar -x -C "$RUN/tmp/plan" || no "The plan could not be tried."
(cd "$RUN/tmp/plan" && env -i "${ENV[@]}" /bin/bash -c '
  copilot --version && "$APMX_APM_BACKEND" --version && apmx --from "$FACTORY" --plan &&
  python -c "import sys, pathlib; from apmx.contracts.member import read_page; read_page(pathlib.Path(sys.argv[1]))" "$PAGE"
') > "$RUN/preflight.txt" 2>&1 < /dev/null || no "The preflight failed: see $RUN/preflight.txt."
rm -rf "$RUN/tmp/plan"
if pmset -g batt 2>/dev/null | grep -q "Battery Power"; then no "This Mac runs on its battery."; fi

[ -f "$FILE" ] && [ ! -L "$FILE" ] || no "There is no token file."
[ "$(stat -f '%Lp %Su' "$FILE")" = "600 $(id -un)" ] || no "The token file must be readable by its owner only."
mkdir "$RUN/started" 2>/dev/null || no "It was started before."
IFS= read -r COPILOT_GITHUB_TOKEN < "$FILE"
rm -f "$FILE"
[ -n "$COPILOT_GITHUB_TOKEN" ] && [ ! -e "$FILE" ] ||
  { rmdir "$RUN/started"; no "The token file was empty or could not be deleted."; }

cd "$RUN/work" || exit 2
exec 3< <(printf '%s' "$COPILOT_GITHUB_TOKEN"); unset COPILOT_GITHUB_TOKEN
set -m  # its own process group, which a Ctrl+C signal can reach
env -i "${ENV[@]}" /bin/bash -c '
  COPILOT_GITHUB_TOKEN=$(cat <&3); export COPILOT_GITHUB_TOKEN; exec 3<&-
  exec /bin/bash "$GUARD" env PR=5820 apmx --from "$FACTORY" --member "$PAGE" --model claude-opus-5.6 \
    --allow-host-access --allow-unproven-inputs
' > "$RUN/member-output.txt" 2>&1 < /dev/null &
PID=$!; disown; exec 3<&-
echo "$PID" > "$RUN/member.pid"
echo "Started. Process group $PID. Output: $RUN/member-output.txt"
