# Editor

**Status:** Draft · **Prefix:** EDIT

## Purpose

Lay out good-looking pages without code, for every screen size.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Site | id, team, name, template, styles, status | ids, text, id, json, enum | yes | status: draft, published |
| Page | id, site, title, slug, sections, hidden, password_hash | ids, text, text, list, bool, hash | yes | ≤ 500 pages |
| Section | id, page, kind, blocks, background, padding, position | ids, enum, list, fill, enum, index | yes | kind: hero, text, gallery, features, pricing, testimonials, contact, footer, custom |
| Block | id, section, kind, content, style, column, mobile_hidden | ids, enum, json, json, int, bool | yes | kind: heading, text, image, button, video, map, form, embed, spacer |
| Styles | site, colors, fonts, button_style, spacing | ids, palette, {heading, body}, enum, enum | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EDIT-1 | A new site starts from a template with its pages, sections and styles, filled with sample content to replace. | given template "Restaurant", when chosen, then its pages exist with sample text |
| EDIT-2 | Sections are added from a gallery of layouts, reordered by drag, duplicated and deleted; blocks are edited in place. | given a section dragged above another, when dropped, then the page order changes |
| EDIT-3 | Site styles (colors, fonts, buttons) apply everywhere; a block styled by hand keeps its own style. | given the heading font changed, when saved, then every heading uses it |
| EDIT-4 | Every layout adapts to phones: columns stack below 768 px in order; blocks can be hidden on mobile; the editor previews desktop, tablet and phone. | given a 3-column section, when previewed on phone, then the columns stack |
| EDIT-5 | Changes are saved as a draft every 5 s and go live only on publish; undo covers the last 50 steps. | given unpublished changes, when a visitor loads the site, then they see the published version |
| EDIT-6 | Images are resized and served in sizes that fit each screen, with alt text asked when added. | given a 4,000 px photo, when shown on a phone, then a smaller version is served |
| EDIT-7 | Pages can be hidden from navigation, or protected with a password. | given a password page, when a visitor opens it, then the password is asked |
| EDIT-8 | Switching template keeps pages and content and re-applies the new template's styles and section layouts. | given a site switched to another template, when done, then all pages are kept |

## Examples

- "Restaurant" → sample pages
- 3 columns on phone → stacked
- unpublished changes → visitors see the old version
- 4,000 px photo on phone → smaller file
