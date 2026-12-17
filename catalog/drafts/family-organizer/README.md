---
specfork: 1
name: "@specfork/family-organizer"
summary: One shared place for a household with a color-coded family calendar, to-do lists, chores with points for kids, shopping lists, a weekly meal plan and reminders.
license: CC-BY-4.0
tags: [family, household, calendar, chores, planning]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Family organizer

A household runs its week from one app on every family member's phone. The family calendar
shows everyone's appointments in their own color; to-do lists and chores are shared out, kids
earn points for chores done, and the meal plan and shopping list keep dinner sorted. Parents
control what children can change.

Inspired by apps like Cozi and FamilyWall.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [household.md](specs/household.md) | HH | Family members, roles, family calendar, reminders, agenda email |
| [chores.md](specs/chores.md) | CHR | To-do lists, chores, rotation, points and rewards |
| [meals.md](specs/meals.md) | MEAL | Weekly meal plan, recipes, shopping list |

Members sign in with `@specfork/auth`; young children can use a parent-managed profile without email.
