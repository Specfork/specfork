---
specfork: 1
name: "@specfork/app-hosting"
summary: Deploy web apps from a git repository on every push, with preview deploys per branch, environment variables, custom domains with automatic TLS, logs and one-click rollback.
license: CC-BY-4.0
tags: [developer-tools, hosting, deployment, devops]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# App hosting

A team connects a git repository and the platform builds and runs the app on every push.
The production branch goes live; other branches and pull requests get their own preview
address. Settings and secrets live in environment variables, domains get certificates on
their own, logs stream live, and any earlier deploy can be put back in one step.

Inspired by apps like Heroku, Vercel and Netlify.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [projects.md](specs/projects.md) | PRJ | Projects, repository link, build settings, environment variables |
| [deploys.md](specs/deploys.md) | DEP | Builds, production and preview deploys, rollback, logs |
| [domains.md](specs/domains.md) | DOM | Default and custom domains, certificates, redirects |

A project belongs to a team (`@specfork/teams`); people sign in with `@specfork/auth`.
Deploy results go out as notifications and webhook events.
