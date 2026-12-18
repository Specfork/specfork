# Components

**Status:** Draft · **Prefix:** CMP

## Purpose

Reuse design parts across a file and a team: components, instances, variants, styles and libraries.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Component | layer, name, description | ids, text, text | yes | name may use `/` for groups ("Button/Primary") |
| ComponentSet | id, name, properties | ids, text, list of {name, values} | no | variants; ≤ 50 properties |
| Instance | layer, component, overrides | ids, map | yes | overrides of text, fills, visibility, nested instance swaps |
| Property | component, name, type, default | ids, text, enum, value | no | type: text, boolean, instance_swap, variant |
| Style | id, file, kind, name, value | ids, enum, text, value | yes | kind: color, text, effect, grid |
| Library | file, published_version, subscribers | ids, int, list | no | a file published for others |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CMP-1 | Turning a layer into a component lets it be placed many times as instances; editing the component updates every instance in the file at once. | given 3 instances, when the component's fill becomes red, then all 3 turn red |
| CMP-2 | An instance's overrides are kept when the component changes, except for properties the override doesn't touch. | given an instance with text "Buy", when the component's color changes, then the instance keeps "Buy" and gets the new color |
| CMP-3 | Instances can't have children added or removed; detaching turns one into a plain frame no longer linked. | given an instance, when detached, then later component edits don't change it |
| CMP-4 | A component set groups variants by property values ("Size=Small, State=Hover"); an instance switches variant by property and keeps compatible overrides. | given an instance with text "Go" at State=Default, when switched to Hover, then it shows the Hover variant with "Go" |
| CMP-5 | Text and boolean properties expose a label or a layer's visibility as a simple field on every instance. | given a boolean property "Icon", when set false on an instance, then its icon layer is hidden |
| CMP-6 | Styles store a color, text style, effect or grid by name; layers using a style follow changes to it. | given a style Brand/Primary used by 10 layers, when its color changes, then all 10 change |
| CMP-7 | A file's components and styles are published as a library with a change summary; subscribed files see "updates available" and accept them all or one by one. | given a library update, when a subscribing file accepts, then its instances show the new version |
| CMP-8 | Deleting a published component keeps existing instances working (shown as from a deleted component) until detached. | given a deleted library component, when a subscriber file opens, then its instances still render |
| CMP-9 | The assets panel lists components and styles from the file and enabled libraries, searchable by name and description. | given "button" typed, when searched, then components whose names contain Button are listed |

## Examples

- component fill → red → all instances red
- override "Buy" + component color change → "Buy" kept, color new
- State=Default "Go" → Hover → Hover variant with "Go"
- library update accepted → instances updated
