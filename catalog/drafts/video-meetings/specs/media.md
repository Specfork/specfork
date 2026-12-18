# Media

**Status:** Draft · **Prefix:** MED

## Purpose

Carry voices, faces and screens with as little delay and as much quality as the network allows.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Track | participant, kind, muted, resolution, bitrate_kbps | ids, enum, bool, text, int | yes | kind: audio, camera, screen, screen_audio |
| Layout | participant, mode, pinned, spotlight | ids, enum, id, id | yes | mode: speaker, gallery, sidebar; gallery ≤ 49 tiles per page |
| DeviceSettings | user, mic, camera, speaker, noise_suppression, background | ids, text, enum, enum | no | background: none, blur, image |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MED-1 | Audio and video are encrypted in transit; mouth-to-ear delay stays under 400 ms on a normal connection. | given two participants on a 50 ms connection, when one speaks, then the other hears it in < 400 ms |
| MED-2 | Each sender sends several qualities; each receiver gets the one fitting its bandwidth and the tile size it shows. | given a receiver on 500 kbps, when 4 cameras are on, then it gets low-quality streams and no freezing |
| MED-3 | When bandwidth falls, video degrades first and audio last; under 100 kbps video turns off with a notice. | given 80 kbps, when measured for 5 s, then video stops and audio continues |
| MED-4 | Speaker view shows whoever speaks loudest for at least 1 s; gallery shows everyone in tiles, video tiles first. | given Ben speaks for 2 s, when in speaker view, then Ben is the large tile |
| MED-5 | Sharing a screen, window or tab sends it as its own track at up to 1080p and 15 fps (30 for video), with tab audio if chosen; one person shares at a time unless the host allows more. | given Ana sharing, when Ben starts sharing, then Ana's share stops |
| MED-6 | Each person mutes and unmutes themselves; a "you are muted" notice shows when they speak while muted. | given muted, when the user speaks, then the notice shows |
| MED-7 | Noise suppression and background blur or replacement run on the user's device and can be turned off. | given blur on, when sent, then the background is blurred for everyone |
| MED-8 | Pinning a tile keeps it large for that viewer; spotlight by a host makes it large for everyone. | given the host spotlights Ana, when anyone views, then Ana is the large tile |
| MED-9 | Connection quality is shown per participant, and audio-only mode can be chosen. | given audio-only on, when in a call, then no video is received |

## Examples

- 500 kbps, 4 cameras → low quality, no freezing
- 80 kbps → video off, audio on
- Ben speaks 2 s → large tile
- Ben shares while Ana shares → Ana's stops
