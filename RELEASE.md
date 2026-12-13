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
  monitored (watch **Security alerts** or **All Activity** with email
  notifications). Verified **disabled** on 2026-12-14 via the GitHub API; this
  blocks the release. No email contact is published.
- [ ] **Create a repository ruleset for `main`** with the five separate checks
  (`lint`, `test`, `race`, `parity`, `vuln`), require a pull request, require
  status checks to pass, require up-to-date branches and conversation
  resolution, block force pushes/deletions, and do not allow bypass. Do **not**
  require an approving review (single maintainer; GitHub disallows
  self-approval). Verified **unprotected** on 2026-12-14; see
  `.github/BRANCH_PROTECTION.md`.
- [ ] Re-verify private reporting and the `main` ruleset immediately before
  releasing.
- [ ] Merge the reviewed branch via a pull request.
- [ ] Create an **annotated** `v0.1.0` tag, push it (`git push origin v0.1.0`),
  and publish a GitHub release whose notes come from `CHANGELOG.md`.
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
