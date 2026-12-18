---
specfork: 1
name: "@specfork/property-management"
summary: Manage rental properties and units, tenants and leases, monthly rent charges and online payments with late fees, maintenance requests, and owner statements, with portals for tenants and owners.
license: CC-BY-4.0
tags: [real-estate, property-management, rent, leases, landlords]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Property management

Landlords and property managers run rental homes and apartments. Properties hold units,
units have leases with tenants, and each lease charges rent every month. Tenants pay online in
a portal and send maintenance requests with photos; managers assign them to staff or vendors.
Owners see what their properties earn in monthly statements.

Inspired by apps like Buildium and AppFolio.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [leases.md](specs/leases.md) | LSE | Properties, units, tenants, applications, leases, renewals, move-out |
| [rent.md](specs/rent.md) | RENT | Charges, payments, late fees, deposits, tenant ledger, reminders |
| [maintenance.md](specs/maintenance.md) | MNT | Requests, work orders, vendors, inspections |
| [owners.md](specs/owners.md) | OWN | Owners, statements, distributions, reports |

A management company is a team (`@specfork/teams`); tenants and owners sign in with `@specfork/auth` to their portals.
