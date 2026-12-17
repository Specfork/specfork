# Feedback

**Status:** Draft · **Prefix:** FB

## Purpose

Learn which articles help, which don't, and what customers look for but can't find.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Vote | article, locale, helpful, at, visitor_hash | ids, text, bool, time, hash | yes | one per visitor per article per day |
| ArticleComment | article, author, body, status | ids, text, enum | no | status: pending, published, rejected |
| ArticleStats | article, day, views, helpful, not_helpful, tickets_after | ids, date, ints | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FB-1 | Each article asks "Was this helpful?"; a "no" offers a short free-text reason that goes to the article owner. | given "no" with a reason, when submitted, then the owner sees the reason |
| FB-2 | The helpful score = helpful ÷ all votes over the range; articles under 50 % with at least 20 votes are flagged. | given 8 helpful of 20, when shown, then the article is flagged at 40 % |
| FB-3 | Comments, if on for the center, need moderation before showing. | given a new comment, when posted, then it waits in pending |
| FB-4 | The search report lists top searches, searches with no results, and searches followed by a ticket within 30 minutes. | given 15 searches for "refund status" with no results, when the report opens, then it is listed |
| FB-5 | Article stats show views, votes and how many readers opened a ticket afterwards. | given 3 tickets after reading, when stats show, then tickets_after is 3 |
| FB-6 | Vote counts don't store visitors' identities beyond a daily hash used to stop repeat votes. | given a vote, when stored, then no IP or user id is kept |

## Examples

- "no" with a reason → owner sees it
- 8 of 20 helpful → flagged 40 %
- "refund status" without results → in report
- vote → only a daily hash kept
