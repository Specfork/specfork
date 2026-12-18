---
specfork: 1
name: "@specfork/product-analytics"
summary: Track what users do in a product as events with properties, tie them to people across devices, and answer questions with trends, funnels, retention, user paths and cohorts.
license: CC-BY-4.0
tags: [analytics, product, events, funnels, retention]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/privacy": "^0.1.0"
---

# Product analytics

An app sends an event for each thing a user does ("Signed up", "Added to cart") with
properties. Events are tied to a person, even across devices and before and after sign-in.
The team then asks questions without SQL: how often something happens, where people drop out
of a funnel, who comes back, which paths they take, and how groups of users differ. It
follows users and events; page-view statistics for a website are `@specfork/web-analytics`.

Inspired by apps like Mixpanel and Amplitude.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [events.md](specs/events.md) | EVT | Ingestion API, event and property rules, data governance |
| [identity.md](specs/identity.md) | IDN | Anonymous and known users, merging, user profiles |
| [reports.md](specs/reports.md) | RPT | Trends, funnels, retention, paths, breakdowns, boards |
| [cohorts.md](specs/cohorts.md) | COH | Cohorts, exports, deletion requests |

A project belongs to a team (`@specfork/teams`); people sign in with `@specfork/auth`; data
subject requests follow `@specfork/privacy`.
