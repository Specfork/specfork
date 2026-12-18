---
specfork: 1
name: "@specfork/online-store"
summary: Run an online shop with products, variants and stock, collections, a storefront, cart and checkout, discount codes, shipping rates and taxes, orders, fulfilment, refunds and returns.
license: CC-BY-4.0
tags: [ecommerce, shop, store, checkout, inventory]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Online store

A merchant lists products with sizes and colors, tracks stock, and sells through a storefront
on their own domain. Shoppers fill a cart, apply a discount, pick shipping, and pay. Staff
then pack and ship orders, send tracking, and handle refunds and returns.

Inspired by apps like Shopify and BigCommerce.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [products.md](specs/products.md) | PROD | Products, options and variants, stock, collections, media |
| [checkout.md](specs/checkout.md) | CHK | Cart, discounts, checkout steps, customer accounts |
| [shipping.md](specs/shipping.md) | SHIP | Shipping zones and rates, taxes, currencies |
| [orders.md](specs/orders.md) | ORD | Orders, fulfilment, tracking, refunds, returns, notifications |
| [storefront.md](specs/storefront.md) | SHOP | Pages, navigation, search, themes, domain, SEO |

A store is a team (`@specfork/teams`) of staff who sign in with `@specfork/auth`. Payments go
through `@specfork/payments`; order events go out as webhooks.
