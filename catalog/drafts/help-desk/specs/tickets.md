# Tickets

**Status:** Draft · **Prefix:** TKT

## Purpose

Capture every customer request as a ticket and keep the whole conversation on it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Ticket | id, number, team, requester, subject, status, priority, type, group, assignee, tags, channel, created_at | ids, int, id, text, enum, enum, enum, id, id, list, enum, time | yes | status: new, open, pending, on_hold, solved, closed; priority: low, normal, high, urgent |
| Ticket | custom_fields, cc, organization | map, emails, id | no | ≤ 100 custom fields |
| Comment | ticket, author, body, public, attachments, via, at | ids, rich text, bool, list, enum, time | yes | attachments ≤ 50 MB each |
| Requester | id, email, name, organization, language | ids, email, text, id, text | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TKT-1 | An email to a support address creates a ticket with the sender as requester; replies to ticket emails are added as comments to the same ticket, matched by a token in the reply address or headers. | given a reply to a ticket email, when received, then it is a comment on that ticket |
| TKT-2 | Web forms create tickets with their fields; forms can show fields per ticket type. | given form "Billing" with field invoice number, when submitted, then the ticket has that field |
| TKT-3 | Public comments are emailed to the requester and cc's; internal notes are seen only by agents. | given an internal note, when saved, then the requester gets no email |
| TKT-4 | A requester reply on a pending or solved ticket reopens it to open; on a closed ticket it creates a follow-up ticket linked to the old one. | given a closed ticket, when the requester replies, then a new linked ticket is created |
| TKT-5 | Solved tickets close automatically 4 days after solving; closed tickets can't be changed. | given a ticket solved 4 days ago, when the job runs, then it is closed |
| TKT-6 | Merging tickets moves the comments of the source into the target with a note, and closes the source. | given ticket 12 merged into 10, when done, then 10 has 12's comments and 12 is closed |
| TKT-7 | Agents can create tickets on behalf of customers (phone calls) and split a comment into a new ticket. | given a comment split, when done, then a new ticket starts with that comment |
| TKT-8 | Emails from addresses on the suspended list, or detected as automatic replies or loops, don't create tickets and go to a review queue. | given an out-of-office reply, when received, then it goes to suspended |

## Examples

- reply to ticket email → comment on it
- internal note → no email
- reply on closed → new linked ticket
- 12 merged into 10 → 12 closed
