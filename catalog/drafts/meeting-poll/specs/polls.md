# Polls

**Status:** Draft · **Prefix:** POLL

## Purpose

Set up the options and rules of a poll and share it with one link.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Poll | id, organizer, title, location, description, timezone, kind, status, created_at | ids, text, text, text, tz or floating, enum, enum, time | yes | kind: times, all_day; status: open, closed, finalized |
| Option | poll, start, end, position | ids, time or date, time or date, index | yes | 2–100 options |
| Settings | poll, if_need_be, hide_votes, one_option_only, max_votes_per_option, deadline, require_email | ids, bool, bool, bool, int, time, bool | yes | — |
| Links | poll, participant_token, admin_token | ids, text, text | yes | ≥ 128 random bits each |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| POLL-1 | Options are dates (all-day) or date and time ranges, picked on a calendar; one time range can be copied to several days. | given 14:00–15:00 copied to Mon, Tue, Wed, when saved, then 3 options exist |
| POLL-2 | Timed polls have a time zone; each participant sees options in their own zone with the original shown on hover; floating polls show the same clock times to everyone. | given a poll in Europe/Berlin at 10:00, when viewed in New York in winter, then it shows 04:00 |
| POLL-3 | Creating a poll gives a participant link to share and an admin link (also emailed to the organizer) to manage it. | given a new poll, when created, then the organizer's email holds the admin link |
| POLL-4 | Settings: allow "if need be", hide votes from other participants, allow one option only, limit votes per option (first come), set a deadline, require an email. | given max 1 vote per option and Ana took Monday, when Ben votes yes on Monday, then it is refused |
| POLL-5 | Options can be added to an open poll; removing an option with votes asks for confirmation and tells voters. | given an option with 3 votes removed, when confirmed, then those 3 voters are notified |
| POLL-6 | Polls can be duplicated with their options moved by a chosen number of weeks. | given a poll duplicated +1 week, when done, then every option is 7 days later |

## Examples

- 14:00–15:00 to 3 days → 3 options
- Berlin 10:00 in New York (winter) → 04:00
- max 1 per option, taken → refused
- duplicate +1 week → 7 days later
