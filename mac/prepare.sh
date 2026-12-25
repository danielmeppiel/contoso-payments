#!/bin/bash
# prepare.sh <new folder> <apmx commit> <factory commit> <base branch> <guard> <copilot>: all the run needs, in one folder.
# <guard> is the program that limits the run on a shared machine. <copilot> is the folder of Copilot 1.0.129
# as Copilot's own updater unpacks it, or the address of an npm registry, which gives 1.0.128. Starts no agent and reads no token.
set -eu
RUN=${1:?new folder}; APMX=${2:?apmx commit}; FACTORY=${3:?factory commit}; BASE=${4:?base branch}; GUARD=${5:?guard}; COPILOT=${6:?copilot 1.0.129 or a registry}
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
case "$COPILOT" in
https://*)
  npm install --no-fund --no-audit --registry "$COPILOT" --cache "$RUN/tmp/npm" --prefix "$RUN/copilot-cli" @github/copilot@1.0.128 ;;
*)
  grep -q '"version": "1.0.129"' "$COPILOT/package.json" || { echo "This is not Copilot 1.0.129."; exit 2; }
  mkdir -p "$RUN/copilot-cli/node_modules/.bin" "$RUN/copilot-cli/node_modules/copilot"
  # Only the program's own files, not the mark that the updater leaves.
  (cd "$COPILOT" && tar -cf - --exclude ./.extraction-complete .) | tar -xf - -C "$RUN/copilot-cli/node_modules/copilot"
  printf '#!/bin/bash\n# No agent of this run may search past sessions or code on GitHub: both would pass the network rule.\nexec node "%s" --excluded-tools=session_store_sql,lexical_code_search,semantic_code_search "$@"\n' "$RUN/copilot-cli/node_modules/copilot/index.js" > "$RUN/copilot-cli/node_modules/.bin/copilot"
  chmod 755 "$RUN/copilot-cli/node_modules/.bin/copilot"
  (cd "$RUN/copilot-cli/node_modules/copilot" && find . -type f -print0 | LC_ALL=C sort -z | xargs -0 shasum -a 256) > "$RUN/copilot-files.txt"
  echo "Copilot files: $(shasum -a 256 < "$RUN/copilot-files.txt" | cut -c1-64), $(wc -l < "$RUN/copilot-files.txt") files"
  ;;
esac
PATH="$RUN/copilot-cli/node_modules/.bin:$PATH" COPILOT_CACHE_HOME="$RUN/home/cache" COPILOT_AUTO_UPDATE=false copilot --version
printf 'danielmeppiel/contoso-payments/pence-factory#%s' "$FACTORY" > "$RUN/factory-ref"
cp "$HERE/../decisions/001-half-a-penny.md" "$RUN/team/decisions/"
cp "$HERE/start-member.sh" "$RUN/"
[ ! -f "$HERE/charter.md" ] || sed "s#RUN_FOLDER#$RUN#g; s#BASE_BRANCH#$BASE#g" "$HERE/charter.md" > "$RUN/team/charter.md"
"$RUN/venv/bin/apmx" --version; "$RUN/apm-backend/apm" --version | head -1
echo "Prepared: $RUN"
