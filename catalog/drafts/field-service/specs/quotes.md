# Quotes

**Status:** Draft · **Prefix:** QUO

## Purpose

Turn an enquiry into approved work quickly.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Client | id, team, name, email, phone, properties, tags, notes | ids, text, email, text, list, list, text | yes | — |
| PropertyAddress | client, address, lat, lng, access_notes | ids, address, number, number, text | yes | — |
| Request | id, client, property, description, photos, preferred_times, source | ids, id, id, text, images, list, enum | yes | source: web form, phone, email |
| Quote | id, client, property, number, lines, optional_lines, deposit, status, expires_on | ids, id, id, text, list, list, Money, enum, date | yes | status: draft, sent, approved, changes_requested, expired |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| QUO-1 | A request form on the business's website creates the client (or matches them by email or phone) and a request. | given an existing client's email, when the form is submitted, then the request joins that client |
| QUO-2 | Quotes are built from saved services and products with prices, optional lines the client can tick, taxes and an optional deposit. | given 2 optional lines, when the client ticks one, then the total includes only that one |
| QUO-3 | Clients see the quote on their page, approve it with a signature, or ask for changes with a message. | given approval with a signature, when submitted, then the quote is approved and the team notified |
| QUO-4 | A required deposit is paid online at approval through `@specfork/payments`. | given a deposit of 100, when approving, then 100 is charged before the quote counts as approved |
| QUO-5 | Unanswered quotes get a follow-up email after 3 days, and expire on their date. | given no answer after 3 days, when the check runs, then a follow-up is sent |
| QUO-6 | An approved quote converts into a job with its lines in one click. | given an approved quote, when converted, then a job with the same lines exists |

## Examples

- known email → request on that client
- one of 2 optional lines ticked → total with it
- deposit 100 → charged at approval
- approved → job with same lines
