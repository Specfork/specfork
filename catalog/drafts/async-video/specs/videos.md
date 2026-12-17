# Videos

**Status:** Draft · **Prefix:** VID

## Purpose

Make each video easy to watch, edit lightly, find again and share safely.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Video | id, owner, team, folder, title, description, duration_s, thumbnail, created_at | ids, text, text, int, image, time | yes | title defaults to the date and source |
| Transcript | video, language, segments | ids, text, list of {start_ms, end_ms, text} | no | — |
| Edit | video, trims, cuts, version | ids, ranges, ranges, int | no | non-destructive |
| Access | video, mode, password_hash, expires_at, allow_download | ids, enum, hash, time, bool | yes | mode: team, anyone_with_link, specific_people |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VID-1 | The player plays at 0.5×–2.5× speed, with keyboard shortcuts, full screen and chapters from the description timestamps. | given "02:15 Demo" in the description, when played, then a chapter Demo starts at 2:15 |
| VID-2 | A transcript is made within 2× the video length; it shows beside the video, clicking a line jumps there, and captions can be turned on. | given a transcript line at 1:10 clicked, when played, then playback starts at 1:10 |
| VID-3 | Trimming the start and end, and cutting parts out (also by deleting transcript words), changes what viewers see without a new link; the original can be restored. | given 10 s trimmed from the start, when the link plays, then it starts 10 s later |
| VID-4 | Title, summary and chapters can be suggested from the transcript, and the owner accepts or edits them. | given a transcript, when suggestions run, then a title and summary are offered |
| VID-5 | Access: team only, anyone with the link, or specific people; optional password and expiry; downloads on or off. | given a password, when a viewer opens the link, then the password is asked |
| VID-6 | Videos sit in personal and shared team folders; search matches titles and transcripts. | given a word said in a video, when searched, then the video is found |
| VID-7 | Links unfurl as a playable preview in chat apps and can be embedded in pages with an embed code. | given the embed code in a page, when loaded, then the video plays inline |
| VID-8 | Deleted videos stay in the trash 30 days; their links show "video deleted". | given a deleted video's link, when opened, then it says the video was deleted |

## Examples

- "02:15 Demo" → chapter at 2:15
- 10 s trimmed → link starts 10 s later
- password → asked
- word in a video's speech → found
