---
specfork: 1
name: "@specfork/cycle-tracker"
summary: Log periods, symptoms and moods, predict the next period and fertile window from past cycles, get reminders, and keep all health data on the device unless the user chooses an encrypted backup.
license: CC-BY-4.0
tags: [health, menstrual-cycle, privacy, tracking, personal]
requires:
  "@specfork/auth": "^0.3.0"
---

# Cycle tracker

People who menstruate log their periods and how they feel, and the app predicts the next
period and the fertile window from their own history. Reminders come before a period is due
and for pills. Because this is sensitive health data, it stays on the phone by default, with
no account, no ads and no sharing; an optional backup is end-to-end encrypted.

Inspired by apps like Flo and Clue.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [logging.md](specs/logging.md) | LOG | Period days, flow, symptoms, moods, temperature, notes |
| [predictions.md](specs/predictions.md) | PRED | Cycle length, next period, fertile window, irregular cycles, reminders |
| [privacy.md](specs/privacy.md) | PRIV | On-device storage, app lock, encrypted backup, export, deletion |

The app works without an account; `@specfork/auth` is used only for the optional encrypted backup.
Predictions are estimates, not medical advice or contraception, and the app says so.
