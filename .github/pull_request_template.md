<!-- Thank you for contributing! Please read CONTRIBUTING.md first. -->

## Summary

<!-- What does this PR change, and why? Link related issues with "Fixes #123".
     For bug fixes, use a fix: or fix(scope): title. -->

## Evidence

<!-- Describe the checks you ran. For widget changes, name the golden test and
     show red on master / green here. For bug fixes, embed the recording:
     ![before and after](https://raw.githubusercontent.com/<owner>/<repo>/<commit-sha>/docs/fixes/<issue>/before_after.gif) -->

## Checklist

- [ ] Tests added or updated where behaviour changed
- [ ] User-visible changes added to `CHANGELOG.md` under **Unreleased**
- [ ] Examples updated if an example demonstrates the changed behaviour
- [ ] Bug fix: regression test, `_repro/<issue>/main.go` with recording command, and verified `docs/fixes/<issue>/before_after.gif` linked above
- [ ] `gofmt -l .` is empty; `go vet ./...`, `go test ./...` and `make smoke` pass locally
- [ ] `go vet <file>` passes for changed programs under `_examples/`, `_test/` and `_repro/`
