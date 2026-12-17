---
title: Connect a command station
description: Connect a command station.
audience: admin
status: development
reviewedVersion: main
lastReviewed: 2026-11-08
---

# Connect a command station

A command station is optional. You can manage vehicles, pictures, and CV files without connected hardware. Setup and station operations require **Admin**.


<GuideFigure name="digital-settings" alt="Configure the station your RailKeeper server can actually reach." caption="Configure the station your RailKeeper server can actually reach. Synthetic demo data, not factory settings. Click for full size." />

## Configure a connection

1. Open **Settings > Digital command stations**.
2. Choose the actual station type.
3. Enter the station's IP address and its required port. Read the address from the station itself.
4. Save the settings and run the connection test.
5. Open **Digital command stations** in the sidebar for the supported workflows.

A successful ping does not establish that RailKeeper can reach the required services. Connectivity from the RailKeeper server matters, not only connectivity from your browser.

## Continue working with a saved read

After **Read data**, RailKeeper retains the last successfully read result when you leave the view,
reload the page, or restart RailKeeper. Use **Read data** again to fetch current station data.
If that attempt fails, the previous result remains available.

Each saved result belongs to the configured station, address, and port. Results stay separate when
you switch connections. Reopening the view loads the saved result; sending changes to the station
still requires your explicit confirmation in the corresponding write workflow.

## What does each connection support?

| Station | Current scope |
| --- | --- |
| ESU ECoS | compare and adopt locomotive data, read stored CVs, and use confirmed write workflows; separate image transfer |
| Märklin CS3 | read and compare locomotive data, without a general write-back workflow |
| Z21 | Connection test, diagnostics and bounded comparison of known addresses; no full roster or CVs |
| Intellibox 3 | Z21-compatible connection testing and diagnostics, not a complete locomotive-list import |

For Z21 and Intellibox 3, RailKeeper accepts private IP addresses on UDP ports **21105** and **21106**.
A hostname is accepted when every resolved address is private.
If you use the optional [allowlist](deployment-configuration#command-station-targets), each address
must also be listed for the relevant protocol and port.

## ECoS: do not confuse the two connections

- **Port 15471:** RailKeeper requires this TCP port for the ECoS protocol. Use a private LAN address or a hostname that resolves only to private addresses.
- **Port 80:** web interface and image transfer. Normally open `http://YOUR-ECOS-IP/` in a browser, without `:15471`.

Separate networks need suitable routing, netmask, gateway, and any required firewall rules. Do not change station settings speculatively when only one application cannot connect.

ECoS consists (`MULTI`) have no decoder address of their own. RailKeeper excludes these groups
from the locomotive import and reports their count in the completion notice under **Messages**.
Individually addressed vehicles are still loaded; groups do not create additional vehicles or
CV assignments.

## Next steps

- [Adopt ECoS locomotives and stored CVs](../guide/import-export/ecos-sync)
- [Prepare and confirm locomotive images](../guide/vehicles/locomotive-images)
- [Import CS3 locomotives](../guide/import-export/cs3-import)

[Compatibility and recorded device evidence](../reference/command-station-compatibility) · [Z21 address comparison](../guide/import-export/z21-compare).
