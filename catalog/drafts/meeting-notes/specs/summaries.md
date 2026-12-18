# Summaries

**Status:** Draft · **Prefix:** SUM

## Purpose

Say what the meeting decided and who does what, and make every meeting answerable.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Summary | meeting, overview, topics, decisions, action_items, template | ids, text, list, list, list, id | yes | — |
| ActionItem | meeting, text, owner, due, done, source_ms | ids, text, id, date, bool, int | yes | — |
| Template | team, name, sections | ids, text, list | no | for example sales call, stand-up, interview |
| Share | meeting, principal, role | ids, user or team or link, enum | yes | role: view, edit |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SUM-1 | A summary is written from the transcript with an overview, topics with times, decisions and action items, following the chosen template's sections. | given template stand-up, when summarised, then sections yesterday, today and blockers are filled |
| SUM-2 | Every action item and decision links to the moment in the transcript it came from. | given an action item, when clicked, then the transcript jumps to its source |
| SUM-3 | Action items get an owner when a speaker commits to it ("I'll send the deck"), and can be edited, checked off or sent to a task tool. | given Ana said "I'll send the deck", when summarised, then the item's owner is Ana |
| SUM-4 | After the meeting, attendees with accounts get the summary by email, if the owner turned it on. | given auto-send on and 4 attendees, when the summary is ready, then 4 emails are sent |
| SUM-5 | Users ask questions in plain language across meetings they can see, and get answers that cite meetings and moments. | given "what did we decide about pricing?", when asked, then the answer cites the meeting and time |
| SUM-6 | Meetings are private to the owner by default and shared with people, the team or a link; viewers of a shared meeting can't see others the owner didn't share. | given a meeting shared with Ben, when Ben asks a question across meetings, then only meetings shared with him are used |

## Examples

- stand-up template → three sections filled
- "I'll send the deck" by Ana → owner Ana
- auto-send, 4 attendees → 4 emails
- question → answer with cited moments
