# Chats

**Status:** Draft · **Prefix:** CHAT

## Purpose

Talk with one person or a group, and know when messages arrive and are read.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Chat | id, kind, members, name, avatar, disappearing_s, muted_until, pinned, archived | ids, enum, list, text, image, int, time, bool, bool | yes | kind: direct, group; groups ≤ 1,024 members |
| Message | id, chat, sender, sent_at, kind, body, reply_to, edited_at, deleted | ids, id, time, enum, text, id, time, bool | yes | text ≤ 65,536 chars |
| Receipt | message, device_owner, kind, at | ids, id, enum, time | yes | kind: delivered, read |
| GroupRole | chat, member, admin | ids, id, bool | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHAT-1 | A message shows one tick when the server has it, two when delivered to a recipient device, and coloured when read; read receipts follow both sides' settings. | given Ben has read receipts off, when he reads, then Ana sees delivered only |
| CHAT-2 | Messages sent offline are queued on the device and sent in order when online. | given 3 messages written offline, when online, then they arrive in order |
| CHAT-3 | Replies quote the original; reactions (one per person per message) show under it; messages can be edited within 15 minutes and deleted for everyone within 48 hours. | given a message 20 minutes old, when edited, then the error is `edit_window_passed` |
| CHAT-4 | Group admins add and remove members, change name and settings, and make others admins; only admins can send if "admins only" is on. | given admins only on, when a member sends, then it is refused |
| CHAT-5 | Disappearing messages delete themselves from every device after the chosen time (1 hour to 90 days) from when they were sent. | given 1 day set, when 1 day passes, then the message is gone from both phones |
| CHAT-6 | Typing indicators show while someone types, if both have them on. | given Ben typing, when Ana watches the chat, then "typing…" shows |
| CHAT-7 | Chats can be muted for a time, pinned (up to 3) and archived; muted chats don't notify but still count unread. | given a muted chat, when a message arrives, then no notification shows |
| CHAT-8 | Search runs on the device over decrypted messages, since the server can't read them. | given a word in an old message, when searched offline, then it is found |

## Examples

- Ben reads with receipts off → delivered only
- edit after 20 minutes → `edit_window_passed`
- 1-day disappearing → gone after a day
- admins only, member sends → refused
