---
title: Create and edit a coach set
description: Create and edit a coach set.
audience: user
status: stable
reviewedVersion: 0.3.5
lastReviewed: 2026-12-28
---

# Create and edit a coach set

**Goal:** Maintain shared product information once while finding each coach separately.
Use Admin or Editor and synthetic exercise data.

## 1. Create a two-coach set

1. Open **Vehicle inventory > New vehicle** and choose **Set** entry.
2. Name it **Demo-Wagenset**, manufacturer **Roco**, article number **DEMO-SET**, gauge **H0**.
3. Choose a suitable category, for example **Personenwagen**, and a vehicle count of **2**.
4. Select **Continue to article data**. Review a suggestion or continue without adopting one.
5. Under **Vehicle details**, complete the shared set fields and the **Vehicle 1** and **Vehicle 2**
   tabs. Supply suitable subtypes and distinct names or vehicle numbers.
6. Review the fields and save the set.

<GuideFigure name="vehicle-set" alt="First set creation step with shared basics and two planned member vehicles." caption="Guided creation starts with type and basic data. Article data and individual vehicles follow in separate steps. Synthetic v0.3.0 demo." />

**Expected:** One set inventory number and two independent vehicle inventory numbers.
The active set scheme supplies the set number; members use their matching vehicle schemes.

## 2. Find members again

Search inventory for **Demo-Wagenset** and expand its row using the arrow.

<GuideFigure name="set-members" alt="Expanded demo coach set with its two individually managed members." caption="The actual two-coach set in inventory. Searching by set name keeps its members together." />

Open an individual coach to inspect its vehicle number or technical details.
In inventory, **Actions** stays visible when scrolling horizontally.

## 3. Change shared information

Select **Edit** on the set row rather than a member row.
Change the shared article number from **DEMO-SET** to **DEMO-SET-2**.

<GuideFigure name="set-shared-edit" alt="Set editor with its shared article number changed before saving." caption="The shared record is being edited. This does not replace the two coaches' individual vehicle numbers." />

Select **Save**, reopen the set and check **DEMO-SET-2**, two members and their distinct vehicle
numbers. This shared change was actually saved in the demo.

| Information | Edit at |
| --- | --- |
| Shared article number, EAN, purchase and packaging | Set |
| Vehicle number or individual technical detail | Individual vehicle |
| Set image and shared attachments | **Uploads** in the set dialog |
| Individual coach images | That vehicle's Uploads |

## 4. Compare and adopt catalog revisions

The set view shows saved set details and their article basis under **Article revisions**.
Select **Edit** to review a revision or draft a new article in **General**. Select only the fields
you want to adopt now. Individual values are initially protected. Confirmation saves the set's
article revision without changing its member vehicles.

Unsaved set details and the article draft survive switching to **Uploads**. If confirmation changes
a field you are also editing, the dialog shows both values. Explicitly choose the saved values or
your draft before saving set details. **Cancel** discards unsaved set details; confirmed article
and image actions remain saved.

After an unknown save result or a failed refresh, **Save** remains disabled. **Reload the saved view**
reads the current set without repeating confirmation. Refresh the article comparison afterwards
if necessary. [Field selection and article revisions](./index#adopt-selected-article-revision-values).

## 5. Manage shared attachments

Open **Edit set > Uploads**. Below the set image, upload or drop a manual, receipt or
other attachment. Add a category and note if needed. The set view offers preview and
download. The editor can download selected attachments as a ZIP, delete them or save
matching web documents to the set.

RailKeeper saves confirmed uploads and deletions and saved attachment details directly
to the set. Deleting its last vehicle opens a warning that the set and its attachments
will be deleted too.

## 6. Transfer related data

CSV/JSON transfer can carry set structure, but contains no media and not all vehicle subrecords.
For a complete compatible move, use an application backup.
[Export limits](../import-export/exports) · [Practice a restore](../../administration/restore-exercise).
