---
specfork: 1
name: "@specfork/remote-desktop"
summary: See and control another computer by device ID and one-time password, with host consent, unattended access, end-to-end encryption, file transfer and session logs.
license: CC-BY-4.0
tags: [desktop, remote-access, support]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
---

# Remote desktop

A host app runs on a computer and shows a device ID and a one-time password. Someone with
the viewer app enters them, the person at the host accepts, and the viewer sees the screen
and controls mouse and keyboard. Devices can also be set up for unattended access and kept
in a team address book. Traffic is encrypted end to end; a relay server is used only when a
direct connection fails.

Inspired by apps like TeamViewer and AnyDesk.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [devices.md](specs/devices.md) | DEV | Device IDs, one-time and permanent passwords, presence, address book |
| [sessions.md](specs/sessions.md) | SES | Connecting, consent, permissions, encryption, relay, ending, session log |
| [streaming.md](specs/streaming.md) | STR | Screen, displays, quality, input, clipboard |
| [files.md](specs/files.md) | XFR | File transfer in both directions |

Accounts (`@specfork/auth`) and teams (`@specfork/teams`) are needed only for the address book
and account-based access; connecting by ID and password works without an account.
