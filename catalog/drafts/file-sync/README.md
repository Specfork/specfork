---
specfork: 1
name: "@specfork/file-sync"
summary: Files and folders kept in sync across computers and phones, shared folders, share links with expiry and password, version history, trash, previews and storage quotas.
license: CC-BY-4.0
tags: [files, sync, storage, sharing, backup]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# File sync

Each person has a cloud folder that a desktop app keeps in sync with a folder on every
computer, and that phones and the web show on demand. Folders are shared with other people,
files are shared by link, and every change keeps the earlier version. Deleted files wait in
the trash before they are gone.

Inspired by apps like Dropbox, Google Drive and OneDrive.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [files.md](specs/files.md) | FILE | Files, folders, upload and download, previews, search, quota |
| [sync.md](specs/sync.md) | SYNC | Desktop and phone clients, change feed, conflicts, selective sync |
| [sharing.md](specs/sharing.md) | SHARE | Shared folders, roles, share links, file requests |
| [history.md](specs/history.md) | HIST | Versions, trash, restore, activity |

People sign in with `@specfork/auth`; a team account (`@specfork/teams`) adds team folders and
admin controls over sharing.
