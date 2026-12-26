# Contributing to termui

Thanks for helping improve termui. This document covers the local workflow and what
reviewers expect from a change. For usage questions, please open a GitHub issue with the
`question` label rather than a pull request.

## Project layout

| Path | Purpose |
|---|---|
| `*.go` (root) | Core: `Buffer`, `Block`, `Grid`, `Style`, events, and the terminal backend |
| `widgets/` | Built-in widgets (BarChart, List, Plot, Table, …) |
| `drawille/` | Braille canvas helpers used by `Canvas` |
| `_examples/` | Runnable examples, one `package main` per file. The leading underscore makes the go tool skip this directory |
| `_test/` | Manual test programs that need a real terminal |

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

make run-examples         # run every example in sequence
go run _examples/plot.go  # or a single one
```

Because `_examples/` is excluded from `./...`, CI compiles each example individually with
`go vet <file>`. Do the same locally when you touch an example.

### Running full-screen examples from a script or an agent

Examples take over the terminal, so they are awkward to drive from a non-interactive
shell. [Developing termui with Rex](docs/developing-with-rex.md) shows how to run an
example inside a Rex session, capture the rendered screen, send it keys, and confirm
it exited.

## Pull requests

1. **For anything larger than a bug fix, open an issue first.** Describe the problem and
   the proposed API so maintainers can agree on the shape before code exists. Large
   unannounced PRs tend to sit unreviewed.
2. **Add tests** for behaviour you add or fix. Golden-buffer tests (compare the `Buffer`
   a widget draws against an expected one) are the house style.
3. **Update `CHANGELOG.md`** under **Unreleased**, following
   [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
4. **Update examples** if they demonstrate the behaviour you changed.
5. Make sure `gofmt`, `go vet ./...`, and `go test ./...` pass. CI runs the same on
   Linux, macOS, and Windows, on the minimum supported Go and the latest release.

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
