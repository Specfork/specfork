---
specfork: 1
name: "@specfork/it-assets"
summary: Track hardware and software licences, check assets out to people and locations, schedule maintenance, depreciate value, audit with barcode scans, and see who has what.
license: CC-BY-4.0
tags: [it, asset-management, hardware, licences, operations]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# IT assets

An IT or operations team knows every laptop, phone, monitor and licence the company owns, who
has it, and where it is. Assets are checked out and back in with a record, licences count
their seats, maintenance and warranty dates come with reminders, value depreciates over time,
and audits confirm with a scan that everything is where it should be.

Inspired by apps like Asset Panda and Lansweeper.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [assets.md](specs/assets.md) | AST | Assets, models, categories, statuses, custom fields, labels, import |
| [assignments.md](specs/assignments.md) | ASN | Check-out and check-in, people and locations, acceptance, history |
| [lifecycle.md](specs/lifecycle.md) | LIFE | Licences, maintenance, warranties, depreciation, audits, reports |

A company is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
