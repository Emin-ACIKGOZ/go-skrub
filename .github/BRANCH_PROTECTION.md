# Branch protection requirements — `main`

These are the required settings for the first release. They are documentation
only; this branch does not change remote settings.

## Mechanism

Use a **repository ruleset** targeting `main` (Settings → Rules → Rulesets).
Rulesets support explicit bypass lists and avoid the single-classic-rule
limitation. The classic `/branches/main/protection` API is not used.

## Required status checks

| Context | Workflow job | Command |
|---|---|---|
| `lint` | `lint` | `golangci-lint run --config .golangci.yml ./...` |
| `test` | `test` | `go test ./...` (plus gofmt, vet, `go mod verify`) |
| `race` | `race` | `go test -race ./...` |
| `parity` | `parity` | `go test -tags=parity ./...` |
| `vuln` | `vuln` | `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...` |

Require all **five separate checks**. Do not collapse them into an aggregate
job; separate contexts show which verification failed.

## Approval policy

- Require a pull request before merging.
- **Do not require an approving review.** GitHub does not allow self-approval,
  and this is a single-maintainer repository. Independent review remains part of
  the project process, not a GitHub approval gate.
- Do not enable "dismiss stale approvals"; there are no required approvals.

## Recommended ruleset settings

- Require status checks to pass before merging.
- Require branches to be up to date before merging (strict).
- Require conversation resolution before merging (a pull-request rule option).
- Block force pushes.
- Restrict deletions.
- Leave the ruleset **bypass list empty** so the owner is subject to the same
  checks. (No approval is required, so this does not block a solo owner.)
- Linear history is **not** required; a reviewed merge commit is acceptable. If
  it is enabled later, use rebase/squash merges.

## Current verified status (2026-12-14)

- `GET /repos/Emin-ACIKGOZ/go-skrub/branches/main/protection` → **404 Branch not protected**.
- `GET /repos/Emin-ACIKGOZ/go-skrub/rulesets` → **[]** (no rulesets).
- Private vulnerability reporting: **disabled** (`{"enabled":false}`).

All three status items above are owner actions. Re-verify them immediately
before tagging; API observations can go stale. The release checklist in
`RELEASE.md` treats them as administrative release blockers, not code defects.
