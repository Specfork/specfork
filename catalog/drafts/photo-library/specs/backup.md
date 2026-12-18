# Backup

**Status:** Draft · **Prefix:** BAK

## Purpose

The phone app backs up new photos and videos without being asked, and survives bad connections.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| DeviceSettings | device, user, enabled, folders, wifi_only, while_charging | ids, bool, list, bool, bool | yes | defaults: enabled false, all folders, wifi_only true, while_charging false |
| DeviceAsset | device, local_id, sha256, asset | ids, hex, id | yes | asset null until backed up |
| Upload | id, user, size, received, expires_at | ids, int, int, time | yes | chunks of 8 MB; expires 24 h after last chunk |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BAK-1 | The app sends the hashes of local items in the chosen folders; the server answers which it already has, and only the others are uploaded. | given 100 local photos of which 90 are already on the server, when backup runs, then 10 are uploaded |
| BAK-2 | Backup runs when the app opens and in the background whenever the phone allows, respecting `wifi_only` and `while_charging`. | given wifi_only on and only mobile data, when backup would run, then nothing is uploaded |
| BAK-3 | Uploads are resumable: the client asks how much was received and continues from there; an upload unfinished for 24 h is discarded. | given a 100 MB video cut at 48 MB, when the app retries within 24 h, then it continues from 48 MB |
| BAK-4 | The server checks the finished upload against the hash the client sent; a mismatch discards it and the app retries once. | given a corrupted upload, when it finishes, then it is discarded and retried |
| BAK-5 | Backed-up items keep their original files, including live-photo pairs, which are stored as one asset with a still and a short video. | given a live photo, when backed up, then one asset has both the still and the video |
| BAK-6 | "Free up space" lists local items that are backed up and not in the trash, with their total size, and deletes them from the phone after the user confirms. | given 50 backed-up items of 2 GB, when I free up space, then the app offers to remove 50 items, 2 GB |
| BAK-7 | Deleting a photo on the phone never deletes it from the library, and the reverse. | given a backed-up photo deleted on the phone, when I open the library, then the photo is still there |
| BAK-8 | The app shows backup status: items left, current item, and the last error with its reason. | given quota exceeded during backup, when I open status, then it says backup stopped: quota exceeded |

## Examples

- 100 local, 90 known → 10 uploaded
- wifi_only, on mobile data → 0 uploaded
- cut at 48 MB, retry → resume at 48 MB
- free up space: 50 items, 2 GB → offered for removal
