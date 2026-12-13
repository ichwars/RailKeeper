---
layout: home
title: Manage your model railway collection locally
description: Vehicles, pictures, documents, maintenance and decoder data in one place. RailKeeper for Windows and Docker, with an English and German handbook.
audience: reference
status: stable
reviewedVersion: 0.3.2
lastReviewed: 2026-12-13
hero:
  name: RailKeeper
  text: Your model railway collection in one place
  tagline: Keep vehicles, pictures, documents, maintenance and decoder data together. Locally on your computer or home server. Free and open source.
  image:
    src: /brand/railkeeper-mark.png
    alt: RailKeeper
  actions:
    - theme: brand
      text: Download for Windows
      link: https://github.com/ichwars/RailKeeper/releases/latest
    - theme: alt
      text: Start with Docker
      link: /try#docker
    - theme: alt
      text: Try with sample data
      link: /try#sample-data
features:
  - title: Find your stock
    details: Record locomotives, coaches and sets, search by manufacturer or inventory number, and bring in your own tables with an import preview.
    link: /guide/vehicles/
  - title: Documents with their vehicle
    details: Keep pictures, manuals and attachments with the right model. Add decoder data and functions as you need them.
    link: /guide/vehicles/media
  - title: Keep track of maintenance
    details: Document cleaning, repairs and modifications. Look up work that is due and the condition of your vehicles.
    link: /guide/vehicles/maintenance
---

## See how RailKeeper works

Start with one locomotive or import an existing list.
You do not need a command station to manage your collection.
The pictures show synthetic sample data in a separate demo installation.

### 1. Search your collection

Find a model and open its record. Vehicles from a shared box can be grouped as a set.

<GuideFigure name="vehicles" alt="Vehicle inventory with a demo locomotive, coaches and an expandable set." caption="Stock, filters and vehicle sets at a glance. Click for the full picture." />

### 2. Add pictures and documents

Keep photos and documents with the vehicle so that its manual is easy to find later.

<GuideFigure name="media" alt="Vehicle editor with picture and attachment sections and upload buttons." caption="Manage pictures and attachments directly on the vehicle." />

### 3. Plan the next service

Record completed work and what still needs doing.

<GuideFigure name="maintenance" alt="Vehicle maintenance section showing a planned cleaning entry." caption="Plan maintenance and look up its history on the vehicle." />

## Your first try

The [tester quick start](try) takes you from startup through importing two sample vehicles
to adding a third vehicle with a picture. The downloads and a short checklist are on the same page.

Windows x64 has an installer. AMD64 and ARM64 Docker images are available for your home server.
Use the [handbook](guide/) for the next tasks and the
[installation guide](administration/deployment-configuration) for ongoing operation.

[Code signing policy for Windows](reference/code-signing-policy)

The pictures show **v0.3.0** with synthetic demo data. See the
[release notes](https://github.com/ichwars/RailKeeper/releases/tag/v0.3.2) and
[changelog](https://github.com/ichwars/RailKeeper/blob/main/CHANGELOG.md#032---2026-12-13) for the current stable release.

## How is RailKeeper tested?

[Release checks](reference/releases-and-support) link to the evidence for published versions.
Follow the [independent build and restore guide](https://github.com/ichwars/RailKeeper/blob/main/docs/independent-qualification.md#english)
to verify a build yourself. The [restore exercise](administration/restore-exercise) walks through
exporting, importing into a separate instance and comparing the restored data.

## Share your experience

Tell us what worked and where you got stuck in
[Discussions](https://github.com/ichwars/RailKeeper/discussions/categories/general).
Use the [feedback questions](try#feedback) for your first report.

Does RailKeeper help you? Support the project with a
[star on GitHub](https://github.com/ichwars/RailKeeper).
