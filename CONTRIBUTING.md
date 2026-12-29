# Contributing to termui

Thanks for helping improve termui. This document covers the local workflow and what
reviewers expect from a change. For usage questions, please open a GitHub issue with the
`question` label rather than a pull request.

Coding agents: [AGENTS.md](AGENTS.md) states this same workflow as hard rules — read it
before your first change.

## Project layout

| Path | Purpose |
|---|---|
| `*.go` (root) | Core: `Buffer`, `Block`, `Grid`, `Style`, events, and the terminal backend |
| `widgets/` | Built-in widgets (BarChart, List, Plot, Table, …) |
| `drawille/` | Braille canvas helpers used by `Canvas` |
| `_examples/` | Runnable examples, one `package main` per file. The leading underscore makes the go tool skip this directory |
| `_test/` | Manual test programs that need a real terminal |
| `_repro/<issue>/` | Reproduction programs for fixed bugs, used to record the GIFs under `docs/fixes/` |
| `docs/fixes/<issue>/` | BEFORE/AFTER recordings attached to bug-fix PRs |
| `scripts/` | Developer tooling; `smoke.sh` runs every example under tmux (also used by CI) |

## Development workflow

termui targets the Go version shipped by the current Debian **oldstable**. The `go`
directive in `go.mod` is the source of truth and is also the minimum version tested in
CI.

```sh
git clone git@github.com:gizak/termui.git
cd termui

go build ./...            # compile the library
go vet ./...              # static checks
go test ./...             # unit tests
gofmt -l .                # must print nothing

make run-examples         # run every example in sequence, by hand
go run _examples/plot.go  # or a single one
make smoke                # run every example headlessly and check it renders and exits cleanly
```

Because `_examples/` is excluded from `./...`, CI compiles each example individually with
`go vet <file>` and then smoke-tests each one in tmux (below). Do the same locally when you
touch an example.

### Running full-screen examples from a script or an agent

Examples take over the terminal, so they are awkward to drive from a non-interactive
shell. They run fine inside tmux, which is also how CI exercises them:

```sh
tmux -L termui-dev new-session -d -s termui -x 120 -y 40 'go run _examples/demo.go'
tmux -L termui-dev capture-pane -p -t termui     # what was rendered
tmux -L termui-dev send-keys -t termui q         # every example exits on q (or Ctrl-C)
```

The session closes by itself when the example exits. `scripts/smoke.sh` automates this
for every example: it builds each one, runs it in a tmux pane, checks that the expected
text was rendered, sends `q`, and checks the exit status. Run it with `make smoke`; CI
runs the same script on PRs and pushes to `master`.

If you use Rex instead of tmux, [Developing termui with Rex](docs/developing-with-rex.md)
is the equivalent loop.

## Pull requests

1. **For anything larger than a bug fix, open an issue first.** Describe the problem and
   the proposed API so maintainers can agree on the shape before code exists. Large
   unannounced PRs tend to sit unreviewed.
2. **Add tests** for behaviour you add or fix. For widget output, compare the `Buffer`
   a widget draws against an expected one. Show that the test fails on `master` and
   passes on your branch.
3. **Update `CHANGELOG.md`** for user-visible changes under **Unreleased**, with
   `[#issue]` link references following [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
4. **Update examples** if they demonstrate the behaviour you changed.
5. `gofmt -l .` must print nothing. Run `go vet ./...`, `go test ./...` and `make smoke`
   for every change. Run `go vet <file>` on each changed Go file under `_examples/`,
   `_test/` and `_repro/`, which `./...` skips.
6. **Bug fixes come with a test, repro and recording.** Use a `fix:` or `fix(scope):`
   PR title. Include a golden-buffer test (see `widgets/list_test.go`), a standalone
   `_repro/<issue>/main.go` and `docs/fixes/<issue>/before_after.gif`. Use the same
   repro source for both builds, copying it into a clean `master` worktree first:

   ```sh
   go build -o /tmp/before _repro/<issue>/main.go   # on master
   go build -o /tmp/after  _repro/<issue>/main.go   # on your branch
   go run ./internal/cmd/beforeafter -title "#<issue> what was wrong" \
       -label-before "BEFORE  master" -label-after "AFTER  fix" \
       -before /tmp/before -after /tmp/after -keys j,j,q -out docs/fixes/<issue>/before_after.gif
   ```

   Put the reproduction program in `_repro/<issue>/main.go` (an `//go:build ignore`
   program like the examples, with the exact recording command in its header) so a
   reviewer can regenerate the GIF. Watch it before pushing. Embed it in the PR with
   `![before and after](https://raw.githubusercontent.com/<owner>/<repo>/<commit-sha>/docs/fixes/<issue>/before_after.gif)`.
   Use a commit in the PR containing the recording so the link survives branch deletion.

   It runs both programs side by side in tmux, sends them the same keys, and renders the
   screens as an animated GIF. It needs tmux, ImageMagick and ffmpeg.

CI checks that recordings referenced in the PR exist in the proposed merge.
For `fix:` or `fix(scope):` titles or a checked **Bug fix** box, it also requires
a changed test and a matching repro. Reviewers still check that the test reproduces
the bug, the link works and the recording shows the fix.

Commit messages and PR titles follow a light `type: summary` convention (`feat:`, `fix:`, `docs:`,
`chore:`, `refactor:`), as seen in `git log`.

## Branches and merges

Branch from the latest `master`. Use one worktree per concurrent PR. Use `docs-…`
for documentation branches because the existing `docs` ref prevents `docs/…`.
Keep your branch current by merging `origin/master` rather than force-pushing a
replacement tree. Submit a PR; never push directly to `master`.

Maintainers: review the complete diff against the request, including evidence.
Require `CI passed` and all other required checks on the up-to-date candidate.
Merge only the reviewed head using a merge commit:

```sh
gh pr merge <number> --merge --match-head-commit <reviewed-sha>
```

If the candidate changes, review and test again. Verify the merge parents,
ancestry on `origin/master` and tree against the reviewed candidate before
deleting only that PR's branch.

### Enabling the GitHub ruleset

[`.github/master.ruleset.json`](.github/master.ruleset.json) is the GitHub
API configuration, not an automatically applied workflow. It requires an
up-to-date PR, resolved conversations, a merge commit and `CI passed` from
GitHub Actions (app `15368`), including for admins. It does not require a
second reviewer.

After the workflow lands and `CI passed` has succeeded, update open branches
from `master` so their PRs have the new check. An administrator can then
inspect existing rules, create this ruleset once and verify enforcement:

```sh
gh api repos/gizak/termui/rulesets
gh api --method POST repos/gizak/termui/rulesets --input .github/master.ruleset.json
gh api repos/gizak/termui/rules/branches/master
```

For an existing ruleset, compare its configuration first and update it by ID
with `PUT` instead of creating a duplicate. When adding mandatory jobs to
`ci.yml`, include them in `gate.needs`; keep the required check name stable.

## Releases

Releases are Git tags following [Semantic Versioning](https://semver.org/spec/v2.0.0.html); a new
major version gets a new module path (`/v3`, `/v4`, …) so that older majors stay
importable.

## License

By contributing, you agree that your contributions will be licensed under the MIT
License in `LICENSE`.
