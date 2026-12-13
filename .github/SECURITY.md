# Security Policy

## Reporting a Vulnerability

Please do **not** open a public issue or pull request for a security problem.

GitHub private vulnerability reporting is the preferred channel
(**Security → Advisories → Report a vulnerability**). **Verified status on
2026-12-14: private vulnerability reporting is disabled for this repository.**
Enabling it is an owner action and a release blocker; it must also be monitored.

Until it is enabled, do not disclose details publicly. Contact the maintainer
through the repository owner profile and ask for a private channel before
sharing details. No email address is published here because none has been
provided; do not treat an invented address as valid.

Include:

- A clear description of the issue
- Steps to reproduce, if applicable
- Potential impact and affected versions

## Supported Versions

| Version | Supported | Minimum Go |
|---|---|---|
| `0.1.x` | Yes, once `v0.1.0` is tagged (prepared) | 1.26.12 |
| `main` | Yes (development) | 1.26.12 |
| Older releases | No | — |

Until the `v0.1.0` tag exists, only the `main` branch is supported. The `0.1.x`
row describes the prepared first release, not an already-published version. Each release
must state its supported Go version here and in `go.mod`.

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
