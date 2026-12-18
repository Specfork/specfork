# Invoices

**Status:** Draft · **Prefix:** INV

## Purpose

Turn subscriptions into correct invoices, collect them, and report the revenue.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Invoice | id, customer, number, lines, subtotal, discounts, tax, total, credits_applied, amount_due, status, issued_at, due_at | ids, text, list, Money, Money, Money, Money, Money, Money, enum, time, time | yes | status: draft, open, paid, void, uncollectible |
| Line | invoice, description, period, quantity, unit_amount, amount, proration | ids, text, range, number, Money, Money, bool | yes | — |
| CreditNote | id, customer, invoice, amount, reason | ids, Money, enum | no | — |
| CustomerCredit | customer, balance | ids, Money | yes | used before charging |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| INV-1 | At each period start an invoice is drafted with the plan, add-ons, prorations and last period's usage, finalised after 1 hour (time to adjust), and charged to the payment method. | given a renewal, when 1 hour passes, then the invoice is open and charged |
| INV-2 | Coupons apply to the lines they cover; tax is computed per line by the customer's address and tax id (reverse charge for valid business ids abroad). | given a valid EU business id from another country, when invoiced, then tax is 0 with a reverse charge note |
| INV-3 | Customer credit is used before charging the card. | given credit 15 and an invoice of 30, when charged, then 15 is charged to the card |
| INV-4 | Invoice numbers are sequential without gaps per team; finalised invoices can't be edited, only voided or credited. | given a finalised invoice, when a line is edited, then the error is `invoice_finalised` |
| INV-5 | Credit notes reduce what is owed or refund to the card. | given a credit note of 10 refunded, when processed, then 10 goes back to the card |
| INV-6 | Revenue reports show monthly recurring revenue, new, expansion, contraction and churned revenue, and active subscriptions per month. | given one upgrade from 30 to 60, when reported, then expansion is 30 |
| INV-7 | Invoices are emailed as PDF and available in the portal. | given an invoice paid, when the customer opens the portal, then its PDF downloads |

## Examples

- renewal → drafted, final after 1 hour, charged
- foreign business id → tax 0, reverse charge
- credit 15 on 30 → 15 charged
- upgrade 30 → 60 → expansion 30
