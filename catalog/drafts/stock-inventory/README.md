---
specfork: 1
name: "@specfork/stock-inventory"
summary: Track items and stock levels across locations, receive and move stock, count it with barcode scanning, create purchase and sales orders, and get low-stock alerts and stock value reports.
license: CC-BY-4.0
tags: [inventory, stock, warehouse, barcodes, small-business]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Stock inventory

Small businesses know what they have and where. Items carry SKUs, barcodes, photos and units;
stock is kept per location and bin. Every receipt, transfer, sale and adjustment is a
recorded move, so stock levels are always explained. Staff count with a phone's camera,
purchase orders refill what runs low, and reports show stock value.

Inspired by apps like Sortly, inFlow and Zoho Inventory.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [items.md](specs/items.md) | ITEM | Items, variants, units, barcodes, locations, custom fields |
| [moves.md](specs/moves.md) | MOVE | Receipts, transfers, adjustments, stock counts, history, costing |
| [orders.md](specs/orders.md) | ORD | Suppliers, purchase orders, sales orders, reorder points, reports |

A business is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
