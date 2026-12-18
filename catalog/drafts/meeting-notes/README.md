---
specfork: 1
name: "@specfork/meeting-notes"
summary: Record or upload a meeting and get a transcript with speakers and timestamps, a summary, action items and decisions, then search, ask questions across meetings, and share notes.
license: CC-BY-4.0
tags: [ai, meetings, transcription, productivity, notes]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Meeting notes

Nobody has to take notes. The app records a meeting (from the browser, a phone, an uploaded
file, or an assistant that joins the video call), transcribes it with speaker names, and
writes a summary with action items and decisions. Teams search every meeting, ask questions
across them, and share notes with people who weren't there.

Inspired by apps like Otter.ai and Fireflies.ai.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [capture.md](specs/capture.md) | CAP | Recording, uploads, joining calls, consent |
| [transcripts.md](specs/transcripts.md) | TRN | Transcription, speakers, editing, playback, search |
| [summaries.md](specs/summaries.md) | SUM | Summaries, action items, questions across meetings, sharing |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
