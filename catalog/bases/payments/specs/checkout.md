# Checkout

**Status:** Draft · **Prefix:** PAY

## Purpose

Charge a buyer once through a hosted checkout and keep a record the app can trust.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Money | amount, currency | int, text | yes | amount in minor units (cents), ≥ 0; ISO 4217 code |
| Checkout | id, buyer, items, total, status, return_url, expires_at | ids, list, Money, enum, url, time | yes | status: open, paid, expired, cancelled; expires after 24 h |
| Checkout | idempotency_key | text | yes | unique per app; ≤ 255 chars |
| Payment | id, checkout, provider_ref, amount, status, paid_at | ids, text, Money, enum, time | yes | status: pending, succeeded, failed, refunded, partly_refunded |
| Refund | id, payment, amount, reason, status | ids, Money, text, enum | yes | sum of refunds ≤ payment amount |
| ProviderEvent | id, type, payload, received_at, handled | text, text, json, time, bool | yes | id unique; kept 90 days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAY-1 | Amounts are whole numbers of the currency's minor unit; currencies without minor units (JPY) use the whole unit; amounts in different currencies are never added together. | given 19.99 EUR, when stored, then amount is 1999 and currency EUR |
| PAY-2 | Starting a checkout sends the items and total to the provider and returns a provider-hosted URL; card details are entered only there and never reach the app. | given a cart of 2 items, when checkout starts, then the response holds a provider URL and no card field exists in the app |
| PAY-3 | Two checkout requests with the same idempotency key return the same checkout instead of creating a second one. | given key k used once, when the same request is sent with k again, then the same checkout id is returned |
| PAY-4 | A checkout counts as paid only after a provider event confirms it, not when the buyer lands on the return URL. | given the buyer returns but no event arrived, when the order page loads, then the status is "processing" |
| PAY-5 | Provider events are accepted only with a valid signature and handled once each; repeats of the same event id are answered with success and ignored. | given event e1 handled, when e1 arrives again, then the response is 200 and nothing changes |
| PAY-6 | Events may arrive out of order; a later status never goes back to an earlier one (succeeded never returns to pending). | given payment succeeded, when a delayed "pending" event arrives, then the status stays succeeded |
| PAY-7 | An open checkout expires after 24 hours; reserved stock or seats held for it are released. | given a checkout opened 25 h ago and not paid, when cleanup runs, then it is expired and its hold released |
| PAY-8 | Staff with the right permission refund all or part of a payment; refunds over the remaining amount are refused with `refund_too_large`. | given a 50.00 payment refunded 30.00, when 25.00 more is requested, then the error is `refund_too_large` |
| PAY-9 | A refund changes the payment to `refunded` or `partly_refunded` only after the provider confirms it. | given a 20.00 refund of 50.00 confirmed, when the payment loads, then it is partly_refunded |
| PAY-10 | The buyer gets a receipt by email with items, total, tax lines and the last 4 digits of the card when the provider gives them. | given a paid checkout, when the event is handled, then one receipt email is sent to the buyer |
| PAY-11 | Test mode uses the provider's test keys; test payments are marked and excluded from revenue reports. | given test mode on, when a payment succeeds, then it shows "test" and revenue stays 0 |

## Examples

- 19.99 EUR → {amount: 1999, currency: EUR}
- same idempotency key twice → one checkout
- buyer returned, no event yet → "processing"
- 50.00 paid, 30.00 refunded, ask 25.00 → `refund_too_large`
