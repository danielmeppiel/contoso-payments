#!/bin/bash
# prepare.sh <new folder> <apmx commit> <factory commit> <base branch> <guard>: all the run needs, in one folder.
# <guard> is the program that limits the run on a shared machine. Starts no agent and reads no token.
set -eu
RUN=${1:?new folder}; APMX=${2:?apmx commit}; FACTORY=${3:?factory commit}; BASE=${4:?base branch}; GUARD=${5:?guard}
HERE=$(cd "$(dirname "$0")" && pwd -P)
[ -e "$RUN" ] && { echo "The folder exists already."; exit 2; }
mkdir -p "$RUN/home" "$RUN/tmp" "$RUN/team/members/api/brief" "$RUN/team/decisions"
RUN=$(cd "$RUN" && pwd -P); chmod 700 "$RUN"
export HOME="$RUN/home" TMPDIR="$RUN/tmp" PIP_CACHE_DIR="$RUN/tmp/pip" PIP_DISABLE_PIP_VERSION_CHECK=1
git clone -q https://github.com/danielmeppiel/apmx "$RUN/apmx" && git -C "$RUN/apmx" checkout -q "$APMX"
/opt/homebrew/bin/python3 -m venv "$RUN/venv"
"$RUN/venv/bin/pip" install -q "$RUN/apmx"
(cd "$RUN/apmx" && "$RUN/venv/bin/python" scripts/release.py provision-apm --target macos-arm64 --output "$RUN/apm-backend")
# Only the base branch: the member finds neither the factory nor its checks in its clone.
git clone -q --single-branch -b "$BASE" https://github.com/danielmeppiel/contoso-payments "$RUN/shop"
git -C "$RUN/shop" worktree add -q "$RUN/work" -b milestone/api "origin/$BASE"
printf '%s' "$GUARD" > "$RUN/guard"
printf '%s:%s' "$(dirname "$(command -v node)")" "$(dirname "$(command -v go)")" > "$RUN/tools"
npm install --silent --no-fund --no-audit --cache "$RUN/tmp/npm" --prefix "$RUN/copilot-cli" @github/copilot@1.0.129
printf 'danielmeppiel/contoso-payments/pence-factory#%s' "$FACTORY" > "$RUN/factory-ref"
cp "$HERE/../decisions/001-half-a-penny.md" "$RUN/team/decisions/"
cp "$HERE/start-member.sh" "$RUN/"
[ ! -f "$HERE/charter.md" ] || sed "s#RUN_FOLDER#$RUN#g; s#BASE_BRANCH#$BASE#g" "$HERE/charter.md" > "$RUN/team/charter.md"
"$RUN/venv/bin/apmx" --version; "$RUN/apm-backend/apm" --version | head -1
echo "Prepared: $RUN"
