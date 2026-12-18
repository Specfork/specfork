# Sync

**Status:** Draft · **Prefix:** SYNC

## Purpose

Keep a vault the same on several devices without the server being able to read it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| RemoteVault | id, user, name, salt, key_check | ids, text, bytes, bytes | yes | ≤ 10 per user |
| FileRecord | vault, path_cipher, content_cipher, hash, version, deleted, device, at | ids, bytes, bytes, hex, int, bool, id, time | yes | file ≤ 200 MB |
| SyncSettings | device, vault, excluded_folders, sync_settings_dir, file_types | ids, list, bool, set | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SYNC-1 | File names and contents are encrypted on the device with a key derived from a vault password the server never receives; a wrong password is detected by `key_check` without trying to decrypt files. | given a wrong vault password, when connecting, then the error is `wrong_password` and nothing is downloaded |
| SYNC-2 | Changes are uploaded within 10 s and other devices online get them within 10 s. | given two devices online, when a note is edited on one, then the other shows it within 20 s |
| SYNC-3 | When two devices changed the same Markdown note since the last sync, the changes are merged line by line; when they touch the same lines, both versions are kept with conflict markers and the user is told. | given different paragraphs edited on two devices, when synced, then the note has both edits |
| SYNC-4 | Other files that conflict keep the newest version and save the other as "name (conflict <device> <date>)". | given an image changed on two devices, when synced, then one conflict copy is created |
| SYNC-5 | Version history keeps every synced version of a file for 12 months and can restore one; deleted files can be restored in that time too. | given a note deleted 3 months ago, when restored, then it comes back with its last content |
| SYNC-6 | Folders and file types can be excluded per device; excluded files are left alone on both sides. | given folder Private excluded on the phone, when syncing, then the phone never downloads it |
| SYNC-7 | Without sync the app makes no network calls besides optional update checks, which can be turned off. | given sync off and update checks off, when the app runs, then it makes no network requests |

## Examples

- wrong vault password → `wrong_password`, nothing downloaded
- different paragraphs on two devices → merged
- same lines changed → conflict markers + notice
- Private excluded on phone → not downloaded
