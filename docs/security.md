# Security

Manual security testing: [Strix pilot setup and operation (Deutsch / English)](strix-pilot.md).

RailKeeper is intended for local-first and small self-hosted installations. This document describes the implemented baseline and the remaining hardening work.

## Implemented

- no default credentials
- first-run setup gate
- Argon2id password hashing
- new passwords require at least 12 Unicode code points. Existing passwords are verified as stored.
- random session and CSRF tokens
- session token hashes stored in SQLite
- HTTP-only session cookie
- SameSite cookies
- current-user password change with automatic revocation of other sessions
- admin password resets revoke the affected user's active sessions
- public password reset keeps one reset record per account. While an unused link is valid, repeat
  requests keep that link and send no further email. New requests remove expired and orphaned records,
  and unknown addresses create no reset record. The audit log retains the latest 1,000 password reset
  request events. Successful resets and other audit actions are outside that limit.
- Password reset requests acknowledge valid input before waiting for account lookup, link issuance or
  SMTP. One worker handles up to 32 queued requests with a 15-second deadline per job. Requests that
  overflow the in-memory queue receive the same acknowledgement. Pending jobs are discarded on shutdown.
- optional secure cookies via `RAILKEEPER_COOKIE_SECURE=true`
- CSRF validation for API write requests
- role enforcement with Admin, Editor, Viewer and Messe roles
- Accounts with only the Messe role can read active symbols for the exhibition function picker. The server
  enforces that limit and denies access to the master-data management view and general inventory routes.
- admin-only user management for local accounts and role assignment
- admin-only session review and targeted local session revocation
- persistent rate limiting for login and setup attempts
- audit logs for setup, login, logout, password, session, user, vehicle and exhibition-list changes
- structured security event review in the settings area
- application backups exclude local users, roles, sessions, rate limits, audit logs, password hashes, app settings and user settings
- backup validation warns about ignored authentication and settings tables instead of importing them
- backup export stops if the uploads directory or an entry in it is a symbolic link, and file reads
  remain confined to the opened uploads directory
- configurable image and attachment upload size limits
- configurable allowed attachment extensions via `RAILKEEPER_ALLOWED_ATTACHMENT_EXTENSIONS`
- executable attachment extension blocklist
- server-side MIME detection for attachments
- filesystem media sources confined to the upload directory with `os.Root`, including symlink boundaries
- active image, thumbnail, attachment and CV-file paths checked before destructive backup restore;
  historical Windows separators are normalized only for reading, without changing stored path text
- Windows Standalone stores persistent data outside the replaceable program directory by default
- legacy Windows data migration uses verified manifests, SQLite-consistent snapshots, link and
  reparse-point rejection, atomic promotion, and an unchanged retained source
- different legacy and safe databases stop on a loopback-only static safety page before normal APIs,
  seeds, or schema migrations start
- pending migrations on existing databases require a validated private SQLite safety copy
- the Admin folder-opening API accepts no client path and is capability-gated to local Windows
  Standalone operation
- Windows release-package validation rejects data, upload, attachment, thumbnail, backup, and SQLite
  content in both the staged directory and final ZIP
- external article, image and document fetches require public HTTP(S) URLs and reject private, loopback, link-local, multicast and unspecified targets before redirects and TCP dial
- static asset cache separation from API responses
- security headers: `nosniff`, `same-origin` referrer policy, frame blocking, CSP and permissions policy with camera limited to same-origin barcode scanning while microphone and geolocation stay disabled

## Operational Notes

- Put RailKeeper behind HTTPS before setting `RAILKEEPER_COOKIE_SECURE=true`.
- Keep the `/data` directory private and backed up.
- Keep `%LOCALAPPDATA%\RailKeeper\data` private and backed up for Windows Standalone.
- Treat `safety-backups` as private production data. These copies include local authentication data
  and are not public diagnostics or substitutes for an external backup.
- An explicit `RAILKEEPER_DATA_DIR` inside a program folder or on removable media bypasses the safe
  Windows default and can be lost with that location.
- Do not expose the service directly to the internet without a reverse proxy and TLS.
- Article search fetches third-party pages and should be considered untrusted input; results are suggestions and require explicit user selection.

## Mandatory Invariants

- Every API route declares its server-side access role explicitly.
- Every state-changing API request remains CSRF-protected.
- Authorization changes include negative-path tests for unauthenticated and insufficient roles.
- External URLs use the shared safe-fetch path, including redirect and network-target validation.
- Filesystem paths derived from input remain confined to the configured data directory.
- Application backups continue to exclude users, credentials, sessions and other local auth data.
- Password changes and administrative resets revoke the affected sessions as documented.

## Automated Checks

- CodeQL analyzes Go and JavaScript/TypeScript changes.
- Dependabot monitors Go modules, npm, Docker and GitHub Actions dependencies.
- `govulncheck` and `npm audit` scan dependencies in dependency pull requests and on a schedule.
- The npm audit includes runtime and development dependencies for both the frontend and
  documentation. Manifest and lockfile changes in either project trigger the audit; a failure
  in either project fails the check, and both projects are still examined.
- Trivy scans the repository and runtime Docker image. Pull requests build and scan the image
  locally without publishing it; pushes to `main` and release tags publish and scan the image.
- `golangci-lint`, backend tests, frontend tests and the frontend production build gate changes.

Security findings must be reported privately as described in the repository-level
[`SECURITY.md`](../SECURITY.md).

## Open Hardening Work

- optional public read-only vehicle pages with explicit per-item enablement
