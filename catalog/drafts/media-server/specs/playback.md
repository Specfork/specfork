# Playback

**Status:** Draft · **Prefix:** PLAY

## Purpose

Play anything on any device, convert it only when needed, and remember where each person stopped.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| DeviceProfile | client, containers, video_codecs, audio_codecs, max_resolution, subtitle_formats | text, sets, int, set | yes | sent by the client at the start of playback |
| PlaybackSession | id, user, item, file, method, bitrate_kbps, audio_track, subtitle_track, position_s | ids, enum, int, int, int, int | yes | method: direct_play, direct_stream, transcode |
| Progress | user, item, position_s, watched, last_played | ids, int, bool, time | yes | — |
| TranscodeSettings | max_sessions, hardware, temp_dir | int, enum, path | yes | max 1–20; hardware: none or device |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PLAY-1 | Playback sends the file as is when the device supports its container and codecs (direct play); repackages it when only the container is unsupported (direct stream); otherwise converts it (transcode). | given an mkv the device can't open but whose codecs it plays, when played, then the method is direct_stream |
| PLAY-2 | The user picks a quality limit (original, or 20, 12, 8, 4, 2 Mbps, 720p and lower); a file above the limit is transcoded down. | given an 18 Mbps file and a 4 Mbps limit, when played, then it is transcoded to ≤ 4 Mbps |
| PLAY-3 | Seeking in a transcode restarts the conversion at the new position within 3 s instead of converting everything before it. | given a 2-hour film, when the user jumps to 1:30, then playback resumes there within 3 s |
| PLAY-4 | When the server is at max transcode sessions, a new transcode is refused with `server_busy`; direct play still works. | given max 2 and 2 transcodes running, when a third needs a transcode, then the error is server_busy |
| PLAY-5 | Audio and subtitle tracks are listed by language and title; the user's preferred languages are chosen by default; forced subtitles show when audio is in another language. | given preferred audio German and a German track, when played, then the German track is chosen |
| PLAY-6 | Text subtitles are sent to clients that support them; image subtitles, or text subtitles the client can't show, are burned into a transcode. | given image subtitles and a client without support, when turned on, then the video is transcoded with them burned in |
| PLAY-7 | Progress is saved every 10 s; an item counts as watched past 90 % and can be marked watched or unwatched by hand. | given 95 % played, when stopped, then the item is watched |
| PLAY-8 | "Continue watching" lists started items not watched, and for series the next unwatched episode after the last watched one. | given episode 3 watched, when home loads, then episode 4 is offered |
| PLAY-9 | Episodes can play one after another with a countdown before the next, and intros detected as the same audio at the start of several episodes can be skipped. | given an episode ends, when the countdown ends, then the next episode plays |
| PLAY-10 | Temp transcode files are deleted when the session ends or after 1 hour without requests. | given a client that vanished, when 1 hour passes, then its temp files are deleted |

## Examples

- mkv with playable codecs → direct_stream
- 18 Mbps file, 4 Mbps limit → transcode ≤ 4 Mbps
- 95 % played → watched
- episode 3 watched → continue with 4
