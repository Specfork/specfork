# Passes

**Status:** Draft · **Prefix:** PASS

## Purpose

Sell the right kind of access and know what each member has left.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| PassType | id, studio, name, kind, credits, valid_days, price, classes, intro_only | ids, text, enum, int, int, Money, ids, bool | yes | kind: pack, membership_unlimited, membership_limited; limited = credits per week |
| Pass | id, member, type, credits_left, starts, ends, status, subscription | ids, id, int, date, date, enum, id | yes | status: active, expired, frozen |
| Freeze | pass, from, to | ids, date, date | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PASS-1 | Class packs give a number of credits valid for a number of days from first use or purchase; unused credits expire with the pack. | given a 10-pack valid 90 days, when day 91 comes, then its credits expire |
| PASS-2 | Unlimited memberships book any included class; limited ones allow a number per week (Monday–Sunday). | given 2 per week used, when a third is booked this week, then it is refused |
| PASS-3 | Memberships renew through recurring payments (`@specfork/payments:RCUR-3`); failed renewals block new bookings until paid. | given a failed renewal, when the member books, then it is refused with a link to pay |
| PASS-4 | Intro offers can be bought once per person. | given Ana bought the intro offer, when she buys it again, then it is refused |
| PASS-5 | Staff freeze a membership for a time (for example injury), pausing billing and extending the end date. | given a 2-week freeze, when done, then the end date moves 2 weeks |
| PASS-6 | Reports show attendance per class and instructor, fill rate, active members, revenue per pass type and members with expiring packs. | given 15 of 20 places used, when shown, then the fill rate is 75 % |

## Examples

- 10-pack, day 91 → expired
- 3rd booking on 2 per week → refused
- intro offer twice → refused
- 15 of 20 → 75 %
