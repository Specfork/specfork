---
specfork: 1
name: "@specfork/time-tracker"
summary: Track time with a timer or manual entries against clients, projects and tasks, mark it billable with hourly rates, submit and approve weekly timesheets, and report hours and amounts.
license: CC-BY-4.0
tags: [time-tracking, timesheets, billing, productivity, teams]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Time tracker

People start a timer when they begin work or add time afterwards, against a client, project
and task. Billable time carries an hourly rate, so reports show both hours and money. Teams
submit weekly timesheets for approval, and managers see where the hours went and how projects
are doing against their budgets.

Inspired by apps like Toggl Track, Harvest and Clockify.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [entries.md](specs/entries.md) | ENT | Timer, manual entries, idle time, tags, rounding |
| [projects.md](specs/projects.md) | PRJ | Clients, projects, tasks, rates, budgets |
| [timesheets.md](specs/timesheets.md) | TS | Weekly timesheets, submission, approval, locking, reminders |
| [reports.md](specs/reports.md) | RPT | Summary and detailed reports, billable amounts, exports |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
