# Growth

**Status:** Draft · **Prefix:** GROW

## Purpose

Show the writer how posts do and where readers come from, and help readers bring readers.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| PostStats | post, sent, delivered, opens, unique_opens, clicks, unique_clicks, web_views, new_subscribers, unsubscribes | ids, ints | yes | updated within 5 min |
| Click | delivery, url, at | ids, text, time | no | — |
| Referral | referrer, referred, at | subscriber ids, time | no | counted when referred confirms |
| Reward | publication, referrals_needed, description | ids, int, text | no | ≤ 10 levels |
| Recommendation | from_publication, to_publication | ids | no | shown after sign-up |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| GROW-1 | Open rate is unique opens ÷ delivered; click rate is unique clicks ÷ delivered; opens from machine prefetching (opens within 2 s of delivery from known scanners) are left out. | given 1,000 delivered and 450 unique opens, when shown, then the open rate is 45 % |
| GROW-2 | Links in emails go through a redirect that records the click and sends the reader on within 100 ms; tracking can be turned off per publication. | given tracking off, when a post is sent, then links point straight to their targets |
| GROW-3 | The subscriber chart shows totals per day and sign-ups by source (website, embed, import, referral, recommendation). | given 5 sign-ups from referrals today, when the chart loads, then referral shows 5 for today |
| GROW-4 | Each subscriber has a personal referral link; when someone confirms through it, the referrer's count goes up and reward levels reached are emailed to them. | given a reward at 3 referrals, when the third confirms, then the referrer gets the reward email |
| GROW-5 | Writers recommend other publications; after signing up, readers are offered those to subscribe to with one click each. | given 2 recommendations, when a reader signs up, then both are offered |
| GROW-6 | Stats are per post and for the whole publication over a chosen range, and export as CSV. | given range last 30 days, when exported, then each post in the range is a row |

## Examples

- 450 unique opens of 1,000 delivered → 45 %
- tracking off → direct links
- 3rd referral confirms → reward email
- 5 referral sign-ups today → referral 5
