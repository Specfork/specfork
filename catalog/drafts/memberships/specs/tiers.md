# Tiers

**Status:** Draft · **Prefix:** TIER

## Purpose

Let fans support a creator at the level they choose and get the perks of that level.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Creator | id, user, handle, name, about, cover, currency, payout_account | ids, text, text, text, image, text, id | yes | handle unique |
| Tier | id, creator, name, price, interval, perks, limit, position, archived | ids, text, Money, enum, list, int, index, bool | yes | interval: month, year; limit caps members |
| Membership | id, creator, member, tier, subscription, status, joined_at | ids, id, id, id, id, enum, time | yes | status follows the payment subscription |
| Tip | id, creator, from, amount, message, public | ids, id or name, Money, text, bool | no | one-off |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TIER-1 | The creator page shows tiers ordered by price with perks and member counts (if the creator shows them); a full tier shows "sold out". | given a tier limit of 50 with 50 members, when the page loads, then it shows sold out |
| TIER-2 | Joining a tier goes through recurring payments (`@specfork/payments:RCUR-1`); access starts when the payment is confirmed. | given a confirmed payment, when handled, then the member sees tier posts |
| TIER-3 | Upgrading unlocks the higher tier at once; the new price is charged from the next renewal, with no partial charges (`@specfork/payments:RCUR-8`); downgrading takes effect at the next renewal. | given an upgrade from 5 to 10 mid-period, when done, then the higher tier's posts unlock now and 10 is charged at renewal |
| TIER-4 | Cancelling keeps access until the period ends (`@specfork/payments:RCUR-7`). | given cancel on the 10th of a period ending on the 1st, when the 20th comes, then access continues |
| TIER-5 | Archiving a tier stops new joins; existing members keep it until they leave. | given an archived tier with 5 members, when the page loads, then it is hidden and the 5 keep access |
| TIER-6 | Anyone can send a one-off tip with a message, with or without an account; public tips show on the creator page. | given a public tip with a message, when paid, then it shows on the page |
| TIER-7 | Members can pay more than the tier price if they choose. | given a 5 tier and 8 chosen, when joined, then 8 is charged monthly |

## Examples

- 50 of 50 → sold out
- upgrade 5 → 10 mid-period → unlocked now, 10 from renewal
- cancel mid-period → access to period end
- public tip → shown on page
