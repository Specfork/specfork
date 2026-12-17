# Dependencies

**Status:** Draft · **Prefix:** DEP

## Purpose

Tie tasks together so the plan moves as one, and show what can't slip.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Link | project, predecessor, successor, kind, lag_days | ids, id, id, enum, number | yes | kind: finish_to_start, start_to_start, finish_to_finish, start_to_finish; lag may be negative |
| Constraint | task, kind, date | ids, enum, date | no | as_soon_as_possible (default), start_no_earlier_than, finish_no_later_than, must_start_on |
| ScheduleResult | task, early_start, early_finish, late_start, late_finish, total_float, critical | ids, dates, number, bool | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DEP-1 | With finish-to-start, a successor starts on the next working day after its predecessor finishes plus the lag in working days. | given A finishes Wednesday and lag 1, when scheduled, then B starts Friday |
| DEP-2 | Changing a task's dates or duration reschedules its successors automatically, across the whole chain. | given A extended by 2 days, when saved, then B and C move 2 working days later |
| DEP-3 | Links that would make a loop are refused. | given A → B, when B → A is drawn, then the error is `dependency_loop` |
| DEP-4 | Constraints hold tasks: "start no earlier than" moves a task no earlier than its date; a "finish no later than" that can't be met shows a conflict. | given finish no later than 10 March and predecessors pushing it to 12 March, when scheduled, then a conflict shows |
| DEP-5 | The critical path is the chain of tasks with zero total float; critical tasks are highlighted. | given two parallel chains of 10 and 7 days, when computed, then the 10-day chain is critical and the other has 3 days float |
| DEP-6 | Links are drawn by dragging from one bar to another and show as arrows. | given a drag from A's end to B's start, when dropped, then a finish-to-start link exists |

## Examples

- A ends Wed, lag 1 → B starts Fri
- A +2 days → B, C +2
- B → A after A → B → `dependency_loop`
- chains 10 and 7 → 10 critical, 3 float
