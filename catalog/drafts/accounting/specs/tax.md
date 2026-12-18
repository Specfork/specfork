# Tax

**Status:** Draft · **Prefix:** TAX

## Purpose

Charge and reclaim sales tax correctly and add it up for the return.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| TaxRate | id, org, name, rate, kind, report_box | ids, text, percent, enum, text | yes | kind: output, input, exempt, zero, reverse_charge |
| TaxSettings | org, basis, period, amounts_are | ids, enum, enum, enum | yes | basis: invoice (accrual), cash; period: monthly, quarterly, yearly; amounts_are: exclusive, inclusive |
| TaxReturn | id, org, period, boxes, status, filed_at | ids, range, map, enum, time | no | status: draft, filed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TAX-1 | Each line's tax = line amount × rate when amounts are exclusive, or amount × rate ÷ (1 + rate) when inclusive, rounded per line. | given inclusive 120 at 20 %, when computed, then tax is 20.00 |
| TAX-2 | Reverse charge lines post both input and output tax of the same amount, with no net payable. | given a reverse-charge bill of 100 at 20 %, when posted, then input 20 and output 20 |
| TAX-3 | On invoice basis, tax counts in the period of the document date; on cash basis, in the period of the payment, in proportion to the amount paid. | given cash basis and half of an invoice paid in Q2, when Q2's return runs, then half its tax counts |
| TAX-4 | The return adds up tax and net amounts per report box for the period and shows the documents behind each box. | given box "sales at standard rate", when opened, then its invoices are listed |
| TAX-5 | Filing a return locks its period (LED-4) and records a liability (or claim) for the net tax. | given a return filed for Q1, when an entry in Q1 is edited, then the error is `period_locked` |
| TAX-6 | Entries changed in an already filed period after unlocking show as adjustments in the next return. | given a Q1 invoice changed after filing, when Q2's return runs, then the difference shows as an adjustment |

## Examples

- inclusive 120 at 20 % → 20.00
- reverse charge 100 → input 20 + output 20
- cash basis, half paid in Q2 → half the tax in Q2
- filed Q1 → Q1 locked
