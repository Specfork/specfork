# Library

**Status:** Draft · **Prefix:** LIB

## Purpose

Turn folders of audio files into a clean, searchable library.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Folder | id, path, users | ids, path, list | yes | users who may see it |
| Track | id, file, title, artist, album_artist, album, track_no, disc_no, year, genres, duration_s, bitrate, format, replay_gain | ids, path, text, text, text, text, int, int, int, list, int, int, enum, number | yes | formats: MP3, AAC, FLAC, ALAC, Opus, Vorbis, WAV |
| Album | id, name, album_artist, year, artwork, compilation | ids, text, text, int, image, bool | yes | grouped by album artist and name |
| Artist | id, name, sort_name, image | ids, text, text, image | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIB-1 | A scan reads tags from every audio file in the folders; new, changed and removed files are picked up by a full scan and by file events within 1 minute. | given a new album copied in, when 1 minute passes, then it is in the library |
| LIB-2 | Tracks group into albums by album artist and album name, so a compilation with many track artists is one album. | given 12 tracks with different artists and album artist "Various", when scanned, then one album exists |
| LIB-3 | Missing tags fall back to the folder layout (Artist/Album/NN Title) and then to the file name. | given no tags in "Band/Debut/03 Song.flac", when scanned, then artist Band, album Debut, track 3 Song |
| LIB-4 | Artwork comes from embedded images first, then cover.jpg or folder.jpg in the album folder. | given no embedded art and cover.jpg, when scanned, then cover.jpg is the album art |
| LIB-5 | Multiple artists and genres in one tag split on ";" and "/" into separate entries. | given genre "Rock; Pop", when scanned, then the track has genres Rock and Pop |
| LIB-6 | Browsing lists artists, albums, tracks and genres, sorted by sort name (ignoring "The"), year, date added or play count. | given "The Band", when sorted, then it sorts under B |
| LIB-7 | Search matches artist, album and track names as the user types, ignoring case and accents, and groups results by kind. | given "beyonce", when searched, then "Beyoncé" is found |
| LIB-8 | Users see only tracks in folders they are allowed. | given Ben not allowed folder Kids, when he searches a song only there, then nothing is found |

## Examples

- "Various" album artist → one compilation album
- untagged "Band/Debut/03 Song.flac" → Band / Debut / 3 Song
- "Rock; Pop" → two genres
- "beyonce" → "Beyoncé"
