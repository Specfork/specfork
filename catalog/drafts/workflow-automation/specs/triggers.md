# Triggers

**Status:** Draft · **Prefix:** TRG

## Purpose

What starts a run: a webhook call, a schedule, a new item in an app, or a person.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Trigger | type | enum | yes | webhook, schedule, poll, manual |
| Webhook | path_token | text | webhook | ≥ 128 random bits; URL `/hooks/<token>` |
| Webhook | methods | set | webhook | default POST |
| Schedule | cron | text | schedule | 5 fields: minute hour day month weekday |
| Schedule | time_zone | IANA zone | schedule | default the team's (`@specfork/teams:TEAM-13`) |
| Poll | connection, operation, every_minutes | ids, int | poll | every_minutes 1–1,440, default 15 |
| Poll | seen_ids | set of text | poll | last 10,000 item ids |
| Manual | sample_input | json | no | ≤ 100 KB |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TRG-1 | A webhook call to an enabled workflow starts a run with data `{method, headers, query, body}`; a JSON body is parsed, a form body becomes key/value, anything else is text. | given POST `{"a":1}`, when it arrives, then the run's trigger data has body.a = 1 |
| TRG-2 | The webhook answers 200 with `{run_id}` as soon as the run is queued; bodies over 5 MB get 413 and no run. | given a 6 MB body, when it is posted, then the response is 413 and no run exists |
| TRG-3 | A call to a disabled workflow, an unknown token or a method not in `methods` gets 404 and starts nothing. | given a disabled workflow, when its URL is called, then the response is 404 |
| TRG-4 | A schedule fires at every minute matching its cron in its time zone; minutes skipped by a daylight-saving change don't fire, repeated hours fire once. | given cron `30 2 * * *` in Europe/Berlin, when clocks jump from 02:00 to 03:00, then no run starts that day |
| TRG-5 | Schedules fire at most once per minute; a fire missed while the system was down for under 1 hour runs once on recovery, older ones are skipped. | given a 09:00 fire missed by a 20-minute outage, when the system recovers at 09:20, then one run starts |
| TRG-6 | A poll trigger calls its operation every `every_minutes`; items whose id is not in `seen_ids` start one run each, oldest first, and are added to `seen_ids`. | given seen ids {1, 2}, when a poll returns 1, 2, 3, then one run starts for item 3 |
| TRG-7 | The first poll after publishing records the ids it sees and starts no runs. | given a newly published poll trigger, when the first poll returns 5 items, then no run starts |
| TRG-8 | A poll returning more than 100 new items starts runs for the 100 oldest and the rest on following polls. | given 150 new items, when one poll runs, then 100 runs start |
| TRG-9 | A manual run uses the entered input, or `sample_input`, as trigger data, and works on a disabled workflow for testing. | given a disabled workflow, when I run it manually with `{"x":1}`, then a run starts with trigger data `{"x":1}` |
| TRG-10 | Polling stops after 10 failed polls in a row and the workflow owner is notified (`@specfork/notifications`, type `trigger_failing`). | given 10 failing polls in a row, when the 10th fails, then polling stops and the owner gets one notification |

## Examples

- POST {"a":1} → run with body.a = 1, response 200 {run_id}
- disabled workflow, URL called → 404
- seen {1,2}, poll returns [1,2,3] → 1 run (item 3)
- first poll after publish returns 5 items → 0 runs
