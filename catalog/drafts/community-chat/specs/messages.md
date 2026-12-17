# Messages

**Status:** Draft · **Prefix:** MSG

## Purpose

Talk in channels, threads and private messages, and only be pinged for what matters.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Message | id, channel, author, text, attachments, embeds, reply_to, edited_at, pinned | ids, text, list, list, id, time, bool | yes | ≤ 4,000 chars; ≤ 10 attachments, 25 MB each |
| Thread | id, parent_channel, starter, name, archived, auto_archive_min | ids, text, bool, int | no | archive after 1 h, 24 h, 3 days or 7 days of no messages |
| DMChannel | id, members | ids | yes | 2–10 members |
| NotifySetting | user, server or channel, level, muted_until | ids, enum, time | yes | level: all, mentions, nothing |
| Emoji | server, name, image | ids, text, image | no | ≤ 100 per server |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MSG-1 | Messages appear for everyone in the channel within 1 s; Markdown formatting, spoilers `\|\|text\|\|` and code blocks are rendered. | given a message with a spoiler, when shown, then the text is hidden until clicked |
| MSG-2 | Replies quote the original; mentioning `@user` or `@role` notifies them; `@everyone` and `@here` need mention_everyone. | given no mention_everyone, when a member types @everyone, then nobody is notified |
| MSG-3 | Threads start from a message or in a forum, have their own members, and archive after inactivity; posting in an archived thread unarchives it. | given an archived thread, when someone posts, then it is active again |
| MSG-4 | Direct messages work between people who share a server, unless the receiver turned that off for the server; group DMs hold up to 10 people. | given Ben turned off DMs from server S, when Ana (only in S with him) messages him, then it is refused |
| MSG-5 | Unread channels are bold; mentions show a count badge on the channel and server. | given 2 mentions in a channel, when the sidebar loads, then the badge shows 2 |
| MSG-6 | Notification level per server and channel (all, mentions, nothing), plus mute for a time; the most specific setting wins. | given server mentions-only and channel all, when a message arrives in the channel, then the user is notified |
| MSG-7 | Custom server emoji can be used in that server by anyone, and elsewhere only by members of that server. | given Ben not in server S, when he tries S's emoji elsewhere, then it shows as text |
| MSG-8 | Links unfurl into embeds (title, description, image) unless the author suppresses them; private addresses are never fetched. | given a link to a public page, when posted, then an embed shows |

## Examples

- spoiler → hidden until clicked
- @everyone without permission → nobody notified
- post in archived thread → active again
- server mentions-only, channel all → notified
