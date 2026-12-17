---
specfork: 1
name: "@specfork/webmail"
summary: A fast web mail client for IMAP and SMTP accounts with threaded conversations, labels, search, snooze, send later and undo send, filters, signatures and keyboard shortcuts.
license: CC-BY-4.0
tags: [email, webmail, productivity, imap, communication]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Webmail

People read and write email in the browser from one or several existing mailboxes. Messages
group into conversations, labels and folders organise them, and search finds anything in
seconds. Snooze brings a message back later, send later and undo send prevent mistakes,
filters sort mail automatically, and every action has a keyboard shortcut.

Inspired by apps like Gmail, Outlook and Superhuman.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [accounts.md](specs/accounts.md) | ACCT | Connecting mailboxes, sync, identities, security |
| [mailbox.md](specs/mailbox.md) | MBX | Conversations, labels and folders, archive, search, reading |
| [compose.md](specs/compose.md) | COMP | Writing, replies, attachments, signatures, send later, undo send |
| [triage.md](specs/triage.md) | TRI | Snooze, filters, keyboard shortcuts, notifications, split inbox |

People sign in with `@specfork/auth`; mailbox passwords and tokens are stored encrypted.
