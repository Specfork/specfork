---
specfork: 1
name: "@specfork/email-marketing"
summary: Grow mailing lists with double opt-in, segment contacts, send campaigns from templates now or later, run automated email sequences, handle bounces and unsubscribes, and see opens and clicks.
license: CC-BY-4.0
tags: [email, marketing, newsletters, automation, crm]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/privacy": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Email marketing

A business keeps its contacts in lists, collects new ones through sign-up forms with
confirmation, and groups them into segments by fields, tags and behaviour. Campaigns are
designed from templates and sent at once or on a schedule; automations send a series of
emails when someone joins or does something. Bounces, complaints and unsubscribes are handled
automatically, and reports show what people opened and clicked.

Inspired by apps like Mailchimp and Brevo.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [contacts.md](specs/contacts.md) | CON | Lists, contacts, fields, tags, forms, double opt-in, segments, import |
| [campaigns.md](specs/campaigns.md) | CMP | Templates, editor, sending, scheduling, A/B tests |
| [automations.md](specs/automations.md) | AUT | Triggers, delays, conditions, sequences |
| [deliverability.md](specs/deliverability.md) | DLV | Sending domain, bounces, complaints, unsubscribes, reports |

An account is a team (`@specfork/teams`); contacts' rights follow `@specfork/privacy`.
