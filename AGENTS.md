# AGENTS.md — rules for coding agents

Rules for coding agents working in this repository — human-directed or
autonomous. Human contributors: see [CONTRIBUTING.md](CONTRIBUTING.md); the
same quality bar applies to agent-authored PRs, and CI does not know the
difference.

termui is a full-screen TUI library: `go test` can verify widget math but not
what a user actually sees. These rules exist so that "it compiles" never
passes for "it works".

## Verify every change

Run the applicable checks locally before opening a PR. CI tests the proposed
merge; it cannot judge whether the regression test or recording proves the fix.

1. `gofmt -l .` must print nothing; `go vet ./...`; `go test ./...`.
2. **Golden-buffer test** for anything that changes widget output. House
   style: compare the `Buffer` a widget draws against an expected one (see
   `widgets/list_test.go`). The test must fail on `master` and pass on your
   branch — red/green, or it is not evidence.
3. **`make smoke`** — all examples run in tmux: each must render its
   expected text, quit on `q`, and exit 0. This is the exact script CI runs in
   the `Example smoke test (tmux)` job, so local green predicts CI green. Run
   it for library-only changes too; it has caught regressions unit tests
   missed.
4. **Bug fixes** additionally produce the repro and recording below.

`./...` skips `_examples/`, `_test/` and `_repro/`. Run `go vet <file>` on
each changed Go file there. CI checks these programs explicitly; preserve
their paths and build tags.

## Bug fixes come with a test, a repro, and a recording

Three artifacts, no exceptions:

- the golden-buffer test from rule 2,
- `_repro/<issue>/main.go` — an `//go:build ignore` program that reproduces
  the bug, with the exact recording command in its header comment,
- `docs/fixes/<issue>/before_after.gif`, linked from the PR description
  using the contributor's repository and commit SHA, not a branch name.

The GIF is recorded with `internal/cmd/beforeafter`, which runs both builds
side by side in tmux and drives them with the same keys:

```sh
go build -o /tmp/before _repro/<issue>/main.go   # build from master
go build -o /tmp/after  _repro/<issue>/main.go   # build from your branch
go run ./internal/cmd/beforeafter -title "#<issue> what was wrong" \
    -before /tmp/before -after /tmp/after -keys j,j,q \
    -out docs/fixes/<issue>/before_after.gif
```

Watch the GIF before pushing: the bug must be visible on the BEFORE side and
the fix on the AFTER side. A panic trace on the left is good evidence, not a
failed recording. Never hand-edit a GIF — re-record. Reviewers regenerate
evidence from the command in the repro header instead of trusting it.

## Driving a TUI headlessly

Examples take over the terminal, so drive them in tmux (or Rex, see
[docs/developing-with-rex.md](docs/developing-with-rex.md)):

```sh
tmux -L termui-dev new-session -d -s demo -x 120 -y 40 'go run _examples/demo.go'
tmux -L termui-dev capture-pane -p -t demo    # what was rendered
tmux -L termui-dev send-keys -t demo q        # every example exits on q
```

Always use a socket label (`-L`): it keeps a private server so you never touch
a human's own tmux sessions. `#{alternate_on}` is the "it is rendering"
signal; with `remain-on-exit on`, `#{pane_dead_status}` is the exit status.

## Process rules

- Use a separate worktree per concurrent PR and a topic branch (`fix/…`,
  `feat/…`, `docs-…`, `chore/…`). Never push to `master`.
- Open a PR following [CONTRIBUTING.md](CONTRIBUTING.md#pull-requests).
  Merge only with the maintainer's explicit go for that specific change.
  Follow the [merge skill](.agents/skills/merge/SKILL.md) for an authorized
  merge: review the exact diff, require `CI passed` and all other required
  checks, and pin the merge to the reviewed head SHA. Restart verification
  if the candidate changes.
- User-visible changes add a `CHANGELOG.md` entry under **Unreleased** with
  `[#issue]` link references.
- Examples must stay quit-able with `q`. If an example's on-screen title
  changes, update its expectation in `expected()` in `scripts/smoke.sh`.
- After merging a PR, delete only that PR's branch. Deleting extra branches
  closes their open PRs, and GitHub will not reopen them.
- No new module dependencies in `scripts/smoke.sh` or
  `internal/cmd/beforeafter`; they run in CI and on contributor machines.
- Commits follow a light `type: summary` convention (`fix:`, `docs:`, `chore:`),
  as in `git log`.
