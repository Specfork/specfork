# Backup

**Status:** Draft · **Prefix:** BAK

## Purpose

Survive a lost or new phone without trusting the server with the secrets.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Vault | user, salt, kdf_params, ciphertext, version, updated_at | ids, bytes, json, bytes, int, time | yes | key from backup password via a memory-hard KDF |
| Device | user, name, added_at, last_sync | ids, text, time, time | yes | ≤ 10 |
| ExportFile | format, encrypted | enum, bool | no | format: own encrypted JSON, plain otpauth URI list, QR codes |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BAK-1 | Backup is off until the user turns it on and sets a backup password of at least 10 characters; the password never leaves the device. | given backup on, when the server's copy is inspected, then it holds only ciphertext and KDF parameters |
| BAK-2 | Changes to accounts are encrypted and uploaded within 10 s; other devices of the user download and decrypt them with the same password. | given an account added on the phone, when the tablet syncs, then it appears there |
| BAK-3 | Restoring on a new device needs sign-in and the backup password; a wrong password can't decrypt and shows `wrong_password`. | given a wrong password, when restoring, then the error is `wrong_password` and nothing is restored |
| BAK-4 | A forgotten backup password can't be recovered; the user is told this when setting it. | given setup, when the password is set, then the warning is shown and must be confirmed |
| BAK-5 | Export writes an encrypted file, or after a confirmation warning, a plain list of `otpauth://` URIs or QR codes to scan into another app. | given plain export, when chosen, then a warning must be confirmed first |
| BAK-6 | Import reads the app's own files, `otpauth://` lists, and common export formats of other authenticator apps. | given a list of 3 URIs, when imported, then 3 accounts are added |
| BAK-7 | Removing a device from the backup stops it syncing; it keeps its local accounts. | given the tablet removed, when it next syncs, then it is refused and its accounts stay locally |

## Examples

- server copy → ciphertext only
- wrong backup password → `wrong_password`
- plain export → warning first
- 3 URIs imported → 3 accounts
