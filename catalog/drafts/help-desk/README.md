---
specfork: 1
name: "@specfork/help-desk"
summary: Turn emails and web forms into tickets with priorities, groups and assignment rules, meet response and resolution targets, reply faster with macros, and let customers follow tickets and rate the help.
license: CC-BY-4.0
tags: [support, help-desk, tickets, sla, customer-service]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Help desk

Customer requests arrive by email and web form and become tickets. Rules route each ticket to
the right group and agent and set its priority; service-level targets say how fast it must be
answered and solved. Agents reply, add internal notes and use macros; customers follow their
tickets in a portal and rate the help when it is solved. It is centred on tickets and targets;
conversational chat support is `@specfork/support-inbox`.

Inspired by apps like Zendesk and Freshdesk.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [tickets.md](specs/tickets.md) | TKT | Channels, ticket fields, statuses, replies and notes, merging |
| [routing.md](specs/routing.md) | RTE | Groups, assignment, triggers, time-based automations |
| [sla.md](specs/sla.md) | SLA | Business hours, targets, breaches, escalation |
| [agents.md](specs/agents.md) | AGT | Views, macros, collision detection, customer portal, satisfaction |

Agents belong to a team (`@specfork/teams`) and sign in with `@specfork/auth`; customers sign in to the portal the same way.
