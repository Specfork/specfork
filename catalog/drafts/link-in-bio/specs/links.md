# Links

**Status:** Draft · **Prefix:** LNK

## Purpose

List what the owner wants people to visit, in the right order, at the right time.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Item | id, page, kind, title, url, thumbnail, position, enabled | ids, enum, text, url, image, index, bool | yes | kind: link, header, embed; title ≤ 100; ≤ 200 items |
| Item | starts_at, ends_at, priority | time, time, enum | no | priority: none, highlight, top |
| Embed | item, provider, url | ids, enum, url | embed | video, music, map, form from known providers |
| Redirect | page, item, until | ids, id, time | no | sends visitors straight to that link |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LNK-1 | Items show in the owner's order; dragging reorders them; headers divide them into sections. | given items A, B, C, when C is dragged to the top, then the order is C, A, B |
| LNK-2 | Disabled items and items outside their start and end times are hidden from visitors and greyed in the editor. | given a link starting tomorrow 09:00, when visited today, then it isn't shown |
| LNK-3 | Times use the owner's time zone; a scheduled link appears and disappears within 1 minute of its times. | given ends_at 18:00, when 18:01 comes, then the link is gone |
| LNK-4 | A highlighted item animates once to draw attention; a top item is pinned above all others. | given item B marked top, when visited, then B is first |
| LNK-5 | Embeds from supported providers play in the page; other URLs are refused as embeds and offered as plain links. | given an unsupported URL as embed, when saved, then it is offered as a link |
| LNK-6 | URLs are checked against a harmful-site list when saved; flagged ones are refused. | given a flagged URL, when saved, then the error is `unsafe_url` |
| LNK-7 | A redirect sends every visitor of the page straight to one link until a time, then the page shows normally. | given redirect to a launch video until Friday, when visited on Thursday, then the visitor lands on the video |
| LNK-8 | A thumbnail is fetched from the link's page when none is uploaded. | given no thumbnail, when a link is saved, then the page's preview image is used |

## Examples

- C dragged to top → C, A, B
- starts tomorrow → hidden today
- top item B → first
- flagged URL → `unsafe_url`
