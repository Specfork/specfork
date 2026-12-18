# Creator

**Status:** Draft · **Prefix:** CRTR

## Purpose

Help the creator know their supporters, talk to them and get paid.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Message | creator, to, subject, body, sent_at | ids, all or tiers or member, text, text, time | yes | — |
| Earnings | creator, month, gross, fees, refunds, net | ids, month, Money, Money, Money, Money | yes | computed |
| Payout | creator, amount, status, paid_at | ids, Money, enum, time | yes | status: pending, paid, failed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CRTR-1 | The member list shows each member's tier, amount, start date, lifetime paid and status, filterable and exportable as CSV. | given 30 members, when exported, then 30 rows are written |
| CRTR-2 | Creators message all members, chosen tiers or one member; members can reply privately. | given a message to Gold, when sent, then only Gold members get it |
| CRTR-3 | Earnings per month show gross, platform and payment fees, refunds and net; test payments are excluded. | given 10 members at 5 and fees of 0.50 each, when shown, then net is 45 |
| CRTR-4 | Net earnings are paid out monthly to the creator's payout account once over a minimum of 10, through the payment provider. | given net 8 this month, when payouts run, then it carries over to next month |
| CRTR-5 | New members, cancellations and failed payments notify the creator in a daily summary. | given 3 new members today, when the summary goes out, then it lists 3 |
| CRTR-6 | Members can see their payment history and download receipts. | given 6 payments, when the history opens, then 6 receipts are listed |

## Examples

- 30 members → 30-row CSV
- message to Gold → Gold only
- 10 × 5 − 10 × 0.50 → 45 net
- net 8 → carried over
