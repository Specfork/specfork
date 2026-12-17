# Triage

**Status:** Draft · **Prefix:** TRI

## Purpose

Get through the inbox fast and keep the noise out.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Snooze | thread, until | ids, time | no | — |
| Filter | account, conditions, actions, position | ids, list, list, index | yes | conditions: from, to, subject, has words, size, has attachment; actions: label, archive, mark read, star, forward, delete |
| Split | user, name, query, position | ids, text, query, index | no | extra inbox tabs |
| Shortcut | action, keys | enum, text | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TRI-1 | Snoozing hides a thread until the chosen time, then puts it back at the top of the inbox as unread; a reply in the meantime brings it back early. | given snoozed until tomorrow 09:00, when 09:00 comes, then it is at the top, unread |
| TRI-2 | Filters run on new mail in order; matching mail gets every action of every matching filter unless a filter says "stop". | given a filter "from:news → archive", when a newsletter arrives, then it skips the inbox |
| TRI-3 | Filters can be applied to existing mail when saved. | given apply to existing, when saved, then matching old mail is labelled |
| TRI-4 | Split inboxes show tabs by saved queries (for example "VIP", "Newsletters"), each with its own unread count. | given split VIP from:boss, when mail from boss arrives, then the VIP count goes up |
| TRI-5 | Keyboard shortcuts cover moving (j/k), opening (enter), archive (e), reply (r), reply all (a), forward (f), compose (c), search (/), label (l), snooze (h); a command palette lists every action. | given a thread selected, when "e" is pressed, then it is archived |
| TRI-6 | Desktop notifications for new mail can be on for all mail, only the primary inbox, or off. | given primary only, when a newsletter arrives, then no notification shows |
| TRI-7 | Marking spam moves the message to Junk and, if chosen, creates a filter for the sender. | given marked spam with "block sender", when the sender writes again, then it goes to Junk |

## Examples

- snoozed until 09:00 → back on top, unread
- from:news → archived
- "e" → archived
- spam + block → future mail to Junk
