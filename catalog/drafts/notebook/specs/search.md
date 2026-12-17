# Search

**Status:** Draft · **Prefix:** SRCH

## Purpose

Find a note by anything in it, including words in photos and PDFs.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Query | text, operators | text, list | yes | notebook:, tag:, intitle:, created:, updated:, todo:, resource:, any:, -term, "phrase" |
| Recognition | attachment, text, words with boxes, status | ids, text, list, enum | no | images and PDFs; status: pending, done, failed |
| SavedSearch | owner, name, query | ids, text, text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRCH-1 | Search matches titles, text, tags, attachment names, text inside PDFs and office files, and text recognised in images (printed and handwritten). | given a photo of a whiteboard with "budget", when "budget" is searched, then that note is found |
| SRCH-2 | Text recognition runs within 10 minutes of an attachment syncing; hits inside images are highlighted on the image. | given a match in a photo, when the note opens, then the word is boxed on the photo |
| SRCH-3 | Operators narrow results: `notebook:`, `tag:`, `intitle:`, `created:` and `updated:` with dates or relative days (`created:day-7`), `todo:true` or `false`, `resource:application/pdf`. | given created:day-7, when searched, then only notes created in the last 7 days show |
| SRCH-4 | All words must match unless the query starts with `any:`; `-term` excludes; quotes match a phrase. | given "any: cat dog", when searched, then notes with either word show |
| SRCH-5 | Searches can be saved and made shortcuts. | given a saved search, when opened later, then it shows current matches |
| SRCH-6 | Search works offline on notes stored on the device, including their recognised text already synced. | given offline, when searching, then local notes are searched |

## Examples

- whiteboard photo with "budget" → found
- created:day-7 → last 7 days only
- "any: cat dog" → either word
- offline → local notes searched
