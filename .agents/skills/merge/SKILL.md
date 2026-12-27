---
name: merge
description: >-
  Land the current changes in the termui repository (github.com/gizak/termui):
  commit the working tree to a topic branch, run the project's local checks,
  open a pull request, wait for every required CI check, and merge into the
  default branch (master) with a merge commit. Invoke this skill only when the
  user has explicitly requested merging — via Merge Change, /merge, or words
  like "land it" or "merge this" — never for review, preparation, running
  checks, or skill installation.
disable-model-invocation: true
metadata:
  delta-action: land
---

# merge — land changes in termui

Carry an explicit merge request through this repository's pull-request
workflow, ending with the changes merged into `origin/master`.

The user's explicit request that invoked this skill is the authority to
proceed: start the workflow immediately and do not re-ask whether to merge or
say that you are waiting for a merge request. Stop only for genuine blockers
(failed or stuck checks, missing authentication, ambiguous conflicts, unclear
scope) and then clearly report that the changes have **not** merged.

Repository rules enforced throughout (see AGENTS.md and CONTRIBUTING.md):
work happens on a topic branch; `master` is never pushed to directly; every
required check must pass before merging; merges are merge commits; after
merging, delete only that PR's branch.

## Merging an existing PR instead

If the merge request names an existing PR (number, URL, or branch) rather than
the current changes, check out that PR's branch (`gh pr checkout <n>`), apply
the same checks gating below (every required check green on the PR's current
head commit; no `BLOCKED`, `UNSTABLE`, or `DIRTY` merge state in
`gh pr view <n> --json mergeStateStatus`), merge with
`gh pr merge <n> --merge --delete-branch`, and confirm the result the same way
as step 7. Never bypass review requirements without an explicit user
instruction.

## 1. Prepare the branch and commits

- Inspect the current state: `git status --porcelain -b` and
  `git log --oneline -5`.
- If the checked-out branch is the default branch (`master`), create a topic
  branch named for the change — `fix/<topic>`, `feat/<topic>`, `docs/<topic>`,
  or `chore/<topic>`. If already on a suitable topic branch, keep it.
- Stage the files that belong to this change, including untracked ones it
  needs (tests, `_repro/<issue>/main.go`, `docs/fixes/` GIFs, changelog,
  docs). Leave unrelated local edits and generated junk unstaged. Never
  commit credentials or secret-bearing files.
- Commit with the `type: summary` convention (`fix:`, `feat:`, `docs:`,
  `chore:`, `refactor:` — see `git log`). Reference the issue in the body
  (`Fixes #123`) when there is one.

## 2. Local verification — all must pass before pushing

Run all four gates (AGENTS.md "Verify every change"; same steps as
`.github/workflows/ci.yml`):

```sh
gofmt -l .        # must print nothing
go vet ./...
go test ./...
make smoke        # scripts/smoke.sh: all examples in tmux; run even for library-only changes
```

- `./...` silently skips `_examples/`, `_test/`, and `_repro/`. If you touched
  files there, also run `go vet <file>` on each touched file (CI compiles every
  one; see the "Compile examples" step in `.github/workflows/ci.yml`).
- `make smoke` needs `tmux`. If tmux is missing, report the blocker and stop —
  do not push claiming green.
- Fix any failure and commit the fix before pushing; never push red.

## 3. Bug-fix artifacts (only when the change fixes a bug)

Skip for docs, chore, and refactor changes. Per AGENTS.md and CONTRIBUTING.md:

- A golden-buffer test covers the fix (house style, `widgets/list_test.go`) and
  passes — it already ran in `go test ./...`.
- `_repro/<issue>/main.go` exists: an `//go:build ignore` program with the
  exact recording command in its header comment.
