# Banking

**Status:** Draft · **Prefix:** BANK

## Purpose

Bring in what really happened at the bank and match it to the books.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| BankAccount | id, org, name, account, currency, ledger_account | ids, text, text, text, id | yes | — |
| StatementLine | id, bank_account, date, amount, payee, description, reference, status, import_id | ids, date, Money, text, text, text, enum, text | yes | status: unmatched, matched, reconciled; import_id unique per account |
| BankRule | id, org, conditions, account, tax, contact, priority | ids, list, id, id, id, int | no | conditions on payee, description, amount |
| Reconciliation | bank_account, statement_date, statement_balance, difference | ids, date, Money, Money | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BANK-1 | Statement lines come from a bank feed provider or from imported files (CSV with column mapping, OFX, CAMT); a line with an import id already seen is skipped. | given the same OFX imported twice, when done, then no line is duplicated |
| BANK-2 | Suggested matches pair a line with open invoices, bills or payments of the same amount and a close date (±14 days), best first. | given a +120 line and an open invoice of 120, when the line shows, then the invoice is suggested |
| BANK-3 | Confirming a match records a payment for each matched document not yet paid and marks the line matched; one line can match several documents adding up to its amount. | given a line of 200 and invoices 120 and 80, when both are matched, then both are paid |
| BANK-4 | Lines with no document are coded directly to an account, tax and contact, creating a spend or receive entry. | given a −15 line coded to bank fees, when saved, then a bank fee expense of 15 is posted |
| BANK-5 | Bank rules code new lines automatically when their conditions match, by priority, and mark them for review. | given rule payee contains "Coffee" → Meals, when such a line arrives, then it is coded to Meals |
| BANK-6 | Reconciling to a statement date compares the statement's closing balance with the book balance of matched lines and shows the difference, which must be 0 to finish. | given a statement balance 1,000 and book 990, when reconciling, then the difference 10 is shown and finishing is refused |
| BANK-7 | Transfers between two of the organisation's bank accounts match the out line in one with the in line in the other. | given −500 in A and +500 in B the same day, when matched as transfer, then no income or expense is posted |

## Examples

- OFX imported twice → no duplicates
- +120 line ↔ invoice 120 → suggested
- 200 line ↔ 120 + 80 → both paid
- difference 10 → can't finish
