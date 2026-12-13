# Release Checklist — v0.1.0

This document prepares the first release. It does **not** create a tag, publish a
release, or change remote settings.

## Version

**v0.1.0** — pre-1.0 API stability. The `Validate` target parameter was removed
in this release; definitions are setup-then-use; custom tags are intentionally
limited (see `MIGRATION_GUIDE.md`).

## Technical preconditions (completed on the branch)

- [x] Go 1.26.12 minimum, exact CI toolchain.
- [x] `go test ./...`
- [x] `go test -race ./...`
- [x] `go test -tags=parity ./...`
- [x] `go vet ./...`
- [x] `gofmt -l .` empty
- [x] `go mod verify`
- [x] `golangci-lint run --config .golangci.yml ./...` (0 issues)
- [x] `govulncheck ./...` (no reachable vulnerabilities)
- [x] Clean worktree; generated artifacts untracked.
- [x] CHANGELOG entry for `0.1.0`.

## Administrative preconditions (owner actions)

- [ ] **Enable GitHub private vulnerability reporting** and confirm it is
  monitored. Verified **disabled** on 2026-12-14 via the GitHub API; this
  repository has no tag/release yet, so the release checklist blocks on it.
- [ ] **Protect `main`** with the five required checks
  (`lint`, `test`, `race`, `parity`, `vuln`). Verified **unprotected** on
  2026-12-14; see `.github/BRANCH_PROTECTION.md`.
- [ ] Merge the reviewed branch via a pull request.
- [ ] Create an annotated `v0.1.0` tag and publish the release.
- [ ] Verify the Go module proxy serves `v0.1.0`.

## Known limitations in 0.1.0

- `Validate` takes bound rules only (`Validate(rule)`).
- Definitions are setup-then-use and not safe for concurrent modification.
- Custom tags are limited to string/int/slice fields or `dive`/`keys` sections;
  bare custom map tags and mixed/OR tags are rejected.
- Exhaustive one-test-per-finding regression expansion and full definition
  setter synchronization are deferred.
- Engine consolidation (stateless rules vs stateful chains) is intentionally
  not part of this release.
