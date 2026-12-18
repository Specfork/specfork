# Apps

**Status:** Draft · **Prefix:** APP

## Purpose

Lay out screens from ready components and bind them to data.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| App | id, team, folder, name, pages | ids, text, list | yes | ≤ 30 pages |
| Component | id, page, type, name, x, y, w, h, props, hidden | ids, enum, text, ints, json, expression | yes | 12-column grid; name unique per app |
| Component | type | enum | yes | table, form, text_input, number_input, select, multiselect, date, checkbox, button, text, chart, container, tabs, modal, file_input, json_editor, key_value |
| Variable | app, name, initial | ids, text, json | no | app-level state set by event handlers |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| APP-1 | Components are dragged onto a 12-column grid, resized and grouped into containers, tabs and modals; overlapping placements push others down. | given a component dropped over another, when released, then the other moves down |
| APP-2 | A table shows rows from bound data with sortable, filterable, paged columns; columns are inferred from the data and can be renamed, hidden, formatted and made editable. | given data of 3 fields, when bound, then 3 columns show |
| APP-3 | Editable table cells collect changes and expose them as `changesetArray`, which a save query uses; nothing is saved until it runs. | given 2 cells edited, when the save button runs updateRows, then 2 rows are sent |
| APP-4 | A form groups inputs, checks required and pattern rules on submit, and exposes all values as one object. | given a required email empty, when submitted, then the submit handler doesn't run and the field shows an error |
| APP-5 | `hidden` and `disabled` take expressions, so parts of the screen show only for some users or states. | given hidden "{{ !current_user.groups.includes('admin') }}", when a non-admin opens, then the component isn't shown |
| APP-6 | URL parameters and the current page are part of state; changing pages keeps app variables. | given ?id=7, when the app loads, then url.id is "7" |
| APP-7 | The editor previews the app with live data while building; users of the app see only released versions (GOV-3). | given an unreleased change, when a user opens the app, then they don't see it |
| APP-8 | Apps lay out for mobile by stacking components in grid order below 600 px width, with per-component "hide on mobile". | given a phone-width screen, when opened, then components show in one column |
| APP-9 | Reusable modules group components and queries with inputs and outputs, and are used in several apps; changing a module updates every app on its next release. | given a module in 3 apps, when the module changes and apps are released, then all 3 show the change |

## Examples

- data with 3 fields → 3 columns
- 2 cells edited + save → 2 rows sent
- non-admin with hidden expression → component not shown
- ?id=7 → url.id "7"
