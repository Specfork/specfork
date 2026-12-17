# Pages

**Status:** Draft · **Prefix:** PAGE

## Purpose

Put pages of PDFs together, take them apart, and fix their order and orientation.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| PageRange | text | text | yes | "1-3,5,8-" style; pages count from 1 |
| MergeOptions | order, bookmarks, blank_between | list, enum, bool | no | bookmarks: keep, per_file, none |
| SplitOptions | mode, ranges, every_n, max_size_mb | enum, list, int, int | yes | mode: ranges, every_n, each_page, by_size, by_bookmarks |
| PageOp | page, rotate, delete, position | int, 0/90/180/270, bool, int | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAGE-1 | Merge joins files in the order shown, which the user changes by dragging; form fields with clashing names are renamed so both keep their values. | given A (2 pages) and B (3 pages), when merged as B then A, then the result has 5 pages starting with B |
| PAGE-2 | Page ranges accept single pages, ranges and open ends; pages outside the document are an error naming them. | given "2-4,9" on a 5-page file, when run, then the error names page 9 |
| PAGE-3 | Split by ranges makes one file per range; every_n makes files of N pages; each_page one per page; by_size files under the size; by_bookmarks one per top-level bookmark. | given every_n 2 on 5 pages, when split, then files of 2, 2 and 1 pages |
| PAGE-4 | The page view shows thumbnails to drag into a new order, rotate by 90°, delete, or insert blank pages; changes apply on save. | given page 3 rotated 90°, when saved, then page 3 is landscape |
| PAGE-5 | Extract copies chosen pages into a new file and leaves the original unchanged. | given pages 2–3 extracted, when done, then a 2-page file is returned |
| PAGE-6 | Links, bookmarks and form fields on kept pages keep working; those pointing to removed pages are dropped. | given a bookmark to a deleted page, when saved, then the bookmark is gone |
| PAGE-7 | Page size and margins can be changed (fit to A4 or Letter, add margins, scale), keeping content proportions. | given Letter pages fitted to A4, when done, then each page is A4 with content scaled to fit |

## Examples

- merge B then A → B's 3 pages first, 5 in total
- "2-4,9" on 5 pages → error names 9
- every 2 on 5 pages → 2, 2, 1
- bookmark to a deleted page → dropped
