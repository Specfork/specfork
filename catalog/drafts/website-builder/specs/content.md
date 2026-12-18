# Content

**Status:** Draft · **Prefix:** CONT

## Purpose

Keep the site alive with posts, take messages through forms, and help visitors find their way.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Post | id, site, title, slug, body, cover, author, tags, status, publish_at | ids, text, text, rich text, image, id, list, enum, time | yes | status: draft, scheduled, published |
| Form | id, site, fields, recipients, success_message, spam_check | ids, list, emails, text, bool | no | — |
| Submission | form, values, at | ids, map, time | yes | kept 1 year |
| Media | id, site, file, alt, folder | ids, file, text, text | yes | images ≤ 20 MB, videos ≤ 1 GB |
| Menu | site, items | ids, list of {label, page or url, children} | yes | 2 levels |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CONT-1 | Blog posts list newest first on the blog page with pagination (10 per page), tags pages and an RSS feed. | given 25 posts, when the blog page loads, then 10 show and 3 pages exist |
| CONT-2 | Posts can be scheduled; a scheduled post goes live at its time without republishing the site. | given a post scheduled for 09:00, when 09:00 comes, then it is live |
| CONT-3 | Form submissions are stored, emailed to the recipients, and checked for spam (a trap field and a minimum fill time of 3 s). | given the trap field filled, when submitted, then nothing is emailed |
| CONT-4 | The media library keeps uploads in folders; images in use can't be deleted without confirming the pages that use them. | given an image used on 2 pages, when deleted, then the 2 pages are listed for confirmation |
| CONT-5 | The menu links pages, anchors on pages and outside URLs, two levels deep, and shows as a hamburger menu on phones. | given a phone, when the menu opens, then items and their children show |
| CONT-6 | Submissions export as CSV. | given 12 submissions, when exported, then 12 rows are written |

## Examples

- 25 posts → 10 per page, 3 pages
- scheduled 09:00 → live at 09:00
- trap filled → not emailed
- image used on 2 pages → confirmation lists them
