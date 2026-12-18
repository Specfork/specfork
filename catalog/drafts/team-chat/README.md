---
specfork: 1
name: "@specfork/team-chat"
summary: Team messaging with public and private channels, direct messages, threads, mentions, reactions, files, unread tracking, search, notification settings and integrations.
license: CC-BY-4.0
tags: [saas, chat, messaging, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Team chat

A team talks in channels organised by topic, in direct messages and in threads. Messages
carry formatting, mentions, reactions and files; each person sees what they haven't read yet,
finds old messages with search, and chooses what notifies them. Other tools post into
channels through incoming webhooks and receive events through outgoing ones.

Inspired by apps like Slack and Microsoft Teams.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [channels.md](specs/channels.md) | CHN | Public and private channels, direct and group messages, membership, archive |
| [messages.md](specs/messages.md) | MSG | Posting, formatting, edit, delete, mentions, reactions, pins, files, unread |
| [threads.md](specs/threads.md) | THR | Replies, followers, thread unread |
| [search.md](specs/search.md) | SRCH | Search syntax, scope, ordering |
| [alerts.md](specs/alerts.md) | ALRT | Notification levels, do-not-disturb, integrations |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`. Messages reach
open sessions within 1 second.
