# Room

**Status:** Draft · **Prefix:** ROOM

## Purpose

Run the meeting: control who speaks, talk in writing, react, and split into smaller groups.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| RoomState | meeting, locked, mute_on_entry, chat_mode, share_mode | ids, bool, bool, enum, enum | yes | chat_mode: everyone, hosts_only, off; share_mode: hosts, everyone |
| ChatMessage | meeting, from, to, text, at | ids, id, id or everyone, text, time | yes | ≤ 4,000 chars; private messages allowed if set |
| Hand | meeting, participant, raised_at | ids, time | no | — |
| BreakoutRoom | meeting, name, members | ids, text, list | no | ≤ 50 rooms |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ROOM-1 | Hosts and co-hosts mute one or everyone, stop someone's video, remove someone (who can't rejoin that meeting), and make co-hosts. | given Ben removed, when he opens the link again, then the error is `removed` |
| ROOM-2 | Hosts can't unmute people; they send an "ask to unmute" the person accepts. | given the host asks Ben to unmute, when Ben accepts, then he is unmuted |
| ROOM-3 | Locking the meeting stops anyone new from joining, including the waiting room. | given locked, when Ana opens the link, then she sees "meeting locked" |
| ROOM-4 | Chat sends to everyone or, if allowed, privately to one person; people joining late see messages sent to everyone since the start. | given 10 messages before Ben joined, when he opens chat, then he sees them |
| ROOM-5 | Raised hands show in the order raised; the host can lower one or all; speaking doesn't lower them. | given Ana then Ben raise hands, when the list shows, then Ana is first |
| ROOM-6 | Reactions show on the sender's tile for 5 s. | given Ana sends 👏, when shown, then it is on Ana's tile for 5 s |
| ROOM-7 | Hosts create breakout rooms, assign people by hand or at random, open them with a timer, broadcast a message to all, and close them with a 60-second countdown that brings everyone back. | given 10 people and 3 rooms at random, when opened, then rooms have 4, 3 and 3 people |
| ROOM-8 | Participants in a breakout room can ask for help, which notifies the host with the room name. | given Ben asks for help in Room 2, when sent, then the host sees "Room 2 needs help" |
| ROOM-9 | If the host leaves without ending, the host role passes to a co-host, or else to the longest-present signed-in participant. | given the host leaves and no co-host, when it happens, then the longest-present member is host |

## Examples

- removed → can't rejoin
- 10 people, 3 rooms at random → 4, 3, 3
- Ana then Ben raise hands → Ana first
- locked → "meeting locked"
