# SLA

**Status:** Draft · **Prefix:** SLA

## Purpose

Promise response and resolution times, track them per ticket, and act before they are missed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Schedule | id, team, timezone, hours, holidays | ids, tz, weekly ranges, dates | yes | — |
| Policy | id, team, conditions, targets, schedule, position | ids, list, map priority→{first_reply_min, next_reply_min, resolution_min}, id, index | yes | first matching policy applies |
| Timer | ticket, metric, target_at, paused, breached_at, achieved_at | ids, enum, time, bool, time, time | yes | metric: first_reply, next_reply, resolution |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SLA-1 | When a ticket is created or changes priority, the first matching policy sets its targets, counted in business hours of the policy's schedule. | given hours Mon–Fri 09:00–17:00 and a 2 h first reply target, when a ticket arrives Friday 16:00, then the target is Monday 10:00 |
| SLA-2 | First reply is achieved by the first public agent comment; next reply by the next public agent comment after each customer reply; resolution by solving. | given a customer reply, when an agent replies publicly, then the next-reply timer is achieved |
| SLA-3 | Resolution time pauses while the ticket is pending or on hold for the customer, and resumes when it opens again. | given 3 hours pending, when reopened, then the resolution target moves 3 business hours later |
| SLA-4 | Ticket lists show time left or time over for the nearest target, red when breached and amber within 25 % of the target time. | given 20 minutes left of a 2 h target, when listed, then it shows amber |
| SLA-5 | A breach is recorded once per timer and can trigger escalation (notify the group lead, raise priority). | given a breach, when it happens, then the lead is notified once |
| SLA-6 | Holidays in the schedule count as non-business days. | given a holiday on Monday, when a target falls then, then it moves to Tuesday |
| SLA-7 | Reports show achieved and breached share per policy, priority, group and agent for a range. | given 90 achieved of 100, when reported, then 90 % shows |

## Examples

- Friday 16:00 + 2 business hours → Monday 10:00
- 3 h pending → resolution 3 h later
- 20 min left of 2 h → amber
- holiday Monday → Tuesday
