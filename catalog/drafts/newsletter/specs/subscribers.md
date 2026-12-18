# Subscribers

**Status:** Draft · **Prefix:** SUBR

## Purpose

Build a list of readers who really asked for the newsletter, and let them leave easily.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Subscriber | id, publication, email, name, status, tier, source, created_at | ids, email, text, enum, enum, text, time | yes | status: pending, active, unsubscribed, bounced, complained; tier: free, paid, comp |
| Subscriber | custom_fields, tags | map, list | no | ≤ 20 fields |
| Segment | id, publication, name, filter | ids, text, query | no | over status, tier, tags, fields, opens, signup date |
| Import | id, file, rows, imported, skipped, consent_confirmed | ids, file, ints, bool | yes | CSV ≤ 500,000 rows |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SUBR-1 | Signing up on the website or an embed form creates a `pending` subscriber and sends a confirmation email; the link makes them `active`. | given a sign-up, when the confirm link is opened, then the status is active |
| SUBR-2 | Unconfirmed sign-ups get one reminder after 24 h and are deleted after 7 days. | given a pending sign-up 8 days old, when cleanup runs, then it is deleted |
| SUBR-3 | Each email address is subscribed once per publication; signing up again re-sends the confirmation or says they are already subscribed. | given an active subscriber, when they sign up again, then no duplicate is made |
| SUBR-4 | Imports need the writer to confirm the people agreed to receive email; known bad addresses and previously unsubscribed ones are skipped and counted. | given 100 rows with 3 earlier unsubscribes, when imported, then 97 are added and 3 skipped |
| SUBR-5 | Every email has a one-click unsubscribe link and list-unsubscribe headers; unsubscribing takes effect at once and never needs a sign-in. | given an unsubscribe click, when the next post is sent, then that person isn't emailed |
| SUBR-6 | Unsubscribing from email doesn't cancel a paid plan; the reader is told and can cancel it separately ([PAID-5](paid.md)). | given a paid subscriber who unsubscribes from email, when it is done, then the paid plan is still active |
| SUBR-7 | Segments are saved filters used to target posts and to view and export subscribers. | given segment "opened in last 30 days", when a post targets it, then only those subscribers get it |
| SUBR-8 | Writers export the list as CSV; deleting a subscriber removes their personal data and keeps only an anonymous count in stats. | given a deleted subscriber, when stats load, then totals still count them anonymously |
| SUBR-9 | Subscriber events (created, confirmed, upgraded, unsubscribed) are sent as webhook events. | given a confirmed sign-up, when confirmed, then `subscriber.confirmed` is sent |

## Examples

- sign-up + confirm link → active
- 100 imported rows with 3 unsubscribed → 97 added
- unsubscribe → next post not sent to them
- paid subscriber unsubscribes from email → plan still active
