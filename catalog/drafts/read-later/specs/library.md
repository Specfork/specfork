# Library

**Status:** Draft · **Prefix:** LIB

## Purpose

Keep the reading list short and find saved things again, with the parts that mattered.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Tag | user, name | ids, text | no | ≤ 1,000 |
| Favourite | item | id | no | — |
| Highlight | id, item, quote, start, end, note, color, created_at | ids, text, position, position, text, enum, time | no | note ≤ 10,000 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIB-1 | The list shows unread items newest first, with filters for archive, favourites, tags, articles, videos and long or short reads. | given filter "short reads", when listed, then only items under 10 minutes show |
| LIB-2 | Archiving removes an item from the list but keeps it searchable; deleting removes it for good. | given an archived item, when searched by title, then it is found |
| LIB-3 | Selecting text in the reader makes a highlight; a highlight can carry a note; highlights stay in place after the article is re-extracted. | given a highlight, when the item is re-fetched, then the same text is highlighted |
| LIB-4 | A highlights view lists all highlights across items, newest first, searchable. | given 5 highlights in 3 items, when the view opens, then 5 are listed |
| LIB-5 | Search matches titles, sites and full article text, and works offline on the offline set. | given a word only in an item's body, when searched, then it is found |
| LIB-6 | Tags can be renamed and merged; renaming updates every item. | given tag ai renamed to ml, when done, then items with ai have ml |
| LIB-7 | The whole library exports as CSV (URL, title, tags, status, saved date) and highlights as Markdown; imports accept CSV and browser bookmark files. | given an export, when opened, then each item is a row |

## Examples

- short reads → under 10 minutes
- archived → still searchable
- 5 highlights in 3 items → 5 listed
- tag ai → ml everywhere
