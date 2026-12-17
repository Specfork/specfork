---
specfork: 1
name: "@specfork/newsletter"
summary: Write posts once and publish them to a website and to subscribers' inboxes, with free and paid subscriptions, paywalls, an archive, referrals and growth and open stats.
license: CC-BY-4.0
tags: [publishing, newsletter, email, creators, subscriptions]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Newsletter

A writer runs a publication: each post goes out by email and appears on the publication's
website at the same time. Readers subscribe for free or pay for more; posts can be open to
all, to subscribers, or to paying members only. The writer sees who signs up, who opens and
clicks, and where growth comes from.

Inspired by apps like Substack and Beehiiv.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [posts.md](specs/posts.md) | POST | Editor, drafts, scheduling, audience, website, archive, comments |
| [subscribers.md](specs/subscribers.md) | SUBR | Sign-up, confirmation, import, segments, unsubscribe |
| [paid.md](specs/paid.md) | PAID | Paid plans, paywall, comps, gifts |
| [sending.md](specs/sending.md) | SEND | Email delivery, bounces, complaints, sending domain |
| [growth.md](specs/growth.md) | GROW | Post and list stats, referrals, recommendations |

A publication is a team (`@specfork/teams`) of writers and editors; payments go through
`@specfork/payments`, and the money goes to the publication's own provider account.
