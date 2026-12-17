# Reports

**Status:** Draft · **Prefix:** RPT

## Purpose

Check expenses against the rules and get them approved by the right people.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Report | id, employee, title, expenses, total, status, submitted_at, approvals | ids, text, list, Money, enum, time, list | yes | status: draft, submitted, approved, rejected, reimbursed |
| ApprovalChain | team, steps | ids, list of {approver: manager or role or user, above_amount} | yes | — |
| Policy | team, category, max_amount, receipt_required_above, needs_description, allowed_days | ids, id, Money, Money, bool, set | no | — |
| Violation | expense, rule, message, explained | ids, text, text, text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RPT-1 | Policies check each expense and show violations (over the limit, missing receipt above an amount, missing description, weekend spend) before submitting; the employee can add an explanation. | given meals max 50 and an expense of 70, when checked, then a violation shows |
| RPT-2 | Submitting sends the report to the first approver in the chain; steps with above_amount apply only when the total exceeds it. | given a finance step above 1,000 and a total of 800, when submitted, then only the manager approves |
| RPT-3 | Approvers approve, reject with a reason, or send back single expenses; the employee is notified of each decision. | given one expense sent back, when the employee looks, then that expense is editable and the rest wait |
| RPT-4 | Nobody approves their own report; a manager's own report goes to their manager. | given Ana submits and is her team's approver, when routed, then it goes to Ana's manager |
| RPT-5 | Approvers are reminded of pending reports after 3 days. | given a report pending 3 days, when the check runs, then the approver is reminded |
| RPT-6 | Approved reports are locked; changes need finance to reopen them. | given an approved report, when edited, then the error is `report_locked` |

## Examples

- 70 against max 50 → violation
- 800 with a step above 1,000 → manager only
- Ana's own report → her manager
- approved → `report_locked`
