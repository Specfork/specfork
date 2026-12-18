# Assignments

**Status:** Draft · **Prefix:** ASN

## Purpose

Know who has which asset, since when, and that they agreed to it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Assignment | asset, target, checked_out_at, expected_back, checked_in_at, by, notes | ids, person or location, time, date, time, id, text | yes | one open assignment per asset |
| Acceptance | assignment, signature, accepted_at | ids, image, time | no | — |
| Person | id, team, name, email, department, location, status | ids, text, email, text, id, enum | yes | may come from the team directory |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ASN-1 | Checking out an asset that is ready sets it deployed and records who has it; an asset already deployed must be checked in first. | given a deployed laptop, when checked out to Ben, then the error is `already_deployed` |
| ASN-2 | People can be asked to accept an asset by email, signing on screen; the acceptance is stored with the assignment. | given acceptance required, when Ben signs, then the signature is stored |
| ASN-3 | Assets past their expected return date are listed as overdue and their holders reminded. | given expected back yesterday, when today starts, then the holder is reminded |
| ASN-4 | Each person's page lists what they hold; offboarding shows everything to collect. | given Ben leaving with 3 assets, when offboarding opens, then the 3 are listed |
| ASN-5 | Every asset keeps a full history of assignments, statuses and maintenance. | given 4 past holders, when history opens, then 4 assignments show |
| ASN-6 | People can see and report problems with their own assets in a self-service view. | given Ben reports a broken screen, when sent, then IT gets a request on that asset |

## Examples

- deployed laptop to Ben → `already_deployed`
- acceptance → signature stored
- overdue → reminder
- leaving with 3 → 3 to collect
