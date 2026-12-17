---
specfork: 1
name: "@specfork/video-meetings"
summary: Video calls by link with a waiting room, screen sharing, chat, reactions and raised hands, breakout rooms, host controls, recordings and transcripts.
license: CC-BY-4.0
tags: [video, meetings, conferencing, communication]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Video meetings

Anyone with the link joins a call from the browser or an app. The host lets people in from a
waiting room, and participants talk, share screens, chat, react and raise hands. Hosts manage
the room (mute, remove, lock, split into breakout rooms) and can record the meeting with a
transcript.

Inspired by apps like Zoom and Google Meet.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [meetings.md](specs/meetings.md) | MTG | Meetings, links, scheduling, joining, waiting room |
| [media.md](specs/media.md) | MED | Audio, video, screen share, layouts, bandwidth |
| [room.md](specs/room.md) | ROOM | Host controls, chat, reactions, hands, breakout rooms |
| [recording.md](specs/recording.md) | REC | Recording, transcripts, captions, storage |

Hosts sign in with `@specfork/auth` and belong to a team (`@specfork/teams`); guests can join without an account.
