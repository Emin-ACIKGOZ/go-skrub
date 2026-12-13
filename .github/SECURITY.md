# Security Policy

## Reporting a Vulnerability

Please do **not** open a public issue or pull request for a security problem.

GitHub private vulnerability reporting is the **only intended reporting
channel, once enabled**. No security email address is published, because none
has been provided; do not treat an invented address as valid.

**Verified status on 2026-12-14: private vulnerability reporting is disabled
for this repository.** Enabling it and confirming that it is monitored is an
owner action and a release blocker.

When enabled:

1. Use **Security → Advisories → Report a vulnerability**.
2. Repository administrators/owner are notified when they watch the repository
   for **Security alerts** (or **All Activity**) and have email notifications
   enabled for watched repositories.
3. Include a clear description, reproduction steps, potential impact, and
   affected versions.

Until it is enabled, do not disclose details publicly. The release checklist in
`RELEASE.md` blocks the release on this setting.

## Supported Versions

| Version | Supported | Minimum Go |
|---|---|---|
| `0.1.x` | Yes, once `v0.1.0` is tagged (prepared) | 1.26.12 |
| `main` | Yes (development) | 1.26.12 |
| Older releases | No | — |

Until the `v0.1.0` tag exists, only the `main` branch is supported. The `0.1.x`
row describes the prepared first release, not an already-published version.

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
