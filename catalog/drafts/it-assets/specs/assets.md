# Assets

**Status:** Draft · **Prefix:** AST

## Purpose

Keep one accurate record for every physical asset.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Asset | id, team, tag, serial, model, status, location, purchase_date, cost, supplier, warranty_until, notes, custom_fields | ids, text, text, id, enum, id, date, Money, id, date, text, map | yes | tag unique per team; status: ready, deployed, in_repair, lost, retired |
| Model | id, team, name, manufacturer, category, depreciation | ids, text, text, id, id | yes | — |
| Category | id, team, name, kind, fields | ids, text, enum, list | yes | kind: laptop, phone, monitor, peripheral, furniture, vehicle, other |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| AST-1 | Asset tags are unique; new assets get the next tag in the team's pattern (for example IT-00042). | given last tag IT-00041, when an asset is added, then it gets IT-00042 |
| AST-2 | Categories define extra fields (for example RAM, IMEI) that their assets show and require if set. | given category phone requiring IMEI, when a phone is saved without it, then it is refused |
| AST-3 | Labels with the tag as barcode or QR code print in standard sizes; scanning one opens the asset. | given a scanned label, when matched, then that asset opens |
| AST-4 | Status changes are logged; retired assets keep their history and leave active lists. | given an asset retired, when the active list loads, then it isn't there |
| AST-5 | Assets import from CSV with model and category matched by name and created if missing. | given 100 rows with 3 new models, when imported, then 100 assets and 3 models exist |
| AST-6 | Search covers tag, serial, model, assignee, location and custom fields. | given a serial typed, when searched, then the asset is found |

## Examples

- after IT-00041 → IT-00042
- phone without IMEI → refused
- label scan → asset opens
- 100 rows, 3 new models → created
