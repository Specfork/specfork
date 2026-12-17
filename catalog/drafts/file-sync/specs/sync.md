# Sync

**Status:** Draft · **Prefix:** SYNC

## Purpose

Keep the same files on every device, and settle it when two devices changed the same file.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Device | id, user, name, platform, last_seen | ids, text, enum, time | yes | platform: desktop, phone, web |
| Cursor | device, position | ids, int | yes | position in the space's change feed |
| Change | space, seq, node, kind, at, by_device | ids, int, ids, enum, time, id | yes | kind: create, update, move, delete; kept 90 days |
| SyncRule | device, folder, mode | ids, enum | no | mode: synced, online_only, excluded |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SYNC-1 | Every change in a space gets the next sequence number; a device asks for changes after its cursor and gets them in order. | given cursor 10 and changes 11–13, when the device polls, then it gets 11, 12, 13 |
| SYNC-2 | Devices are told of new changes within 5 s through a long-lived connection and fall back to polling every 60 s. | given a desktop online, when a file is added on the web, then it appears on the desktop within 5 s |
| SYNC-3 | A device away longer than the feed is kept (90 days) gets `cursor_expired` and does a full compare by hash, uploading nothing that is already the same. | given a laptop off for 100 days, when it returns, then it re-lists and only changed files transfer |
| SYNC-4 | An upload says which version it was based on; if the server has a newer one, the upload is kept as "name (conflicted copy from <device> <date>).ext" next to it. | given Ana and Ben both edit v3 offline, when Ben syncs second, then his file becomes a conflicted copy |
| SYNC-5 | Changes of a local file are sent only for the 4 MB blocks that changed. | given one byte changed in a 1 GB file, when synced, then one block is uploaded |
| SYNC-6 | Online-only files show in the local folder with name and size but take no space; opening one downloads it first. | given an online-only file, when opened, then it downloads and opens |
| SYNC-7 | Excluded folders aren't synced to that device; deleting one locally doesn't delete it in the cloud. | given folder Photos excluded, when it is missing locally, then it still exists in the cloud |
| SYNC-8 | A local deletion of more than 1,000 files at once asks the user to confirm before syncing it. | given 2,000 files deleted locally, when the client notices, then it asks before deleting them in the cloud |
| SYNC-9 | Names that the local system can't store (reserved words, characters, length) are kept in the cloud and shown on that device as not synced with the reason. | given a file named "con.txt" on a system that forbids it, when syncing, then it is listed as not synced |
| SYNC-10 | Phones can upload new photos and videos from the camera roll into a chosen folder, on Wi-Fi only by default. | given camera upload on and mobile data, when a photo is taken, then it waits for Wi-Fi |
| SYNC-11 | A user can see their devices and unlink one; an unlinked device stops syncing and, if chosen, deletes its local copy on next contact. | given remote wipe chosen, when the device connects, then its synced folder is removed |

## Examples

- cursor 10, changes 11–13 → 11, 12, 13
- both edit v3 → later one becomes "(conflicted copy …)"
- 1 byte changed in 1 GB → one 4 MB block
- 2,000 local deletions → confirm first
