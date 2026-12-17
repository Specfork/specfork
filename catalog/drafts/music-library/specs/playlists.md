# Playlists

**Status:** Draft · **Prefix:** PL

## Purpose

Collect music the way each listener likes, and take it along offline.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Playlist | id, owner, name, description, tracks, public | ids, text, text, list, bool | yes | ≤ 10,000 tracks; a track may repeat |
| SmartPlaylist | id, owner, name, rules, match, sort, limit | ids, text, list, enum, field, int | no | match: all, any |
| Favourite | user, target | ids, track or album or artist | no | — |
| Download | device, target, status, size | ids, playlist or album, enum, int | no | status: queued, done, failed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PL-1 | Playlists keep tracks in the owner's order, allow duplicates, and can be reordered by drag. | given a track added twice, when the playlist shows, then it appears twice |
| PL-2 | Smart playlists update by themselves from rules on artist, album, genre, year, play count, last played, date added and favourite. | given rule genre = Jazz and year < 1970, when a 1965 jazz album is added, then its tracks join |
| PL-3 | Favourites can be tracks, albums or artists, and a favourites list shows each kind. | given an album starred, when Favourites opens, then it is under albums |
| PL-4 | Public playlists are visible to other users of the server, read-only; only the owner edits. | given Ana's public playlist, when Ben opens it, then he can play but not edit |
| PL-5 | Playlists import and export as M3U8 with relative paths; unmatched entries in an import are listed. | given an M3U8 with 2 unknown files, when imported, then 2 entries are reported unmatched |
| PL-6 | Phones download chosen albums and playlists for offline play, in the original or a chosen lower quality, and keep downloaded playlists in sync with changes. | given a downloaded playlist with a new track, when the phone syncs, then the new track is downloaded |
| PL-7 | Offline plays are recorded and sent when the phone is online again. | given 5 plays offline, when online, then history shows 5 plays |
| PL-8 | Removing a track file removes it from playlists, keeping a "missing" note where it was. | given a deleted file in a playlist, when shown, then its place reads missing |

## Examples

- track added twice → shown twice
- Jazz before 1970 → 1965 album joins
- M3U8 with 2 unknown → 2 unmatched
- 5 offline plays → in history later
