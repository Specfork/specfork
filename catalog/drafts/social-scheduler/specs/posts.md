# Posts

**Status:** Draft · **Prefix:** POST

## Purpose

Write once, adapt per network, and have everything go out at the right time.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Post | id, team, author, status, text, media, link, tags | ids, enum, text, list, url, list | yes | status: draft, pending_approval, scheduled, queued, publishing, published, failed |
| Version | post, channel, text, media, first_comment, scheduled_at, published_url, error | ids, text, list, text, time, url, text | yes | one per selected channel |
| Slot | channel, weekday, time | ids, 1–7, time | no | ≤ 50 per channel |
| Media | id, team, file, kind, alt_text, width, height, duration_s | ids, file, enum, text, int, int, int | no | image, video, gif |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| POST-1 | One post goes to several channels; each gets its own version, which starts as the shared text and can be customised without changing the others. | given a post to 3 channels, when one version is edited, then the other 2 keep the shared text |
| POST-2 | Scheduling sets a time per post (the same instant for all channels) or adds it to each channel's queue, taking the next free slot. | given slots 09:00 and 17:00 and the 09:00 taken, when queued, then it gets 17:00 |
| POST-3 | Removing a queued post moves later posts up into the freed slot only if "shuffle up" is on. | given shuffle on and posts at 09:00 and 17:00, when the 09:00 one is removed, then the 17:00 one moves to 09:00 |
| POST-4 | Posts are published within 1 minute of their time; failures retry 3 times over 15 minutes, then become `failed` with the network's error and the author is notified. | given the network down for 30 minutes, when retries run out, then the post is failed and the author notified |
| POST-5 | Images are checked and resized to each network's limits on upload; videos over a limit show which channel can't take them. | given a 5-minute video and a network limit of 2 minutes, when attached, then that channel shows an error |
| POST-6 | The calendar shows scheduled, queued and published posts by day, week or month, filterable by channel and tag; dragging a post to another time reschedules it. | given a post dragged from Monday to Tuesday 10:00, when dropped, then it is scheduled for Tuesday 10:00 |
| POST-7 | Links can be shortened with tracking parameters added from the team's settings. | given UTM source "social", when a link is added, then it carries utm_source=social |
| POST-8 | A first comment, where the network supports it, is posted right after the post. | given a first comment, when the post is published, then the comment is added under it |
| POST-9 | Published posts keep their network URL and can't be edited in the app; deleting asks whether to delete on the network too. | given a published post deleted with "also on network", when done, then the network post is removed |

## Examples

- 09:00 taken → queued at 17:00
- edit one of 3 versions → others unchanged
- network down 30 min → failed + notified
- dragged to Tuesday 10:00 → rescheduled
