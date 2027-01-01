---
name: merge
description: >-
  Land explicitly authorized termui changes or an existing PR through reviewed,
  SHA-pinned CI and a merge commit. Not for review, preparation, or testing.
disable-model-invocation: true
metadata:
  delta-action: land
---

# Merge into gizak/termui

Start only on the maintainer's explicit request to land **this change**.
That request is sufficient; do not ask again for the same scope. Green checks,
write access and a request for review are not authorization. Never push to the
default branch, bypass protection, or use `--admin`, squash or rebase merges.

## 1. Identify the change

Inspect `git status --porcelain -b`, `git log --oneline -5`, `git remote -v`
and `gh repo view gizak/termui --json defaultBranchRef,viewerPermission`.
Require `origin` to point to `gizak/termui`, authenticated `gh`, and `WRITE`,
`MAINTAIN` or `ADMIN`. Set `repo=gizak/termui` and `base` to the reported
default branch (currently `master`). Fetch `origin`.

- **Existing PR:** resolve its number into `pr` and go to step 3. Do not
  publish local changes or replace the contributor's branch.
- **Local changes:** use an isolated topic branch (`fix/…`, `feat/…`, `docs-…`,
  `chore/…`). Keep concurrent PRs in separate worktrees. Inspect the entire
  branch diff, stage only intended files, and commit as `type: summary` with
  issue references. Leave unrelated work and credentials untouched.

## 2. Verify and publish local changes

Follow [AGENTS.md](../../../AGENTS.md#verify-every-change) on the clean
committed tree. Require empty `gofmt -l .`, passing `go vet ./...`,
`go test ./...`, `make smoke` (requires tmux), and individual vet checks
for changed standalone programs. Verify step 3's evidence before pushing.
Fix failures and repeat; do not push red.

Push only the topic branch (`git push -u origin HEAD:refs/heads/<topic>`).
Use `.github/pull_request_template.md`, a `type: summary` title, `Fixes #…`
where applicable and SHA-pinned recording links. Check only verified boxes.
Create the PR with `gh pr create -R "$repo" --base "$base" --head <topic>
--title <title> --body-file <file>` and record its number in `pr`.

## 3. Freeze and review the candidate (both paths)

Read the PR's state, target, source, head SHA, title and body together:

```sh
gh pr view "$pr" -R "$repo" --json state,isDraft,baseRefName,baseRefOid,headRefName,headRefOid,isCrossRepository,title,body
```

Require an open, non-draft PR targeting `$base`. Record `headRefOid` as
`sha`, `baseRefOid` as `base_sha` and `headRefName` as `topic`. For a local
PR, require the published head to match the commit verified in step 2.

```sh
git fetch origin "$base" "refs/pull/$pr/head"
git rev-parse "origin/$base"
git merge-base --is-ancestor "$base_sha" "$sha"
git diff --stat "$base_sha" "$sha"
git diff "$base_sha" "$sha"
```

Require the fetched base to equal `base_sha` and the ancestry check to pass.
Review **every changed path and the actual diff** against the authorized
request, not the branch name or PR title. Account for missing files as well
as unexpected additions. Check out the exact SHA in an isolated clean
worktree for existing PRs and run the local checks from step 2 there.

- User-visible changes need `CHANGELOG.md` under **Unreleased** with issue links.
- Widget output needs a golden-buffer test: verify red on the base with the
  test applied, green on the candidate.
- Bug fixes require that test, `_repro/<issue>/main.go` with its recording
  command and `docs/fixes/<issue>/before_after.gif`. Verify the link resolves
  to the candidate's recording. Regenerate from the reviewed command and
  watch the comparison. A BEFORE panic is valid. If unable to verify, report
  the gap and stop. Re-record incorrect GIFs; never hand-edit them.

**Candidate changed?** Discard stale results. For a behind branch you own,
merge `origin/$base` on the topic branch, resolve only unambiguous conflicts,
repeat local verification and push normally. Never force-push a replacement
tree. Restart step 3 on any head or base change. For a fork needing updates,
ask its author. Stop for changed scope, ambiguous conflicts or unrelated work.

## 4. Wait for CI and merge the reviewed SHA

Wait with `gh pr checks "$pr" -R "$repo" --watch`. Allow time for checks to
appear. Inspect `gh pr checks "$pr" -R "$repo" --json workflow,event,name,state,link`:
require `CI passed` from the `CI` pull_request run in `SUCCESS`, plus success
for all other required checks. A missing, skipped, cancelled, failing or
unverifiable check is not approval. After about 30 minutes pending, report the
Actions link and stop. Fix attributable failures on your own branch and restart
verification; report infrastructure or contributor failures without bypassing.

Immediately re-read step 3's PR fields plus `mergeStateStatus`. Require
`CLEAN`, unchanged head, base, target, scope and evidence, and the same
maintainer authorization. If anything changed, repeat verification. Use the
**originally reviewed** SHA, never a fresh lookup as the merge argument:

```sh
gh pr merge "$pr" -R "$repo" --merge --match-head-commit "$sha"
```

## 5. Verify landing before cleanup

Even on a CLI error, query `gh pr view "$pr" -R "$repo" --json state,mergeCommit`
before retrying or reporting failure. If `MERGED`, record `mergeCommit.oid`
as `merge`. Require all of the following:

```sh
git fetch origin "$base"
test "$(git rev-parse "$merge^1")" = "$base_sha"
test "$(git rev-parse "$merge^2")" = "$sha"
git merge-base --is-ancestor "$merge" "origin/$base"
git diff --exit-code "$sha" "$merge" --
```

Since the candidate contained the current base, the merged tree must match
it exactly, including evidence. On mismatch, stop and report **merged,
verification failed**; do not retry, delete branches or revert automatically.

Delete only this PR's topic branch, never a fork, shared branch or a branch
with another open PR. Guard remote deletion against new commits:

```sh
git push --force-with-lease="refs/heads/$topic:$sha" origin --delete "$topic"
```

Verify remote absence with `git ls-remote --heads origin "refs/heads/$topic"`.
Remove a matching local branch only if safe with `git branch -d`; preserve
other worktrees and new commits. Cleanup failure is **merged, cleanup pending**.

Report the PR, reviewed SHA, merge SHA, check summary, verification and cleanup.
Report post-merge `gh run list -R "$repo" --event push --commit "$merge"`
separately. For any blocker, state the actual merge status (unknown if not
verifiable), reason and next step.
