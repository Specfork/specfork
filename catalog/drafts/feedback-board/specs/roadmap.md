# Roadmap

**Status:** Draft · **Prefix:** ROAD

## Purpose

Show what is coming and what shipped, and tell the people who asked.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Roadmap | team, columns, boards, public | ids, list of statuses, ids, bool | yes | default columns: planned, in progress, complete |
| Entry | id, team, title, body, posts, labels, published_at | ids, text, Markdown, ids, list, time | no | changelog entry |
| Subscription | user, kind | ids, enum | no | kind: changelog by email |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ROAD-1 | The public roadmap shows public posts in columns by status, with vote counts, from the chosen boards. | given 3 planned posts, when the roadmap opens, then the planned column shows 3 |
| ROAD-2 | Posts on private boards never appear on the public roadmap. | given a planned post on a private board, when the public roadmap loads, then it isn't shown |
| ROAD-3 | A changelog entry links the posts it delivers; publishing marks them complete and emails their voters. | given an entry linking a post with 40 voters, when published, then 40 voters are emailed |
| ROAD-4 | The changelog is a public page and feed, newest first, filterable by label, and people can subscribe by email. | given an email subscriber, when an entry is published, then they get it |
| ROAD-5 | Changelog entries can be scheduled for a future time. | given an entry scheduled for Monday 09:00, when it comes, then it is published |
| ROAD-6 | A small widget shows the latest changelog entries inside the product with an unread badge. | given 2 entries since the user last opened it, when the widget loads, then the badge shows 2 |

## Examples

- 3 planned → column of 3
- private-board post → not on public roadmap
- entry with 40 voters → 40 emails
- 2 new entries → badge 2
