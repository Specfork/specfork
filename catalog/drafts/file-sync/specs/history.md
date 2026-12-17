# History

**Status:** Draft · **Prefix:** HIST

## Purpose

Undo mistakes: earlier versions, a trash, and a record of who changed what.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Version | id, file, size, content_hash, at, by, device | ids, int, hex, time, id, id | yes | kept per HIST-1 |
| TrashItem | node, original_path, deleted_at, deleted_by | ids, text, time, id | yes | kept 30 days (team plans up to 180) |
| Activity | space, node, user, kind, at | ids, enum, time | yes | kind: added, edited, moved, renamed, deleted, restored, shared; kept 1 year |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| HIST-1 | Each file keeps every version for 30 days and at least the last 10 versions; older ones are removed by a daily job. | given 12 versions all older than 30 days, when the job runs, then 10 remain |
| HIST-2 | Restoring a version makes a new version with that content; nothing is lost. | given versions v1, v2, when v1 is restored, then v3 equals v1 |
| HIST-3 | Old versions count against the quota; the version list shows each one's size and author. | given 3 versions of 1 MB, when the quota is shown, then they count 3 MB |
| HIST-4 | Deleting moves files to the trash, which keeps their path; restoring puts them back, re-creating missing parent folders. | given a/b/c.txt deleted with folder a, when c.txt is restored, then a/b/c.txt exists again |
| HIST-5 | Deleting a folder puts it in the trash as one item; restoring it restores its content as it was when deleted. | given folder X with 5 files deleted, when X is restored, then the 5 files are back |
| HIST-6 | Emptying the trash, or items aging out, deletes them permanently and frees their quota. | given 2 GB in the trash, when it is emptied, then used space drops by 2 GB |
| HIST-7 | Folder rewind restores a whole folder to how it was at a chosen time in the last 30 days, as one undoable action. | given many files changed by mistake at 14:00, when the folder is rewound to 13:59, then every file is as it was at 13:59 |
| HIST-8 | The activity list shows who did what in a folder, newest first, filterable by person and kind. | given Ben renamed a file, when the activity loads, then "Ben renamed a.txt to b.txt" shows |
| HIST-9 | Many deletions by one device within an hour (over 500 files) notify the space owner with a link to restore them. | given 800 deletions in 10 minutes, when noticed, then the owner gets a notification with a restore link |

## Examples

- 12 old versions → 10 kept
- restore v1 of v1, v2 → v3 = v1
- a/b/c.txt restored after a was deleted → a/b recreated
- rewind to 13:59 → folder as at 13:59
