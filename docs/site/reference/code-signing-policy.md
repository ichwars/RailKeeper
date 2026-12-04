---
title: Code signing policy for Windows
description: Policy for approving, signing and verifying RailKeeper for Windows.
audience: reference
status: development
reviewedVersion: main
lastReviewed: 2026-12-04
---

# Code signing policy for Windows

> **Current status.** Published Windows packages are unsigned. RailKeeper plans to use free code
> signing provided by SignPath.io, with a certificate from the SignPath Foundation.
> Signing depends on acceptance and technical activation.

## Which files will be signed?

The proposed signing scope is `RailKeeper.exe` and `Start RailKeeper.exe` in the
official Windows x64 Standalone ZIP. The **Windows Standalone Package** workflow
builds both from a verified release tag in the public `ichwars/RailKeeper` repository
on GitHub-hosted runners. Package validation checks the product name and version
against the package and release tag.
[Source code](https://github.com/ichwars/RailKeeper) ·
[Windows build workflow](https://github.com/ichwars/RailKeeper/blob/main/.github/workflows/windows-standalone.yml)

## Who reviews and approves?

| Responsibility | Assignment |
| --- | --- |
| Author with commit rights | `@ichwars` is the maintainer named in `CODEOWNERS`. |
| Review | `@ichwars` reviews contributions. Contributions from people without commit rights require review by an authorized team member before acceptance. |
| Manual signing approval | `@ichwars` approves signing requests. Each signing request requires approval for the specific release build. |

Multi-factor authentication is required for the accounts involved on GitHub and SignPath.
The project verifies SignPath setup before the first signing request.
[Repository code owners](https://github.com/ichwars/RailKeeper/blob/main/.github/CODEOWNERS) ·
[SignPath Foundation conditions](https://signpath.org/terms)

## From build to download

1. The approver checks the tag, source commit, successful build run and corresponding
   workflow artifact, then manually approves the signing request.
2. Both executables receive timestamped Authenticode signatures after the final resource
   change. The signing configuration enforces the product name `RailKeeper` and a common
   product version. The ZIP, its checksum and build attestation follow.
3. Package verification checks the version and expected publisher. The corresponding release
   notes name the publisher shown in the certificate and link to the available evidence.
   [GitHub Releases](https://github.com/ichwars/RailKeeper/releases)

After acceptance and activation, the home and download pages will show the credit
“Free code signing provided by SignPath.io, certificate by SignPath Foundation”.
[SignPath integration with GitHub](https://docs.signpath.io/trusted-build-systems/github)

## Verify a signed download

For a release explicitly marked as signed, first compare the ZIP's SHA-256 value with
`checksums.txt` for that release. Extract the ZIP and use PowerShell to check both
signatures. Expect `Valid` and the publisher named in the release notes for each file.

```powershell
Get-AuthenticodeSignature -LiteralPath '.\RailKeeper.exe', '.\Start RailKeeper.exe' |
  Select-Object Path, Status, @{Name='Publisher'; Expression={$_.SignerCertificate.Subject}}
```

If either check fails, leave the file unopened and use the private reporting channel.
[Security reporting](https://github.com/ichwars/RailKeeper/security/policy)

## Privacy information for external connections

### First launch on Windows

On first launch, `Start RailKeeper.exe` displays the complete privacy notice in a
native dialog you can read offline, before the RailKeeper server or WebView2 starts.
You can scroll through the text and switch between German and English using the
language selector. The ZIP contains the same text as `PRIVACY-Windows.de.txt` and
`PRIVACY-Windows.en.txt`. Web addresses in the notice are provided for reference.
Displaying the notice does not open them. If you launch directly in the browser
with `start-railkeeper.bat`, you can read the included text files before starting.

The dialog offers three equally styled buttons: **Cancel**, **Start in the default
browser**, and **Start in the RailKeeper window**. **Cancel**, **X**, and **Esc**
close the dialog before the server or WebView2 starts. Both launch modes use the
same data folder. The browser option opens the local RailKeeper address in your
configured Windows default browser without starting RailKeeper's WebView2 instance.
The browser follows its own privacy settings. If the runtime is missing, the
launcher offers the browser option and a link to Microsoft's download.

When you choose the RailKeeper window and the runtime is available, the launcher
stores the displayed notice version locally per Windows account, outside the
database and backups. The notice appears again if the record is missing, invalid,
or for an older version. Choosing the browser or cancelling leaves the record
unchanged. [Windows startup guide](../administration/deployment-configuration)

### Which connections are made?

- **WebView2, diagnostic data, and SmartScreen.** `Start RailKeeper.exe` uses the Microsoft Edge
  WebView2 Evergreen Runtime already installed on the PC to display the desktop window.
  The runtime is distributed separately and the launcher does not install it. Microsoft collects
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
  the ZIP directly from GitHub.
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

1. Check the active data folder under **Settings > General**. If you want to keep your data,
   save a backup outside the application folder.
2. Close RailKeeper with **X** in the desktop window or press **Ctrl+C** in the console
   if you started it in the browser. Then delete the extracted application folder.
   If it contains a data folder, move or back up that data first.
3. The separate data folder defaults to `%LOCALAPPDATA%\RailKeeper\data`. Delete it or
   your custom data folder only if you want to remove the local data. The folder
   `%LOCALAPPDATA%\RailKeeper\WebView2` contains RailKeeper's desktop window profiles.
   Delete it only if you want to remove all RailKeeper desktop window profiles for this
   Windows account. To clear the local notice record, delete
   `%LOCALAPPDATA%\RailKeeper\webview2-privacy-notice`.
   The shared Microsoft WebView2 Runtime can stay installed.
