---
specfork: 1
name: "@specfork/authenticator"
summary: Keep two-factor accounts on your phone and show their time-based one-time codes, add them by QR code, lock the app, and back them up end-to-end encrypted with import and export.
license: CC-BY-4.0
tags: [security, two-factor, otp, privacy, mobile]
requires:
  "@specfork/auth": "^0.3.0"
---

# Authenticator

Many services ask for a 6-digit code from an app when signing in. This app holds the secrets
for those accounts, shows the current code for each with a countdown, and adds new ones by
scanning the QR code a service shows. The app locks with the phone's biometrics, and an
optional backup is encrypted with a password only the user knows, so a lost phone doesn't
lock them out.

Inspired by apps like Authy and Google Authenticator.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [accounts.md](specs/accounts.md) | ACC | Adding accounts, QR and URI format, editing, ordering |
| [codes.md](specs/codes.md) | CODE | Time and counter codes, display, copying, app lock |
| [backup.md](specs/backup.md) | BAK | Encrypted backup and sync, import, export, recovery |

The app works offline without an account; `@specfork/auth` is needed only for the backup.
