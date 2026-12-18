---
specfork: 1
name: "@specfork/feature-flags"
summary: Turn features on and off per environment without deploying, target users with rules and segments, roll out by percentage, kill a feature in one click, with an audit log and evaluation API.
license: CC-BY-4.0
tags: [developer-tools, feature-flags, release, experimentation]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/webhooks": "^0.3.0"
---

# Feature flags

Developers wrap new code in a flag and ship it switched off. Product and engineering then
decide in the dashboard who sees it: internal users first, a beta segment, 10 % of everyone,
then all. If something breaks, one switch turns it off everywhere within seconds. Apps ask an
evaluation API or an SDK that keeps the rules locally, and every change is logged.

Inspired by apps like LaunchDarkly and Statsig.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [flags.md](specs/flags.md) | FLAG | Projects, environments, flags, variations, kill switch |
| [targeting.md](specs/targeting.md) | TGT | Individual targets, rules, segments, percentage rollouts, prerequisites |
| [evaluation.md](specs/evaluation.md) | EVAL | Keys, evaluation API, local SDK evaluation, streaming updates, defaults |
| [governance.md](specs/governance.md) | GOV | Audit log, approvals, scheduled changes, stale flags, events |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
