# Automation

**Status:** Draft · **Prefix:** AUTO

## Purpose

Let a board change cards on its own: rules that react to events, buttons, and scheduled commands.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Rule | id, board, trigger, conditions, actions, enabled, created_by | ids, json, list, list, bool, id | yes | ≤ 100 per board; ≤ 10 actions each |
| Trigger | kind, params | enum, json | yes | card_added_to_list, card_moved_to_list, label_added, due_date_reached, checklist_completed, member_added |
| Action | kind, params | enum, json | yes | move_to_list, move_to_top, add_label, remove_label, add_member, set_due, mark_due_complete, add_checklist, post_comment, archive |
| Button | id, board, name, scope, actions | ids, text, enum, list | yes | scope: card (on each card), board |
| Schedule | id, board, cron, actions, timezone | ids, text, list, text | yes | at most hourly |
| RuleRun | rule, card, at, result | ids, time, enum | yes | result: ok, skipped, failed; last 1,000 per board |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| AUTO-1 | When a trigger event happens and all conditions match, the rule's actions run in order within 10 s, as the rule's creator. | given rule "moved to Done → mark due complete", when a card moves to Done, then its due date is complete |
| AUTO-2 | Changes made by a rule are shown in the activity as "by automation" and can trigger other rules, at most 5 levels deep per original event. | given rules A→B→A in a loop, when started, then it stops after 5 runs and logs `loop_limit` |
| AUTO-3 | A failing action stops that run, logs `failed` with the reason and notifies the rule's creator once per hour at most. | given an action moving to a deleted list, when it runs, then the run is failed and the creator is notified |
| AUTO-4 | Card buttons run their actions on the card they are clicked on; board buttons run on cards matched by a filter (list, label, member, due). | given a board button "archive all in Done", when clicked, then every card in Done is archived |
| AUTO-5 | Scheduled commands run at their time in the board's time zone (`@specfork/teams:TEAM-13`), on cards matched by a filter. | given every Monday 09:00 "move cards in Next to Now", when Monday 09:00 comes, then those cards move |
| AUTO-6 | `due_date_reached` fires once per card for a chosen offset (at due, or N hours or days before or after). | given offset 1 day before, when the card is due tomorrow at this time, then the rule fires once |
| AUTO-7 | Only board admins create, edit or turn off rules, buttons and schedules; members use buttons. | given a member, when they create a rule, then the error is `forbidden` |
| AUTO-8 | Rules stop running when their creator leaves the board; admins see them marked "owner left" and can take them over. | given the creator removed from the board, when the trigger happens, then the rule is skipped |
| AUTO-9 | Card events (created, moved, updated, archived, commented) are sent as webhook events. | given a webhook on the board, when a card moves, then `card.moved` is delivered with from and to lists |

## Examples

- moved to Done → due complete
- loop of rules → stops after 5, `loop_limit`
- board button in Done → all Done cards archived
- creator removed → rule skipped
