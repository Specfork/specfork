---
specfork: 1
name: "@specfork/digital-products"
summary: Sell downloads, licence keys and pay-what-you-want products from a simple storefront, with checkout, receipts, secure download links, discount codes, sales taxes and affiliates.
license: CC-BY-4.0
tags: [ecommerce, digital-goods, creators, licensing, downloads]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Digital products

Creators and small software makers sell things that are delivered as files or keys: e-books,
templates, presets, courses in a folder, plugins and apps. Each product gets a page and a
one-step checkout; buyers get a receipt and download links or licence keys right away.
Discount codes, pay-what-you-want prices and affiliates help sell more, and sales tax is
handled per buyer's country.

Inspired by apps like Gumroad and Lemon Squeezy.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [products.md](specs/products.md) | PRD | Products, versions, pricing models, product pages, discount codes |
| [delivery.md](specs/delivery.md) | DLV | Checkout, tax, receipts, download links, licence keys, refunds, buyer library |
| [growth.md](specs/growth.md) | GRO | Affiliates, sales stats, customer emails, payouts |

Sellers and buyers sign in with `@specfork/auth`; payments go through `@specfork/payments`; sales go out as webhooks.
