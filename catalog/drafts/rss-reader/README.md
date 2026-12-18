---
specfork: 1
name: "@specfork/rss-reader"
summary: Subscribe to RSS and Atom feeds in folders, read new articles with unread counts, star and save them, filter with rules and keyword alerts, and import or export subscriptions as OPML.
license: CC-BY-4.0
tags: [rss, feeds, news, reading, personal]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# RSS reader

People follow sites, blogs, podcasts and newsletters through their feeds instead of visiting
them. The reader fetches every feed on a schedule, keeps folders of subscriptions with unread
counts, and shows articles in list, card or full-text views. Rules hide noise, tag or star
matches, and alert on keywords; subscriptions move in and out as OPML.

Inspired by apps like Feedly and Inoreader.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [feeds.md](specs/feeds.md) | FEED | Subscribing, discovery, fetching, folders, OPML |
| [reading.md](specs/reading.md) | READ | Unread state, views, starring, full text, keyboard, search |
| [rules.md](specs/rules.md) | RULE | Filters, actions, keyword alerts, deduplication |

People sign in with `@specfork/auth`.
