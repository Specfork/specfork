# Feeds

**Status:** Draft · **Prefix:** FEED

## Purpose

Follow any site that has a feed, and keep fetching it politely.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Feed | id, url, site_url, title, icon, etag, last_modified, last_fetched, next_fetch, error_count | ids, url, url, text, image, text, text, time, time, int | yes | shared by all subscribers |
| Subscription | user, feed, title, folder, created_at | ids, text, id, time | yes | ≤ 2,500 per user |
| Folder | id, user, name, position | ids, text, index | yes | one level |
| Entry | id, feed, guid, url, title, author, content, published_at, fetched_at, enclosures | ids, text, url, text, text, html, time, time, list | yes | kept 1 year unless starred |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FEED-1 | Pasting a site URL finds its feeds from link tags and common paths and lets the user pick one; pasting a feed URL subscribes directly. | given a blog URL with two feed links, when pasted, then both are offered |
| FEED-2 | RSS 0.9x–2.0, Atom 1.0 and JSON Feed are read; HTML in entries is sanitised (no scripts, styles or event handlers). | given an entry with a script tag, when shown, then the script isn't in the content |
| FEED-3 | Feeds are fetched every 30 minutes, every 10 minutes when they posted more than 10 entries in the last day, and every 24 hours when silent for 30 days, using conditional requests; a 304 answer changes nothing. | given a feed answering 304, when fetched, then no entries are added |
| FEED-4 | Entries are identified by guid, or by URL when there is none, so edits update an entry instead of duplicating it. | given an entry re-published with a changed title, when fetched, then the existing entry's title changes |
| FEED-5 | After 10 failures in a row a feed is marked broken and shown to its subscribers with the error; a permanent redirect updates the feed URL. | given a 301 to a new URL, when fetched, then the feed URL is updated |
| FEED-6 | OPML import creates folders and subscriptions; export writes all subscriptions with folders. | given an OPML of 3 folders and 20 feeds, when imported, then 3 folders and 20 subscriptions exist |
| FEED-7 | Feeds are fetched once for all subscribers; fetching never reaches private or loopback addresses. | given a feed URL resolving to 10.0.0.5, when added, then it is refused |
| FEED-8 | Podcast enclosures (audio) show with a player that remembers the position. | given an audio enclosure, when played to 12:00 and closed, then it resumes at 12:00 |

## Examples

- blog URL with two feeds → both offered
- 304 → nothing added
- 301 → feed URL updated
- OPML 3 folders, 20 feeds → imported
