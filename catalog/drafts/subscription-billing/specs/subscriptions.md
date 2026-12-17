# Subscriptions

**Status:** Draft · **Prefix:** SUBS

## Purpose

Bill each customer correctly through trials, changes and usage.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Customer | id, team, email, name, company, tax_id, address, currency, payment_method | ids, email, text, text, text, address, text, id | yes | — |
| Subscription | id, customer, plan, quantity, addons, coupons, status, period_start, period_end, trial_end, cancel_at | ids, id, int, list, list, enum, time, time, time, time | yes | status: trialing, active, past_due, paused, cancelled |
| Usage | subscription, addon, quantity, at, idempotency_key | ids, number, time, text | metered | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SUBS-1 | A trial needs no card unless the plan asks for one; at trial end the first invoice is charged, or the subscription is cancelled if there is no payment method. | given a trial without a card, when it ends, then the subscription is cancelled and the customer told |
| SUBS-2 | Upgrades (higher price or quantity) apply at once: the unused part of the old price is credited and the new price charged for the rest of the period, by the second. | given 30 → 60 per month exactly halfway, when upgraded, then the customer pays 15 now |
| SUBS-3 | Downgrades apply at the period end unless the team sets them to apply at once with a credit. | given a downgrade mid-period, when saved, then the change is scheduled for period end |
| SUBS-4 | Usage records add up per metered add-on over the period and are billed on the period's invoice; the same idempotency key is counted once. | given usage 100 sent twice with the same key, when billed, then 100 counts |
| SUBS-5 | Cancelling sets cancel_at to the period end or now; immediate cancellation can credit the unused time. | given cancel now with credit halfway through 30, when done, then 15 is credited |
| SUBS-6 | Pausing stops invoices until a resume date; the period restarts on resume. | given a pause until 1 June, when 1 June comes, then billing restarts with a new period |
| SUBS-7 | Every change is in the subscription's history with who made it (team member, customer in portal, or API). | given a quantity change in the portal, when the history opens, then it says by customer |

## Examples

- trial ends, no card → cancelled
- 30 → 60 at halfway → 15 now
- same usage key twice → once
- cancel now halfway through 30 → 15 credit
