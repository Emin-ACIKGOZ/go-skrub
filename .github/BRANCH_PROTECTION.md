# Branch protection requirements — `main`

These are the required settings for the first release. They are documentation
only; this branch does not change remote settings.

## Required status checks

| Context | Workflow job | Command |
|---|---|---|
| `lint` | `lint` | `golangci-lint run --config .golangci.yml ./...` |
| `test` | `test` | `go test ./...` (plus gofmt, vet, `go mod verify`) |
| `race` | `race` | `go test -race ./...` |
| `parity` | `parity` | `go test -tags=parity ./...` |
| `vuln` | `vuln` | `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...` |

## Recommended settings

- Require status checks to pass before merging.
- Require a pull request before merging.
- Require at least one approving review.
- Dismiss stale approvals when new commits are pushed.
- Require conversation resolution before merging.
- Require branches to be up to date before merging.
- Require linear history (optional, if the team wants it).
- Block force pushes and branch deletion.
- Do not allow bypass, including administrators.

## Current verified status (2026-12-14)

- `GET /repos/Emin-ACIKGOZ/go-skrub/branches/main/protection` → **404 Branch not protected**.
- `GET /repos/Emin-ACIKGOZ/go-skrub/rulesets` → **[]** (no rulesets).
- Private vulnerability reporting: **disabled** (`{"enabled":false}`).

All three status items above are owner actions. The release checklist in
`RELEASE.md` treats them as administrative release blockers, not code defects.
