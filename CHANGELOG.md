# Changelog

[Deutsch](CHANGELOG.de.md)

All notable changes to RailKeeper are documented in this file.

## [0.3.5] - 2026-12-28

This release includes the changes since the published v0.3.3 release. The v0.3.4 tag
records the first release attempt, which stopped at Windows qualification.

### Appearance and tables

- RailKeeper uses consistent font sizes, line heights and spacing across the app. Inventory
  metrics distinguish values and labels more clearly. The RailKeeper icon is back in the
  browser tab. [#504]
- **Settings > Appearance** lets you configure the background, accent and style separately for
  Light and Dark. System mode follows the operating system. Changes apply immediately to pages,
  dialogs and controls and are saved to the user profile. [#504]
- Tables share header, action-column and pagination controls. In inventory, **Actions** stays
  visible on the right while scrolling horizontally. The vertical scrollbar appears below the
  header on pointer interaction or focus without changing table width. Paginated lists offer
  15, 30, 50 or 100 items per page where supported. [#504]
- The three-dot menus for sets and individual vehicles support keyboard navigation. Escape
  closes the menu and returns focus to its button. [#504]
- Vehicle and set photos fill the card's image area with a centered crop within its rounded
  frame. Cards have consistent widths. Set cards show the same image as the inventory table.
  [#505]

### Vehicle sets and backups

- Shared attachments are available below the set image in **Edit set > Uploads**. Upload or
  drop files, set categories and notes, preview files and download them. Selected attachments
  can be downloaded as a ZIP or deleted after confirmation. Matching web documents can be saved
  as set attachments. [#503], [#504]
- Deleting the last vehicle in a set prompts a warning that RailKeeper will also remove the set
  and its attachments. [#504]
- SQLite migration 0089 adds the table for set attachments. Backup format 30 includes their
  metadata, file contents and set associations. Compatible older backups can still be restored.
  [#504]

### Dependencies and CI

- Windows data preservation tests recognize backup format 30 as supported. Regular CI
  runs the data preservation comparisons before release.
- The browser test opens read-only value history through the current inventory quick menu.

- Updated Lucide React to 1.96.0, Vite to 8.4.6 and the React plug-in for Vite to 6.4.0. [#506]
- Updated the GitHub Action used by the Go lint job to 10.0.0. The qualified Go linter remains
  at 2.14.0. [#507]
- Updated typescript-eslint to 8.77.0 in the separate frontend lint environment. [#508]

## [0.3.3] - 2026-12-22

### Sign-in, accounts and first-time setup

- Sign-in requires JSON and rejects foreign browser origins. Local operation and trusted reverse
  proxy deployments remain supported. [#489]
- TOTP enrollment verifies the current password before revealing the secret and again before
  activation. Enrollment attempts are limited. The first-admin setup code is masked on screen.
  Direct local Windows setup can still proceed without a code. [#490], [#491]
- New passwords require at least twelve Unicode code points during setup, account management,
  changes and recovery. Previously stored passwords remain usable. [#495]
- Password reset links sent by email use HTTPS. The public acknowledgement stays uniform. Account
  lookup, link issuance and delivery run in a bounded background queue with time limits. Local HTTP
  operation remains supported. [#475], [#494]
- An unused reset link remains valid per account until it expires or is used. Repeat requests during
  that time send no additional email. SQLite keeps at most one reset record per account and the
  latest 1,000 audit entries for reset requests. [#478], [#492]

### Inventory, exhibitions and file handling

- Messe-only accounts see active symbols in the function picker. The management view is restricted
  for these accounts. [#493]
- The function symbol generator limits SVG inputs to 64 KiB before parsing and rejects DTD
  declarations. [#477]
- The QR preview and print view display the code as an image. PNG and SVG downloads remain
  available. [#488]
- Vehicle images, set images and attachments restored from backups are served using server-detected
  file types. Unsuitable formats are offered as downloads. Previews are limited to suitable types.
  HTML attachments open in an isolated preview. [#486]
- Accessory imports and write operations for vehicle attachments, master data and command stations
  enforce JSON size limits before decoding. Most requests are limited to 64 KiB. Function symbol
  entries can use up to 5 MiB. [#479]

### Backup, exports and Windows migration

- Backup export confines file access to the uploads directory and rejects symbolic links. [#474]
- SQLite migrations and Windows legacy data migration keep file access within their designated
  directories. Linked scripts and redirected file or directory access are rejected, including
  staging and migration receipts. [#476]
- Export jobs enforce size, storage and concurrency limits per account and installation. Each export
  supports up to 20,000 records and 25 MiB. RailKeeper checks free disk space on supported systems
  and removes expired jobs and files after 30 days. [#480]
- Creating and running export jobs also have persistent per-account and installation-wide limits per
  rolling 60-second window. [#482]

### Command stations and external requests

- ECoS TCP replies and live data have line-length, count and total-size limits. RailKeeper closes
  connections that exceed the protocol limits. [#481]
- Article and media fetches validate the actual public HTTP(S) destination. Environment proxies are
  disabled for these fetches and shared address space is blocked. Command stations use validated
  private destinations and ports appropriate for their protocols. [#483], [#484]
- Set `RAILKEEPER_DIGITAL_CENTER_TARGETS` to restrict Z21, Intellibox 3, ECoS and CS3 to explicitly
  approved IP addresses and ports. Docker Compose forwards the setting. [#485]

### Runtime, dependencies and CI

- The Docker runtime uses a minimal shell-free image and an unprivileged user. The previously
  updated base image supplies certificates and time-zone data in a build stage. Native checks cover
  Linux AMD64 and ARM64. [#469], [#487]
- Documentation build dependencies were updated. CI repository checkouts stop retaining Git
  credentials by default. [#474]
- Go dependencies for cryptography, image processing and system calls were updated. The runtime
  cryptography library received a further update. [#470], [#497]
- Frontend dependencies for icons, types, compilation, bundling and browser simulation were updated.
  Resize tests simulate pointer capture to cover browser behaviour. [#471], [#498]
- The isolated frontend lint dependencies were updated in two steps. [#473], [#500]
- Pinned actions for code analysis, scan report uploads and publishing documentation artifacts were
  updated. [#472], [#499]
- The unused manual security test pilot, including its workflow, test environment, scripts and
  documentation, was removed. Historical local test artifacts remain excluded from Git and Docker
  builds. [#496]

## [0.3.2] - 2026-12-13

### Windows installer, updates, and migration

- RailKeeper for Windows x64 now has a per-user installer with official RailKeeper branding and
  a Start menu entry. Choose your default browser or a dedicated RailKeeper window powered by
  WebView2. German and English privacy information is included. If WebView2 Runtime is missing,
  Setup can install it from Microsoft after you agree. [#467], [#430], [#433], [#435]
- Setup detects existing data at the destination and suggests data folders from extracted ZIP
  releases. You can also select your old folder manually. Updates preserve data and launch mode,
  create a recovery copy before switching, and reject older installers. The in-app update display
  distinguishes installer and ZIP downloads. [#467]
- Windows uninstall keeps your data by default. You can separately remove default data, legacy
  RailKeeper WebView2 profiles, and recovery copies created by Setup. Manually stored backups and
  the shared WebView2 Runtime are retained. [#467]
- Closing the RailKeeper window shuts down the local server cleanly. Windows dialogs follow the
  system display language, and the first-launch dialog works in smaller desktop areas.
  [#429], [#430], [#459], [#438]

### First-time setup, inventory, and help

- First-time Windows setup accessed directly on the same PC can create the first administrator
  without a setup code. Network and proxy access still require the code. [#434]
- External spare-part lookups are off by default and have a separate opt-in in Settings.
  Local documents and sources remain available. [#432]
- Press Escape to close the mobile navigation and return focus to the menu button. The inventory
  filter now says “No maintenance due” to describe its results more accurately. [#461]
- The documentation adds checked examples for SMTP password recovery, bug reports, personal views,
  and club workflows. It clarifies the documented ESU and Uhlenbrock decoder sources.
  [#461], [#441], [#428]

### Security and distribution

- Go 1.27.5, SQLite 1.64.0, age 1.4.0, frontend libraries, and CI tools include the updates
  integrated since v0.3.0. The Alpine Docker runtime requires patched BusyBox and SSL packages.
  [#458], [#466]
- Encrypted bug-report contact supports both classic and hybrid age recipients. Existing keys
  remain usable. The direct deprecated OpenPGP dependency was removed. [#416], [#466]
- The release pipeline publishes the verified Windows installer with SHA-256 and build provenance.
  Authenticode signing is on hold. Docker images for Linux AMD64 and ARM64 include software bills
  of materials and build provenance. CI checks the upgrade and app-backup restore from the
  previous stable release. [#467], [#423], [#421], [#422]

## [0.3.1-beta.1] - 2026-11-30

### Changed

- The Windows ZIP starts RailKeeper in a dedicated WebView2 window via `Start RailKeeper.exe`.
  On first launch the starter displays the full privacy notice in German or English.
  The default browser remains available, including on PCs without WebView2.
  Closing the desktop window shuts down the local RailKeeper server.
- First-time setup accessed directly on the same Windows PC creates the first administrator
  without a code. The setup code still applies to network or proxy access.
- External spare-part lookups are off by default and can be enabled in Settings.
- The Windows ZIP includes version information, an application icon and third-party license
  texts. The release pipeline checks the native package, its SHA-256 checksum and provenance.
  Docker builds include software bills of materials and provenance.

### Verification

- CI verifies an upgrade from the last stable release and restores its original RailKeeper
  backup. Synthetic test files replace the deprecated OpenPGP fixture generator.

## [0.3.0] - 2026-11-20

- Accessory set component lists, drag-to-reorder vehicle images, direct multi-file uploads in the quick menu, and ZIP download or confirmed deletion of selected documents.

- Backup format 29 preserves set contents. Older backups remain readable. The release check verifies the roadmap against the runtime version.

## [0.2.0] - 2026-11-09

### Added

- Manual vehicle valuations with effective dates, provenance, corrections and retained history.
  Collection summaries separate currencies and explicitly identify missing valuations.
- Separate decoder units, installations and removals, CV working groups and archived partial
  snapshots with original sources. Indexed CVs retain their full identity and provenance.
- Recognized browsers, protection against reused two-factor codes and administrator recovery
  of locked logins.
- Personal inventory views, guided first setup and additional guides for decoders, valuations,
  data preservation and operator handoff.

### Changed

- The command-station workspace retains the latest read until another read is requested.
  Reading, comparison, adoption and explicitly confirmed device changes remain separate steps.
- Interface typography, local fonts and application controls consistently follow the established
  design. Accessories use the inventory layout; narrow views, dialogs, action targets and global
  navigation have been refined.
- Vehicle, catalog, decoder, valuation, authentication and exhibition logic is split into smaller
  domain modules with checked boundaries. Existing API contracts are preserved.
- Application backups use format version 28. Compatibility checks and restore preserve supported
  older collection data; local users and configuration remain separate.
- Go 1.27.3 is aligned across the module, analyzer, CI and native builds. Enforced size,
  architecture, coverage, race, fuzz and HTTP contract checks guard subsequent changes.

### Fixed

- Failed saves and imports retain drafts and support retrying or reloading. Conflicts are
  visibly reviewed before adoption.
- Corrected logout after session revocation, mobile labels, file and numeric controls,
  overlapping actions and popup geometry.
- Valuation calculations do not treat unknown historical values as zero. Sets contribute
  through their vehicles; set prices are not added to the collection again.

### Security

- Login and password verification have bounded time and workload; role, CSRF, cookie, upload
  and private file access checks have been strengthened.
- Dependencies and build tools were updated and qualified for Windows and Linux AMD64/ARM64.
  Existing authentication data is neither published in collection backups nor overwritten
  when restoring such a backup.

## [0.1.22] - 2026-11-01

### Added

- Stable Docker images for Linux AMD64 and ARM64, with native startup, SQLite, frontend and
  vulnerability checks before publishing shared tags. Raspberry Pi requires a 64-bit ARM OS.
- A unified ECoS read/compare/adopt workflow for locomotive records, stored CVs and static
  function keys, preserving drafts and incomplete comparison results.
- Manufacturer/model decoder profiles, indexed CV handling, file imports, function flags and
  reviewable manufacturer-specific CV explanations and suggestions.
- Locomotive image crop, matting and ECoS export tools, plus explicitly confirmed direct
  image transfer with preview and verification.
- Bilingual handbook walkthroughs for imports, images, operation and recovery.

### Changed

- SQLite is updated to 1.61.1 with matching libc 1.79.0; Lucide, Vite and GitHub Actions are updated.
- The runtime version, Docker examples and stable documentation metadata now identify v0.1.22.
- Application backups use format version 24 and retain compatibility validation for older
  supported backups. Back up application data and the persistent volume before upgrading.

### Removed

- Removed the layout workspace, module and track planning, planning APIs and Planner role.
  Vehicle accessory reservations and installations remain available. Existing planning allocations
  are archived, released or returned to source storage without losing owned stock.

### Security

- Raised the minimum Go version to 1.26.10 to address reachable standard-library vulnerabilities
  reported by `govulncheck`.
- Updated the transitive frontend dependency `source-map-js` to 1.2.2 to address
  GHSA-68fv-2mgg-jv7q.
- Replaced deprecated OpenPGP imports reported by GO-2026-5932 with the maintained ProtonMail
  implementation, preserving version-1 MDC verification and all ECoS backup import boundaries.

## [0.1.21] - 2026-10-03

### Changed

- Go and SQLite dependencies, React, Lucide, Vite, Vitest, coverage, and other frontend build and
  test packages were updated to the current, previously checked state of `main`. The frontend
  package explicitly uses ES modules.
- Dependabot updates Vitest and its related packages together. Node 25 updates remain excluded
  from the Docker build based on Node 24.
- The runtime version, Docker installation examples, and documentation version metadata are
  aligned with v0.1.21.
- New versions with matching release notes are published as GitHub releases after successful
  `main` CI. The release workflow starts the existing Docker and Windows builds for the checked tag.

### Security

- The frontend lockfile includes updated Undici dependencies to address known vulnerabilities.
- Dependency pull requests run Go and npm vulnerability checks. The npm audit includes development
  dependencies used to build and test the frontend.
- Pull requests build Docker images locally and scan them with Trivy without publishing them.
  Images from `main` and release tags continue to be published and scanned.
- GitHub Actions SHA pins, including CodeQL, were updated.

## [0.1.20.4] - 2026-09-03

### Changed

- Exhibitions have a separate A4 landscape print document. It includes every saved entry in the
  selected event with images, model and control data, operating days, availability, status, complete
  function assignments, and notes. Screen filters do not limit the report; navigation and controls
  are excluded.
- Z21 provides a read-only preview of known locomotive addresses with time and item limits.
  Intellibox transport selection and Z21 diagnostics distinguish available capabilities from
  planned ones more clearly. These flows do not write to the command station.

### Fixed

- Printing waits for images and remains disabled while a newly selected exhibition is loading.
  Legacy free-text function assignments are preserved. Hidden row actions no longer cause
  page overflow in the exhibition view.
- ECoS rejects incomplete compatibility replies and distinguishes them from complete replies
  with firmware that has not yet been verified.
- Concurrent edits and autosaves in the layout twin preserve other unsaved drafts. Position
  history, conflict reloads, and stale replies after switching modules were corrected.
- The track planner safeguards dragging, gauge validation, material analysis, and transactional
  snapping. Module-port previews account for unsaved placements; dimension changes cannot leave
  existing ports outside module bounds.

## [0.1.20.3] - 2026-08-28

### Added

- Märklin CS3 and CS3 Plus can read their locomotive rosters through the known read-only endpoints
  into the Digital centers workspace. Diagnostics, comparison, conflict review, and RailKeeper
  vehicle creation or assignment remain separate from writes to the command station.
- Vehicle CSV files recognize complete sets, set memberships, and individual member labels. The
  import preview presents set changes explicitly before applying them.
- Master-data records can be bulk-deactivated through an accessible multi-selection workflow.

### Changed

- Vehicle and accessory tables use persistent, resizable columns. The mobile vehicle view,
  required-field cues, contextual exhibition controls, typography, design tokens, and reduced
  motion handling were consolidated.
- Article-search status messages distinguish real progress more clearly from indeterminate
  processing phases. Temporary working documents were removed from `docs/`, and documentation
  governance was clarified.

### Fixed

- Set member labels and unmapped existing values survive CSV replacement. Set rows and selection,
  data, and action columns remain aligned after resizing.
- CS3 vehicle drafts and external mappings preserve the `cs3` provider instead of being stored
  incorrectly as ECoS mappings.

### Security

- CS3 HTTP targets are restricted to private LAN addresses before any request. Loopback,
  link-local, public, and mixed DNS targets are rejected, validated DNS results are pinned for the
  request, and redirects remain disabled.
- The runtime image enforces updated Alpine OpenSSL packages.

## [0.1.20.2] - 2026-08-24

### Changed

- Import and export profiles show direction, status, areas, and format in one consistently aligned
  table.
- Start actions use compact, accessible icons. Long CSV mappings and review results remain fully
  scrollable and usable throughout the import dialogs.
- Go, SQLite, frontend, and GitHub Actions dependencies were updated.

### Fixed

- Removed table offsets and cramped lower sections in the import/export workspace.
- Import reviews can proceed through confirmation even with extensive CSV mappings.

### Security

- Administrators can permanently delete cancelled transfer jobs only after confirmation. The
  restriction is enforced server-side and the action is recorded in the audit log.

## [0.1.20.1] - 2026-08-24

### Added

- Vehicle sets can have a dedicated main image used in inventory, mobile views, and set dialogs,
  with a focused upload workflow for managing it.
- The Digital centers workspace can safely adopt reviewed ECoS locomotives and, after explicit
  authorization, create missing locomotives on the device through a controlled workflow.

### Changed

- Import and export profiles are listed together with explicit direction, areas, format, and
  status. Vehicle CSV files support all 62 transfer fields and persisted, user-reviewed column
  mappings.
- Navigation and personal workspace visibility synchronize more consistently.
- Backups use format version 20 and include vehicle-set main-image assignments.

### Fixed

- Partial and legacy vehicle CSV files preserve every unmapped existing field during replacement.
  Incomplete mappings, unknown boolean values, and contradictory profile data are rejected before
  apply.
- CSV protection markers survive export and reimport without data loss. Version-1 JSON packages
  are processed strictly through their historical schema.
- ECoS reads, vehicle assignment, write conflicts, and result handling are hardened against stale,
  incomplete, or ambiguous device state.

### Security

- ECoS writes remain limited to explicitly authorized differences and are verified on the device
  after writing.
- CSV formula injection, multipart upload order, and transactional import apply are handled without
  silent data mutation.

## [0.1.20] - 2026-08-22

### Added

- The redesigned overview brings together inventory metrics, maintenance, value trends, and stock
  composition in compact cards and charts. Detail dialogs and direct filter links lead from each
  metric to the affected vehicles and accessories.
- Persistent data-transfer profiles and an auditable job history support versioned exports, import
  previews, conflict decisions, and transactional application of reviewed vehicle, accessory, and
  exhibition data.
- The **Digital centers** workspace provides durable sessions, locomotive worklists, desired-versus-
  actual comparisons, and passive live telemetry. Writes require an explicit, time-limited grant
  followed by final confirmation.
- Exhibition operation has a dedicated responsive workspace for lists, entries, lock states, and
  deliberately approved conflict exceptions.
- The independently authored **RailKeeper Werkstatt-Linie** replaces all bundled function
  graphics. Its 94 symbols provide active, inactive, and print palettes for the 86 known ECoS
  function-description codes plus neutral fallback types.

### Changed

- Data transfer, digital centers, and exhibition use compact, bilingual, responsive interfaces
  with app-owned controls and persistently stored work state.
- Backups use format version 19, include data-transfer profiles and exhibition conflict exceptions,
  and preserve custom symbol keys. Restoring an older backup keeps the currently installed bundled
  symbol library protected.
- ECoS codes remain solely as neutral compatibility metadata. RailKeeper includes no manufacturer
  function graphics or graphic source files.

### Security

- Server-side authorization enforces role and exhibition boundaries for the new workspaces. Import
  preview, path validation, atomic export claiming, and transactional application treat transfer
  files as untrusted input.
- Digital centers remain passive by default. Writes are limited to reviewed differences,
  short-lived grants, and explicit user confirmation.

## [0.1.19.2] - 2026-08-19

### Changed

- Vehicle sets are collapsed by default in the inventory. Mixed member categories and types are
  summarized explicitly, while the hierarchy, selection controls, and set dialogs use the compact
  aligned layout.
- Article-search results prioritize candidates with the most extracted fields, use score as a
  stable tie-breaker, and present more restrained result actions on desktop.

### Fixed

- Set data can be edited and saved through the full set editor with the same validated dropdowns
  used by individual vehicles.
- Set values now act as creation defaults instead of overwriting member records. Individual set
  vehicles can keep and edit their own category, type, model, technical, storage, and condition
  data without changing the canonical set.
- Set summary and editor dialogs, member alignment, checkboxes, hierarchy guides, and responsive
  layouts render consistently on desktop and mobile.

## [0.1.19.1] - 2026-08-17

### Changed

- The three-step vehicle creation dialog now follows the agreed compact desktop and mobile layout,
  including clearer step navigation, restrained actions, responsive article results, and a focused
  review of imported data.
- Sets use a durable, automatically assigned `RK-SET` inventory number and appear as canonical rows
  with ordered member vehicles across table, card, and mobile inventory views.

### Fixed

- Set creation preserves reviewed article fields and images, validates every member, keeps drafts
  isolated per exact username, and respects configured article-search sources.
- Set grouping, sorting, optional columns, filtered member access, duplication, editing, deletion,
  backup restore, and inventory valuation remain consistent across partial and legacy data paths.
- Compact action placement, preview placeholders, column alignment, search sizing, hierarchy guides,
  and narrow-screen behavior now match the approved inventory layout.

## [0.1.19] - 2026-08-16

### Added

- Vehicle creation now guides users through type and core data, optional barcode or web search, and
  the remaining vehicle data in three steps.
- Vehicles that belong together can be created as a set with shared article, acquisition, storage,
  and condition data plus individual inventory and vehicle numbers. Sets appear as expandable
  groups in table and mobile inventory views.
- The bilingual handbook now also documents import and export, general settings, and management of
  general and article-specific master data.

### Changed

- Set creation validates every member before external image retrieval. Shared set data remains
  protected while individual members are edited, and set prices contribute exactly once to
  inventory valuation.
- The OpenAPI contract, backups, and restores include the set model and its ordered members.

### Fixed

- Selected article images survive set creation; ECoS drafts continue through the complete
  persistence path for mappings, CV values, and functions.
- Vehicle quick menus remain fully accessible at limited viewport heights.
- The master-data action column stays visible at the right table edge without causing page-level
  horizontal overflow.

## [0.1.18] - 2026-08-16

### Added

- The vehicle inventory now provides per-user column visibility and ordering, additional inventory
  filters, expanded search, and compact expandable mobile cards.
- Vehicles now record acquisition, purchase price and date, storage, condition, and packaging.
  Vehicle and accessory list and purchase values are evaluated separately and summarized clearly
  on the overview.
- Master data can be deactivated, reactivated, and deleted only when no domain references remain.
  Origin and lifecycle state survive exports and backups.
- The Windows standalone build can show available versions and download the matching ZIP directly.
  Persistent data paths, validated SQLite snapshots, and automatic pre-migration backups protect
  existing installations.
- The bilingual RailKeeper handbook now documents setup, overview, vehicles, maintenance, media,
  decoder/CV data, search, accessories, and exhibition operation.

### Changed

- CSV import and export cover every scalar vehicle field. Unambiguous German and English headers,
  additional aliases, and the existing change preview provide a lossless RailKeeper CSV round trip.
- The vehicle inventory supports `PluX12`; action menus remain visible and keyboard-accessible in
  table and mobile views.

### Fixed

- Overview metrics remain on a single row on wide screens.
- Vehicle quick menus are no longer obscured at table or viewport edges.
- Windows updates separate the program package from user data instead of risking data stored inside
  an overwritten installation directory.

### Security

- A consistent SQLite snapshot is created before database migrations; unsafe or ambiguous Windows
  data paths block startup with an actionable diagnostic.
- Master-data imports and changes preserve referenced historical values and enforce lifecycle rules
  on the server.

## [0.1.17.6] - 2026-08-15

### Changed

- Digital-center setup now guides users through four explicit steps from adapter selection and
  configuration to connection testing and deliberate activation.
- Connection testing, diagnostics, technical details, ECoS messages, and the safety scope now share
  one operational workspace.
- Adapters can be activated, deactivated, and removed completely. The ECoS live monitor remains
  gated by a successful test and an active connection.
- The redesigned workflow adapts to narrow screens without horizontal overflow.

## [0.1.17.5] - 2026-08-15

### Changed

- The layout workspace remains available by direct URL but is no longer shown in the main
  navigation.

## [0.1.17.4] - 2026-08-14

### Fixed

- Manufacturer, article number, and storage headers retain their intended widths and no longer
  overlap in the configurable accessory table.

## [0.1.17.3] - 2026-08-14

### Added

- Added repository ownership, contribution, conduct, support, trademark, and third-party notice
  files.
- The accessory table now provides persistent column selection for image, inventory number,
  manufacturer, article number, name, type, gauge, stock, and storage. Inventory number and name
  cannot both be hidden.

### Changed

- New RailKeeper versions are licensed under `AGPL-3.0-only` so modified network-hosted versions
  remain open and provide corresponding source to their users. Existing releases retain their
  previous license terms; AGPL continues to permit commercial use.
- Project funding now links only to GitHub Sponsors and Ko-fi as voluntary tips without benefits,
  paid support, SLA, or special access.
- ECoS integration now reads only locomotive master data, CV values, and static function
  definitions. Write sync remains limited to name, address, and protocol after review and
  confirmation.
- Current speed, direction, active function states, locomotive images, switch objects, routes,
  S88, boosters, and other ECoS object managers were removed from queries and UI contracts.
- Archive, restore, and permanent deletion are now direct, labelled icon actions in table, card,
  and compact views. The previous three-dot menu has been removed.

## [0.1.17.2] - 2026-08-14

### Added

- The layout workspace now provides an interactive digital twin, editable technical positions,
  module ports, track plans, revision previews, material reservations, and track-library exchange.
- Track planning supports verified Tillig geometry, flex tracks, transition curves, elevation
  profiles, free plan objects, clearance checks, grade limits, and connection analysis.
- The accessory overview now offers persistent table and card views plus a compact mobile list.
- Administrators can permanently delete completely unused accessory articles after an explicit
  confirmation.

### Changed

- The layout navigation is enabled again and opens the expanded operational workspace.
- Accessory row and card actions share the same keyboard-accessible menu behavior.

### Fixed

- Imported track manufacturers remain intact and track libraries load consistently.
- Accessory action menus stay visible at table and mobile-card edges, and long card metadata labels
  remain separated.

### Security

- Permanent accessory deletion is enforced server-side for administrators and is rejected whenever
  stock, purchases, movements, reservations, installations, history, assets, or layout references
  exist.

## [0.1.17.1] - 2026-08-13

### Added

- Accessory article search now extracts labelled track specifications such as track system,
  dimensions, direction, roadbed, connections, and digital suitability as individually selectable
  typed suggestions.
- Selecting a gauge automatically fills its configured scale until the scale is edited manually.
- New or previously untagged accessories receive synchronized keyword suggestions from their name,
  manufacturer, article type, and subtype until the keyword field is edited manually.

### Fixed

- The accessory article-search dialog now renders above the editor instead of remaining hidden
  behind its modal layer.
- Gauge multi-selects react to typed option labels and keep Escape scoped to the open option list
  instead of closing the complete article editor.
- Malformed or incompatible track specifications from external pages cannot be selected or imported.

## [0.1.17] - 2026-08-13

### Added

- Article-data and barcode search are now available directly while creating or editing accessories,
  with source previews and explicit field-by-field selection before values are applied.
- Selected product images from article-search results can be imported as private accessory
  documents after saving the article.
- GitHub sponsorship links now include Buy Me a Coffee and PayPal.

### Changed

- The former `Article Overview` area is now named `Accessories` while its existing `/accessories`
  route remains stable.
- Shared article-search and barcode dialogs now use app-owned modal, keyboard, focus-trap, and focus
  restoration behavior in both vehicle and accessory workflows.
- Updated `modernc.org/sqlite` to 1.56.0, `lucide-react` to 1.29.0, and Vite to 8.2.1.

### Fixed

- Unknown or inactive manufacturer and gauge suggestions can no longer be selected when the
  corresponding master-data value is unavailable.
- Remote image-import retries are idempotent, preserve existing primary images, and return an
  already committed document without downloading it again.
- Escape and Tab remain scoped to the active nested search dialog instead of reaching the accessory
  editor behind it.

### Security

- Remote accessory images are restricted to public HTTP(S) targets with URL, DNS, redirect, MIME,
  and attachment-size validation before they are stored.

## [0.1.16] - 2026-08-09

### Added

- Complete article catalogue and inventory with generated inventory numbers, quantity or individual
  tracking, controlled attributes, purchases, and stock units.
- Storage-location stock, transactional stock movements, reservations, installations, condition
  history, removals, documents, and consolidated usage history.
- Sortable, selection-first article overview with product images and operational stock summaries.
- Layout, module, setup, plan-variant, and plan-revision foundations with version-conflict protection.
- Backup format version 3 for the extended article data while retaining import support for backup
  versions 1 and 2.

### Changed

- Article forms now use configured master-data dropdowns for manufacturers, gauges, article types,
  subtypes, stock units, and controlled additional fields.
- Article overview metrics use prominent totals with quieter supporting values.
- Article editing, stock booking, reservation, installation, and track-specific forms use compact,
  aligned multi-column layouts.
- Article master data is consolidated under `Settings > Data` with separate general and article
  groups.
- The main-navigation item is named `Layout` and remains visible but temporarily disabled while the
  workspace is refined. Direct `/layouts` access and the layout API remain available.

### Fixed

- Preserved transactional stock and allocation invariants across retries, transfers, reservations,
  installations, removals, and restore operations.
- Preserved inactive controlled attributes and historical values in editing and backups.
- Hardened article inputs, document validation, search queries, legacy updates, and focus restoration
  after confirmation dialogs.
- Retained backup version 1 and 2 compatibility without weakening version 3 completeness checks.

### Security

- Tightened API validation and protected master-data import invariants.
- Kept backup restore preflight conservative and authentication data excluded from exports.

[0.1.22]: https://github.com/ichwars/RailKeeper/compare/v0.1.21...v0.1.22
[0.1.20.2]: https://github.com/ichwars/RailKeeper/compare/v0.1.20.1...v0.1.20.2
[0.1.20.1]: https://github.com/ichwars/RailKeeper/compare/v0.1.20...v0.1.20.1
[0.1.20]: https://github.com/ichwars/RailKeeper/compare/v0.1.19.2...v0.1.20
[0.1.19.2]: https://github.com/ichwars/RailKeeper/compare/v0.1.19.1...v0.1.19.2
[0.1.19.1]: https://github.com/ichwars/RailKeeper/compare/v0.1.19...v0.1.19.1
[0.1.19]: https://github.com/ichwars/RailKeeper/compare/v0.1.18...v0.1.19
[0.1.18]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.6...v0.1.18
[0.1.17.6]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.5...v0.1.17.6
[0.1.17.5]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.4...v0.1.17.5
[0.1.17.4]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.3...v0.1.17.4
[0.1.17.3]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.2...v0.1.17.3
[0.1.17.2]: https://github.com/ichwars/RailKeeper/compare/v0.1.17.1...v0.1.17.2
[0.1.17.1]: https://github.com/ichwars/RailKeeper/compare/v0.1.17...v0.1.17.1
[0.1.17]: https://github.com/ichwars/RailKeeper/compare/v0.1.16...v0.1.17
[0.1.16]: https://github.com/ichwars/RailKeeper/compare/v0.1.15...v0.1.16

[0.3.1-beta.1]: https://github.com/ichwars/RailKeeper/compare/v0.3.0...v0.3.1-beta.1

[0.3.2]: https://github.com/ichwars/RailKeeper/compare/v0.3.0...v0.3.2
[#416]: https://github.com/ichwars/RailKeeper/pull/416
[#421]: https://github.com/ichwars/RailKeeper/pull/421
[#422]: https://github.com/ichwars/RailKeeper/pull/422
[#423]: https://github.com/ichwars/RailKeeper/pull/423
[#428]: https://github.com/ichwars/RailKeeper/pull/428
[#429]: https://github.com/ichwars/RailKeeper/pull/429
[#430]: https://github.com/ichwars/RailKeeper/pull/430
[#432]: https://github.com/ichwars/RailKeeper/pull/432
[#433]: https://github.com/ichwars/RailKeeper/pull/433
[#434]: https://github.com/ichwars/RailKeeper/pull/434
[#435]: https://github.com/ichwars/RailKeeper/pull/435
[#438]: https://github.com/ichwars/RailKeeper/pull/438
[#441]: https://github.com/ichwars/RailKeeper/pull/441
[#458]: https://github.com/ichwars/RailKeeper/pull/458
[#459]: https://github.com/ichwars/RailKeeper/pull/459
[#461]: https://github.com/ichwars/RailKeeper/pull/461
[#466]: https://github.com/ichwars/RailKeeper/pull/466
[#467]: https://github.com/ichwars/RailKeeper/pull/467

[0.3.5]: https://github.com/ichwars/RailKeeper/compare/v0.3.3...v0.3.5
[0.3.3]: https://github.com/ichwars/RailKeeper/compare/v0.3.2...v0.3.3
[#469]: https://github.com/ichwars/RailKeeper/pull/469
[#470]: https://github.com/ichwars/RailKeeper/pull/470
[#471]: https://github.com/ichwars/RailKeeper/pull/471
[#472]: https://github.com/ichwars/RailKeeper/pull/472
[#473]: https://github.com/ichwars/RailKeeper/pull/473
[#474]: https://github.com/ichwars/RailKeeper/pull/474
[#475]: https://github.com/ichwars/RailKeeper/pull/475
[#476]: https://github.com/ichwars/RailKeeper/pull/476
[#477]: https://github.com/ichwars/RailKeeper/pull/477
[#478]: https://github.com/ichwars/RailKeeper/pull/478
[#479]: https://github.com/ichwars/RailKeeper/pull/479
[#480]: https://github.com/ichwars/RailKeeper/pull/480
[#481]: https://github.com/ichwars/RailKeeper/pull/481
[#482]: https://github.com/ichwars/RailKeeper/pull/482
[#483]: https://github.com/ichwars/RailKeeper/pull/483
[#484]: https://github.com/ichwars/RailKeeper/pull/484
[#485]: https://github.com/ichwars/RailKeeper/pull/485
[#486]: https://github.com/ichwars/RailKeeper/pull/486
[#487]: https://github.com/ichwars/RailKeeper/pull/487
[#488]: https://github.com/ichwars/RailKeeper/pull/488
[#489]: https://github.com/ichwars/RailKeeper/pull/489
[#490]: https://github.com/ichwars/RailKeeper/pull/490
[#491]: https://github.com/ichwars/RailKeeper/pull/491
[#492]: https://github.com/ichwars/RailKeeper/pull/492
[#493]: https://github.com/ichwars/RailKeeper/pull/493
[#494]: https://github.com/ichwars/RailKeeper/pull/494
[#495]: https://github.com/ichwars/RailKeeper/pull/495
[#496]: https://github.com/ichwars/RailKeeper/pull/496
[#497]: https://github.com/ichwars/RailKeeper/pull/497
[#498]: https://github.com/ichwars/RailKeeper/pull/498
[#499]: https://github.com/ichwars/RailKeeper/pull/499
[#500]: https://github.com/ichwars/RailKeeper/pull/500
[#503]: https://github.com/ichwars/RailKeeper/issues/503
[#504]: https://github.com/ichwars/RailKeeper/pull/504
[#505]: https://github.com/ichwars/RailKeeper/pull/505
[#506]: https://github.com/ichwars/RailKeeper/pull/506
[#507]: https://github.com/ichwars/RailKeeper/pull/507
[#508]: https://github.com/ichwars/RailKeeper/pull/508
