# Shipping and taxes

**Status:** Draft · **Prefix:** SHIP

## Purpose

Charge the right amount for delivery and tax wherever the shopper is.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Zone | id, store, name, countries, regions | ids, text, list, list | yes | a country belongs to one zone |
| Rate | zone, name, kind, price, min, max, free_above | ids, text, enum, Money, number, number, Money | yes | kind: flat, by_weight, by_price, pickup, carrier_calculated |
| TaxRule | store, country, region, rate, applies_to_shipping, included_in_prices | ids, text, text, percent, bool, bool | yes | — |
| Currency | store, code, rate, rounding | ids, text, number, enum | no | presentment currencies |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHIP-1 | Shipping rates offered are those of the zone holding the address whose conditions (weight or price range) fit the cart; none fitting means "no shipping to this address". | given an address in no zone, when checking out, then "we don't ship here" shows |
| SHIP-2 | By-weight rates use the sum of variant weights times quantities; free_above makes the rate 0 when the subtotal after discounts reaches it. | given free above 50 and subtotal 55, when rates show, then standard is free |
| SHIP-3 | Pickup lets shoppers pick a store location with no shipping charge and no shipping address. | given pickup chosen, when checking out, then no shipping address is asked |
| SHIP-4 | Tax is computed per line from the rule for the shipping address (or the pickup location), rounded per line to the minor unit. | given 19 % on 10.00 and 0.99, when computed, then tax is 1.90 + 0.19 = 2.09 |
| SHIP-5 | When prices include tax, the shown price stays the same and the tax inside it is shown; otherwise tax is added. | given included 20 % and price 12.00, when shown, then tax line reads 2.00 included |
| SHIP-6 | Shipping is taxed only where the rule says so. | given applies_to_shipping off, when computed, then shipping has no tax |
| SHIP-7 | Shoppers may see prices in another currency, converted at the store's rate and rounded per its rule; the order records both currencies, and payment is in the shown one. | given rate 1.1 and rounding to the nearest .99, when a 20 item shows in USD, then it is 21.99 |

## Examples

- address in no zone → "we don't ship here"
- free above 50, subtotal 55 → free
- 19 % on 10.00 and 0.99 → 2.09
- 20 → USD at 1.1, nearest .99 → 21.99
