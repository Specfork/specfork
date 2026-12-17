# Stats

**Status:** Draft · **Prefix:** STAT

## Purpose

Show what worked, per post and per account, and suggest when to post.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| PostStats | version, impressions, reach, likes, comments, shares, clicks, saves, video_views, fetched_at | ids, ints, time | no | fetched from the network |
| ChannelStats | channel, day, followers, impressions, engagements | ids, date, ints | no | — |
| Report | id, team, channels, range, metrics, schedule, recipients | ids, list, range, list, cron, list | no | PDF or CSV |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| STAT-1 | Post stats are fetched at 1 hour, 24 hours, 7 days and 30 days after publishing, and on request; metrics a network doesn't give are shown as "—". | given a network without saves, when stats show, then saves is "—" |
| STAT-2 | Engagement rate is (likes + comments + shares + saves + clicks) ÷ impressions. | given 1,000 impressions and 50 engagements, when shown, then the rate is 5 % |
| STAT-3 | Channel stats show follower growth and totals per day over a chosen range, compared with the previous range. | given last 30 days, when shown, then the change from the 30 days before is shown |
| STAT-4 | Best times to post are suggested per channel from the hours and weekdays when the channel's past posts had the highest engagement rate (at least 20 posts needed). | given 10 posts, when best times are asked, then it says more posts are needed |
| STAT-5 | Reports collect chosen metrics over channels and a range, export as PDF or CSV, and can be emailed on a schedule. | given a monthly report, when the month ends, then recipients get the PDF |
| STAT-6 | Top posts list sorts posts in a range by a chosen metric. | given sort by clicks, when listed, then the post with most clicks is first |

## Examples

- 50 engagements / 1,000 impressions → 5 %
- network without saves → "—"
- 10 posts → not enough for best times
- monthly report → PDF emailed
