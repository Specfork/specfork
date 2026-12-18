---
specfork: 1
name: "@specfork/hr-records"
summary: Keep employee records and documents, show an org chart, run time-off policies with requests and approvals, and onboard and offboard people with checklists, with access limited by role.
license: CC-BY-4.0
tags: [hr, employees, time-off, onboarding, people]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/privacy": "^0.1.0"
---

# HR records

A small or mid-sized company keeps its people data in one place: who works here, in what job,
reporting to whom, with which contract and documents. Employees request time off against
their allowance and managers approve it. New hires get an onboarding checklist, leavers an
offboarding one, and everyone sees only what their role allows.

Inspired by apps like BambooHR and Personio.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [employees.md](specs/employees.md) | EMP | Employee records, job history, org chart, documents, field access |
| [time-off.md](specs/time-off.md) | PTO | Policies, accrual, balances, requests, approvals, holidays, calendar |
| [onboarding.md](specs/onboarding.md) | ONB | Onboarding and offboarding checklists, e-signing documents, reminders |

A company is a team (`@specfork/teams`); employees' data rights follow `@specfork/privacy`.
