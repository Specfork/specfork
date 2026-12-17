# Servers

**Status:** Draft · **Prefix:** SRV

## Purpose

Create a community space, organise its channels, and let people in.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Server | id, owner, name, icon, description, rules_channel, default_notifications | ids, text, image, text, id, enum | yes | name 2–100; ≤ 100 servers joined per user |
| Category | id, server, name, position | ids, text, index | no | ≤ 50 |
| Channel | id, server, category, kind, name, topic, position, slow_mode_s, age_restricted | ids, enum, text, text, index, int, bool | yes | kind: text, voice, announcement, forum, stage; ≤ 500 channels |
| Member | server, user, nickname, joined_at, roles | ids, text, time, list | yes | — |
| Invite | code, server, channel, creator, max_uses, uses, expires_at | text, ids, int, int, time | yes | expiry: 30 min to never; default 7 days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRV-1 | The creator owns the server and has every permission; ownership can be transferred to another member. | given ownership transferred to Ben, when done, then Ben has every permission and Ana is a member |
| SRV-2 | Invites join a person to the server and land them in the invite's channel; expired or used-up invites answer `invite_invalid`. | given max_uses 1 used once, when another person uses it, then the error is `invite_invalid` |
| SRV-3 | Channels sort by position within categories; dragging a channel into a category syncs its permissions to the category unless changed later. | given a channel dragged into category Staff, when synced, then it has Staff's permissions |
| SRV-4 | Slow mode lets each member send one message per N seconds in that channel; people with "manage messages" are exempt. | given slow mode 30 s, when a member posts twice in 10 s, then the second is refused with `slow_mode` |
| SRV-5 | Announcement channels can be followed by other servers; posts published there are copied into the following channels. | given server B follows A's announcements, when A publishes, then the post appears in B's channel |
| SRV-6 | Forum channels hold posts as threads with titles and tags; the list sorts by recent activity or creation. | given a forum, when a post is created, then it shows as a thread with its title |
| SRV-7 | Age-restricted channels ask members to confirm their age once before showing. | given an age-restricted channel, when first opened, then a confirmation shows |
| SRV-8 | Leaving a server removes the member and their roles; their messages stay. | given Ben leaves, when his old messages load, then they still show with his name |

## Examples

- invite used up → `invite_invalid`
- slow mode 30 s, two posts in 10 s → `slow_mode`
- follow announcements → posts copied
- channel dragged into Staff → Staff's permissions
