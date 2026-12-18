---
specfork: 1
name: "@specfork/shift-scheduling"
summary: Plan staff shifts by role and location, respect availability and time off, publish schedules to phones, let staff swap and pick up open shifts, clock in and out, and export timesheets.
license: CC-BY-4.0
tags: [scheduling, shifts, workforce, time-clock, small-business]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Shift scheduling

Restaurants, shops, clinics and other shift-based businesses plan who works when. Managers
build the week from templates, see availability, time off and labour cost while they plan, and
publish the schedule to everyone's phone. Staff swap shifts or pick up open ones with
approval, clock in at work, and timesheets go to payroll.

Inspired by apps like When I Work, Deputy and Homebase.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [schedules.md](specs/schedules.md) | SCHED | Locations, roles, shifts, templates, conflicts, labour cost, publishing |
| [changes.md](specs/changes.md) | CHG | Availability, time off, swaps, drops, open shifts, approvals |
| [timeclock.md](specs/timeclock.md) | CLK | Clock in and out, breaks, location checks, timesheets, overtime, export |

A business is a team (`@specfork/teams`); staff sign in with `@specfork/auth`.
