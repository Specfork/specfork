---
specfork: 1
name: "@specfork/shopping-list"
summary: Shared shopping lists that update live for the whole household, with items sorted by store aisle, quantities and notes, favourites and history for quick adding, and checking off while shopping.
license: CC-BY-4.0
tags: [shopping, groceries, lists, household, sharing]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Shopping list

A household keeps its grocery and shopping lists on everyone's phone. Anyone adds items, which
sort themselves by aisle so the trip through the store is quick. Checking off an item shows for
everyone at once, so two people can shop together. Frequent items are a tap away, and lists
work offline in the store.

Inspired by apps like AnyList and OurGroceries.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [lists.md](specs/lists.md) | LIST | Lists, sharing, live updates, offline, notifications |
| [items.md](specs/items.md) | ITEM | Items, quantities, aisles, stores, favourites, history, voice adding |

People sign in with `@specfork/auth`; a list is shared with the people it is shared with, not a team.
