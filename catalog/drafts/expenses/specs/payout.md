# Payout

**Status:** Draft · **Prefix:** PAY

## Purpose

Pay employees back and hand the numbers to accounting.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Reimbursement | report, amount, method, paid_at, reference | ids, Money, enum, time, text | yes | method: bank transfer file, payroll, manual |
| PaymentBatch | team, reports, file, created_at | ids, list, file, time | no | standard bank transfer file |
| ExportMapping | team, category, account, tax_code | ids, id, text, text | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAY-1 | Reimbursable amount = sum of non-card, approved expenses in the report; company card expenses are not reimbursed. | given 100 out of pocket and 50 on the company card, when approved, then 100 is reimbursable |
| PAY-2 | Finance creates a payment batch of approved reports as a standard bank transfer file, and marks them reimbursed when paid; employees are notified. | given 5 approved reports, when batched, then one file with 5 transfers is created |
| PAY-3 | Approved expenses export to accounting with account and tax code mapped per category, and billable ones tagged by project for invoicing clients. | given category Travel mapped to account 6100, when exported, then travel lines use 6100 |
| PAY-4 | Analytics show spend per category, employee, project and merchant over a range. | given last quarter, when shown, then spend per category is listed |
| PAY-5 | Receipts and reports are kept for the retention set by the company (default 10 years) and exported with images for audits. | given an audit export, when done, then each expense has its receipt image |

## Examples

- 100 out of pocket + 50 card → 100 reimbursed
- 5 reports → one transfer file
- Travel → account 6100
- audit export → receipts included
