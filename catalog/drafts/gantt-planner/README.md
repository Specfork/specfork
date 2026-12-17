---
specfork: 1
name: "@specfork/gantt-planner"
summary: Plan projects as tasks on a timeline with a work breakdown, dependencies, milestones, working calendars, the critical path, baselines, progress tracking and resource load.
license: CC-BY-4.0
tags: [project-management, gantt, planning, scheduling, resources]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Gantt planner

Project managers plan work that has to happen in a certain order by certain dates: building,
events, product launches, client projects. Tasks nest into phases, depend on each other, and
move automatically when something earlier slips. The critical path shows what can't slip,
baselines show how the plan changed, and resource views show who is overloaded. Day-to-day
issue tracking is `@specfork/projects`; shared task boards are kanban-board.

Inspired by apps like Microsoft Project and TeamGantt.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [tasks.md](specs/tasks.md) | TASK | Projects, work breakdown, durations, working calendars, milestones |
| [dependencies.md](specs/dependencies.md) | DEP | Links, lags, constraints, automatic scheduling, critical path |
| [tracking.md](specs/tracking.md) | TRK | Progress, baselines, variance, resources and load, sharing, export |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
