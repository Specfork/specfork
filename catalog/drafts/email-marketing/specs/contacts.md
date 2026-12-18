# Contacts

**Status:** Draft · **Prefix:** CON

## Purpose

Collect contacts with real consent and group them so each email reaches the right people.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| List | id, team, name, double_opt_in, from_name, from_email | ids, text, bool, text, email | yes | double opt-in on by default |
| Contact | id, list, email, status, fields, tags, source, consent_at, consent_ip_hash | ids, email, enum, map, list, text, time, hash | yes | status: pending, subscribed, unsubscribed, bounced, complained; email unique per list |
| Field | list, key, type | ids, text, enum | no | text, number, date, choice; ≤ 50 |
| Segment | id, list, name, match, conditions | ids, text, enum, list | no | match: all, any; conditions on fields, tags, activity, signup date |
| Form | id, list, fields, success_message, redirect | ids, list, text, url | no | embed code or hosted page |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CON-1 | A sign-up through a form creates a `pending` contact and sends a confirmation email when double opt-in is on; the link makes them `subscribed` and records the time. | given double opt-in, when the link is clicked, then status is subscribed with consent_at set |
| CON-2 | Signing up again with an email already subscribed doesn't create a duplicate and updates the submitted fields. | given a subscribed email with name empty, when it signs up again with a name, then the name is set |
| CON-3 | Imports from CSV map columns to fields, need a statement that contacts agreed, and skip addresses that are unsubscribed, bounced or complained anywhere in the account. | given 3 previously bounced addresses in an import, when imported, then those 3 are skipped |
| CON-4 | Tags are added and removed by hand, by import, by form or by automation; segments update live as contacts change. | given segment tag = vip, when a contact is tagged vip, then they are in the segment |
| CON-5 | Activity conditions cover opened or clicked any or a given campaign in the last N days, and never opened. | given "clicked in last 30 days", when computed, then only contacts with a click in 30 days match |
| CON-6 | A contact's page shows fields, tags, consent record and every email sent, opened and clicked. | given a contact, when opened, then their send history is listed |
| CON-7 | Deleting a contact removes their data and keeps only a hash of the address to stop re-import if they had unsubscribed. | given a deleted unsubscribed contact, when re-imported, then they are skipped |
| CON-8 | Forms include a hidden trap field and reject submissions that fill it. | given the trap filled, when submitted, then no contact is made |

## Examples

- double opt-in link clicked → subscribed, consent time saved
- 3 bounced addresses in import → skipped
- tagged vip → joins vip segment
- trap field filled → no contact
