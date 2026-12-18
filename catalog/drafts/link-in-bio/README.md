---
specfork: 1
name: "@specfork/link-in-bio"
summary: One public profile page per person or brand with a list of links, social icons, embeds and themes, links that switch on and off on a schedule, and stats of views and clicks.
license: CC-BY-4.0
tags: [creators, links, profile-page, marketing, no-code]
requires:
  "@specfork/auth": "^0.3.0"
---

# Link in bio

Social profiles allow one link. This app turns it into a small page with everything a creator
or business wants to point to: latest video, shop, booking page, newsletter. The owner adds
and orders links, picks a theme, schedules links for a launch, and sees which links people
click.

Inspired by apps like Linktree.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [profile.md](specs/profile.md) | PROF | Page address, header, theme, social icons, SEO, sensitive content |
| [links.md](specs/links.md) | LNK | Links, headers, embeds, scheduling, priority, redirect |
| [stats.md](specs/stats.md) | STAT | Views, clicks, click-through rate, sources |

Owners sign in with `@specfork/auth`; visitors don't.
