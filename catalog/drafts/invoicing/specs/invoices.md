# Invoices

**Status:** Draft · **Prefix:** INV

## Purpose

Create correct quotes and invoices, send them, and know their state.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Document | id, team, kind, number, client, issue_date, due_date, currency, status | ids, enum, text, id, date, date, text, enum | yes | kind: quote, invoice; invoice status: draft, sent, viewed, partly_paid, paid, overdue, void |
| Line | document, description, quantity, unit_price, discount_percent, taxes | ids, text, number, Money, percent, ids | yes | ≤ 500 lines |
| Document | discount, shipping, notes, terms, po_number | Money or percent, Money, text, text, text | no | — |
| Totals | subtotal, discount, taxes [{name, amount}], total, paid, balance | Money | yes | computed |
| Numbering | team, kind, prefix, next | ids, enum, text, int | yes | e.g. INV-0001 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| INV-1 | Line amount = quantity × unit price − line discount; taxes per line; total = subtotal − document discount + shipping + taxes; each amount rounded half up to the minor unit. | given 3 × 9.99 with 10 % tax, when computed, then line 29.97, tax 3.00, total 32.97 |
| INV-2 | A document discount is spread over lines in proportion before taxes are computed. | given lines 100 and 50 with tax 20 % on the first only and a 15 discount, when computed, then tax is 18.00 |
| INV-3 | Invoice numbers are given when the invoice is first sent, in sequence without gaps; drafts have none. | given INV-0007 last, when a draft is sent, then it becomes INV-0008 |
| INV-4 | Sent invoices can't change amounts; to correct one, void it (or issue a credit note) and send a new one. | given a sent invoice, when a line is edited, then the error is `document_locked` |
| INV-5 | A quote accepted by the client (in the portal) or by hand converts to an invoice with the same lines in one click. | given an accepted quote, when converted, then a draft invoice with its lines is created |
| INV-6 | Sending emails a link to the portal view and a PDF; opening the link marks it `viewed`. | given a sent invoice, when the client opens it, then status is viewed |
| INV-7 | Unpaid invoices past their due date become `overdue` at the start of the next day in the business's time zone. | given due 31 May unpaid, when 1 June starts, then it is overdue |
| INV-8 | The PDF shows the business and client details, number, dates, lines, tax breakdown, totals, balance, payment instructions and the footer, in the client's language. | given a German client, when the PDF is made, then labels are in German |
| INV-9 | Documents can be duplicated; the list filters by status, client and date and exports CSV. | given filter overdue, when listed, then only overdue invoices show |

## Examples

- 3 × 9.99, 10 % → 29.97 + 3.00 = 32.97
- last INV-0007 → INV-0008 on send
- edit a sent invoice → `document_locked`
- due 31 May unpaid → overdue on 1 June
