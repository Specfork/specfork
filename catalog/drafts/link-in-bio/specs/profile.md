# Profile

**Status:** Draft · **Prefix:** PROF

## Purpose

Give each owner a fast, good-looking page at a short address.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Page | id, owner, handle, title, bio, avatar, theme, published | ids, text, text, text, image, json, bool | yes | handle `[a-z0-9_.]{3,30}`, unique; bio ≤ 160 chars |
| Theme | background, button_style, button_color, font, text_color | color or gradient or image, enum, color, enum, color | yes | button_style: fill, outline, shadow, rounded, pill |
| SocialIcon | page, network, url, position | ids, text, url, index | no | ≤ 20; shown as icons |
| Seo | page, meta_title, meta_description, share_image | ids, text, text, image | no | — |
| Sensitive | page, kind | ids, enum | no | none, 18_plus, 21_plus, sensitive |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PROF-1 | The page lives at `/<handle>`; handles are unique ignoring case and can't be a reserved word (admin, api, help, login, settings, signup). | given handle "Ana" taken by "ana", when chosen, then the error is `handle_taken` |
| PROF-2 | Changing the handle keeps the old one redirecting for 30 days and then frees it. | given handle changed from ana to ana.art, when /ana opens within 30 days, then it redirects |
| PROF-3 | The page renders without scripts and loads in under 1 s on a slow mobile connection (page under 100 KB besides images). | given scripts disabled, when the page loads, then every link works |
| PROF-4 | The editor previews the page live on a phone frame as the owner changes it. | given the theme color changed, when picked, then the preview updates at once |
| PROF-5 | A sensitive page shows an age or content warning that visitors must accept before seeing links. | given 18_plus, when a visitor opens the page, then a confirmation shows first |
| PROF-6 | Meta title, description and share image are used when the page link is shared and default to title, bio and avatar. | given no meta set, when the page is shared, then the preview uses title, bio and avatar |
| PROF-7 | An unpublished page shows "page not available" to visitors. | given published off, when visited, then "page not available" shows |

## Examples

- "Ana" when "ana" exists → `handle_taken`
- handle changed → old one redirects 30 days
- scripts off → links still work
- 18_plus → warning first
