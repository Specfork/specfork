# Paid

**Status:** Draft · **Prefix:** PAID

## Purpose

Let readers pay to support the writer and read paid posts.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Plan | publication, monthly, yearly, founding_min, currency, trial_days | ids, Money, Money, Money, text, int | no | uses `@specfork/payments` recurring prices |
| Membership | subscriber, plan, interval, subscription, status | ids, enum, id, enum | yes | status follows the payment subscription |
| Comp | subscriber, until, reason | ids, date, text | no | free paid access given by the writer |
| Gift | id, buyer_email, recipient_email, months, redeemed_at | ids, email, email, int, time | no | 1, 3 or 12 months |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAID-1 | Turning on paid subscriptions sets a monthly and a yearly price and an optional higher "founding" price chosen freely above a minimum. | given yearly 50 and founding min 150, when a reader picks founding 200, then they are charged 200 a year |
| PAID-2 | Upgrading goes through checkout and recurring billing (`@specfork/payments:RCUR-1`); the subscriber's tier becomes paid when the subscription is active. | given a paid checkout confirmed, when the event is handled, then the subscriber's tier is paid |
| PAID-3 | Paid access lasts while the payment subscription grants access (`@specfork/payments:RCUR-6`); when it ends, the tier falls back to free and the reader stays subscribed. | given a subscription that ended, when handled, then the tier is free and status still active |
| PAID-4 | Writers give comps (free paid access until a date), which show as paid and end on their own. | given a comp until 1 June, when 2 June comes, then the tier is free |
| PAID-5 | Readers manage their plan on an account page: change interval, update the card, cancel (access until period end). | given cancel on 10 March with period end 1 April, when 20 March, then paid posts still open |
| PAID-6 | Gifts are paid once; the recipient gets an email to redeem, and gets paid access for the months bought without a card. | given a 3-month gift redeemed on 1 May, when 1 August comes, then access ends |
| PAID-7 | Prices shown on the site match the reader's currency only when the writer set one; otherwise the publication's currency is shown. | given only EUR prices, when a reader from the US views the page, then prices show in EUR |
| PAID-8 | Writers see paid subscribers, monthly recurring revenue, churn in the last 30 days and gross volume; test payments are excluded. | given 10 monthly at 5 and 2 yearly at 50, when MRR is shown, then it is 58.33 |

## Examples

- founding min 150, reader picks 200 → 200/year
- comp until 1 June → free from 2 June
- gift 3 months from 1 May → ends 1 August
- 10 × 5/month + 2 × 50/year → MRR 58.33
