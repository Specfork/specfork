# Recovery and portal

**Status:** Draft · **Prefix:** REC

## Purpose

Win back failed payments and let customers handle their own billing.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| RetrySchedule | team, days, final_action | ids, list of int, enum | yes | default 3, 5, 7; final_action: cancel, pause, mark_unpaid |
| DunningEmail | team, step, subject, body | ids, int, text, text | yes | — |
| PortalSession | customer, token, expires_at, return_url | ids, text, time, url | yes | expires 1 hour |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REC-1 | A failed charge sets the subscription `past_due` and retries on the schedule; each failure sends the step's email with a link to update the card. | given failures on day 0 and 3, when day 3 fails, then the second email is sent |
| REC-2 | After the last retry fails, the final action runs and the team is notified. | given final action cancel, when the last retry fails, then the subscription is cancelled |
| REC-3 | Updating the card in the portal retries the open invoice at once. | given a new card added, when saved, then the open invoice is charged |
| REC-4 | Cards about to expire get an email 30 days before. | given a card expiring next month, when the check runs, then the customer is emailed |
| REC-5 | The portal is opened by a short-lived signed link created by the app; customers change plan and quantity (within allowed options), update billing details and cards, see invoices and cancel. | given an expired portal link, when opened, then it is refused |
| REC-6 | Subscription, invoice and payment events go out as webhooks so the app grants or removes access. | given a subscription cancelled, when it happens, then `subscription.cancelled` is delivered |

## Examples

- second failure → second email
- last retry with cancel → cancelled
- new card → open invoice charged
- expired portal link → refused
