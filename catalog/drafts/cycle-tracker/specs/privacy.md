# Privacy

**Status:** Draft · **Prefix:** PRIV

## Purpose

Treat reproductive health data as the user's alone.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| LocalStore | data, encrypted_at_rest | bytes, bool | yes | always encrypted on the device |
| Backup | user, ciphertext, salt, updated_at | ids, bytes, bytes, time | no | key from a passphrase the server never sees |
| AppLock | method, timeout_s | enum, int | no | biometric, PIN |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PRIV-1 | All data is stored on the device, encrypted at rest; with no backup the app makes no network requests except optional update checks. | given backup off, when the app runs, then it sends no health data anywhere |
| PRIV-2 | The app has no ads, no third-party analytics or tracking libraries, and shares data with no one. | given the app's network traffic, when inspected, then no third-party analytics calls exist |
| PRIV-3 | The optional backup is end-to-end encrypted with a passphrase; a wrong passphrase can't restore. | given a wrong passphrase, when restoring, then nothing is restored |
| PRIV-4 | An app lock with biometrics or PIN protects the app after the set timeout. | given timeout 0, when the app reopens, then unlocking is asked |
| PRIV-5 | Data exports as CSV and JSON; a summary PDF of the last 6 cycles can be made to show a doctor. | given a PDF export, when made, then it lists the last 6 cycles and symptoms |
| PRIV-6 | Deleting all data wipes the device store and the backup, after one confirmation. | given delete all confirmed, when done, then no logs remain and the backup is gone |

## Examples

- backup off → no health data sent
- no third-party analytics
- wrong passphrase → nothing restored
- delete all → device and backup wiped
