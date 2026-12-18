# Finding

**Status:** Draft · **Prefix:** FIND

## Purpose

Find any saved link fast, and keep the collection healthy.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| LinkCheck | bookmark, checked_at, status_code, broken, redirected_to | ids, time, int, bool, url | yes | weekly |
| ViewSettings | user, layout, sort | ids, enum, enum | yes | layout: list, cards, headlines, moodboard |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FIND-1 | Search matches titles, descriptions, notes, tags, URLs and archived page text, with filters for collection, tag, type (article, video, image, document), date and favourites. | given a word only in an archived page, when searched, then the bookmark is found |
| FIND-2 | Search operators: `#tag`, `site:example.org`, `"phrase"`, `-word`, `created:2027-03`. | given "#recipes site:example.org", when searched, then only matching bookmarks show |
| FIND-3 | Links are checked weekly; 404 and 410 answers, or failures on 3 checks in a row, mark them broken; permanent redirects offer to update the URL. | given 3 failed checks, when the third fails, then the bookmark is marked broken |
| FIND-4 | Duplicates (same URL ignoring tracking parameters and trailing slashes) are listed for merging. | given two bookmarks differing only by utm parameters, when checked, then they are listed as duplicates |
| FIND-5 | Import reads standard browser bookmark files and other services' exports, keeping folders as collections and tags. | given a browser file with 3 folders, when imported, then 3 collections exist |
| FIND-6 | Export writes the standard bookmark file, CSV and JSON. | given an export, when opened in a browser, then the folders and links import |
| FIND-7 | Bulk actions move, tag, untag, favourite or delete selected bookmarks. | given 10 selected and tag "later" added, when done, then all 10 have it |

## Examples

- word only in archive → found
- "#recipes site:example.org" → filtered
- 3 failed checks → broken
- utm-only difference → duplicates
