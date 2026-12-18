---
specfork: 1
name: "@specfork/file-transfer"
summary: Send large files to anyone by link or email without an account, with an expiry date, download limits, an optional password, download notifications, and automatic deletion.
license: CC-BY-4.0
tags: [files, sharing, transfer, privacy, utilities]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# File transfer

Someone needs to send files too big for email. They drop them on a page, choose to get a link
or send it to email addresses, and set when it expires. Recipients see a simple download page,
the sender hears when files are downloaded, and everything is deleted when the transfer
expires.

Inspired by apps like WeTransfer.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [transfers.md](specs/transfers.md) | XFER | Uploading, link and email transfers, limits, expiry, password, deletion |
| [downloads.md](specs/downloads.md) | DL | Download page, previews, ZIP download, notifications, requests to upload |

Sending works without an account (email verified by a code); `@specfork/auth` accounts raise limits and keep a history.
