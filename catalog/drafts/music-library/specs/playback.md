# Playback

**Status:** Draft · **Prefix:** PLAY

## Purpose

Play smoothly on any device and connection, and remember what was played.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Stream | track, user, format, max_bitrate_kbps, offset_s | ids, enum, int, int | yes | format: original or a lossy target |
| Queue | user, tracks, position, position_s, updated_at, device | ids, list, int, int, time, text | yes | ≤ 5,000 tracks |
| Play | user, track, at, duration_played_s | ids, time, int | yes | — |
| PlayerSettings | user, gapless, crossfade_s, levelling | ids, bool, 0–12, enum | yes | levelling: off, track, album |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PLAY-1 | Tracks stream as the original file when the client supports its format and the bitrate limit allows; otherwise they are converted on the fly to a lossy format at the limit. | given a FLAC file and a 192 kbps limit, when streamed, then the client gets 192 kbps audio |
| PLAY-2 | Seeking works in original and converted streams. | given a converted stream, when the user seeks to 2:00, then playback starts at 2:00 within 1 s |
| PLAY-3 | Gapless playback joins tracks of an album without silence; crossfade blends the end of one track into the next for the set seconds. | given gapless on, when a live album plays, then there is no gap between tracks |
| PLAY-4 | Volume levelling uses replay gain tags per track or per album, so loudness is even without changing albums' internal dynamics. | given album levelling, when two albums play, then each is adjusted by its album gain |
| PLAY-5 | The queue can be added to (next or last), reordered, cleared, shuffled and repeated (one or all). | given "play next" on a track, when chosen, then it is right after the current one |
| PLAY-6 | The queue and position sync to the server every 10 s, so another device can continue where the first stopped. | given 1:30 into a track on the phone, when the laptop resumes, then it continues at 1:30 |
| PLAY-7 | A play counts once half the track or 4 minutes have played, whichever comes first, and feeds history, play counts and "recently played". | given a 6-minute track played 3:10, when counted, then one play is added |
| PLAY-8 | Plays can be sent to a scrobbling service the user connects. | given a connected scrobbler, when a play counts, then it is sent there |

## Examples

- FLAC, limit 192 kbps → 192 kbps stream
- "play next" → right after current
- 1:30 on phone → laptop resumes at 1:30
- 6-minute track at 3:10 → one play