- `docs/fixes/<issue>/before_after.gif` exists.
- View the GIF as an image. The bug must be visible on the BEFORE side and the
  fix on the AFTER side; a panic trace on the BEFORE side is good evidence. If
  this session cannot view images, report the GIF as "present but visually
  unverified" — never claim visual verification that did not happen. If the
  GIF shows the wrong thing, re-record it with `internal/cmd/beforeafter`
  using the command from the repro's header; never hand-edit a GIF.
- `CHANGELOG.md` has an entry under `## [Unreleased]` for user-visible
  changes, with `[#issue]` link references (Keep a Changelog style).

## 4. Push and open the PR

- Confirm the destination at run time:
  `gh repo view --json defaultBranchRef -q .defaultBranchRef`. It is `master`
  today (CONTRIBUTING.md's mention of `main` is stale); target the branch this
  command reports, not a hard-coded guess.
- Push: `git push -u origin <branch>`.
- Build the PR body from `.github/pull_request_template.md`: a `## Summary`
  (what and why, with `Fixes #123` when applicable) and the `## Checklist` with
  boxes ticked only for what was actually verified. Then:

  ```sh
  gh pr create --title "fix: summary" --body-file /tmp/pr-body.md --base <default-branch>
  ```

  The title follows the same `type: summary` convention as the commit.
- If PR creation fails for authentication or permission reasons, stop and
  report; do not work around the gate.

## 5. Wait for required checks — merge only on all green

- The required set comes from `.github/workflows/ci.yml`: nine "Build & test"
  matrix jobs (Linux, macOS, Windows × Go 1.19/stable), `gofmt`, and "Example
  smoke test (tmux)", plus any checks GitHub marks required.
- Right after opening the PR, checks may not be reported yet: re-run
  `gh pr checks <number>` after a minute until they appear, then wait with
  `gh pr checks <number> --watch` (non-interactive; exits non-zero if any
  check fails).
- Merge only when every required check has concluded successfully on this
  PR's head commit. Pending, failing, missing, or unverifiable checks ⇒ do
  not merge. Starting checks, assuming they will pass, or seeing only some
  pass is not enough.
- If checks are still pending after roughly 30 minutes, stop and report the
  state with the PR's Actions link — the changes are not merged.
- A check that failed because of the change: fix it, commit, push; the checks
  restart; wait again. A failure that looks unrelated or like CI
  infrastructure: stop and report — do not guess or bypass.

## 6. Merge

- Verify merge rights once:
  `gh repo view --json viewerPermission -q .viewerPermission` must be `ADMIN`,
  `MAINTAIN`, or `WRITE`. AGENTS.md permits merging only with the maintainer's
  explicit go for that specific merge; the user's request that invoked this
  skill is that go. Without merge rights, stop and report.
- Merge with a merge commit, matching the repository's history (`git log`):

  ```sh
  gh pr merge <number> --merge --delete-branch
  ```

  `--delete-branch` removes exactly this PR's branch, remote and local, as
  AGENTS.md requires. Do not use `--squash` or `--rebase`.

## 7. Confirm the result

- `gh pr view <number> --json state,mergeCommit` reports `state: MERGED`.
- `git fetch origin` then `git log origin/master --oneline -3` shows the merge
  commit, with the PR number in its subject.
- Report: PR number, merge commit SHA, final check summary, branch deletion.
- If any step above stopped, report that the changes have **not** merged, the
  blocking reason, and the next concrete step.

## Conflicts

- If the branch conflicts with the default branch: `git fetch origin`, then
  `git merge origin/master` (or rebase) locally. Resolve automatically only
  when the intended result is clearly this change; keep unrelated work
  intact. Re-run the local gates in step 2 before pushing; the checks restart.
- Ambiguous conflicts, resolutions that would overwrite someone else's work,
  or destructive fixes: stop and ask, listing the conflicted files.

## Blockers

Stop and report — changes not merged — on any of: no or invalid `gh`
authentication (`gh auth status`), missing `tmux` for `make smoke`, failing
or stuck required checks, unresolved or ambiguous conflicts, missing merge
rights, or unclear/contradictory scope. Every stop names the blocker and the
next concrete step.
