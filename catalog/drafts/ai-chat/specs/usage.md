# Usage

**Status:** Draft · **Prefix:** USE

## Purpose

Count tokens, limit use per person, report cost, and keep chats only as long as the team wants.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| UsageRecord | user, model, message, tokens_in, tokens_out, cost, at | ids, int, decimal, time | yes | one per assistant message |
| Limit | scope | enum | yes | team default, or one user |
| Limit | model | model id | no | null = all models together |
| Limit | messages_per_window, window_hours | int | no | 1–10,000; 1–168 |
| Limit | tokens_per_month | int | no | 1,000–1,000,000,000 |
| Settings | retention_days | int | no | 1–3,650; null = keep forever |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| USE-1 | Each finished, stopped or failed reply stores a usage record with the provider's token counts and cost = tokens_in × price_in / 1,000,000 + tokens_out × price_out / 1,000,000. | given price_in 3 and price_out 15, when a reply uses 1,000 in and 500 out, then its cost is 0.0105 |
| USE-2 | A message limit counts the user's sent messages in the last `window_hours` (sliding); reaching it refuses sends with `limit_reached` and the time the oldest counted message leaves the window. | given limit 3 per 3 h and sends at 10:00, 10:30, 11:00, when I send at 11:10, then the error is `limit_reached` with reset 13:00 |
| USE-3 | A token limit counts tokens_in + tokens_out in the current calendar month in the team's time zone (`@specfork/teams:TEAM-13`); a send that starts while under it runs to the end. | given 999,000 of 1,000,000 used, when a reply uses 5,000, then it completes and the next send is refused |
| USE-4 | A user's own limit replaces the team default for the same model scope; a model-specific limit applies on top of the all-models limit. | given team 50/3 h and Ana 200/3 h, when Ana sends her 60th message, then it is accepted |
| USE-5 | Users see their own usage and remaining limits; admins see a report per user, model and day with tokens and cost, exportable as CSV. | given Ana used 2 models today, when an admin opens the report, then it shows 2 rows for Ana today |
| USE-6 | With `retention_days` set, chats whose last message is older are deleted daily with their files and shares; usage records are kept. | given retention 30 and a chat last used 31 days ago, when cleanup runs, then the chat is gone and its usage stays in the report |
| USE-7 | A user can delete all their own chats at once; this is confirmed by typing "delete" and can't be undone. | given 12 chats, when I confirm delete all, then I have 0 chats |

## Examples

- 1,000 in × 3 + 500 out × 15 per 1M → cost 0.0105
- limit 3 / 3 h; sends 10:00, 10:30, 11:00; send 11:10 → `limit_reached`, reset 13:00
- team 50 / 3 h, Ana 200 / 3 h → Ana's 60th accepted
- retention 30, chat idle 31 days → deleted, usage kept
