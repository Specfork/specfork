# Meals

**Status:** Draft · **Prefix:** MEAL

## Purpose

Decide the week's meals together and shop for them in one go.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| MealPlan | household, date, meal, recipe or text, cook | ids, date, enum, id or text, id | yes | meal: breakfast, lunch, dinner |
| Recipe | id, household, name, ingredients, steps, url | ids, text, list, text, url | no | — |
| ShoppingItem | household, name, quantity, checked, from_recipe | ids, text, text, bool, id | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MEAL-1 | The week view shows meals per day; a meal is a saved recipe or a short note, with an optional cook. | given Tuesday dinner "pasta" by Ben, when shown, then it says pasta and Ben |
| MEAL-2 | Adding a planned recipe's ingredients to the shopping list skips items already on it. | given milk on the list and a recipe needing milk, when added, then milk isn't duplicated |
| MEAL-3 | Recipes can be saved from a web page link, reading their name and ingredients. | given a recipe URL, when saved, then the ingredients are filled |
| MEAL-4 | The shopping list updates for everyone within 2 s and works offline in the store. | given Ana checks bread, when Ben looks, then it is checked within 2 s |
| MEAL-5 | Last week's plan can be copied to this week. | given last week copied, when done, then this week has the same meals |
| MEAL-6 | Planned meals appear on the family calendar if the household turns it on. | given dinner on the calendar on, when shown, then Tuesday 18:00 shows pasta |

## Examples

- Tuesday "pasta" by Ben → shown with Ben
- milk already listed → not duplicated
- recipe URL → ingredients filled
- copy last week → same meals
