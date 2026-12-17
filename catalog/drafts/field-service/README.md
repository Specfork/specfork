---
specfork: 1
name: "@specfork/field-service"
summary: Run a home service business with client requests and quotes, jobs and visits on a dispatch calendar, a phone app for technicians with checklists and photos, invoices, online payment and a client page.
license: CC-BY-4.0
tags: [field-service, scheduling, dispatch, invoicing, small-business]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Field service

Plumbers, cleaners, landscapers and electricians run their business from one app. Requests
come in from the website, quotes go out and get approved online, approved work becomes jobs
with visits on a dispatch calendar, and technicians see their day, follow checklists, take
photos and collect a signature on their phone. Invoices follow the work, and clients pay
online from their own page.

Inspired by apps like Jobber and Housecall Pro.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [quotes.md](specs/quotes.md) | QUO | Clients, properties, requests, quotes, online approval |
| [jobs.md](specs/jobs.md) | JOB | Jobs, visits, recurring work, dispatch calendar, routes, notifications to clients |
| [field.md](specs/field.md) | FLD | Technician app, checklists, photos, time tracking, signatures, offline |
| [billing.md](specs/billing.md) | BILL | Invoices, payments, tips, reminders, client page, reports |

A business is a team (`@specfork/teams`); clients use a client page; payments go through `@specfork/payments`.
