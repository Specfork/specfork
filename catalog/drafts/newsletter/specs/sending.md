# Sending

**Status:** Draft · **Prefix:** SEND

## Purpose

Get every post into inboxes reliably and keep the list healthy.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Send | id, post, segment, recipients, started_at, finished_at | ids, int, time, time | yes | one per post (plus tests) |
| Delivery | send, subscriber, status, at, error | ids, enum, time, text | yes | status: queued, sent, delivered, bounced, complained, failed |
| SendingDomain | publication, domain, dkim, spf_ok, dmarc_ok, verified | ids, hostname, keys, bool, bool, bool | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SEND-1 | A send emails each recipient once, even if the job restarts; recipients are fixed when sending starts. | given a send restarted halfway, when it finishes, then nobody got two copies |
| SEND-2 | Sending 100,000 emails finishes within 1 hour. | given 100,000 recipients, when sent, then finished_at − started_at ≤ 1 h |
| SEND-3 | Emails have a plain-text part, the web version link, and the post's images hosted on the publication's web address. | given any post email, when inspected, then it has text and HTML parts |
| SEND-4 | A hard bounce sets the subscriber to `bounced` at once; 3 soft bounces in a row do too. | given a hard bounce, when reported, then the status is bounced and later posts skip them |
| SEND-5 | A spam complaint sets `complained`, unsubscribes the person and never emails them again. | given a complaint, when reported, then they get no further email |
| SEND-6 | A custom sending domain is used once DKIM, SPF and DMARC records are verified; until then mail goes from the platform's domain with the publication's name. | given DKIM missing, when a post is sent, then it goes from the platform domain |
| SEND-7 | If more than 5 % of the first 1,000 deliveries bounce, sending pauses and the writer is asked to check the list. | given 80 bounces in the first 1,000, when counted, then the send pauses |

## Examples

- restart halfway → no duplicates
- hard bounce → bounced, skipped later
- complaint → unsubscribed
- 80 bounces in first 1,000 → paused
