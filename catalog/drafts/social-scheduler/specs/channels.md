# Channels

**Status:** Draft · **Prefix:** CHAN

## Purpose

Connect the social media accounts a team posts to, and know each network's rules.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Channel | id, team, network, kind, name, avatar, timezone, status | ids, text, enum, text, image, tz, enum | yes | kind: profile, page, group, business; status: connected, needs_reconnect, paused |
| Credential | channel, access_token, refresh_token, expires_at, scopes | ids, encrypted, encrypted, time, list | yes | never shown |
| NetworkRules | network, max_chars, max_images, max_video_s, max_video_mb, link_preview, first_comment | text, int, int, int, int, bool, bool | yes | per network, kept up to date by the app |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHAN-1 | Connecting a channel goes through the network's own sign-in and consent; the app stores only the tokens and the scopes granted. | given consent finished, when the channel is saved, then only tokens and scopes are stored, no password |
| CHAN-2 | Tokens are refreshed before they expire; when a network revokes access the channel becomes `needs_reconnect`, its scheduled posts pause, and admins are notified. | given a revoked token, when publishing is tried, then the channel shows needs_reconnect and admins are notified |
| CHAN-3 | Each channel has its own time zone for queue slots and the calendar. | given a channel in Asia/Tokyo with a 09:00 slot, when viewed from Berlin, then the slot shows 01:00 Berlin time (winter) |
| CHAN-4 | Network rules are checked while writing; text over the character limit or too many images shows an error on that channel's version. | given max 280 chars and 300 typed, when composing, then that channel shows "20 over" |
| CHAN-5 | Channels can be grouped (for example by brand or client) to select them together. | given group Client A of 3 channels, when picked in the composer, then all 3 are selected |
| CHAN-6 | Removing a channel deletes its tokens and cancels its scheduled posts after confirmation. | given a channel with 5 scheduled posts, when removed and confirmed, then the 5 are cancelled |

## Examples

- revoked token → needs_reconnect, posts paused
- 300 chars, max 280 → "20 over"
- Tokyo 09:00 → 01:00 Berlin (winter)
- channel removed → its 5 posts cancelled
