# Billing

**Status:** Draft · **Prefix:** BILL

## Purpose

Bill as soon as the work is done and get paid fast.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Invoice | id, client, jobs, number, lines, taxes, total, deposit_applied, balance, due_on, status | ids, id, ids, text, list, Money, Money, Money, Money, date, enum | yes | status: draft, sent, paid, overdue |
| Payment | invoice, amount, method, tip, at | ids, Money, enum, Money, time | yes | method: card, bank, cash, cheque |
| ClientPage | client, token | ids, text | yes | quotes, visits, invoices, payments |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BILL-1 | Completing a visit or job offers to create an invoice from its lines, minus any deposit paid. | given a 500 job with a 100 deposit, when invoiced, then the balance is 400 |
| BILL-2 | Recurring jobs can be invoiced per visit or as one invoice per month. | given 2 visits in a month on monthly billing, when the month ends, then one invoice holds both |
| BILL-3 | Clients pay online from the invoice link with card or bank, optionally adding a tip; technicians can also take card payment on their phone. | given a 10 % tip on 400, when paid, then 440 is charged and 40 recorded as tip |
| BILL-4 | Unpaid invoices get reminders 1 day after the due date and every 7 days after, until paid. | given 8 days overdue, when the reminders run, then 2 reminders were sent |
| BILL-5 | The client page shows the client's quotes, upcoming visits, invoices and payments, and accepts payments and requests. | given the page link, when opened, then upcoming visits show |
| BILL-6 | Reports show revenue, outstanding invoices, jobs completed per technician and quote approval rate. | given 8 of 10 quotes approved, when reported, then 80 % |

## Examples

- 500 − 100 deposit → 400
- 2 visits, monthly → one invoice
- 10 % tip on 400 → 440
- 8 of 10 quotes → 80 %
