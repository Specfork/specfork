# Products

**Status:** Draft · **Prefix:** PROD

## Purpose

Describe what the store sells and how many are left.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Product | id, store, title, handle, description, status, type, vendor, tags | ids, text, text, rich text, enum, text, text, list | yes | handle `[a-z0-9-]{1,255}` unique; status: draft, active, archived |
| Option | product, name, values | ids, text, list | no | ≤ 3 options; ≤ 100 values each |
| Variant | id, product, option_values, sku, barcode, price, compare_at_price, weight_g | ids, list, text, text, Money, Money, int | yes | ≤ 100 variants per product |
| Stock | variant, location, on_hand, committed | ids, int, int | yes | available = on_hand − committed |
| Variant | track_stock, allow_backorder | bool, bool | yes | true, false |
| Media | product, file, alt, position, variant | ids, file, text, index, id | no | ≤ 250 per product |
| Collection | id, store, title, handle, kind, rules, products | ids, text, text, enum, list, list | yes | kind: manual, automatic |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PROD-1 | Options make one variant per combination of values; adding a value adds the variants for it, removing one deletes its variants after confirmation. | given Size S, M and Color Red, Blue, when saved, then 4 variants exist |
| PROD-2 | Only active products show on the storefront; drafts and archived products are hidden and can't be bought. | given a draft product, when its URL is opened, then the response is 404 |
| PROD-3 | Available stock is on hand minus quantities in unfulfilled orders; a variant with tracking at 0 available shows "sold out" unless backorders are allowed. | given on hand 5 and 5 committed, when shown, then it is sold out |
| PROD-4 | Stock changes are recorded with reason (order, refund restock, manual adjust, transfer, count) and staff member. | given a manual adjust of +10, when the history opens, then it shows +10, reason and who |
| PROD-5 | Stock is kept per location; orders take stock from the location chosen by the location priority order. | given two locations with stock 0 and 3, when an order comes, then it is assigned to the one with 3 |
| PROD-6 | Automatic collections include every active product matching all (or any) rules on title, type, vendor, tag, price or stock, and update as products change. | given rule tag = summer, when a product gets tag summer, then it appears in the collection |
| PROD-7 | Compare-at price above the price shows the product as on sale with both prices. | given price 20 and compare-at 25, when shown, then 25 is struck through next to 20 |
| PROD-8 | Products import and export as CSV with one row per variant; import updates by handle and SKU and reports row errors. | given a CSV with one bad price, when imported, then other rows apply and the bad row is reported |
| PROD-9 | Changing a handle keeps a redirect from the old URL. | given handle tee changed to t-shirt, when /products/tee opens, then it redirects |

## Examples

- S, M × Red, Blue → 4 variants
- on hand 5, committed 5 → sold out
- tag summer added → joins automatic collection
- handle changed → old URL redirects
