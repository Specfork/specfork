# Escalation

**Status:** Draft · **Prefix:** ESC

## Purpose

Make sure every alert reaches someone who answers, and wake people the way they choose.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Policy | id, team, name, levels, repeat | ids, text, list, int | yes | repeat the whole policy 0–9 times |
| Level | policy, targets, delay_min | ids, list of user or schedule, int | yes | delay 1–60 |
| ContactMethod | user, kind, address, verified | ids, enum, text, bool | yes | kind: push, sms, voice, email |
| NotificationRule | user, urgency, delay_min, method | ids, enum, int, id | yes | urgency: high, low |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ESC-1 | A new alert notifies level 1's targets (for schedules, whoever is on call); each level not acknowledged within its delay passes the alert to the next level. | given level 1 delay 5 and no acknowledgement, when 5 minutes pass, then level 2 is paged |
| ESC-2 | After the last level, the policy repeats as many times as set, then the alert stays open and admins are told. | given repeat 1 and no answer, when the second round ends, then admins are notified |
| ESC-3 | Each person's rules decide how they are reached per urgency, for example push at once, SMS after 2 minutes, a phone call after 5. | given those rules and no acknowledgement, when 5 minutes pass, then they get a call |
| ESC-4 | High-urgency alerts follow the rules at any time; low-urgency ones only notify by push and email, and never during the person's set quiet hours. | given a low-urgency alert at 03:00 in quiet hours, when raised, then no one is woken |
| ESC-5 | Phone and SMS numbers must be verified with a code before use. | given an unverified number, when an alert fires, then it is skipped and the user warned |
| ESC-6 | Responders acknowledge or resolve by replying to the SMS, pressing a key on the call, or tapping in the app. | given "4" pressed on the call, when the menu says 4 is acknowledge, then the alert is acknowledged |
| ESC-7 | A test notification can be sent to each contact method. | given test sent to SMS, when sent, then a test message arrives |

## Examples

- no ack in 5 min → level 2
- push → SMS at 2 min → call at 5 min
- low urgency at 03:00 → no one woken
- unverified number → skipped
