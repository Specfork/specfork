# Payments

**Status:** Draft · **Prefix:** PAY

## Purpose

Take money any way the customer wants to pay, and give it back correctly.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Tender | ticket, kind, amount, tip, change, card_ref, at | ids, enum, Money, Money, Money, text, time | yes | kind: cash, card, gift_card, other |
| Receipt | ticket, number, channel, address | ids, text, enum, text | yes | channel: print, email, sms, none |
| Refund | ticket, lines, amount, tender, reason, restock, by | ids, list, Money, id, text, bool, id | no | — |
| OfflineSale | ticket, created_at, synced_at | ids, time, time | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAY-1 | Cash payment takes the amount given, with quick buttons for common notes, and shows the change to give. | given total 7.40 and 10 given, when paid, then change shows 2.60 |
| PAY-2 | Card payment sends the amount to the paired card reader; the ticket is paid only when the reader confirms. | given a declined card, when the reader answers, then the ticket stays open |
| PAY-3 | A ticket can be split by amount, by item, or evenly into N parts, each paid with any tender. | given 30 split evenly in 3, when paid, then three tenders of 10 are recorded |
| PAY-4 | Tips can be asked on the card reader or screen as percentages or a custom amount. | given 10 % tip on 20, when chosen, then the card is charged 22 |
| PAY-5 | Receipts show the business, items, taxes, tenders and a receipt number, and are printed, emailed, texted or skipped. | given email chosen, when paid, then the customer gets the receipt by email |
| PAY-6 | Refunds pick lines from the original ticket, go back to the original tender (card refunds through the payment provider), and can restock items. | given 1 of 2 items refunded with restock, when done, then stock grows by 1 |
| PAY-7 | Without internet, cash sales continue and card sales continue if the reader allows offline payments up to a set limit per sale; everything syncs when back online. | given offline and a cash sale, when online again, then the sale appears in reports |
| PAY-8 | Gift cards are sold and redeemed as items and tenders with a balance. | given a gift card of 50 used for 20, when redeemed, then 30 remains |

## Examples

- 10 for 7.40 → change 2.60
- declined card → ticket open
- 30 split in 3 → 3 × 10
- gift card 50 − 20 → 30
