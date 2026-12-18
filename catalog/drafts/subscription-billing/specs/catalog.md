# Catalog

**Status:** Draft · **Prefix:** PLAN

## Purpose

Describe what is sold and how each thing is priced.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Plan | id, team, name, interval, interval_count, trial_days, status | ids, text, enum, int, int, enum | yes | interval: day, week, month, year; status: active, archived |
| Price | plan or addon, currency, model, amount, tiers | ids, text, enum, Money, list of {up_to, unit_amount, flat} | yes | model: flat, per_unit, tiered, volume, package |
| Addon | id, team, name, kind, price | ids, text, enum, id | no | kind: recurring, one_off, metered |
| Coupon | id, code, kind, value, duration, months, max_redemptions, applies_to, expires_at | ids, text, enum, number, enum, int, int, ids, time | no | kind: percent, fixed; duration: once, months, forever |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PLAN-1 | Per-unit prices multiply by quantity (seats); tiered prices charge each unit at its tier's rate; volume prices charge all units at the rate of the tier the total falls in; package prices charge per started package. | given tiers 1–10 at 5 and 11+ at 4, when 15 units are tiered, then the charge is 70 |
| PLAN-2 | Volume pricing for the same tiers and 15 units charges 15 × 4 = 60. | given volume pricing and 15 units, when computed, then 60 |
| PLAN-3 | Package pricing of 10 per 100 units charges 30 for 250 units. | given 250 units, when computed, then 30 |
| PLAN-4 | A plan has one price per currency; customers are billed in their currency. | given a customer in EUR, when subscribed, then the EUR price applies |
| PLAN-5 | Archiving a plan stops new subscriptions; existing ones continue at their price until changed. | given an archived plan with 20 subscribers, when they renew, then they keep the plan |
| PLAN-6 | Coupons reduce charges once, for a number of months, or forever, within their redemption limit and expiry. | given 20 % for 3 months, when the 4th invoice is made, then no discount applies |
| PLAN-7 | Price changes apply to new subscriptions; existing ones move only when the team chooses, with notice to customers. | given a price raised, when a current subscriber renews, then the old price applies unless migrated |

## Examples

- tiered 15 units (5 then 4) → 70
- volume 15 units → 60
- package 250 units at 10/100 → 30
- 20 % for 3 months → none on the 4th
