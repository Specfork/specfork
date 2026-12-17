# Recording

**Status:** Draft · **Prefix:** REC

## Purpose

Start recording in two clicks and have a link ready when you stop.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Recording | id, owner, source, camera, mic, resolution, started_at, duration_s, status | ids, enum, bool, bool, enum, time, int, enum | yes | source: full_screen, window, tab, camera_only; ≤ 45 min on free plans |
| Chunk | recording, seq, bytes, uploaded | ids, int, int, bool | yes | uploaded during recording |
| CameraBubble | recording, position, size, shape | ids, corner or point, enum, enum | no | shape: circle, square |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REC-1 | The recorder offers full screen, a window, a browser tab or camera only, with a camera bubble and mic, and counts down 3 s before starting. | given full screen + camera, when started, then a 3-second countdown precedes recording |
| REC-2 | Chunks upload while recording, so the share link works within 5 s of stopping for recordings under 30 minutes. | given a 10-minute recording, when stopped, then the link plays within 5 s |
| REC-3 | Pause and resume join into one video; "restart" discards what was recorded after asking. | given a pause of 1 minute, when the video plays, then the pause isn't in it |
| REC-4 | The camera bubble can be dragged to any spot and resized while recording, and the recording shows it there. | given the bubble moved to the top left, when watched, then it is top left from that moment |
| REC-5 | Drawing on the screen and click highlighting can be turned on while recording. | given click highlighting on, when the user clicks, then a ring shows at the click in the video |
| REC-6 | If the network drops, recording continues locally and uploads the rest when back online. | given 2 minutes offline while recording, when online, then the full video is available |
| REC-7 | Recordings over the plan's limit stop at the limit with a warning 1 minute before. | given a 45-minute limit, when 44 minutes pass, then a warning shows |
| REC-8 | Videos can also be uploaded from files and get the same features. | given an uploaded MP4, when processed, then it has a link and transcript |

## Examples

- stop a 10-minute recording → link plays in ≤ 5 s
- 1-minute pause → not in the video
- 2 minutes offline → full video later
- 44 of 45 minutes → warning
