# Reading

**Status:** Draft · **Prefix:** READ

## Purpose

Get through new articles fast and keep the ones that matter.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| EntryState | user, entry, read, starred, read_at | ids, bool, bool, time | yes | — |
| ViewSettings | user, layout, sort, show_read, mark_read_on_scroll | ids, enum, enum, bool, bool | yes | layout: title_only, magazine, cards, full_article |
| Saved | user, entry, tags | ids, list | no | kept forever |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| READ-1 | Unread counts show per feed, folder and in total and update as entries are read. | given a folder with 3 and 2 unread, when the sidebar loads, then the folder shows 5 |
| READ-2 | Opening an entry marks it read; with mark-on-scroll, entries scrolled past are marked read; "mark all as read" asks for older than a day, a week, or everything. | given "older than a week", when used, then newer entries stay unread |
| READ-3 | New subscriptions show at most the 20 newest entries as unread. | given a feed with 200 entries, when subscribed, then 20 are unread |
| READ-4 | Starred entries are kept even after the 1-year limit and can carry tags. | given an entry starred 2 years ago, when listed, then it is still there |
| READ-5 | Entries with only a summary can load the full article from the site with one click, using a readable-text extraction. | given a summary-only entry, when "full article" is clicked, then the page text shows |
| READ-6 | Keyboard: j/k next and previous, o open, s star, m toggle read, v open original, shift+a mark all read. | given an entry selected, when "s" is pressed, then it is starred |
| READ-7 | Search covers titles and content of entries in the user's feeds, in a folder or everywhere. | given a word in an entry body, when searched, then the entry is listed |
| READ-8 | Read state syncs across devices within 10 s and through a common sync API used by third-party apps. | given an entry read on the phone, when the web app refreshes, then it is read there |

## Examples

- 3 + 2 unread → folder shows 5
- new feed with 200 entries → 20 unread
- "s" → starred
- read on phone → read on web
