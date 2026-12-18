---
specfork: 1
name: "@specfork/recipes"
summary: Save recipes from web pages in one click, scale servings and convert units, cook step by step, plan meals for the week, and turn the plan into a shopping list sorted by aisle.
license: CC-BY-4.0
tags: [cooking, recipes, meal-planning, shopping-list, household]
requires:
  "@specfork/auth": "^0.3.0"
---

# Recipes

A household keeps all its recipes in one place. A recipe on any website is saved with its
ingredients, steps, times and photo, without the story above it. Servings scale and units
convert, cook mode keeps the screen on and walks through the steps, and a weekly meal plan
turns into one shopping list with quantities added up.

Inspired by apps like Paprika and Whisk.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [recipes.md](specs/recipes.md) | RCP | Import from the web, ingredients, scaling, units, categories, cook mode |
| [planning.md](specs/planning.md) | PLAN | Meal plan, shopping list, aisles, pantry, household sharing |

People sign in with `@specfork/auth`; a household shares one recipe box.
