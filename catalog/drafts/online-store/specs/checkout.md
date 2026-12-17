# Checkout

**Status:** Draft · **Prefix:** CHK

## Purpose

Take a shopper from cart to paid order with as few steps and surprises as possible.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Cart | id, lines, discount_codes, customer, currency, updated_at | ids, list of {variant, qty}, list, id, text, time | yes | ≤ 500 lines; qty 1–999 |
| Discount | id, code, kind, value, applies_to, min_subtotal, starts, ends, usage_limit, once_per_customer, combines | ids, text, enum, number, json, Money, times, int, bool, bool | yes | kind: percent, fixed, free_shipping, buy_x_get_y |
| CheckoutSession | cart, email, shipping_address, billing_address, shipping_rate, totals, payment | ids, email, address, address, id, json, id | yes | uses `@specfork/payments` |
| Customer | id, store, email, name, addresses, accepts_marketing | ids, email, text, list, bool | no | accounts optional for shoppers |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHK-1 | The cart keeps lines by variant; adding the same variant raises its quantity; quantities over available stock are cut to what is left with a notice. | given 3 available, when 5 are added, then the cart has 3 and a notice shows |
| CHK-2 | Carts persist for 30 days in the browser, and for signed-in customers across devices. | given a signed-in customer, when they open the store on another device, then their cart is there |
| CHK-3 | A discount code applies if active, within dates and usage limits, and the cart meets its minimum and product scope; otherwise the reason is shown. | given min subtotal 50 and a cart of 40, when the code is entered, then "spend 10 more" shows |
| CHK-4 | Percent and fixed discounts apply to eligible lines, never below 0; at most one code per order unless codes allow combining. | given 10 off on a 6 item, when applied, then that line is 0 |
| CHK-5 | Buy X get Y adds the cheapest eligible items as the free or discounted ones. | given buy 2 get 1 free and items at 10, 15 and 20, when applied, then the 10 item is free |
| CHK-6 | Checkout asks for email, shipping address, shipping method and payment, in that order; returning customers get saved addresses. | given a signed-in customer with one address, when checkout opens, then it is filled in |
| CHK-7 | Totals are recomputed at each step: subtotal − discounts + shipping + tax ([SHIP](shipping.md)); payment uses the final total. | given a changed address with a higher tax, when updated, then the total changes before payment |
| CHK-8 | Stock is reserved when payment starts and released if the checkout expires (`@specfork/payments:PAY-7`); the order is created only when payment is confirmed. | given payment confirmed, when handled, then one order is created and stock committed |
| CHK-9 | If stock ran out between cart and payment, payment isn't started and the shopper is told which item. | given the last unit sold meanwhile, when payment is started, then "no longer available" shows for it |
| CHK-10 | Abandoned checkouts with an email get one reminder email after 10 hours with a link back to the filled checkout, if the shopper accepted marketing or the store allows it. | given an abandoned checkout with email, when 10 hours pass, then one reminder is sent |

## Examples

- 5 added, 3 available → 3 + notice
- min 50, cart 40 → "spend 10 more"
- buy 2 get 1 on 10, 15, 20 → 10 free
- last unit sold meanwhile → not started, item named
