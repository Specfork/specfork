# Recording

**Status:** Draft · **Prefix:** REC

## Purpose

Keep a meeting for people who missed it, with text to search and read.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Recording | id, meeting, started_by, started_at, ended_at, file, layout, size | ids, id, time, time, file, enum, int | yes | layout: speaker, gallery, shared screen + speaker |
| Transcript | recording, segments | ids, list of {speaker, start_ms, end_ms, text} | no | language detected or chosen |
| Captions | meeting, enabled, language | ids, bool, text | no | live, per viewer |
| Retention | team, days | ids, int | yes | 0 = keep forever |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REC-1 | Hosts (and those allowed by them) start and stop recording; everyone sees a recording indicator and new joiners are told before entering. | given recording on, when Ben joins, then he is told the meeting is recorded |
| REC-2 | The recording is processed within 2× its length and the host is notified with a link. | given a 30-minute recording, when it ends, then it is ready within 60 minutes |
| REC-3 | A transcript with speaker names and times is made for each recording; clicking a line plays from there; search finds words. | given a transcript, when a line at 12:30 is clicked, then playback starts at 12:30 |
| REC-4 | Live captions show what is said with ≤ 3 s delay for each viewer who turns them on. | given captions on, when Ana speaks, then her words show within 3 s |
| REC-5 | Recordings are shared like files: only the host by default, then with chosen people, the team, or a link with an optional passcode and expiry. | given a link with passcode, when opened, then the passcode is asked |
| REC-6 | The team retention deletes recordings older than its days; the host is told 7 days before. | given retention 90 days, when a recording is 90 days old, then it is deleted |
| REC-7 | Downloads offer the video (MP4), audio only and the transcript (VTT and text). | given a transcript download as VTT, when opened, then it has timed cues |

## Examples

- recording on, Ben joins → told first
- 30 min recording → ready in ≤ 60 min
- transcript line 12:30 clicked → plays from 12:30
- retention 90 days → deleted at 90 days
