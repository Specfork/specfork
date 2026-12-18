# Sync

**Status:** Draft · **Prefix:** SYNC

## Purpose

Use notes on every device, with or without a connection, and take them out at any time.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Device | id, user, name, last_sync | ids, text, time | yes | ≤ 10 per user |
| ChangeLog | user, seq, object, kind, at | ids, int, ids, enum, time | yes | kind: upsert, delete |
| OfflineNotebook | device, notebook | ids | no | whole notebook kept on the device |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SYNC-1 | Devices sync changes since their last sequence number within 10 s when online; desktop apps keep every note locally, phones keep chosen offline notebooks and recently opened notes. | given a phone with notebook Trips offline, when in flight mode, then all Trips notes open |
| SYNC-2 | Edits made offline sync when the device is back online. | given 3 notes edited offline, when online, then all 3 reach the server |
| SYNC-3 | When the same note changed on two devices since the last sync, the server version stays and the other is saved as a "conflicting changes" note next to it. | given both devices edited note X, when the second syncs, then a conflict note is created |
| SYNC-4 | Attachments sync after note text, so notes show quickly and attachments follow. | given a note with a 50 MB PDF, when synced, then the text shows before the PDF arrives |
| SYNC-5 | Notebooks and notes export as Markdown files with attachments, as HTML, and in an open XML format other note apps import; all notes export in one ZIP. | given a notebook of 10 notes, when exported as Markdown, then the ZIP has 10 .md files and an attachments folder |
| SYNC-6 | Notes can be imported from that XML format and from Markdown folders, keeping titles, tags, dates and attachments. | given an import of 5 notes with tags, when done, then 5 notes with those tags exist |

## Examples

- Trips offline on phone, flight mode → notes open
- both devices edited X → conflict note
- 50 MB PDF → text first, PDF later
- 10 notes to Markdown → 10 .md files
