# Voice

**Status:** Draft · **Prefix:** VOICE

## Purpose

Drop into a room and talk, share a screen, or run a talk with an audience.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| VoiceState | user, channel, self_mute, self_deaf, server_mute, server_deaf, streaming, video | ids, bools | yes | one voice channel at a time per user |
| VoiceChannel | channel, user_limit, bitrate_kbps, region | ids, int, int, text | yes | limit 0 (none) – 99; bitrate 8–96 |
| Stage | channel, topic, speakers, audience, requests | ids, text, lists | no | only speakers talk |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VOICE-1 | Joining a voice channel needs connect; speaking needs speak; a full channel refuses new members unless they have move_members. | given limit 5 and 5 inside, when a member joins, then the error is `channel_full` |
| VOICE-2 | Everyone sees who is in a voice channel in the sidebar, with mute, deafen and streaming icons, and who is speaking. | given Ben speaking, when others look, then his avatar shows as speaking |
| VOICE-3 | Push-to-talk or voice activity with a sensitivity setting; noise suppression on the device. | given push-to-talk, when the key isn't held, then no audio is sent |
| VOICE-4 | Members with stream share a screen or window; others click to watch; camera video works up to 25 people. | given a stream, when Ana clicks watch, then she sees it |
| VOICE-5 | Moderators server-mute, server-deafen, move or disconnect people in voice. | given Ben server-muted, when he unmutes himself, then he still isn't heard |
| VOICE-6 | Stage channels have speakers and an audience; audience members raise a hand to request to speak, and moderators invite them up. | given Ana raises her hand, when a moderator accepts, then Ana becomes a speaker |
| VOICE-7 | Being alone in a voice channel for 5 minutes with "auto disconnect when alone" on disconnects the user. | given alone 5 minutes, when the setting is on, then they are disconnected |

## Examples

- full channel → `channel_full`
- push-to-talk not held → silent
- server-muted Ben unmutes himself → still silent
- hand raised + accepted → speaker
