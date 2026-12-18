# Time off

**Status:** Draft · **Prefix:** PTO

## Purpose

Let people take time off with clear allowances, quick approvals and a shared view of who is out.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Policy | id, team, name, kind, accrual, amount_days, carry_over_max, year_start, approval | ids, text, enum, enum, number, number, month-day, enum | yes | kind: vacation, sick, parental, unpaid, other; accrual: yearly upfront, monthly, none (unlimited); approval: manager, hr, none |
| Assignment | employee, policy, from | ids, date | yes | — |
| Request | id, employee, policy, start, end, half_days, days, status, note, decided_by | ids, date, date, set, number, enum, text, id | yes | status: pending, approved, declined, cancelled |
| HolidayCalendar | team, location, dates | ids, text, list | yes | — |
| WorkSchedule | employee, weekdays, hours | ids, set, number | yes | default Mon–Fri |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PTO-1 | Requested days count only working days of the employee's schedule, minus public holidays of their location; half days count 0.5. | given Mon–Fri with a holiday on Wednesday, when Monday–Friday is requested, then it counts 4 days |
| PTO-2 | Balances = carried over + accrued so far − approved and pending days; monthly accrual adds amount ÷ 12 on each month's first day. | given 24 days a year monthly, when 1 April comes, then 8 days have accrued |
| PTO-3 | Requests above the balance are refused unless the policy allows going negative. | given balance 2 and a 3-day request, when submitted, then the error is `insufficient_balance` |
| PTO-4 | Requests go to the approver set by the policy, who is notified and approves or declines with a note; the employee is notified. | given a manager approves, when saved, then the employee is notified and the balance drops |
| PTO-5 | At the policy's year start, unused days carry over up to carry_over_max and the rest lapse. | given 7 unused and max 5, when the year starts, then 5 carry over |
| PTO-6 | A team calendar shows who is off when, with only the policy kind visible to colleagues (for example "out", not "sick"). | given Ana on sick leave, when Ben views the calendar, then it shows Ana as out |
| PTO-7 | Approved time off can be cancelled before it starts, restoring the balance. | given approved leave next week cancelled, when saved, then the days return |
| PTO-8 | Calendar feeds of absences can be subscribed to per team. | given a feed, when read, then each approved absence is an event |

## Examples

- Mon–Fri with a Wednesday holiday → 4 days
- 24/year monthly by 1 April → 8 accrued
- balance 2, request 3 → `insufficient_balance`
- 7 unused, max 5 → 5 carried
