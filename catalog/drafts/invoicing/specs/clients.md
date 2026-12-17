# Clients

**Status:** Draft · **Prefix:** CLI

## Purpose

Keep everything an invoice needs ready: the business's own details, clients, items and taxes.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Business | team, name, address, tax_id, logo, currency, payment_terms_days, footer | ids, text, address, text, image, text, int, text | yes | terms default 14 |
| Client | id, team, name, contacts, address, tax_id, currency, language, terms_days | ids, text, list of {name, email}, address, text, text, text, int | yes | name 1–200 |
| Item | id, team, name, description, unit_price, unit, tax | ids, text, text, Money, text, id | no | — |
| Tax | id, team, name, rate, compound | ids, text, percent, bool | no | ≤ 2 taxes per line |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CLI-1 | Each client has one or more contacts; invoices are emailed to the contacts chosen as recipients. | given 2 contacts with one chosen, when sent, then only that one is emailed |
| CLI-2 | A client's currency, language and payment terms are used for their new documents, overriding the business defaults. | given client terms 30, when an invoice is created on 1 May, then it is due 31 May |
| CLI-3 | Items fill a line's description, price, unit and tax when picked; changing the item later doesn't change existing lines. | given item price raised, when an old invoice opens, then it keeps the old price |
| CLI-4 | A compound tax is computed on the amount including the taxes listed before it on the line. | given 100 with tax A 10 % and compound B 5 %, when computed, then B is 5.50 |
| CLI-5 | The client portal (a private link per client) lists their quotes, invoices and payments and lets them accept quotes and pay invoices. | given a portal link, when opened, then the client's documents are listed |
| CLI-6 | A client with documents can't be deleted, only archived; archived clients don't show in pickers. | given a client with an invoice, when deleted, then the error is `has_documents` and archive is offered |
| CLI-7 | Clients import from CSV and export to CSV. | given a CSV of 20 clients, when imported, then 20 clients exist |

## Examples

- terms 30 from 1 May → due 31 May
- 100 + 10 % + compound 5 % → 5.50
- old invoice after price change → old price
- client with invoices deleted → `has_documents`
