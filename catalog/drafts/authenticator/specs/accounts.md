# Accounts

**Status:** Draft · **Prefix:** ACC

## Purpose

Add a two-factor account in seconds and keep the list easy to scan.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Account | id, issuer, label, secret, kind, algorithm, digits, period, counter | ids, text, text, base32, enum, enum, int, int, int | yes | kind: totp, hotp; algorithm: SHA1, SHA256, SHA512; digits 6–8; period 15–120 s |
| Account | icon, group, position, favourite | text, text, index, bool | no | icon from a built-in set by issuer |
| Secret | storage | encrypted in the device's secure key store | yes | never leaves the device unencrypted |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ACC-1 | Scanning a QR code with an `otpauth://` URI adds the account with its issuer, label, secret, algorithm, digits and period; missing values default to SHA1, 6 digits, 30 s. | given otpauth://totp/Shop:ana@x.co?secret=JBSWY3DPEHPK3PXP&issuer=Shop, when scanned, then account Shop / ana@x.co is added |
| ACC-2 | `otpauth-migration` QR codes carrying several accounts at once are read too. | given a migration QR with 5 accounts, when scanned, then 5 accounts are added |
| ACC-3 | Accounts can be added by typing the secret, which is checked to be valid base32 of at least 80 bits. | given secret "ABC", when saved, then the error is `secret_too_short` |
| ACC-4 | Adding an account with the same issuer, label and secret as an existing one is refused as a duplicate. | given the same QR scanned twice, when added, then the second is refused |
| ACC-5 | Issuer and label can be edited; the secret, algorithm and period can't be changed after adding. | given an account, when edited, then only issuer, label, icon and group are editable |
| ACC-6 | Accounts sort by the user's order, with favourites first, and can be grouped and searched by issuer and label. | given "shop" typed, when searched, then accounts with Shop in the issuer show |
| ACC-7 | Deleting an account asks for confirmation and warns that the user may lose access to the service. | given delete, when tapped, then a warning is shown before deleting |
| ACC-8 | Screenshots and screen recording of the app are blocked where the system allows it. | given a screenshot attempt, when made, then the system shows it blocked |

## Examples

- otpauth://totp/Shop:ana@x.co?… → Shop / ana@x.co
- migration QR with 5 → 5 accounts
- secret "ABC" → `secret_too_short`
- same QR twice → refused
