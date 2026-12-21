#!/usr/bin/env bash
# build the four arm commits on Base with a temporary index; prints arm, commit, tree
set -euo pipefail
cd /home/ba/workspace/bjornstack/.claude/worktrees/agent-ad7e32668d4d4fe17
BASE=a3afb686d6e757c631a94844f269b7217700e460
T=$PWD/tmp/jc8k/build
I=evals/story-definition/prompts/bs-jc8k.1
SP=origin/spikes:2026-11-28/bs-09g
P=plugin/skills/story-definition
rm -rf "$T"; mkdir -p "$T/tool" "$T/g"
for f in guidance.py steps.json utc-computation-step2.md; do git show $SP/build/$f > "$T/tool/$f"; done
git diff --quiet $BASE -- strategies tenets
nix develop --no-warn-dirty -c python3 -I "$T/tool/guidance.py" . "$T/g"
for arm in front-tenets w narrow-1 narrow-2; do
  export GIT_INDEX_FILE="$T/index-$arm"
  git read-tree $BASE
  git rm -rq --cached $P/guidance $P/references $P/evals $P/DESIGN.md
  add() { git update-index --add --cacheinfo "100644,$(git hash-object -w "$2"),$1"; }
  case $arm in
    front-tenets) add $P/SKILL.md $I/front-tenets/SKILL.md ;;
    *) git show $SP/bs-09g.3-index-wording/variations/$arm/$P/SKILL.md > "$T/SKILL-$arm.md"
       add $P/SKILL.md "$T/SKILL-$arm.md" ;;
  esac
  case $arm in
    w) git show $BASE:$P/guidance/index.md > "$T/index-w.md"; add $P/guidance/index.md "$T/index-w.md" ;;
    narrow-*) add $P/guidance/index.md $I/$arm/index.md ;;
  esac
  while read -r f; do add "$P/guidance/$f" "$T/g/$f"; done < <(cd "$T/g" && find . -type f | sed 's|^\./||' | sort)
  tree=$(git write-tree)
  commit=$(git commit-tree "$tree" -p $BASE -m "Rebuild bs-09g.3 variation $arm on a3afb68")
  echo "$arm $commit $tree"
  unset GIT_INDEX_FILE
done
