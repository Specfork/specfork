# Privacy

**Status:** Draft · **Prefix:** SEC

## Purpose

Keep a diary truly private, and never lock the writer in.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Key | user, wrapped_key, salt, recovery_hint | ids, bytes, bytes, text | yes | journal key wrapped by a key from the user's passphrase or a saved recovery key |
| SyncRecord | user, object, ciphertext, version, updated_at | ids, id, bytes, int, time | yes | — |
| Lock | device, method, timeout_s | ids, enum, int | no | method: biometric, passcode |
| Export | user, format, journals, range | ids, enum, ids, range | no | format: JSON with media, Markdown, PDF |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SEC-1 | Encrypted journals sync as ciphertext; the server can't read entry text, media or metadata like place. | given an encrypted entry, when the server copy is inspected, then no plain text or place is in it |
| SEC-2 | A new device needs the encryption key, entered as the recovery key or unlocked by an existing signed-in device. | given a new phone without the key, when it signs in, then entries stay locked until the key is given |
| SEC-3 | Losing both the key and every device means the encrypted entries can't be recovered; the user saves the recovery key when turning encryption on. | given encryption turned on, when set up, then the recovery key is shown and must be confirmed saved |
| SEC-4 | The app locks after the chosen time in the background and asks for biometrics or a passcode. | given timeout 60 s, when back after 2 minutes, then unlocking is asked |
| SEC-5 | Edits from several devices sync; if the same entry changed on two devices, both versions are kept for the user to choose. | given two devices edited one entry offline, when synced, then a conflict copy is shown |
| SEC-6 | Exports include text, metadata and media, in JSON (re-importable), Markdown folders, or PDF; a printed book can be made from a date range. | given a JSON export imported into a new account, when done, then all entries and photos are back |

## Examples

- server copy → no plain text
- new phone without key → locked
- 2 minutes away with 60 s timeout → unlock asked
- JSON export → re-imports fully
