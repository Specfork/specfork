# Templates and brand

**Status:** Draft · **Prefix:** TPL

## Purpose

Start from something good, and stay on brand without effort.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Template | id, owner (platform or team), title, format, tags, design | ids, text, enum, list, design | yes | format: social post, story, poster, flyer, banner, presentation, document, logo, card, video |
| BrandKit | id, team, name, colors, fonts, logos | ids, text, list, {heading, subheading, body}, files | no | ≤ 100 colors; fonts may be uploaded |
| Upload | id, owner, file, kind, size | ids, file, enum, int | yes | image ≤ 25 MB, video ≤ 1 GB; kinds: image, video, audio, font |
| LibraryItem | id, kind, tags, licence | ids, enum, list, enum | yes | kind: photo, icon, illustration, shape, sticker; licence: free, pro |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TPL-1 | The gallery filters templates by format, style and color and searches by keywords; using one copies it into a new design the user owns. | given a template used, when the copy is edited, then the template is unchanged |
| TPL-2 | Teams publish their own designs as team templates; members can use but not change them unless they are brand designers. | given a member, when they edit a team template, then a copy is made for them instead |
| TPL-3 | A brand kit holds colors, heading, subheading and body fonts, and logos; brand colors show first in every color picker. | given a brand kit with 3 colors, when the color picker opens, then those 3 are first |
| TPL-4 | "Apply brand" sets a design's text to the kit's fonts by role and maps its colors to the kit's colors, most-used to first. | given a design with two colors, when brand is applied, then the most-used becomes kit color 1 |
| TPL-5 | Uploads are private to the uploader unless added to a team folder; uploaded fonts are usable only by the team that uploaded them. | given Ana uploads a font to her team, when Ben in another team opens the font list, then it isn't there |
| TPL-6 | The library offers photos, icons and illustrations by search; pro items in a design on a free plan show a watermark until removed or the plan allows them. | given a pro photo on a free plan, when exported, then it carries a watermark |
| TPL-7 | Brand controls can lock templates so only marked elements (text, photos) can be changed by members. | given a locked template with an editable title, when a member uses it, then only the title can change |

## Examples

- used template edited → original unchanged
- brand colors first in the picker
- apply brand → fonts by role, colors mapped
- pro photo on free plan → watermark on export
