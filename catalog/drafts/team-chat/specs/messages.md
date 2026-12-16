# Messages

**Status:** Draft · **Prefix:** MSG

## Purpose

Posting, changing and reacting to messages, and keeping track of what each person has read.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Message | id, channel, author | ids | yes | id increases with time within a channel |
| Message | text | text | yes unless files | ≤ 40,000 chars, formatting per MSG-2 |
| Message | thread_root | message id | no | set for replies ([THR](threads.md)) |
| Message | files | list of file ids | no | ≤ 10; each file ≤ 1 GB |
| Message | edited_at, deleted_at | time | no | — |
| Reaction | message, user, emoji | ids, text | yes | unique triple; ≤ 50 distinct emoji per message |
| Pin | channel, message, by | ids | yes | ≤ 100 per channel |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MSG-1 | Members of a channel post in it; posting in a channel one isn't a member of is refused with `not_a_member`. | given Ana is not in channel c, when she posts there, then the error is `not_a_member` |
| MSG-2 | Formatting: `*bold*`, `_italic_`, `~strike~`, `` `code` ``, fenced code blocks, `> quote`, lists, and links; raw HTML is shown as text. | given text "<b>x</b>", when posted, then it shows literally as "<b>x</b>" |
| MSG-3 | Mentions: `@name` notifies that user if they can see the channel; `@channel` notifies all members; `@here` notifies members active in the last 10 minutes; `@channel` and `@here` in channels over 1,000 members need channel admin. | given a 1,500-member channel, when a member posts `@channel`, then the error is `forbidden` |
| MSG-4 | Authors edit their messages at any time (shown "edited"); authors delete their own; channel admins and team admins delete any; a deleted message with replies shows "This message was deleted" and keeps its thread. | given a deleted root with 3 replies, when the channel loads, then the placeholder and its 3 replies show |
| MSG-5 | A reaction toggles: the same user adding the same emoji again removes it; counts and who reacted are shown. | given Ana reacted 👍, when Ana adds 👍 again, then the 👍 count drops by 1 |
| MSG-6 | Any member pins or unpins messages; pinned messages list newest pin first. | given 100 pins, when a member pins another, then the error is `too_many_pins` |
| MSG-7 | Each member's `last_read` advances when they view the newest message; unread count = messages after `last_read` not by them; "mark unread" sets `last_read` to just before a chosen message. | given last_read at message 10 and messages 11–14 by others, when the sidebar loads, then the channel shows 4 unread |
| MSG-8 | Mentions of the user after `last_read` are counted apart and shown as a badge, also for channels set to `nothing`. | given level nothing and an @mention, when the sidebar loads, then the channel shows a mention badge |
| MSG-9 | A link in a message gets a preview (title, description, image) fetched from the page within 10 s, never from private or loopback addresses; the author can remove it. | given a link to an internal 10.x address, when posted, then no preview is fetched |
| MSG-10 | Messages load newest first, 50 per page, with a cursor; jumping to a message loads 25 before and after it. | given 200 messages, when I open the channel, then 50 messages and a cursor load |
| MSG-11 | Team setting `retention_days` (null = forever) deletes messages and files older than it daily. | given retention 365 and a message 366 days old, when cleanup runs, then it is gone |

## Examples

- last_read 10, others posted 11–14 → 4 unread
- Ana 👍 twice → no 👍 from Ana
- "<b>x</b>" → shown as text
- deleted root with 3 replies → placeholder + 3 replies
