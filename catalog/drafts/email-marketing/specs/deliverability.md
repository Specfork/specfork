# Deliverability

**Status:** Draft · **Prefix:** DLV

## Purpose

Land in the inbox, respect people who say no, and report what happened.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| SendingDomain | team, domain, dkim, spf_ok, dmarc_ok, verified | ids, hostname, keys, bool, bool, bool | yes | — |
| Delivery | campaign or automation, contact, status, at, reason | ids, enum, time, text | yes | queued, sent, delivered, soft_bounce, hard_bounce, complaint |
| Engagement | delivery, kind, url, at, machine | ids, enum, url, time, bool | no | kind: open, click |
| Suppression | team, email_hash, reason, at | ids, hash, enum, time | yes | reason: unsubscribed, hard_bounce, complaint, manual |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DLV-1 | Sending from an address needs its domain verified with DKIM and SPF; until then sending is blocked with `domain_unverified`. | given an unverified domain, when a campaign is sent, then the error is `domain_unverified` |
| DLV-2 | Every email carries a one-click unsubscribe header and link; unsubscribing works at once without a sign-in and asks nothing but an optional reason. | given an unsubscribe click, when the next campaign is sent, then the contact is skipped |
| DLV-3 | Hard bounces and complaints add the address to the account's suppression list; 3 soft bounces in a row turn into a hard bounce. | given a complaint, when the next campaign is sent to any list, then the address is skipped |
| DLV-4 | Reports per campaign: delivered, unique opens, unique clicks, bounces, complaints, unsubscribes, and clicks per link; machine opens (by privacy proxies) are counted apart. | given 1,000 delivered and 300 human unique opens, when shown, then the open rate is 30 % |
| DLV-5 | If a campaign's complaint rate goes over 0.3 % or bounce rate over 5 % in the first 1,000 deliveries, sending pauses and admins are told. | given 4 complaints in the first 1,000, when counted, then sending pauses |
| DLV-6 | Delivery events (delivered, opened, clicked, bounced, complained, unsubscribed) can be sent as webhook events. | given a webhook for unsubscribed, when a contact unsubscribes, then the event is delivered |
| DLV-7 | Sending is spread over time per receiving provider so no provider gets more than its set rate. | given a limit of 10,000 per hour to one provider, when 30,000 go there, then it takes at least 3 hours |

## Examples

- unverified domain → `domain_unverified`
- complaint → suppressed on every list
- 300 of 1,000 opened → 30 %
- 4 complaints in first 1,000 → paused
