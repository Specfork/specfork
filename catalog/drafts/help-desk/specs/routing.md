# Routing

**Status:** Draft · **Prefix:** RTE

## Purpose

Get each ticket to the right people with the right priority, automatically.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Group | id, team, name, agents | ids, text, list | yes | — |
| Trigger | id, team, name, conditions, actions, position, active | ids, text, list, list, index, bool | yes | runs on ticket create or update |
| Automation | id, team, name, conditions, actions, active | ids, text, list, list, bool | no | runs hourly on time conditions (hours since created, updated, pending) |
| Assignment | group, method, max_open_per_agent | ids, enum, int | no | method: manual, round_robin, load_balanced |
| Condition | field, operator, value | text, enum, value | yes | on status, priority, channel, subject, body, tags, requester, organization, custom fields |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RTE-1 | Triggers run in order on every create and update; each whose conditions match applies its actions (set group, assignee, priority, tags, fields; send email; call webhook). | given "subject contains refund → group Billing", when such a ticket arrives, then it is in Billing |
| RTE-2 | A trigger must contain a condition its own actions make false, or a "run once" condition, so it can't loop; such triggers are refused on save. | given a trigger adding tag x without checking for x, when saved, then the error is `trigger_may_loop` |
| RTE-3 | Round robin assigns new tickets of a group to its online agents in turn; load balanced picks the agent with the fewest open tickets under the maximum. | given agents with 3 and 5 open tickets, when load balanced, then the one with 3 gets it |
| RTE-4 | Automations act on time, for example close pending tickets after 7 days without a reply or raise priority after 24 h unanswered, at most once per ticket per automation. | given pending 7 days, when the hourly run comes, then the ticket is solved and the requester told |
| RTE-5 | Tickets from VIP organizations can be routed and prioritised by an organization field. | given organization tier VIP, when a ticket arrives, then priority is high |
| RTE-6 | Every trigger and automation change on a ticket is shown in its event log. | given a trigger set the group, when the log opens, then it names the trigger |
| RTE-7 | Ticket events (created, updated, solved) go out as webhook events. | given a solved ticket, when saved, then `ticket.solved` is delivered |

## Examples

- "refund" in subject → Billing
- self-looping trigger → `trigger_may_loop`
- 3 vs 5 open → agent with 3
- pending 7 days → solved
