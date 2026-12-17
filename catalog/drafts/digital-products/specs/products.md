# Products

**Status:** Draft · **Prefix:** PRD

## Purpose

Describe what is for sale and how much it costs, in a page that sells it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Product | id, seller, name, slug, description, cover, kind, status | ids, text, text, rich text, image, enum, enum | yes | kind: download, licence, bundle; status: draft, published, unlisted, archived |
| Price | product, model, amount, minimum, suggested, currency | ids, enum, Money, Money, Money, text | yes | model: fixed, pay_what_you_want, free |
| Variant | product, name, price_delta | ids, text, Money | no | for example "personal" and "team" licences |
| File | product, variant, name, size, version, uploaded_at | ids, ids, text, int, text, time | download | ≤ 5 GB each |
| Discount | seller, code, kind, value, products, limit, used, expires_at | ids, text, enum, number, ids, int, int, time | no | kind: percent, fixed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PRD-1 | A product page shows cover, description, price (and variants), rating, and a buy button that opens checkout over the page. | given a published product, when the page opens, then the buy button is shown |
| PRD-2 | Pay what you want accepts any amount at or above the minimum, showing the suggested price; a minimum of 0 allows free downloads with an email. | given minimum 5, when 3 is entered, then the error is `below_minimum` |
| PRD-3 | Uploading a new file version notifies past buyers (if chosen) and their library gets the new version; old versions stay available. | given version 2 uploaded with notify, when saved, then past buyers get an email |
| PRD-4 | Discount codes apply to their products within limits and dates, and can be put in a link that applies them automatically. | given a link with ?code=SPRING, when checkout opens, then the discount is applied |
| PRD-5 | Unlisted products are reachable by link but not shown on the seller's profile. | given an unlisted product, when the profile loads, then it isn't listed |
| PRD-6 | Bundles sell several products together at one price; buyers get every product in the bundle. | given a bundle of 3, when bought, then 3 products are in the library |
| PRD-7 | Products can be embedded on other sites as a buy button or an overlay checkout. | given the embed code on a site, when clicked, then checkout opens over that site |

## Examples

- minimum 5, enters 3 → `below_minimum`
- ?code=SPRING → applied
- bundle of 3 → 3 in library
- version 2 with notify → buyers emailed
