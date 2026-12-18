# Onboarding

**Status:** Draft · **Prefix:** ONB

## Purpose

Make starting and leaving the company smooth, with nothing forgotten.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ChecklistTemplate | id, team, kind, name, tasks, applies_to | ids, enum, text, list, filter | yes | kind: onboarding, offboarding |
| Task | template, title, assignee_role, due_offset_days, requires_document | ids, text, enum, int, bool | yes | assignee_role: new_hire, manager, hr, it, buddy |
| Checklist | employee, template, tasks, started_at | ids, id, list, time | yes | — |
| SignRequest | employee, document, status | ids, id, enum | no | status: sent, signed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ONB-1 | Setting a start date for a hire starts the matching onboarding checklist; each task gets a due date relative to the start date and an assignee by role. | given a task "prepare laptop" due −3 days for IT, when the start date is 10 May, then IT has it due 7 May |
| ONB-2 | Before the first day, the new hire gets a welcome page with first-day details, their tasks and forms to fill in (personal data, bank details, emergency contact), which fill their record. | given the new hire fills bank details, when saved, then the record has them |
| ONB-3 | Documents that need signing (contract, policies) are sent for e-signature and stored on the record when signed. | given a contract signed, when done, then it is in the employee's documents |
| ONB-4 | Assignees are reminded of tasks due tomorrow and overdue tasks daily. | given an overdue task, when the day starts, then its assignee is reminded |
| ONB-5 | Setting a termination date starts the offboarding checklist (return equipment, remove access, final pay) and schedules the status change to terminated on that date. | given termination on 30 June, when that date ends, then the status is terminated |
| ONB-6 | Templates apply by department and location, so each hire gets the right tasks. | given template for location Berlin, when a Berlin hire starts, then it is used |

## Examples

- start 10 May, −3 days → due 7 May
- bank details on welcome page → in the record
- signed contract → stored
- termination 30 June → terminated after
