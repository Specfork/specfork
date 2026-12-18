# Recipes

**Status:** Draft · **Prefix:** RCP

## Purpose

Keep recipes clean and structured, and cook from them comfortably.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Recipe | id, household, name, source_url, photo, servings, prep_min, cook_min, total_min, categories, rating, notes | ids, text, url, image, int, int, int, int, list, 0–5, text | yes | name ≤ 200 |
| Ingredient | recipe, position, quantity, unit, name, note, section | ids, index, number or range, text, text, text, text | yes | "2–3", "½" allowed |
| Step | recipe, position, text, timer_min, section | ids, index, text, int, text | yes | — |
| Nutrition | recipe, per_serving | ids, map | no | calories, protein, fat, carbs |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RCP-1 | Saving a URL reads the page's structured recipe data (name, ingredients, steps, times, servings, image, nutrition); pages without it are parsed from their text, and the user reviews the result. | given a recipe page with structured data, when saved, then its 9 ingredients and 5 steps are filled |
| RCP-2 | Ingredient lines are split into quantity, unit, name and note ("2 cups flour, sifted" → 2, cup, flour, sifted), including fractions and ranges. | given "1 ½ tbsp olive oil", when parsed, then quantity 1.5, unit tbsp, name olive oil |
| RCP-3 | Scaling servings multiplies every quantity and rounds cups and spoons to the nearest of ¼, ⅓, ½, ⅔ and ¾; ingredients without a quantity are unchanged. | given 4 servings with 1 cup, when scaled to 6, then it reads 1 ½ cups |
| RCP-4 | Units convert between metric and US customary on request, by volume or weight; volume-to-weight conversion is used only for ingredients with a known density. | given 1 cup flour converted to metric weight, when shown, then it reads 120 g |
| RCP-5 | Cook mode shows one step at a time in large type, keeps the screen awake, highlights the ingredients mentioned in the step, and starts the step's timer with a tap. | given a step with "bake 25 minutes", when the timer is tapped, then a 25-minute timer runs |
| RCP-6 | Recipes are organised in categories and searched by name, ingredient and category; "what can I make" finds recipes using chosen ingredients. | given chicken and lemon chosen, when searched, then recipes with both are listed first |
| RCP-7 | A recipe can be shared as a link or exported as a printable page or a standard recipe file, and imported from common recipe app exports. | given an export of 20 recipes, when imported elsewhere, then 20 recipes exist |

## Examples

- "1 ½ tbsp olive oil" → 1.5, tbsp, olive oil
- 1 cup for 4 → 1 ½ cups for 6
- 1 cup flour → 120 g
- "bake 25 minutes" → 25-minute timer
