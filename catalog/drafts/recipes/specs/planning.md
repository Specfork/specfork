# Planning

**Status:** Draft · **Prefix:** PLAN

## Purpose

Decide what to cook this week and buy exactly what it needs.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Household | id, members, week_start, units | ids, list, weekday, enum | yes | units: metric, us |
| PlanEntry | household, date, meal, recipe or note, servings | ids, date, enum, id or text, int | yes | meal: breakfast, lunch, dinner, snack |
| ListItem | household, name, quantity, unit, aisle, checked, from_recipes | ids, text, number, text, enum, bool, ids | yes | aisle: produce, dairy, meat, bakery, frozen, pantry, drinks, household, other |
| PantryItem | household, name, in_stock | ids, text, bool | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PLAN-1 | Recipes are dragged onto days and meals of a week calendar with their own servings; a note can stand in for a recipe ("eat out"). | given a recipe dropped on Tuesday dinner for 2, when saved, then the plan shows it with 2 servings |
| PLAN-2 | "Add week to list" adds the planned recipes' ingredients, scaled to each entry's servings, to the shopping list. | given a recipe for 4 with 2 onions planned for 2, when added, then the list gets 1 onion |
| PLAN-3 | The same ingredient with compatible units is added up into one line; incompatible units stay separate lines. | given 200 g and 0.3 kg of rice, when added, then one line reads 500 g rice |
| PLAN-4 | Pantry items marked in stock are skipped when adding to the list (salt, oil). | given salt in stock, when a week is added, then salt isn't on the list |
| PLAN-5 | Items are sorted by aisle, guessed from the ingredient name and remembered when the user moves one. | given milk moved to "drinks" once, when milk is added again, then it goes to drinks |
| PLAN-6 | Household members share the plan and list; checking off an item shows for everyone within 2 s. | given Ana checks eggs, when Ben looks, then eggs are checked within 2 s |
| PLAN-7 | Checked items can be cleared; the list keeps a history of frequent items for quick adding. | given eggs bought 5 times, when the user types "e", then eggs is suggested first |
| PLAN-8 | A past week can be copied to a new week. | given last week copied, when done, then this week has the same entries |

## Examples

- 2 onions for 4, planned for 2 → 1 onion
- 200 g + 0.3 kg rice → 500 g
- salt in stock → not added
- Ana checks eggs → Ben sees it in ≤ 2 s
