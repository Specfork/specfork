---
specfork: 1
name: "@specfork/kanban-board"
summary: Shared boards of lists and cards with members, labels, due dates, checklists, attachments and comments, plus simple if-this-then-that automation rules and an activity feed.
license: CC-BY-4.0
tags: [productivity, kanban, collaboration, tasks]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Kanban board

A board holds lists from left to right, and lists hold cards that move between them as work
goes on. Cards carry members, labels, due dates, checklists, attachments and comments.
Simple rules move or change cards on their own, and every change lands in an activity feed.
It is a general shared board for any kind of work; software issue tracking is
`@specfork/projects` and personal to-dos are `@specfork/todo`.

Inspired by apps like Trello.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [boards.md](specs/boards.md) | BRD | Boards, lists, membership, visibility, archive, templates |
| [cards.md](specs/cards.md) | CARD | Cards, moving, members, labels, dates, checklists, attachments, comments |
| [automation.md](specs/automation.md) | AUTO | Rules with a trigger and actions, buttons, scheduled commands |
| [activity.md](specs/activity.md) | ACT | Activity feed, watching, notifications, filters and search |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`. Changes reach
others looking at the board within 1 second.
