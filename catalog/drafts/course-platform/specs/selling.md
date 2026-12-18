# Selling

**Status:** Draft · **Prefix:** SELL

## Purpose

Turn visitors into students and manage who has access.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Offer | id, school, courses, kind, price, interval, installments | ids, ids, enum, Money, enum, int | yes | kind: free, one_time, subscription, payment_plan |
| Coupon | school, code, kind, value, offers, limit, expires_at | ids, text, enum, number, ids, int, time | no | — |
| Enrolment | student, course, source, started_at, expires_at, status | ids, enum, time, time, enum | yes | source: purchase, free, manual, bundle; status: active, expired, revoked |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SELL-1 | An offer sells one course or a bundle at a one-time price, a subscription, or a payment plan of N instalments through `@specfork/payments`; free offers need only sign-up. | given a 3-instalment plan of 100 each, when bought, then 100 is charged now and twice more monthly |
| SELL-2 | Paying enrols the student in every course of the offer and emails a welcome with a sign-in link. | given a bundle of 2 courses, when paid, then 2 enrolments exist |
| SELL-3 | A missed instalment or ended subscription pauses access after the payment retries fail. | given the last retry of an instalment fails, when handled, then the enrolment is paused |
| SELL-4 | Coupons lower the price within their offers, limits and dates. | given 25 % off a 200 course, when applied, then the price is 150 |
| SELL-5 | Refunds within the school's refund window revoke the enrolment. | given a refund, when processed, then the student loses access |
| SELL-6 | Creators enrol or remove students by hand, import students from CSV, and set access expiry. | given access for 1 year, when a year passes, then the enrolment expires |
| SELL-7 | Sales and student reports show revenue per offer, enrolments, completion rate and progress per student. | given 40 students and 10 finished, when shown, then completion is 25 % |

## Examples

- 3 × 100 plan → 100 now, 2 more monthly
- bundle of 2 → 2 enrolments
- 25 % off 200 → 150
- 10 of 40 finished → 25 %
