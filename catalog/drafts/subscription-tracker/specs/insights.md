# Insights

**Status:** Draft · **Prefix:** INS

## Purpose

Show the true cost of subscriptions and warn before money goes out.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ReminderSetting | user, days_before, trial_days_before | ids, int, int | yes | default 3 and 2 |
| Totals | user, monthly, yearly, by_category | ids, Money, Money, map | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| INS-1 | The monthly total converts each active subscription to a monthly cost (yearly ÷ 12, weekly × 52 ÷ 12) and adds them; the yearly total is 12 × monthly. | given 120 per year and 10 per month, when totals show, then monthly is 20 |
| INS-2 | Totals split by category and by payment method. | given 2 entertainment subscriptions of 10, when shown, then entertainment is 20 per month |
| INS-3 | A list and calendar show payments due in the next 30 days with dates and amounts. | given 3 renewals this month, when the calendar opens, then 3 are marked |
| INS-4 | Reminders are sent the set days before each renewal and before each trial ends. | given a renewal on the 10th and 3 days, when the 7th comes, then a reminder is sent |
| INS-5 | Savings show the monthly cost of subscriptions cancelled in the last 12 months. | given a 12 per month subscription cancelled, when savings show, then 12 per month is listed |
| INS-6 | Subscriptions export and import as CSV. | given 15 subscriptions, when exported, then 15 rows are written |

## Examples

- 120/year + 10/month → 20/month
- renewal on the 10th, 3 days → reminder on the 7th
- 2 × 10 entertainment → 20
- cancelled 12/month → 12 saved
