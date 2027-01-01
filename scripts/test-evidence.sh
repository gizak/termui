#!/usr/bin/env bash
# Exercise the same commit comparisons as CI, without depending on repo history.
set -euo pipefail
check="$PWD/scripts/check-evidence.sh"
tmp=$(mktemp -d "${TMPDIR:-/tmp}/termui-evidence.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q
commit() {
  git -c user.name=Test -c user.email=test@example.org commit --no-gpg-sign --allow-empty -qm "$1"
}
commit base
base=$(git rev-parse HEAD)

expect() {
  local expected=$1 title=$2 body=$3 actual
  if actual=$(PR_TITLE="$title" PR_BODY="$body" bash "$check" "$base" 2>&1); then
    actual=pass
  fi
  if [[ $actual != *"$expected"* ]]; then
    echo "$title: expected '$expected', got '$actual'" >&2
    exit 1
  fi
}

gif=docs/fixes/123/before_after.gif
repro=_repro/123/main.go
link="![comparison]($gif)"
expect pass 'chore: update CI' ''
expect 'link docs/fixes' 'fix: missing recording' ''
expect 'link docs/fixes' 'other title' '- [x] Bug fix: regression test'
expect '*_test.go' 'fix(widget): missing test' "$link"

mkdir -p docs/fixes/123 _repro/123
echo fixture > "$gif"
echo fixture > "$repro"
echo fixture > widget_test.go
git add widget_test.go
commit test
# Uncommitted files must not mask a dropped commit, even on a non-fix PR.
expect "$gif" 'docs: missing promised recording' "$link"
git add "$gif"
commit recording
expect pass 'docs: optional recording' "$link"
expect "$repro" 'fix: missing repro' "$link"
git add "$repro"
commit repro
expect pass 'fix(widget): complete evidence' "$link"
expect 'docs/fixes/456' 'fix: second recording missing' "$link docs/fixes/456/before_after.gif"
