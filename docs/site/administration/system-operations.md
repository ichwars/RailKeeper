---
title: Updates and operation
description: Updates and operation.
audience: admin
status: development
reviewedVersion: main
lastReviewed: 2026-10-23
---

# Updates and operation

**Goal:** Change versions and verify that inventory and files remain complete.
Use a separate test installation for your first exercise.

## 1. Record version and data location

Open **Settings > General > Updates** and record the current version.
A published release may differ from the `main` development branch.
An offered download does not install the update automatically.

<GuideFigure name="update-version" alt="Update settings with the current RailKeeper version and manual check." caption="Actual browser UI from the local demo. This picture does not show a Windows or Docker update being performed." />

On the same settings page, open **Storage usage**. As Admin, record the active data path and
storage mode. Also check the actual startup or Compose configuration.

<GuideFigure name="update-storage" alt="Storage usage with the separate demo's active data path and storage mode." caption="This path belongs to the synthetic test installation. Use the actual paths and volumes shown in your Windows or Docker environment." />

## 2. Back up before replacement

1. Export an application backup and keep it outside the installation.
2. Validate the file without restoring it. A [restore exercise](restore-exercise) on a second
   installation helps establish the recovery procedure.
3. Also take a consistent copy of the complete data directory or volume, including local
   authentication and configuration. Stop the application or use a suitable consistent snapshot.
4. Record startup options, public URL, port, image tag or ZIP version.
5. Read target release notes and plan downtime without simultaneous edits.

## 3. Update Windows

Download Windows x64 setup, `checksums.txt` and `windows-provenance.jsonl` from the same
[GitHub release](https://github.com/ichwars/RailKeeper/releases). The build attestation ties
the file to the specified release tag and workflow.

```powershell
$tag = Read-Host 'Release tag, including v'
$setup = "RailKeeper-windows-x64-setup-$tag.exe"
$hash = (Get-FileHash -LiteralPath $setup -Algorithm SHA256).Hash.ToLowerInvariant()
if ((Get-Content -LiteralPath .\checksums.txt -Raw).Trim() -cne "$hash  $setup") {
    throw 'SHA-256 verification failed.'
}
gh attestation verify $setup --repo ichwars/RailKeeper --bundle .\windows-provenance.jsonl `
    --signer-workflow ichwars/RailKeeper/.github/workflows/windows-standalone.yml `
    --source-ref "refs/tags/$tag" --deny-self-hosted-runners
if ($LASTEXITCODE -ne 0) { throw 'GitHub attestation verification failed.' }
```

Close RailKeeper using the dedicated window or press **Ctrl+C** in the server console.
Run the verified setup. It updates the installation and retains your startup mode.
After signing in, check your data path under **Settings > General > Storage usage**
and verify your collection and images.

When upgrading an existing database, setup creates a verified data copy with local sign-in
under `%LOCALAPPDATA%\RailKeeper\recovery` and shows its path. If setup migrates data from a
legacy ZIP, that source stays available as the recovery point. Use a recovery point with the
previous program version. To go back, save the current state separately, stop RailKeeper, and
restore the copy that matches the older version. Setup rejects downgrading an active newer
installation. Uninstall it with the keep-data option before installing the matching older
setup, and check the data path before first launch.

Follow the release notes for older ZIP releases. Extract the entire ZIP into its own folder.
[Switch from the ZIP to setup](deployment-configuration#switch-from-the-zip).

## 4. Update Docker

Work in the existing Compose configuration directory. Retain the data volume and environment.
Check the image tag or digest before replacement:

```sh
docker compose config --images
docker compose pull
docker compose up -d
docker compose ps
docker compose logs --tail=100
```

Check configuration and log output for private information before sharing it.
The automatic pre-migration safety copy resides inside the data directory and is not an external backup.

## 5. Recheck the same checkpoints

| Check | Expected result |
| --- | --- |
| Version and `/health` | Intended version and successful health response |
| Authentication | Your existing local account works |
| Inventory and set | Known vehicles and members remain present |
| Picture and attachment | Actually open each, rather than counting thumbnails |
| CVs and functions | Readings, index pages, provenance and manual choices retained |
| Maintenance and master data | Known records remain present |
| New backup | Successful export and validation |
| Station, if used | Reachable from the RailKeeper server; start with a connection test |

For failures, record version, error and affected step. Check data path and logs.
An older application is not automatically compatible with a migrated database.
For rollback, restore the matching application, data and configuration snapshot together.

**Evidence boundary:** The UI and restore exercise were tested in the local demo. Instructions
were checked against startup/migration code and the runbook; these pictures are not Windows or Docker update acceptance.
[Detailed runbook](https://github.com/ichwars/RailKeeper/blob/main/docs/production-runbook.md).
