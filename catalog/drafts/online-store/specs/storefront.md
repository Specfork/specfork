# Storefront

**Status:** Draft · **Prefix:** SHOP

## Purpose

Give the shop a fast, findable public face on the merchant's own domain.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Theme | id, store, name, settings, sections, published | ids, text, json, json, bool | yes | one published at a time |
| Page | id, store, title, handle, body | ids, text, text, rich text | no | about, contact, policies |
| Menu | id, store, handle, items | ids, text, list of {title, link, children} | yes | 3 levels |
| Seo | target, title, description, image | ids, text, text, file | no | title ≤ 70, description ≤ 320 |
| Domain | store, hostname, primary | ids, text, bool | no | one primary; others redirect |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHOP-1 | The storefront has a home page, collection pages, product pages, cart, search, pages and a 404 page, laid out by the published theme. | given a product handle tee, when /products/tee opens, then the product page shows |
| SHOP-2 | Theme sections are arranged and set up in a visual editor with live preview; only publishing makes changes public. | given an unpublished change, when a shopper views the store, then they don't see it |
| SHOP-3 | Product pages show variant pickers; picking a combination shows its price, stock state and image, and a combination that doesn't exist is unavailable. | given Red has no size L, when Red is picked, then L is shown unavailable |
| SHOP-4 | Search matches product titles, tags, types, vendors and SKUs, with typo tolerance and filters by availability, price and options. | given "tshrt", when searched, then "T-shirt" products are found |
| SHOP-5 | Each product and collection page has its own title, description and share image (defaulting from content) and structured data for price and availability. | given a product, when the page is fetched, then it includes product structured data with price |
| SHOP-6 | A sitemap lists active products, collections and pages and updates within an hour of changes. | given a new active product, when an hour passes, then it is in the sitemap |
| SHOP-7 | The store answers on its own domain with HTTPS; other domains redirect to the primary one. | given primary shop.test and alias www.shop.test, when the alias opens, then it redirects to shop.test |
| SHOP-8 | A password page can close the storefront during setup; staff signed in see it anyway. | given password on, when a shopper visits, then the password page shows |

## Examples

- /products/tee → product page
- Red without L → L unavailable
- "tshrt" → T-shirt products
- alias domain → redirect to primary
