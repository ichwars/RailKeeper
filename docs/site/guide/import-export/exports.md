---
title: Export your inventory
description: Export your inventory.
audience: user
status: development
reviewedVersion: main
lastReviewed: 2026-10-23
---

# Export your inventory

**Goal:** Create a reviewable inventory file for a spreadsheet or another RailKeeper installation. Admin, Editor and Viewer may export. Exhibition-only accounts are limited to exhibition lists.


<GuideFigure name="import-export" alt="Export profiles determine the data area and file format." caption="Export profiles determine the data area and file format. Synthetic demo data, not factory settings. Click for full size." />

## Create an export

1. Open **Import/Export > Create profile** and select **Export**.
2. Choose the required area and format. CSV supports exactly **Vehicles** or **Accessories**. Exhibition lists and multiple areas require **JSON**.
3. Select **New export** and the profile, or start from the enabled profile.
4. Check areas and format, then select **Run export**.
5. Use **Download file** to save the result.

Download any files you need within 30 days. RailKeeper automatically removes older export jobs and
their files. An administrator can also delete export files sooner. The displayed storage location
is on the RailKeeper server.

## Which format fits?

| Purpose | Format |
| --- | --- |
| Review vehicle or accessory fields in a spreadsheet | CSV |
| Transfer several areas and their relationships | RailKeeper JSON |
| Transfer sets with individual members | CSV with set columns or RailKeeper JSON |
| Print a readable list or save PDF | Report in vehicle inventory or exhibition |
| Restore inventory and media | [Application backup](../../administration/backup-restore) |

A search or selection in the vehicle inventory does not automatically become a transfer job selection. Check the scope in the export dialog.

## Limits

- An export file can be up to 25 MiB. An export can process up to 20,000 records, including child
  entries.
- Each account can keep up to 40 jobs and 250 MiB of export files. The installation limits are
  400 jobs and 1 GiB. Each account can run one export at a time, with up to two across the
  installation. Running exports reserve space for their output.
- On Linux, macOS, and Windows, RailKeeper also checks free disk space before exporting.
- In a rolling 60-second window, each account can create five export jobs and execute three.
  The installation permits 30 creations and twelve executions. Creating a retry job counts
  toward the creation budget.

An export package is not a complete backup. Vehicle media, CV records, functions, maintenance and local authentication are not part of vehicle transfer. The server versions the JSON package structure and validates it on [import](file-import); do not manually change identifiers, package versions or checksums.

Treat exported files as private collection data. They can contain prices, storage locations and notes.
