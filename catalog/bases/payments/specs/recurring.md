# Recurring

**Status:** Draft · **Prefix:** RCUR

## Purpose

Charge a subscriber on a schedule and keep their access in step with what they paid.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Price | id, product, amount, interval, interval_count, trial_days | ids, Money, enum, int, int | yes | interval: week, month, year; count 1–12; trial 0–90 |
| Subscription | id, customer, price, status, current_period_start, current_period_end | ids, enum, time | yes | status: trialing, active, past_due, cancelled, ended |
| Subscription | cancel_at_period_end, cancelled_at | bool, time | no | — |
| Invoice | id, subscription, amount, period, status, attempts | ids, Money, range, enum, int | yes | status: open, paid, void; attempts ≤ 4 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RCUR-1 | Subscribing goes through checkout ([PAY-2](checkout.md)) and saves the payment method with the provider for later renewals. | given a monthly price, when checkout is paid, then a subscription is active with a period of one month |
| RCUR-2 | With a trial, the first charge happens when the trial ends; status is `trialing` until then. | given trial 14 days, when subscribed on 1 March, then the first invoice is on 15 March |
| RCUR-3 | At the end of each period an invoice is charged; on success the period moves forward by one interval. | given period ending 1 April, when the renewal succeeds, then the period ends 1 May |
| RCUR-4 | Monthly periods that start on the 29th–31st renew on the last day of shorter months. | given start 31 January, when it renews, then the next period ends 28 or 29 February |
| RCUR-5 | A failed renewal sets `past_due`, emails the customer a link to update the card, and retries 3, 5 and 7 days later; after the last failure the subscription is `ended`. | given 4 failed attempts, when the last one fails, then the status is ended |
| RCUR-6 | Access granted by a subscription continues while `trialing`, `active` or `past_due`, and stops when `ended`. | given status past_due, when access is checked, then it is allowed |
| RCUR-7 | Cancelling sets `cancel_at_period_end`; access lasts until the period ends, and resuming before then removes the cancel. | given cancel on 10 March with period end 1 April, when 20 March, then access is allowed |
| RCUR-8 | Changing to another price takes effect at the next renewal; no partial charges or credits. | given a switch from monthly to yearly on 10 March, when 1 April comes, then the yearly price is charged |
| RCUR-9 | A link opens the provider's customer portal, where the customer changes the card, sees invoices and cancels. | given an active subscriber, when they ask for the portal, then a provider portal URL is returned |
| RCUR-10 | Every status change is stored with time and cause (event id or user), visible to staff. | given a renewal failure, when the history loads, then it shows past_due with the event id |

## Examples

- trial 14 days from 1 March → first charge 15 March
- start 31 Jan monthly → next end 28/29 Feb
- 4 failed attempts → ended
- cancel 10 March, period end 1 April → access until 1 April
