---
title: Install RailKeeper
description: Install RailKeeper.
audience: admin
status: development
reviewedVersion: main
lastReviewed: 2026-11-01
---

# Install RailKeeper

Choose where your collection will live: a Windows PC or your own server. RailKeeper needs no cloud service. For self-hosted installations, connect to the application in a browser.

## Windows setup

1. Choose your release channel in [GitHub Releases](https://github.com/ichwars/RailKeeper/releases).
   Download the Windows x64 installer from that release.
   [Verify the download and signing status](../reference/code-signing-policy).
2. Run setup and choose **Default browser** or **RailKeeper window with Microsoft WebView2**.
   Setup installs RailKeeper for your Windows account. The browser option works without WebView2.
   For the dedicated window, setup shows the privacy information and offers to download
   the runtime if it is missing.
3. Open **RailKeeper** in the Start menu. Create your administrator on first use. There is no
   default password. Check the active path under **Settings > General > Storage usage**.

The default data folder is `%LOCALAPPDATA%\RailKeeper\data`. The program is installed separately
under `%LOCALAPPDATA%\Programs\RailKeeper`. An explicit `RAILKEEPER_DATA_DIR` must be an
absolute path outside the program and profile folders.
Use **X** or **Alt+F4** to close the dedicated window. In browser mode, press **Ctrl+C** in the
server console to shut down. Run the same setup version again to change startup mode.

### Switch from the ZIP

Close the ZIP application and back up your data. Setup reuses the existing default data folder.
Setup displays the destination and whether it already contains a database. It suggests ZIP data folders
next to the setup file and in Downloads, Documents and Desktop. Choose a suggestion or browse manually.
For data next to the old executable, select its `data` folder.
The source stays available as a backup. If two data folders differ, setup shows both paths and
stops the migration. Leave the field empty on the next attempt to use the existing default data.
You can also configure a separate absolute data path.

Releases predating setup still provide ZIP downloads. Extract the entire ZIP and start
`Start RailKeeper.exe` or `start-railkeeper.bat` for older packages.
[Updates, data paths and recovery](system-operations).

## Docker: on your computer or server

Git and Docker Compose are required. The [Compose file](https://github.com/ichwars/RailKeeper/blob/main/docker-compose.yml) initially binds the service to the local computer only.

Docker builds support AMD64 and ARM64, including Raspberry Pi with a 64-bit ARM operating system.
32-bit ARM is not supported. Docker selects the architecture automatically; remove any
`platform: linux/amd64` override on ARM64. Stable images include ARM64 starting with v0.1.22,
both through `latest` and versioned release tags. Older release tags remain unchanged.

```sh
git clone https://github.com/ichwars/RailKeeper.git
cd RailKeeper
docker compose pull
docker compose up -d
```

Open `http://localhost:8080` on that computer and create your administrator. Persistent data lives in the `railkeeper_data` volume, mounted at `/data` inside the container. Retain that volume when replacing the application.

## Access from other devices

The operator must configure network or reverse-proxy access explicitly. Use HTTPS and the matching public URL for network access. Secure cookies require HTTPS; an intentionally local HTTP test needs matching cookie settings. Keep authentication and role checks enabled when troubleshooting connectivity.

| Setting | Purpose |
| --- | --- |
| `RAILKEEPER_DATA_DIR` | Persistent data folder, outside replaceable application files |
| `RAILKEEPER_PUBLIC_URL` | User-facing address, also used for password-reset links |
| `RAILKEEPER_COOKIE_SECURE` | Default `auto`: secure cookies for a configured public HTTPS URL; `true`/`false` remain explicit overrides |
| `RAILKEEPER_LOGIN_PARALLEL` | Active password operations, default 2, range 1–4; allow up to 256 MiB per operation |
| `RAILKEEPER_LOGIN_QUEUE` | Bounded waiting slots, default 8, range 0–64 |
| `RAILKEEPER_LOGIN_WAIT_MS` | Maximum wait, default 1000 ms, range 0–2000; 0 rejects immediately |
| `RAILKEEPER_LOGIN_MEMORY_MB` | Active password-work budget, default 512 MiB, range 256–1024; at least parallelism × 256, plus process/GC headroom |
| `RAILKEEPER_TRUSTED_PROXY_CIDRS` | Only your own trusted proxy networks |
| `RAILKEEPER_DIGITAL_CENTER_TARGETS` | Optional restriction to specific command station endpoints |
| `RAILKEEPER_SETUP_REQUIRE_CODE` | Set to `true` if a locally bound Windows Standalone instance is exposed through a local forwarding service |

The full configuration for TLS, upload limits, SMTP, OCR and printers is in the [production runbook](https://github.com/ichwars/RailKeeper/blob/main/docs/production-runbook.md). Next: [your first vehicle](../guide/quick-start) and [backups](backup-restore).

## Command station targets

You can optionally restrict command station connections with `RAILKEEPER_DIGITAL_CENTER_TARGETS`.
If you use this setting, enter comma-separated `protocol=private-IP:port` values in the Compose
`.env` file or the RailKeeper process environment. Recreate the container or restart RailKeeper
to apply changes.

```dotenv
RAILKEEPER_DIGITAL_CENTER_TARGETS=z21=192.168.10.21:21105,cs3=192.168.10.22:80,ecos=192.168.10.23:15471,ecos=192.168.10.23:80
```

Use `z21` for Z21 and Intellibox 3 and enclose a private IPv6 address in brackets.
Include ECoS port 80 if you use web functions for images or stored data. With a list set,
every IP resolved for a hostname must match the selected protocol and port in the list. Invalid
entries prevent startup.

An unset or empty value keeps the standard behavior. Existing stations keep working and you
can add stations through [Digital command stations](digital-centers). The private network and
protocol checks apply in both modes.

## Verify first browser setup

<GuideFigure name="installation-first-admin" alt="First-run setup on an actually empty local installation." caption="The real empty demo requires its own first administrator. This shows browser setup, not Windows installation or Docker commissioning." />

For Windows Standalone bound only to loopback with no configured proxy or external address,
open the local RailKeeper address and create the first administrator without a code.
Use the RailKeeper window or your default browser. Before exposing a loopback-bound instance
through a local forwarding service, enable `RAILKEEPER_SETUP_REQUIRE_CODE=true`.

For network or proxy access, read the one-use code from `setup-code.txt` in the server's local
data folder. For Docker, run `docker compose cp railkeeper:/data/setup-code.txt - | tar -xOf -`.
Windows Standalone defaults to `%LOCALAPPDATA%\RailKeeper\data`. An explicitly configured
data folder takes precedence. The code never appears in public status responses, application
backups or diagnostic exports.

Enter your own username, valid email and a password of at least twelve characters with
confirmation. If the form asks for a code, enter it as well. Successful setup consumes
that code atomically. Existing installations
keep their sign-in. After setup, verify sign-in and the data path under
**Settings > General > Storage usage**.

[Set up accounts and two-factor sign-in](account-security-example) · [SMTP and reset links](smtp-password-reset) · [Update walkthrough](system-operations).

## Login availability and browser proofs

After a complete login, the browser receives a random HttpOnly proof for an independent
login-attempt budget (up to 30 days, ten browsers per account). Password and any required
second factor remain mandatory on every login. Unknown browsers share the existing
ten-attempt/five-minute account budget. Unknown attackers cannot spend a recognized
browser's own budget. IP and global capacity limits still apply, including shared NAT.

Under **Settings → Authentication → User management → Unlock login**, an authenticated admin
can reset account budgets and revoke remembered browser proofs. The action is audited;
password, second-factor protection and existing sessions remain intact. Account, password,
role and second-factor changes also revoke proofs. Application backups exclude these
local authentication records. New browsers and sustained overload remain subject to limits.
