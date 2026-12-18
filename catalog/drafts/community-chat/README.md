---
specfork: 1
name: "@specfork/community-chat"
summary: Community servers with text and voice channels, categories, roles with fine permissions, invite links, threads, direct messages, moderation tools, audit log and bots.
license: CC-BY-4.0
tags: [chat, community, voice, moderation, bots]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Community chat

Anyone creates a server for a community (a game, a class, an open-source project) and invites
people by link. Channels are text or voice, grouped in categories. Roles give members colors
and permissions, down to single channels. Moderators keep order with timeouts, bans, filters
and an audit log, and bots add commands and automation.

Inspired by apps like Discord.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [servers.md](specs/servers.md) | SRV | Servers, channels, categories, invites, membership |
| [roles.md](specs/roles.md) | ROLE | Roles, permissions, channel overrides |
| [messages.md](specs/messages.md) | MSG | Text channels, threads, reactions, direct messages, notifications |
| [voice.md](specs/voice.md) | VOICE | Voice channels, speaking, screen share, stages |
| [moderation.md](specs/moderation.md) | MOD | Timeouts, kicks, bans, filters, verification, audit log, bots |

People sign in with `@specfork/auth`; one account joins many servers.
