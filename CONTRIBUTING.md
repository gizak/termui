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
tmux new-session -d -s termui -x 120 -y 40 'go run _examples/demo.go'
tmux capture-pane -p -t termui     # what was rendered
tmux send-keys -t termui q         # every example exits on q (or Ctrl-C)
```

The session closes by itself when the example exits. `scripts/smoke.sh` automates this
for every example: it builds each one, runs it in a tmux pane, checks that the expected
text was rendered, sends `q`, and checks the exit status. Run it with `make smoke`; CI
runs the same script on every push.

If you use Rex instead of tmux, [Developing termui with Rex](docs/developing-with-rex.md)
is the equivalent loop.

## Pull requests

1. **For anything larger than a bug fix, open an issue first.** Describe the problem and
   the proposed API so maintainers can agree on the shape before code exists. Large
   unannounced PRs tend to sit unreviewed.
2. **Add tests** for behaviour you add or fix. Golden-buffer tests (compare the `Buffer`
   a widget draws against an expected one) are the house style.
3. **Update `CHANGELOG.md`** under **Unreleased**, following
   [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
4. **Update examples** if they demonstrate the behaviour you changed.
5. Make sure `gofmt`, `go vet ./...`, and `go test ./...` pass, and `make smoke` if you
   touched an example. CI runs the same on Linux, macOS, and Windows, on the minimum
   supported Go and the latest release.
6. **Bug fixes come with a test and a recording.** The test is a golden-buffer check of
   the widget's output (see `widgets/list_test.go` for the pattern). The recording is a
   BEFORE/AFTER GIF under `docs/fixes/<issue>.gif`, linked from the PR, produced with
   `internal/cmd/beforeafter`:

   ```sh
   go build -o /tmp/before _repro/<issue>/main.go   # on master
   go build -o /tmp/after  _repro/<issue>/main.go   # on your branch
   go run ./internal/cmd/beforeafter -title "#<issue> what was wrong" \
       -label-before "BEFORE  master" -label-after "AFTER  fix" \
       -before /tmp/before -after /tmp/after -keys j,j,q -out docs/fixes/<issue>/before_after.gif
   ```

   Put the reproduction program in `_repro/<issue>/main.go` (an `//go:build ignore`
   program like the examples, with the exact recording command in its header) so a
   reviewer can regenerate the GIF. An existing example works too when it shows the bug.

   It runs both programs side by side in tmux, sends them the same keys, and renders the
   screens as an animated GIF. It needs tmux, ImageMagick and ffmpeg.

Commit messages follow a light `type: summary` convention (`feat:`, `fix:`, `docs:`,
`chore:`, `refactor:`), as seen in `git log`.

## Branches and releases

`main` is the only long-lived branch and always holds the next release. Releases are
Git tags following [Semantic Versioning](https://semver.org/spec/v2.0.0.html); a new
major version gets a new module path (`/v3`, `/v4`, …) so that older majors stay
importable. Please branch from `main` for your work.

## License

By contributing, you agree that your contributions will be licensed under the MIT
License in `LICENSE`.
