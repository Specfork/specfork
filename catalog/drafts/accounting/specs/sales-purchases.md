# Sales and purchases

**Status:** Draft · **Prefix:** SP

## Purpose

Record what customers owe and what the business owes suppliers, and how they were paid.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Contact | id, org, name, kind, email, tax_id, address, currency | ids, text, set, email, text, address, text | yes | kind ⊆ {customer, supplier} |
| Invoice | id, org, contact, number, date, due_date, lines, status | ids, id, text, date, date, list, enum | yes | status: draft, approved, paid, voided |
| Bill | id, org, contact, reference, date, due_date, lines, status, attachment | ids, id, text, date, date, list, enum, file | yes | — |
| DocLine | description, quantity, unit_amount, account, tax | text, number, Money, id, id | yes | — |
| Payment | id, document, bank_account, date, amount | ids, id, date, Money | yes | partial allowed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SP-1 | Approving an invoice posts receivable debit, income credits per line account and tax payable credit; voiding reverses it. | given an approved invoice of 100 + 20 tax, when posted, then receivable +120, income +100, tax payable +20 |
| SP-2 | Approving a bill posts expense debits, tax receivable debit and payable credit. | given a bill of 50 + 10 tax, when approved, then payable +60 |
| SP-3 | A payment posts between the bank account and receivable or payable; the document is paid when its balance reaches zero. | given 120 paid on a 120 invoice, when recorded, then it is paid |
| SP-4 | Bills can be created from an uploaded or emailed PDF or photo, with supplier, dates, total and tax read from it for review. | given a photographed receipt, when uploaded, then a draft bill shows the read total |
| SP-5 | Credit notes reduce a customer's or supplier's balance and post the reverse of an invoice or bill. | given a credit note of 30 against a customer, when applied, then their balance drops by 30 |
| SP-6 | Approved documents can't be edited after a payment is recorded against them, until the payment is removed. | given a partly paid invoice, when edited, then the error is `has_payments` |
| SP-7 | Each contact shows its open documents, balance and history. | given 2 unpaid invoices, when the contact opens, then both and the total are shown |

## Examples

- invoice 100 + 20 → receivable 120, income 100, tax 20
- 120 paid → paid
- receipt photo → draft bill with total
- edit partly paid invoice → `has_payments`
