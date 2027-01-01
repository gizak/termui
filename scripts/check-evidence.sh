#!/usr/bin/env bash
# Compare the committed candidate (default HEAD) with its base.
# PR_TITLE='fix: ...' PR_BODY='...' bash scripts/check-evidence.sh origin/master
set -euo pipefail

base=${1:?expected a base commit}
candidate=${2:-HEAD}
title=${PR_TITLE:?expected the PR title}
body=${PR_BODY?expected the PR body}
fix=false
fix_title='^fix(\([^)]+\))?!?:'
if [[ $title =~ $fix_title ]] ||
   grep -Eiq '^[[:space:]]*- \[x\] Bug fix:' <<< "$body"; then
  fix=true
fi

# Inspect the commit, not leftover files in a contributor's checkout.
require_file() {
  local mode type size
  read -r mode type _ size _ < <(git ls-tree -l "$candidate" -- "$1") &&
    [[ $mode == 100* && $type == blob && $size -gt 0 ]] && return 0
  echo "Missing or empty file in $candidate: $1" >&2
  exit 1
}

# Include optional recordings on non-fixes too. Only use numeric IDs from
# untrusted PR text to construct paths; never fetch a contributor-supplied URL.
recording='docs/fixes/([0-9]+)/before_after\.gif'
if $fix; then
  if [[ ! $body =~ $recording ]]; then
    echo 'Bug fix: link docs/fixes/<issue>/before_after.gif in the PR.' >&2
    exit 1
  fi
  tests=$(git diff --name-only --no-renames --diff-filter=AM "$base" "$candidate" -- '*_test.go' ':(exclude)_*/**')
  if [[ -z $tests ]]; then
    echo 'Bug fix: add or update a regression test (*_test.go).' >&2
    exit 1
  fi
fi

while [[ $body =~ $recording ]]; do
  gif=${BASH_REMATCH[0]}
  issue=${BASH_REMATCH[1]}
  body=${body#*"$gif"}
  require_file "$gif"
  if $fix; then
    require_file "_repro/$issue/main.go"
  fi
done
