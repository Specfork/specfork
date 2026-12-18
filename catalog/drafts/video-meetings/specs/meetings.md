# Meetings

**Status:** Draft · **Prefix:** MTG

## Purpose

Create a meeting, invite people, and let them in safely.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Meeting | id, code, host, team, title, start, duration_min, recurrence | ids, text, id, id, text, time, int, rule | yes | code `[a-z]{3}-[a-z]{4}-[a-z]{3}`; instant meetings have no start |
| Meeting | passcode, waiting_room, guests_allowed, max_participants | text, bool, bool, int | yes | passcode 6–10 chars; max ≤ 300 |
| Participant | meeting, user or guest_name, role, joined_at, left_at, device | ids, text, enum, time, time, text | yes | role: host, co_host, participant |
| Invite | meeting, email, response | ids, email, enum | no | response: none, yes, no, maybe |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MTG-1 | A meeting is started instantly or scheduled; each has a link with a hard-to-guess code, which stays the same for every occurrence of a recurring meeting. | given a weekly meeting, when two occurrences are opened, then both use the same link |
| MTG-2 | Scheduling sends invitations with a calendar file (time, link, dial-in) and updates or cancels them on change. | given the time moved, when saved, then invitees get an updated calendar invite |
| MTG-3 | Joining shows a preview with camera and mic choices and the name to use; guests type a name. | given a guest, when they open the link, then they must enter a name before joining |
| MTG-4 | With a waiting room, people outside the host's team wait until a host admits them; hosts see who is waiting and admit one or all. | given waiting room on and a guest, when they join, then they wait until admitted |
| MTG-5 | A passcode, if set, is asked before joining unless it is part of the link. | given a link without the passcode, when opened, then the passcode is asked |
| MTG-6 | If guests aren't allowed, people must sign in, and with "team only" must be in the host's team. | given team only, when an outside user joins, then the error is `not_allowed` |
| MTG-7 | When the host hasn't joined, participants wait in the lobby, unless "join before host" is on. | given join before host off, when Ana joins first, then she sees "waiting for the host" |
| MTG-8 | The meeting ends when the host ends it for all or when everyone left; at max_participants new joins are refused with `meeting_full`. | given 300 joined and max 300, when one more joins, then the error is `meeting_full` |
| MTG-9 | After the meeting the host sees a report: participants, join and leave times, total duration. | given 5 participants, when the report opens, then it lists 5 with their times |
| MTG-10 | Calls can also be joined by phone with a dial-in number and meeting id where offered. | given dial-in, when the meeting id is entered by phone, then the caller joins with audio |

## Examples

- weekly meeting → one link for all occurrences
- guest with waiting room → waits until admitted
- 301st participant → `meeting_full`
- moved time → updated calendar invite
