# Find

**Status:** Draft · **Prefix:** FIND

## Purpose

Find any note fast, and see how notes connect.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Query | text, operators | text, list | yes | operators: path:, file:, tag:, line:(), section:(), "phrase", -exclude, OR, /regex/ |
| Result | note, matches | path, list of {line, start, end} | yes | sorted by relevance, then modified |
| GraphSettings | scope, depth, filters, groups | enum, int, query, list of {query, color} | no | scope: whole vault, local (around one note); depth 1–5 |
| Bookmark | target, title | note, heading, search or folder | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FIND-1 | Search matches all words anywhere in a note, ignoring case and accents; quotes match an exact phrase; `-word` excludes; `OR` matches either side. | given "cafe" and a note with "Café", when searched, then it is found |
| FIND-2 | `tag:`, `path:` and `file:` limit by tag, folder and file name; `line:(a b)` needs both words on one line; `/regex/` matches a pattern. | given line:(rome budget), when a note has them on different lines only, then it is not found |
| FIND-3 | Results show each match with a few words around it, and clicking opens the note at that line with matches highlighted. | given a match on line 40, when clicked, then the note opens at line 40 |
| FIND-4 | Search over a vault of 10,000 notes returns in under 500 ms. | given 10,000 notes, when a word is searched, then results show in < 500 ms |
| FIND-5 | The quick switcher opens a note by fuzzy title match, shows recent notes first, and creates a note when nothing matches and Enter is pressed. | given "plnbg" and a note "Plan budget", when typed, then "Plan budget" is offered first |
| FIND-6 | The graph draws notes as dots sized by link count and links as lines; clicking a dot opens the note; filters and color groups use search queries. | given group tag:work in blue, when drawn, then notes tagged work are blue |
| FIND-7 | The local graph shows the current note's neighbourhood up to the chosen depth and updates when another note opens. | given depth 1, when Plan is open, then only Plan and notes linked to or from it are drawn |
| FIND-8 | Orphans (no links in or out) can be shown or hidden; unresolved links can be shown as dots too. | given orphans hidden, when the graph draws, then notes without links aren't drawn |
| FIND-9 | Bookmarks keep notes, headings, searches and folders in a list for one click access. | given a bookmarked search, when clicked, then it runs again |

## Examples

- "cafe" → finds "Café"
- line:(rome budget) on different lines → not found
- "plnbg" → "Plan budget"
- local graph depth 1 → Plan + direct links
