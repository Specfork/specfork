# Items

**Status:** Draft · **Prefix:** ITEM

## Purpose

Add items in a second and have them in store order.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Item | id, list, name, quantity, unit, note, aisle, checked, photo, position | ids, text, number, text, text, id, bool, image, index | yes | name ≤ 100 |
| Aisle | id, store or default, name, position | ids, text, index | yes | defaults: produce, bakery, dairy, meat, frozen, pantry, drinks, household, personal care, other |
| Store | id, owner, name, aisle_order | ids, text, list | no | — |
| ItemMemory | owner, name, aisle, last_quantity, count, favourite | ids, text, id, text, int, bool | yes | learned per household |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ITEM-1 | Typing suggests items from history and favourites first, then common grocery names; choosing one adds it with its last quantity and aisle. | given "mi" and milk in history, when typed, then milk is suggested first |
| ITEM-2 | "2 lemons" or "lemons x2" is read as quantity 2 of lemons. | given "lemons x2", when added, then quantity is 2 and name lemons |
| ITEM-3 | Adding an item already unchecked on the list raises its quantity instead of duplicating it. | given milk on the list, when milk is added again, then its quantity is 2 |
| ITEM-4 | Items are grouped by aisle in the list's store order; new items get their remembered aisle or a guessed one, and moving an item to another aisle is remembered. | given cheese moved to deli once, when cheese is added again, then it goes to deli |
| ITEM-5 | Each store has its own aisle order, set by dragging aisles. | given store A with dairy first, when the list uses store A, then dairy is first |
| ITEM-6 | Items can be added by voice ("add apples and bread"), splitting into separate items. | given "add apples and bread", when spoken, then 2 items are added |
| ITEM-7 | Favourites and frequently bought items can be added from a list of checkboxes. | given 3 favourites ticked, when added, then 3 items join the list |

## Examples

- "mi" → milk first
- "lemons x2" → 2 lemons
- milk again → quantity 2
- "add apples and bread" → 2 items
