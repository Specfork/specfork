---
specfork: 1
name: "@specfork/workflow-automation"
summary: Workflows that start on a webhook, schedule or app event and run steps across apps, with data mapping, filters, branches, loops, delays, retries and run history.
license: CC-BY-4.0
tags: [saas, automation, integrations]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Workflow automation

A team connects the apps it uses and builds workflows: when something happens (a webhook
arrives, a schedule fires, a new record shows up in an app), run a series of steps that read
and write data in other apps. Steps pass data along through mappings, and filters, branches,
loops and delays shape the flow. Every run is recorded step by step and can be replayed.

Inspired by apps like Zapier and Make.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [workflows.md](specs/workflows.md) | FLOW | Workflow, draft and published versions, validation, data mapping |
| [triggers.md](specs/triggers.md) | TRG | Webhook, schedule, polling and manual triggers |
| [steps.md](specs/steps.md) | STEP | Actions, HTTP, filter, branch, loop, delay, formatter |
| [runs.md](specs/runs.md) | RUN | Run records, retries, errors, replay, concurrency, retention |
| [connections.md](specs/connections.md) | CONN | Connectors, credentials, OAuth refresh, connection tests |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`. Connectors for
specific apps are data (CONN-1), not part of this spec.
