---
specfork: 1
name: "@specfork/link-shortener"
summary: Short links on your own domain with custom back-halves, QR codes, expiry and passwords, redirect rules by device or country, and click stats by time, country, referrer and device.
license: CC-BY-4.0
tags: [links, url-shortener, marketing, qr-codes, analytics]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/webhooks": "^0.3.0"
---

# Link shortener

Marketers and teams turn long URLs into short, branded ones (`go.example.test/spring`) that
can be printed as QR codes. Each link can expire, need a password, or send people to
different places by device or country. Every click is counted with where it came from,
without storing who clicked.

Inspired by apps like Bitly and Rebrandly.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [links.md](specs/links.md) | LINK | Domains, links, back-halves, redirects, rules, QR codes, bulk and API |
| [clicks.md](specs/clicks.md) | CLK | Click recording, bots, stats, exports |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
