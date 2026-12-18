# Replay

**Status:** Draft · **Prefix:** PLAY

## Purpose

Watch a visit as it happened, and find the visits worth watching.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Signal | session, kind, at_ms, target | ids, enum, int, text | no | rage_click (3+ clicks in 1 s on one spot), dead_click (no page change within 1 s), error, u_turn (back within 5 s) |
| SessionFilter | pages, events, signals, device, country, duration, date | lists, enum, text, range, range | no | — |
| Note | session, at_ms, author, text | ids, int, id, text | no | — |
| ShareLink | session, token, expires_at | ids, text, time | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PLAY-1 | The player rebuilds the page from the snapshot and changes, shows the mouse and clicks, and plays at 1×, 2×, 4× or 8×. | given 2× speed, when played, then a 60 s session plays in 30 s |
| PLAY-2 | Inactivity longer than 3 s is skipped by default. | given 40 s idle in a session, when played with skipping, then it jumps over it |
| PLAY-3 | The timeline marks page views, clicks, errors and signals; clicking one jumps there. | given a rage click at 1:12, when its mark is clicked, then playback jumps to 1:12 |
| PLAY-4 | Rage clicks, dead clicks, console errors and quick back navigation are detected and stored as signals. | given 4 clicks in 1 s on one button, when processed, then a rage_click signal exists |
| PLAY-5 | Sessions are found by visited page, clicked element text, signal, device, country, duration and date, and listed newest first with their signals. | given filter rage_click on /checkout, when searched, then sessions with that signal on that page show |
| PLAY-6 | The player loads styles and images from the live site at replay time and shows a notice if they have changed or are missing. | given a removed image, when replayed, then an empty box shows with a notice |
| PLAY-7 | Team members leave timestamped notes on a session and share it by an expiring link. | given a share link expiring in 7 days, when opened after 8, then it is refused |
| PLAY-8 | Watched sessions are marked, so the team doesn't watch the same one twice. | given Ana watched a session, when the list loads, then it shows as watched |

## Examples

- 60 s at 2× → 30 s
- 4 clicks in 1 s → rage click
- rage_click on /checkout → matching sessions
- share link after expiry → refused
