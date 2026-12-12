# Security Policy

## Reporting a Vulnerability

Please do **not** open a public issue or pull request for a security problem.

Use GitHub's private vulnerability reporting for this repository
(**Security → Advisories → Report a vulnerability**). If private reporting is
not enabled, contact the maintainer through the repository owner profile and
ask for a private channel before sharing details.

Include:

- A clear description of the issue
- Steps to reproduce, if applicable
- Potential impact and affected versions

An email contact will be published here once the maintainer provides one; this
is tracked as an outstanding owner decision rather than invented here.

## Supported Versions

| Version | Supported | Minimum Go |
|---|---|---|
| Unreleased `main` | Yes (development) | 1.26.12 |
| Tagged releases | None yet | — |
| Older releases | No | — |

Until the first tagged release exists, only the `main` branch is supported.
Each future release must state its supported Go version in this table and in
`go.mod`.

## Scope

This policy applies to:

- Public APIs and exported behavior
- Validation logic, safety guarantees, and concurrency controls
- Middleware, adapters, and reflection helpers

Issues caused by misuse outside documented guarantees are generally out of scope.

## Disclosure Process

Reported vulnerabilities will be reviewed and triaged as soon as possible.
If confirmed, a fix will be developed and released. Public disclosure may occur
after a fix is available.

## Responsible Disclosure

Please allow reasonable time for investigation and remediation before public
disclosure.
