# Register

**Status:** Draft · **Prefix:** REG

## Purpose

Build a sale quickly and correctly at the counter.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Item | id, team, name, category, price, tax, barcode, sku, variants, modifier_groups, color, stock_tracked | ids, text, id, Money, id, text, text, list, ids, color, bool | yes | — |
| ModifierGroup | id, name, options, min, max | ids, text, list of {name, price}, int, int | no | for example milk choice, extra shot |
| Ticket | id, location, staff, lines, discounts, subtotal, tax, total, status, opened_at | ids, id, list, list, Money, Money, Money, enum, time | yes | status: open, paid, voided, refunded |
| TaxRate | team, name, rate, inclusive | ids, text, percent, bool | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REG-1 | Tapping an item on the grid or scanning its barcode adds it to the ticket; tapping again adds 1 to the quantity. | given a scanned barcode of Coffee twice, when scanned, then the ticket has Coffee × 2 |
| REG-2 | Items with variants or required modifiers open a picker; required groups must be answered within their min and max. | given milk choice required, when Latte is tapped, then the milk picker opens |
| REG-3 | Discounts apply to a line or the ticket as percent or amount; discounts above a set percent need a manager PIN. | given a 30 % discount and a 20 % limit, when applied, then a manager PIN is asked |
| REG-4 | Taxes compute per line by the item's rate, inclusive or added, rounded per line. | given 3.50 inclusive at 7 %, when computed, then tax is 0.23 |
| REG-5 | Open tickets can be saved and named (table 4, Ana's order) and reopened from any register of the location. | given a ticket saved as "Table 4", when reopened on another register, then its lines show |
| REG-6 | Custom amounts can be rung up without an item, assigned to a category. | given a custom 5.00 in Misc, when added, then it counts under Misc |
| REG-7 | Unknown barcodes offer to create the item on the spot for staff with the right permission. | given an unknown barcode, when scanned by a manager, then a new-item form opens |

## Examples

- Coffee scanned twice → × 2
- Latte → milk picker
- 30 % over a 20 % limit → manager PIN
- 3.50 incl. 7 % → 0.23 tax
