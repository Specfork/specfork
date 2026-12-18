# Files

**Status:** Draft · **Prefix:** XFR

## Purpose

Send files between viewer and host during a session.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Transfer | id, session, direction | ids, enum | yes | to_host, to_viewer |
| Transfer | items | list of {path, size} | yes | files and folders, recursive |
| Transfer | destination | path | yes | folder on the receiving side |
| Transfer | status, bytes_done, bytes_total | enum, int, int | yes | queued, running, paused, done, failed, cancelled |
| Transfer | conflict_rule | enum | yes | ask (default), overwrite, skip, rename |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| XFR-1 | File transfer needs the `files` permission; without it the transfer view is unavailable. | given files not granted, when the viewer opens file transfer, then the error is `forbidden` |
| XFR-2 | The viewer browses both sides' folders and sends files or whole folders either way; folder structure is kept. | given folder "docs" with 2 sub-folders, when sent to the host, then the host has "docs" with both sub-folders |
| XFR-3 | Progress shows bytes done and total per transfer; transfers run one at a time in the order queued. | given 2 queued transfers, when the first runs, then the second stays `queued` until it is done |
| XFR-4 | A name clash follows `conflict_rule`; `rename` adds " (1)", " (2)" before the extension. | given "a.txt" exists and rule rename, when "a.txt" arrives, then it is saved as "a (1).txt" |
| XFR-5 | A transfer interrupted by a dropped connection resumes from the last fully written 1 MB block when the session reconnects. | given a 100 MB transfer cut at 40.5 MB, when the session reconnects, then it resumes at 40 MB |
| XFR-6 | Each received file is checked against the sender's hash; a mismatch deletes the file and marks the item failed. | given a corrupted block, when the file completes, then it is deleted and the item is `failed` |
| XFR-7 | Files are written with the receiving user's permissions only; paths leaving the destination folder (`..`) are refused. | given an item named "../x", when it arrives, then it is refused and nothing is written outside the destination |
| XFR-8 | Every sent or received file is recorded in the session log ([SES-9](sessions.md)) with name, size and direction. | given 2 files sent, when the log is read, then it lists both with their sizes |

## Examples

- rule rename, "a.txt" exists → "a (1).txt"
- cut at 40.5 MB → resume at 40 MB
- item "../x" → refused
- files not granted → `forbidden`
