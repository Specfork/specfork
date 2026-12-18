---
specfork: 1
name: "@specfork/app-backend"
summary: A ready backend for web and mobile apps with document collections and access rules, user sign-up and sign-in, file storage, live subscriptions to changes, and an admin console.
license: CC-BY-4.0
tags: [backend, developer-tools, database, realtime, baas]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/webhooks": "^0.3.0"
---

# App backend

App developers get a backend without writing a server. Each project has collections of
records that client apps read and write directly over an API, guarded by access rules written
next to the data. End users sign up and sign in to the app, upload files, and receive changes
live. Developers manage it all from a console.

Inspired by apps like Firebase.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [data.md](specs/data.md) | DATA | Projects, collections, records, queries, indexes, API keys |
| [rules.md](specs/rules.md) | RULE | Access rules for records and files, rule testing |
| [app-users.md](specs/app-users.md) | AUSR | End-user accounts of the app, sign-in methods, tokens |
| [files.md](specs/files.md) | FILE | File buckets, uploads, downloads, image sizes |
| [live.md](specs/live.md) | LIVE | Live subscriptions, offline clients, change hooks |

Developers sign in with `@specfork/auth` and share projects as a team (`@specfork/teams`).
End users of the apps built on it follow the account rules of `@specfork/auth` per project.
