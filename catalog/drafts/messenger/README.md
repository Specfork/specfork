---
specfork: 1
name: "@specfork/messenger"
summary: End-to-end encrypted messaging between people and in groups, with photos, voice notes and files, delivery and read receipts, disappearing messages, and linked devices that share one account.
license: CC-BY-4.0
tags: [messaging, chat, encryption, privacy, mobile]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Messenger

A personal messaging app on the phone, with linked desktop and web apps. People message each
other one to one and in groups, send photos, voice notes and files, and see when messages
arrive and are read. Everything is end-to-end encrypted, so the server only passes along
ciphertext it can't read.

Inspired by apps like WhatsApp and Viber.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [accounts.md](specs/accounts.md) | ACC | Phone or username sign-up, contacts, profile, linked devices, blocking |
| [encryption.md](specs/encryption.md) | E2E | Keys, sessions, safety numbers, what the server stores |
| [chats.md](specs/chats.md) | CHAT | Messages, receipts, groups, replies, reactions, disappearing messages |
| [media.md](specs/media.md) | MEDIA | Photos, videos, voice notes, files, backups |

Sessions on each device follow `@specfork/auth`; push notifications carry no message content.
