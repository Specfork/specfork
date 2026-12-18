# Delivery

**Status:** Draft · **Prefix:** DLV

## Purpose

Take payment with the right tax and hand over the product at once, safely.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Sale | id, product, variant, buyer_email, buyer, amount, tax, country, discount, affiliate, status, at | ids, id, email, id, Money, Money, text, id, id, enum, time | yes | status: paid, refunded, chargeback |
| DownloadLink | sale, file, token, expires_at, uses | ids, id, text, time, int | yes | 24 h, ≤ 5 uses, renewable from the library |
| LicenceKey | sale, key, activations, max_activations, status | ids, text, list, int, enum | licence | status: active, disabled |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DLV-1 | Checkout asks only for email and payment details; the sale is created when the payment is confirmed (`@specfork/payments:PAY-4`). | given a confirmed payment, when handled, then a sale exists |
| DLV-2 | Sales tax (VAT and similar) is charged by the buyer's country, found from their card and address; business buyers with a valid tax id are charged none and shown reverse charge. | given a buyer in a 20 % country, when buying a 10 product, then tax is 2 |
| DLV-3 | The receipt email has download links or licence keys and a link to the buyer's library; links expire after 24 hours or 5 uses and can be renewed from the library. | given a link used 5 times, when used again, then it is refused with a link to the library |
| DLV-4 | Licence keys are unique random keys; an API validates a key and records activations up to the maximum. | given max 3 activations and 3 used, when a 4th device activates, then the API answers limit reached |
| DLV-5 | Refunding a sale disables its licence keys and download links. | given a refunded sale, when its key is validated, then the API answers disabled |
| DLV-6 | Buyers see every purchase in a library by signing in or by a link emailed to their address. | given a buyer without an account, when they ask for their library, then a sign-in link is emailed |
| DLV-7 | Sale events (sale, refund, licence activated) go out as webhooks. | given a sale, when paid, then `sale.created` is delivered |

## Examples

- 20 % country, 10 product → tax 2
- 6th use of a link → refused
- 4th activation of 3 → limit reached
- refund → key disabled
