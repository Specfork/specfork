# Shelves

**Status:** Draft · **Prefix:** SHELF

## Purpose

Keep track of every book: what to read next, what is being read, and what was thought of it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Work | id, title, authors, first_published, subjects, description | ids, text, list, int, list, text | yes | from open bibliographic data |
| Edition | id, work, isbn13, format, pages, language, publisher, cover | ids, id, text, enum, int, text, text, image | yes | format: print, ebook, audio |
| ShelfEntry | user, edition, shelf, started_at, finished_at, rating, review, spoiler, reread | ids, id, enum or custom, date, date, 0.5–5, text, bool, int | yes | shelf: want_to_read, reading, read, did_not_finish |
| Progress | entry, at, page or percent or minutes, note | ids, time, number, text | no | — |
| CustomShelf | user, name | ids, text | no | tags such as "favourites", "2027 club" |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHELF-1 | Search finds books by title, author or ISBN; scanning a barcode looks up the ISBN; books not found can be added by hand. | given ISBN 9780000000002 scanned, when found, then that edition opens |
| SHELF-2 | A book is on exactly one of the main shelves at a time, and on any number of custom shelves. | given a book moved from reading to read, when saved, then it is no longer on reading |
| SHELF-3 | Moving a book to reading sets started_at to today; to read sets finished_at to today; both can be changed. | given moved to read today, when saved, then finished_at is today |
| SHELF-4 | Progress updates by page, percent or minutes (audio) show the percentage read. | given page 150 of 300, when updated, then progress shows 50 % |
| SHELF-5 | Ratings are in half stars; reviews can be marked as containing spoilers, which hides them behind a click for others. | given a spoiler review, when Ben views it, then it is hidden until clicked |
| SHELF-6 | Rereads keep each read's dates and rating separately. | given a book read twice, when the history opens, then both reads show |
| SHELF-7 | Library exports from other book apps (CSV) import shelves, dates, ratings and reviews, matching books by ISBN, then title and author. | given 120 rows of which 110 match, when imported, then 110 books are shelved and 10 listed to fix |

## Examples

- barcode scan → edition opens
- reading → read → off reading
- page 150 of 300 → 50 %
- 110 of 120 matched → 10 to fix
