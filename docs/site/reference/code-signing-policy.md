---
title: Code signing policy for Windows
description: Policy for approving, signing and verifying RailKeeper for Windows.
audience: reference
status: development
reviewedVersion: main
lastReviewed: 2026-12-12
---

# Code signing policy for Windows

> **Current status.** Code signing is on hold. RailKeeper's Windows downloads are unsigned.
> Each release discloses the signing status of its download.

## Verify the download

Windows setup is built from the verified release tag. The Windows build generates
`checksums.txt` and a GitHub build attestation for the final setup executable.
Compare its SHA-256 hash and verify the source revision before running setup.
[Verification commands](../administration/system-operations) · [GitHub releases](https://github.com/ichwars/RailKeeper/releases)

Windows can warn when you download or run an unsigned executable. Smart App Control or
managed-device policy can block it. The published evidence lets you verify content and
provenance. Windows applies its own execution policy.
[Microsoft SmartScreen documentation](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)

## Privacy information for external connections

### Startup mode on Windows

Windows setup offers your **default browser** or a **RailKeeper window with WebView2**.
The browser option uses the configured browser. The dedicated window uses Microsoft Edge
WebView2 Evergreen Runtime. Setup displays the privacy information before using the
window or offering an explicit Microsoft download. Updated text requires fresh acknowledgement.
Both modes use the same local data folder.

On older ZIP releases, `Start RailKeeper.exe` shows the offline notice on first launch.
The ZIP also contains the notice as text files.
[Windows installation and ZIP migration](../administration/deployment-configuration)

### Which connections are made?

- **WebView2, diagnostic data, and SmartScreen.** `Start RailKeeper.exe` uses the Microsoft Edge
  WebView2 Evergreen Runtime to display the desktop window. Setup offers the official
  Microsoft bootstrapper when the runtime is missing. Microsoft collects
  required diagnostic data even when optional diagnostic data is turned off in Windows.
  On Windows 11, you can control
  optional diagnostics under **Settings > Privacy & security > Diagnostics & feedback**.
  If the runtime crashes, it may send crash data to Microsoft.
  Microsoft Defender SmartScreen is enabled by default in WebView2. SmartScreen collects and
  sends information to Microsoft to check the reputation of web content.
  WebView2 can open external connections even when the window displays RailKeeper at its
  local server address. Choosing the browser leaves Windows diagnostic and SmartScreen settings as configured.
  [WebView2 data and privacy](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/data-privacy) ·
  [Microsoft Privacy Statement](https://www.microsoft.com/en-us/privacy/privacystatement)
- **Updates and downloads.** Opening settings reads the installed version locally.
  **Check now** retrieves public release data from the configured update source. By default,
  the server sends an HTTPS GET without a request body to the GitHub API. With beta releases
  enabled, it retrieves the release list. If you select a download, the browser downloads
  the matching file directly from GitHub.
  [Updates and operation](../administration/system-operations) ·
  [GitHub privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement)
- **Article search.** When you start a general article search, RailKeeper processes the search input,
  such as a manufacturer, article number or EAN. Depending on the selected sources,
  search terms derived from that input go to DuckDuckGo, and RailKeeper fetches
  external provider, result or document pages. You can turn article search off in the
  current browser. [Article search and settings](../guide/vehicles/search-and-spares) ·
  [DuckDuckGo privacy policy](https://duckduckgo.com/privacy)
- **External spare-part lookups.** Automatic price and availability checks, single lookups,
  and bulk lookups can send manufacturer and part numbers to external sources. They stay off
  until explicitly enabled, including after an upgrade with general web search already enabled.
  Allow them in first setup or under **Settings > General > Article data web search**.
  The setting applies per browser profile and RailKeeper address. Switching it off blocks new
  automatic, single and bulk spare-part lookups. Turning off general web search blocks them as well.
  [Spare-part search and settings](../guide/vehicles/search-and-spares#look-up-one-stored-spare-part)
- **Voluntary issue reports.** When the operator configures a GitHub repository and token
  for reporting, RailKeeper reads repository metadata and labels over HTTPS from the GitHub
  API at `api.github.com` at server startup. If a separate public screenshot repository is
  configured, the server also reads its metadata. These GET requests carry the configured token in the authorization
  header and have no request body. The check applies to both launch modes when configured.
  RailKeeper may repeat the requests when the reporting status is read after the cached result expires.

  RailKeeper creates a GitHub issue containing the report only when you submit the form.
  Review the preview first. You can turn off diagnostics. If you attach an optional screenshot
  and consent, RailKeeper stores it in the public screenshot repository. The reporting guide
  explains the other fields and which data is visible.
  [Issue reports and submitted data](../guide/settings/bug-reporting) ·
  [GitHub privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement)

The [Windows network evidence](https://github.com/ichwars/RailKeeper/issues/414) summarizes socket
samples, browser requests, and RailKeeper's HTTP/2 diagnostics. Microsoft documents the types
of diagnostic data WebView2 may collect.

## Remove RailKeeper

Close RailKeeper with **X** in the dedicated window or **Ctrl+C** in the server console.
Open **Settings > Apps > Installed apps > RailKeeper > Uninstall**. Uninstall removes program
files, shortcuts and the dedicated WebView2 profile. It keeps the default data under
`%LOCALAPPDATA%\RailKeeper\data` by default. When the uninstaller can verify that the
installation used that folder, it offers to remove it and displays its path. Keep backups
you want to retain outside that folder.

When present, the uninstaller asks separately about ZIP-era WebView2 profiles and their privacy
acknowledgement and about the recovery copies created by setup. It retains files you manually
saved in the recovery folder, custom data locations, and the shared Microsoft WebView2 Runtime.
For an older ZIP,
check **Settings > General > Storage usage**. After closing RailKeeper and backing up,
you can remove the extracted program folder.
