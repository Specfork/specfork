# Payments

**Status:** Draft · **Prefix:** PAYT

## Purpose

Record every payment against the right invoice and show what is still owed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Payment | id, team, client, invoice, amount, date, method, reference, online_payment | ids, Money, date, enum, text, id | yes | method: online, bank_transfer, cash, cheque, other |
| CreditNote | id, team, client, number, lines, total, applied | ids, text, list, Money, list of {invoice, amount} | no | numbered like invoices with prefix CN- |
| ClientBalance | client, outstanding, overdue, credit | ids, Money | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAYT-1 | The client pays an invoice's balance online from the portal (`@specfork/payments:PAY-2`); the payment is recorded when the provider confirms it. | given a confirmed online payment of the full balance, when handled, then the invoice is paid |
| PAYT-2 | Staff record manual payments with method, date and reference. | given a bank transfer of 100 recorded, when saved, then the balance drops by 100 |
| PAYT-3 | A partial payment leaves the invoice `partly_paid` with its balance; the client may allow partial online payments with a minimum. | given 300 paid of 500, when saved, then the invoice is partly_paid with balance 200 |
| PAYT-4 | Overpayments become client credit, which is applied to later invoices on request. | given 600 paid on a 500 invoice, when saved, then the client has 100 credit |
| PAYT-5 | A credit note reduces what a client owes; applying it to an invoice lowers that invoice's balance. | given a credit note of 50 applied to a 200 invoice, when saved, then the balance is 150 |
| PAYT-6 | Deleting a payment restores the invoice's balance and status. | given the only payment deleted, when saved, then the invoice is back to sent or overdue |
| PAYT-7 | Reports: outstanding by client, ageing (current, 1–30, 31–60, 61–90, over 90 days), payments received, and tax collected per tax per period; each exports CSV. | given an invoice 45 days overdue, when ageing runs, then it is in 31–60 |
| PAYT-8 | Payments in a currency other than the business's are converted at the payment date's rate for reports. | given a USD payment, when reported in EUR, then it uses that day's rate |

## Examples

- 300 of 500 → partly_paid, 200 left
- 600 on 500 → 100 credit
- credit note 50 on 200 → 150
- 45 days overdue → 31–60 bucket
