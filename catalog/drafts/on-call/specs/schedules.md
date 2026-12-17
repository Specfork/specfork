# Schedules

**Status:** Draft · **Prefix:** SCH

## Purpose

Know at every moment who is on call, fairly shared and easy to swap.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Schedule | id, team, name, timezone, layers | ids, text, tz, list | yes | ≤ 10 layers |
| Layer | schedule, members, rotation, handoff_at, start, restrictions, position | ids, list, enum, time, time, list, index | yes | rotation: daily, weekly, custom hours; restrictions: time-of-day or day-of-week windows |
| Override | schedule, user, start, end, created_by | ids, id, time, time, id | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SCH-1 | A layer rotates through its members in order, changing at the handoff time in the schedule's time zone. | given weekly rotation Ana, Ben, Cai from Monday 09:00, when the third Monday comes, then Cai is on call |
| SCH-2 | Restrictions limit a layer to windows (for example weekdays 09:00–17:00); outside them that layer has no one. | given a weekday layer, when Saturday comes, then that layer is empty |
| SCH-3 | Higher layers win over lower ones where both have someone; the final schedule shows who is on call per moment. | given layer 2 covering nights over layer 1, when 02:00 comes, then layer 2's person is on call |
| SCH-4 | An override puts another person on call for a time span, above all layers. | given Dee overriding Ana Tuesday 18:00–22:00, when 19:00 Tuesday comes, then Dee is on call |
| SCH-5 | Handoffs follow the schedule's time zone through daylight saving changes, so a 09:00 handoff stays at 09:00 local time. | given a handoff on the day clocks change, when it comes, then it happens at 09:00 local |
| SCH-6 | People see their upcoming shifts and can subscribe to them as a calendar feed. | given Ana's calendar feed, when read, then it lists her next shifts |
| SCH-7 | Gaps (moments with no one on call) are highlighted and reported to admins. | given a gap on Sunday 03:00–05:00, when the schedule is saved, then the gap is shown |
| SCH-8 | People about to go on call are notified 1 hour before their shift starts. | given Ben's shift at 09:00, when 08:00 comes, then Ben is notified |

## Examples

- third Monday → Cai
- weekday layer on Saturday → empty
- Dee override at 19:00 → Dee
- gap → highlighted
