# Libraries

**Status:** Draft · **Prefix:** LIB

## Purpose

Turn folders of video files into a browsable catalog with titles, artwork and descriptions.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Library | id, name, kind, folders, language | ids, text, enum, list of paths, text | yes | kind: films, series, home_videos |
| Item | id, library, kind, title, sort_title, year, summary, genres, rating, poster, backdrop | ids, enum, text, text, int, text, list, text, image, image | yes | kind: film, show, season, episode |
| Item | external_ids, locked_fields, added_at | map, set, time | no | fields edited by hand are locked |
| MediaFile | item, path, size, container, video {codec, width, height, hdr}, audio [], subtitles [] | ids, path, int, text, json | yes | one item may have several files (versions) |
| Collection | id, library, name, items | ids, text, list | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIB-1 | A scan walks the library folders, adds new files, updates changed ones and removes items whose files are gone for 2 scans in a row. | given a file deleted, when two scans pass, then its item is removed |
| LIB-2 | The server notices new or changed files within 1 minute through file system events, falling back to a scan every 6 hours. | given a new film copied in, when 1 minute passes, then it is in the library |
| LIB-3 | Films are recognised from names like "Title (Year)/Title (Year).ext"; episodes from "Show/Season 01/Show S01E02.ext", including multi-episode files (S01E02-E03). | given "Show S01E02-E03.mkv", when scanned, then it is listed as episodes 2 and 3 |
| LIB-4 | Matching looks up title and year in a metadata source and takes title, summary, cast, genres, rating, poster and backdrop in the library's language; a low-confidence match is left unmatched for review. | given "Untitled clip.mp4" in films, when scanned, then it shows as unmatched |
| LIB-5 | Users with edit rights fix a match by searching the source and picking the right result, or edit fields by hand; edited fields are locked against later refreshes. | given the summary edited by hand, when metadata refreshes, then the summary is kept |
| LIB-6 | Images and subtitles next to the file (poster.jpg, Title.en.srt) win over downloaded ones. | given poster.jpg in the film's folder, when scanned, then it is the poster |
| LIB-7 | Several files of one film (1080p and 4K) become one item with versions; playback picks the best version the device can play (PLAY-1). | given two files of one film, when browsed, then one item with 2 versions shows |
| LIB-8 | Browsing sorts by title (ignoring leading "The", "A"), year, date added and rating, and filters by genre, year, unwatched and resolution. | given "The Matrix", when sorted by title, then it sorts under M |
| LIB-9 | Collections group items by hand or automatically from a filter (for example all films of one series). | given an automatic collection year < 1970, when a 1965 film is added, then it joins the collection |
| LIB-10 | Home video libraries skip matching and show files with their folder names and dates. | given a home videos library, when scanned, then no metadata lookup is made |

## Examples

- "Show S01E02-E03.mkv" → episodes 2 and 3
- file gone 2 scans → item removed
- poster.jpg beside the film → used as poster
- "The Matrix" sorted under M
