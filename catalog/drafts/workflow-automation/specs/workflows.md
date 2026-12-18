# Workflows

**Status:** Draft · **Prefix:** FLOW

## Purpose

A workflow is one trigger and a tree of steps, edited as a draft and run as a published version.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Workflow | id, team, name | ids, text | yes | name 1–100 chars |
| Workflow | enabled | bool | yes | default false |
| Workflow | draft | definition | yes | being edited |
| Workflow | published_version | int | no | null until first publish |
| Version | workflow, number, definition, published_by, published_at | ids, int, json, user, time | yes | number starts at 1 |
| Definition | trigger | trigger config ([TRG](triggers.md)) | yes | exactly one |
| Definition | steps | list of step configs ([STEP](steps.md)) | yes | ≤ 100 steps in total |
| Step config | id | text | yes | `[a-z0-9_]{1,40}`, unique in the workflow |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FLOW-1 | Editing changes only the draft; runs always use the published version current when the run started. | given version 2 published and a draft change, when the trigger fires, then the run records version 2 |
| FLOW-2 | Publishing validates the draft: trigger configured, every required step input filled, every mapping points to an earlier step or the trigger, every connection exists and passed its last test. Any failure lists the step ids and fields and publishes nothing. | given a step mapping `{{steps.later.id}}` from a later step, when I publish, then the error names that step and field |
| FLOW-3 | A successful publish stores a new version (number + 1); older versions stay viewable and can be copied back to the draft. | given versions 1 and 2, when I restore 1 to the draft and publish, then version 3 equals version 1 |
| FLOW-4 | A workflow can be enabled only with a published version; disabling stops new runs and lets running ones finish. | given a never-published workflow, when I enable it, then the error is `not_published` |
| FLOW-5 | Mappings are templates in step inputs: `{{trigger.<path>}}` and `{{steps.<id>.<path>}}`, where path is dot-separated keys and `[n]` indexes (0-based). | given trigger data `{"user": {"emails": ["a@x.io"]}}`, when an input is `{{trigger.user.emails[0]}}`, then it resolves to "a@x.io" |
| FLOW-6 | An input that is exactly one mapping keeps the value's type; a mapping inside other text becomes text (objects and lists as compact JSON). | given `{{trigger.count}}` = 5, when used alone, then the input is the number 5; when used as "n={{trigger.count}}", then it is "n=5" |
| FLOW-7 | A mapping to a missing path resolves to null, and to an empty string inside text. | given no `trigger.phone`, when an input is "tel: {{trigger.phone}}", then it is "tel: " |
| FLOW-8 | Team permission rows (`@specfork/teams:TEAM-10`): view workflows and runs member+, edit and publish member+, delete workflow admin+, manage connections member+ (own) and admin+ (any). | given a viewer, when they publish, then the error is `forbidden` |
| FLOW-9 | Duplicating a workflow copies its draft, disabled, with name suffix " (copy)" and a new webhook URL. | given workflow W with webhook URL u, when I duplicate it, then the copy is disabled and its URL is not u |

## Examples

- `{{trigger.user.emails[0]}}` on {"user":{"emails":["a@x.io"]}} → "a@x.io"
- `{{trigger.count}}` = 5 alone → 5 (number); "n={{trigger.count}}" → "n=5"
- "tel: {{trigger.phone}}" with no phone → "tel: "
- versions 1, 2; restore 1, publish → version 3 = version 1
