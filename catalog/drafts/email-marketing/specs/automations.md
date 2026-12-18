# Automations

**Status:** Draft · **Prefix:** AUT

## Purpose

Send the right email at the right moment without anyone pressing send.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Automation | id, list, name, trigger, steps, status, re_entry | ids, text, json, list, enum, bool | yes | status: draft, active, paused |
| Trigger | kind, params | enum, json | yes | subscribed, tag_added, field_date (birthday), clicked_link, event (via API), segment_entered |
| Step | kind, params | enum, json | yes | send_email, wait (duration or until weekday/time), condition (yes/no branches), add_tag, remove_tag, update_field, webhook, exit |
| Enrollment | automation, contact, step, entered_at, next_at, status | ids, int, time, time, enum | yes | status: active, completed, exited |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| AUT-1 | A contact meeting the trigger is enrolled and moves through the steps in order; waits schedule the next step. | given "subscribed → wait 2 days → send Welcome 2", when a contact subscribes Monday, then Welcome 2 goes Wednesday |
| AUT-2 | A contact is enrolled once per automation unless re-entry is on. | given re-entry off, when a contact is tagged twice, then they are enrolled once |
| AUT-3 | Conditions split into yes and no paths by field, tag, or whether an earlier email of the automation was opened or clicked. | given "clicked email 1?", when the contact clicked, then they take the yes path |
| AUT-4 | Contacts who unsubscribe, bounce or complain leave all automations at once. | given an enrolled contact unsubscribes, when the next send is due, then nothing is sent |
| AUT-5 | Date triggers fire each year on the field's day at a chosen time in the list's time zone. | given birthday 5 March at 09:00, when 5 March 09:00 comes, then the contact enters |
| AUT-6 | API events (for example "purchased") with a contact email and properties can trigger automations and be used in conditions. | given event purchased with total 80, when a condition "total > 50" checks, then it is yes |
| AUT-7 | Pausing an automation holds contacts where they are; resuming continues them, sending overdue steps at once. | given paused for 3 days during a 1-day wait, when resumed, then the next email sends at once |
| AUT-8 | Editing an active automation applies to contacts when they reach the changed step; removed steps move contacts to the next remaining one. | given a contact waiting on a removed step, when saved, then they move to the next step |
| AUT-9 | Each automation shows per step how many contacts are there, and per email its opens and clicks. | given 40 contacts waiting at step 2, when the report loads, then step 2 shows 40 |

## Examples

- subscribe Monday + wait 2 days → Wednesday
- tagged twice, no re-entry → enrolled once
- unsubscribe mid-sequence → nothing more
- purchased total 80, total > 50 → yes path
