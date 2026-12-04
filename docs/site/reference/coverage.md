---
title: What is documented and reviewed?
description: What is documented and reviewed?
audience: reference
status: stable
reviewedVersion: 0.3.0
lastReviewed: 2026-11-20
---

# What is documented and reviewed?

All 25 topics have an English and a German entry page. This is content coverage, not a claim that
every device, firmware or edge case has been fully tested.

## Read the evidence

| Evidence | Meaning | Limit |
| --- | --- | --- |
| Source review | Instructions checked against current code or operating rules | Not every variant has been run separately |
| Demo interface | Also illustrated by real screenshots from an isolated test installation | Synthetic data, no connected command station |
| Hardware verification | Only where a chapter explicitly identifies a concrete device test | Applies to that device and firmware |

All **150 handbook pictures (75 per language)** were recaptured on **20 November 2026** from the
**v0.3.0** application source, commit `b630d9f2a86c6118da21a98117462a68b926c755`. Separate local demos
use synthetic collections only. Their CV values are not factory settings. Search and command-station
replies are simulated only in the explicitly identified pictures. The version display comes from
the actual release and has not been replaced.
The [capture manifest](https://github.com/ichwars/RailKeeper/blob/main/docs/screenshot-sources.json)
records each file's language, capture timestamp, version, commit, dimensions and SHA256.
Pages show their version scope and editorial review date; their Git modification date is separate.

## Topics and evidence

<CoverageTable />

## Which practical workflows have additional evidence?

| Exercise | Actual evidence |
| --- | --- |
| [F0/F1/F3](../guide/vehicles/functions-walkthrough) | Actual local adoption, combined save, provenance and manual protection |
| [Restore](../administration/restore-exercise) | Real export, validation and restore with CVs/functions/image/maintenance; local authentication preserved; invalid version blocked |
| [Search and spare parts](../guide/vehicles/search-walkthrough) | Search with explicitly simulated replies; actual local TXT extraction |
| [Sets](../guide/vehicles/sets) and [workshop](../guide/accessories/workshop-exercise) | Shared set edit, real local stock transactions and maintenance completion |
| [Operating day](../guide/exhibition/practice) | Conflict dialog, corrected entry, saved lock and generated report |
| [Accounts and two-factor](../administration/account-security-example) | Separate Viewer account, role boundary, real TOTP activation and fresh sign-in |

All exercises use synthetic data. QR code and authenticator secret are masked during capture.
No actual backup or credentials are publicly downloadable.

## What remains open?

- CS3 compatibility uses documented response forms and fixtures; a complete project hardware acceptance is not established.
- Z21 and Intellibox 3 do not yet provide an ECoS-equivalent locomotive/CV import. The guide does not invent that capability.
- The decoder library retains explicit model, firmware and source gaps. A catalogue entry does not imply interpretation of every CV on that model.
- SMTP delivery to a separate test inbox is [verified separately](../administration/smtp-password-reset). Windows/Docker migrations, physical cameras/scanners and native printer/PDF dialogs are not accepted by this demo. Additional network-failure and restore scenarios need separate checks.

## Keeping it current

The topic list and evidence come from [docs/coverage.json](https://github.com/ichwars/RailKeeper/blob/main/docs/coverage.json).
Automated checks inventory routes, API areas, translation keys and configuration variables. They
verify language pairs, metadata, picture files and ownership by handbook topics. Runtime version,
stable documentation version, bilingual changelogs, release notes and every capture record must
also agree. Changed pictures require matching digests and capture evidence. Content accuracy
and hardware behaviour require separate review.

A workflow change updates its guide and both languages in the same pull request. In `docs`, `npm run check` runs tests, ownership checks and the site build. [Report a gap](https://github.com/ichwars/RailKeeper/discussions/categories/q-a).

[The compatibility table](command-station-compatibility) lists functions, evidence and pending physical tests per connection. Z21 has bounded known-address comparison; Intellibox 3 remains limited to testing and diagnostics.
