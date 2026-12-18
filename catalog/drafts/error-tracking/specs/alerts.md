# Alerts

**Status:** Draft · **Prefix:** ALRT

## Purpose

Tell the right people quickly about what matters, without drowning them.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| AlertRule | id, project, conditions, filters, actions, frequency_min | ids, list, list, list, int | yes | conditions: new_issue, regression, count_over (N in M min), users_over, spike (× baseline) |
| Action | kind, target | enum, text | yes | notify_user, notify_team, notify_owners, chat, webhook, create_ticket |
| Ownership | project, rules | ids, list of {path or tag pattern, owner} | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ALRT-1 | A new issue, a regression, or an issue passing a count or user threshold in a window triggers the rule's actions. | given count_over 100 in 60 min, when the 100th event comes in that hour, then the rule fires |
| ALRT-2 | A rule fires at most once per issue per frequency window. | given frequency 30 min, when the condition stays true, then one alert per 30 min is sent |
| ALRT-3 | Spike detection compares the last hour's events of a project with the same hour over the last 7 days and fires above the set multiple. | given baseline 100 per hour and multiple 3, when 350 arrive in an hour, then it fires |
| ALRT-4 | Ownership rules map file paths or tags to people or teams; notify_owners alerts them, and new issues are auto-assigned to them. | given path src/billing/* → team Billing, when a new issue has a top frame there, then Billing is assigned |
| ALRT-5 | Alerts include the issue title, culprit, count, users, release, and a link. | given an alert, when sent, then it contains a link to the issue |
| ALRT-6 | Issue events (created, resolved, regressed, assigned) go to webhooks, and an issue can create a ticket in a linked tracker. | given a ticket action, when fired, then a ticket with the issue link is created |

## Examples

- 100 in an hour → fires
- frequency 30 min → one alert per 30 min
- 350 vs baseline 100, ×3 → fires
- src/billing/* → Billing assigned
