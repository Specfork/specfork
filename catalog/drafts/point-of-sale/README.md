---
specfork: 1
name: "@specfork/point-of-sale"
summary: Ring up sales on a tablet with a product grid and barcode scanner, take cash and card, split payments, print or email receipts, handle refunds, run cash drawer shifts and daily reports, even offline.
license: CC-BY-4.0
tags: [retail, point-of-sale, payments, cafe, small-business]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
---

# Point of sale

A shop or café sells at the counter from a tablet. Staff tap products or scan barcodes, add
modifiers and discounts, and take cash or card. Receipts are printed or emailed, refunds go
back to the original payment, and each shift opens and closes a cash drawer with a count.
Daily reports show sales by product, staff and payment type, and the register keeps working
when the internet drops.

Inspired by apps like Square Point of Sale and Lightspeed.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [register.md](specs/register.md) | REG | Product grid, items, variants, modifiers, barcodes, tickets, discounts, taxes |
| [payments.md](specs/payments.md) | PAY | Cash, card, split payments, tips, receipts, refunds, offline sales |
| [shifts.md](specs/shifts.md) | SHIFT | Staff PINs, cash drawers, shifts, end-of-day reports, stock counts |

A business is a team (`@specfork/teams`); card payments go through `@specfork/payments` and a card reader.
