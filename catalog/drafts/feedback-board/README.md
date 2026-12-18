---
specfork: 1
name: "@specfork/feedback-board"
summary: Users post and upvote ideas and bug reports on public boards; the team sets statuses, merges duplicates, prioritises by votes and value, and shows a public roadmap and changelog.
license: CC-BY-4.0
tags: [feedback, product-management, roadmap, changelog, users]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Feedback board

A product team collects what users want in one place. Users post ideas, vote for the ones they
care about and discuss them; similar posts are suggested before a duplicate is made. The team
triages posts, merges duplicates, moves them through statuses onto a public roadmap, and
announces shipped work in a changelog that tells every voter.

Inspired by apps like Canny and UserVoice.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [posts.md](specs/posts.md) | POST | Boards, posts, votes, comments, similar posts, private boards |
| [triage.md](specs/triage.md) | TRI | Statuses, merging, tags, owners, votes on behalf of customers, prioritising |
| [roadmap.md](specs/roadmap.md) | ROAD | Public roadmap, changelog, notifying voters |

The team is a `@specfork/teams` team; users sign in with `@specfork/auth` or a single sign-on token from the product.
