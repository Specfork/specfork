# Codes

**Status:** Draft · **Prefix:** CODE

## Purpose

Show the right code at the right moment, and keep the app closed to others.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| CodeView | account, code, next_code, seconds_left | ids, text, text, int | yes | computed, never stored |
| LockSettings | enabled, method, timeout_s | bool, enum, int | yes | method: biometric, passcode; timeout 0–300 |
| DisplaySettings | hide_codes, show_next, group_digits | bool, bool, bool | yes | false, true, true |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CODE-1 | TOTP codes follow RFC 6238 from the device clock: counter = floor(unix time ÷ period). | given secret 12345678901234567890 (ASCII), SHA1, 8 digits, at unix time 59, when computed, then the code is 94287082 |
| CODE-2 | HOTP codes follow RFC 4226; tapping "next" increments the counter and saves it before showing the code. | given counter 0 and the RFC secret, when next is tapped, then the code shown is for counter 1, 287082 |
| CODE-3 | Each code shows with a countdown; in the last 5 s the next code is also shown. | given 4 s left, when viewed, then current and next codes show |
| CODE-4 | Tapping a code copies it; the clipboard is cleared after 30 s if it still holds the code. | given a copied code, when 30 s pass, then the clipboard is empty |
| CODE-5 | With hide_codes on, codes show as dots until tapped. | given hide on, when the list shows, then codes are hidden |
| CODE-6 | With the lock on, opening the app or returning after the timeout asks for biometrics or the passcode. | given timeout 60 s, when the app returns after 2 minutes, then it asks to unlock |
| CODE-7 | A clock more than 30 s off from network time shows a warning, since codes would be wrong. | given the device clock 45 s fast, when the app opens, then a clock warning shows |

## Examples

- RFC secret, SHA1, 8 digits, t = 59 → 94287082
- HOTP next from 0 → 287082
- copied code, 30 s later → clipboard cleared
- clock 45 s off → warning
