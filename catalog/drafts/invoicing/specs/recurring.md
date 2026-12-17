# Recurring

**Status:** Draft · **Prefix:** REC

## Purpose

Bill regular clients without lifting a finger, and chase late payments politely.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Recurring | id, team, client, template, frequency, start, end, count, next_date, auto_send, auto_charge | ids, document, enum, date, date, int, date, bool, bool | yes | frequency: weekly, every 2 weeks, monthly, quarterly, yearly |
| ReminderRule | team, offset_days, message | ids, int, text | no | negative = before due; ≤ 5 rules |
| LateFee | team, kind, value, after_days | ids, enum, number, int | no | kind: percent, fixed; applied once |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REC-1 | A recurring profile creates an invoice from its template on each next date, sends it if auto_send is on, or leaves it as a draft and notifies the team. | given monthly from 1 March with auto send, when 1 April comes, then an invoice is created and sent |
| REC-2 | Monthly profiles starting on the 29th–31st create on the last day of shorter months. | given start 31 January, when February comes, then the invoice is dated 28 or 29 February |
| REC-3 | Profiles stop after their end date or count. | given count 3, when 3 invoices were made, then no more are created |
| REC-4 | With auto_charge, the client's saved card is charged on the invoice date through recurring payments; a failure leaves the invoice unpaid and tells both sides. | given a declined card, when charged, then the invoice stays sent and the team is notified |
| REC-5 | Reminder rules email the client before or after the due date for unpaid invoices, once per rule per invoice. | given rules −3 and +7, when an invoice stays unpaid, then 2 reminders are sent |
| REC-6 | A late fee is added once as a separate line after the set days overdue; the client is told. | given 5 % after 14 days on 200, when day 14 passes, then a 10.00 fee line is added |
| REC-7 | Template changes apply to invoices created after the change only. | given a price change in the template, when the next invoice is created, then it has the new price |

## Examples

- monthly from 1 March → 1 April invoice sent
- start 31 Jan → 28/29 Feb
- reminders −3 and +7 → 2 emails
- 5 % fee on 200 after 14 days → 10.00 line
