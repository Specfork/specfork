# Items

**Status:** Draft · **Prefix:** ITEM

## Purpose

Describe each stocked thing once and know where every unit of it is.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Item | id, team, name, sku, barcode, category, unit, photos, cost, price, reorder_point, reorder_qty, custom_fields, archived | ids, text, text, text, id, text, list, Money, Money, number, number, map, bool | yes | sku unique per team |
| Variant | item, options, sku, barcode | ids, map, text, text | no | combinations of options such as size and color |
| Location | id, team, name, parent, kind | ids, text, id, enum | yes | kind: warehouse, store, van, bin |
| StockLevel | item, location, on_hand, reserved | ids, number, number | yes | available = on_hand − reserved |
| UnitConversion | item, from_unit, to_unit, factor | ids, text, text, number | no | for example box of 12 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ITEM-1 | Items are found by name, SKU, barcode, category or custom field; scanning a barcode with the phone camera opens the item. | given a scanned barcode, when matched, then that item opens |
| ITEM-2 | SKUs are unique; a duplicate is refused with `sku_taken`. | given SKU A-1 used, when another item takes A-1, then the error is `sku_taken` |
| ITEM-3 | Stock is kept per location; nested locations (warehouse → shelf → bin) roll up their totals. | given bins with 3 and 4 units in one warehouse, when the warehouse shows, then it has 7 |
| ITEM-4 | Units convert on receipt and sale: receiving 2 boxes of 12 adds 24 pieces. | given box = 12 pieces, when 2 boxes are received, then on hand grows by 24 |
| ITEM-5 | Barcode and QR labels print for items and locations in standard label sizes. | given 10 items selected, when labels print, then 10 labels with codes are made |
| ITEM-6 | Items with stock can't be deleted, only archived; archived items are hidden from pickers. | given an item with stock, when deleted, then the error is `has_stock` |
| ITEM-7 | Items import and export as CSV with stock per location. | given a CSV of 50 items, when imported, then 50 items exist |

## Examples

- scan → item opens
- SKU A-1 twice → `sku_taken`
- bins 3 + 4 → warehouse 7
- 2 boxes of 12 → +24
