---
specfork: 1
name: "@specfork/memberships"
summary: Creators offer paid membership tiers with perks, publish posts only members can see, accept one-off tips, message their members, and get paid out, with members managing their own plans.
license: CC-BY-4.0
tags: [creators, memberships, subscriptions, tips, community]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Memberships

Artists, writers, podcasters and makers get steady support from their audience. A creator
page offers monthly tiers with different perks; members pay through recurring billing and
unlock posts, files and benefits for their tier. Fans can also leave a one-off tip with a
note. Creators message members, see who supports them, and get paid out.

Inspired by apps like Patreon and Buy Me a Coffee.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [tiers.md](specs/tiers.md) | TIER | Creator page, tiers, joining, upgrades, cancelling, tips |
| [posts.md](specs/posts.md) | POST | Posts, access per tier, files, comments, previews |
| [creator.md](specs/creator.md) | CRTR | Member list, messages, earnings, payouts, exports |

People sign in with `@specfork/auth`; money moves through `@specfork/payments`.
