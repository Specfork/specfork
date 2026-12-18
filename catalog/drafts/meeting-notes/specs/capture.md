# Capture

**Status:** Draft · **Prefix:** CAP

## Purpose

Get the meeting's audio in, from wherever the meeting happens, with everyone's knowledge.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Meeting | id, team, owner, title, started_at, duration_s, source, audio, language, attendees | ids, text, time, int, enum, file, text, list | yes | source: browser, phone, upload, call_assistant; ≤ 4 h |
| CalendarLink | user, provider, auto_join | ids, enum, enum | no | auto_join: off, all, only_owned |
| Consent | meeting, notice_sent_at, method | ids, time, enum | yes | method: chat message, spoken notice, calendar note |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CAP-1 | Recording in the browser or phone app captures the microphone, and on desktop optionally the computer's audio, and shows a live transcript while recording. | given recording on a phone, when someone speaks, then words appear within 3 s |
| CAP-2 | Uploading an audio or video file (≤ 4 h, ≤ 2 GB) makes a meeting from it. | given a 1-hour MP4 uploaded, when processed, then a meeting with a transcript exists |
| CAP-3 | With a calendar connected, an assistant joins video calls on the user's calendar as a named participant and records them, as set by auto_join. | given auto_join all and a call at 10:00, when 10:00 comes, then the assistant joins |
| CAP-4 | When the assistant joins, it posts a notice in the call chat that it is recording; participants can ask it to leave, which stops recording. | given a participant removes the assistant, when it leaves, then recording stops |
| CAP-5 | Recordings that stop because of a lost connection resume as part of the same meeting when the connection returns. | given 30 s offline during recording, when back, then one meeting holds both parts |
| CAP-6 | Audio is deleted after a team-set retention (default keep), while the transcript stays. | given retention 30 days, when day 31 comes, then audio is gone and the transcript remains |

## Examples

- phone recording → live words in ≤ 3 s
- 1-hour MP4 → meeting with transcript
- assistant removed → recording stops
- retention 30 days → audio deleted, transcript kept
