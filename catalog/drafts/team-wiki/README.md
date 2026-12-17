---
specfork: 1
name: "@specfork/team-wiki"
summary: A team knowledge base with spaces, nested page trees, a rich editor, templates, page history, inline and page comments, permissions per space and page, and fast search.
license: CC-BY-4.0
tags: [wiki, knowledge-base, documentation, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Team wiki

A team writes down what it knows in one place. Spaces group the pages of a department or
project, and pages nest into a tree. Everyone edits in a rich editor, starts from templates,
and can see and restore every earlier version. Comments sit on the page or on a piece of text,
permissions keep private spaces private, and search finds the right page.

Inspired by apps like Confluence and Slab.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [spaces.md](specs/spaces.md) | SPC | Spaces, page tree, permissions, archive |
| [pages.md](specs/pages.md) | PG | Editor, co-editing, templates, page links, export |
| [history.md](specs/history.md) | HIST | Versions, compare, restore, page watchers |
| [discuss.md](specs/discuss.md) | DISC | Page and inline comments, mentions, reactions, verification |
| [search.md](specs/search.md) | SRCH | Full-text search, filters, recently viewed |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
