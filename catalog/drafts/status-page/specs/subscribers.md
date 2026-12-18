# Subscribers

**Status:** Draft · **Prefix:** SUBS

## Purpose

Let customers hear about problems the way they want, only for what they use.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Subscriber | id, page, channel, address, components, confirmed, created_at | ids, enum, text, list or all, bool, time | yes | channel: email, sms, webhook, chat |
| Feed | page | id | yes | RSS and Atom of incidents and maintenance |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SUBS-1 | Visitors subscribe by email (confirmed by a link), phone (confirmed by a code), webhook URL or chat integration, to all components or chosen ones. | given an email sign-up, when the link is clicked, then the subscriber is confirmed |
| SUBS-2 | Subscribers get incident and maintenance updates only for the components they chose. | given a subscriber to API only, when an incident hits Website only, then they get nothing |
| SUBS-3 | Every email and text has a way to unsubscribe or manage components without signing in. | given an unsubscribe link, when clicked, then no more emails are sent |
| SUBS-4 | Webhook subscribers get JSON for every incident update, maintenance change and component state change, signed per `@specfork/webhooks`. | given a component state change, when it happens, then the webhook gets the new state |
| SUBS-5 | Teams can import subscribers (with consent recorded) and export them as CSV. | given 50 emails imported, when done, then 50 confirmed subscribers exist |
| SUBS-6 | An RSS and Atom feed lists incidents and maintenance with their updates. | given the feed, when read, then each incident is an item |

## Examples

- API-only subscriber, Website incident → nothing sent
- email link clicked → confirmed
- unsubscribe → no more emails
- feed → one item per incident
