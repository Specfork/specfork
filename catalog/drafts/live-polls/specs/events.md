# Events

**Status:** Draft · **Prefix:** EVT

## Purpose

Let an audience join in seconds and follow what the presenter shows.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Event | id, owner, name, code, starts_at, ends_at, settings, collaborators | ids, text, text, time, time, json, list | yes | code 6–8 characters, unique while active; ≤ 10,000 participants |
| Participant | event, device_id, name, joined_at | ids, text, text, time | yes | anonymous unless names are required |
| Screen | event, showing | ids, poll or questions or splash | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EVT-1 | Joining needs only the code (or a link or QR code with it) and works in a phone browser without installing anything. | given the code typed on the join page, when submitted, then the participant sees the event |
| EVT-2 | Events with "names required" ask for a name; otherwise people take part anonymously, and the presenter can't see who voted what. | given anonymous mode, when results are exported, then they have no names |
| EVT-3 | The presenter screen shows the join code and QR code, then whatever the presenter chooses: the active poll's results or the top questions. | given the presenter switches to Q&A, when switched, then the big screen shows the questions |
| EVT-4 | Participants' phones show what is active right now; the presenter can let them browse all open polls instead. | given one active poll, when a participant joins late, then they see that poll |
| EVT-5 | Collaborators (co-presenters, moderators) can be invited to an event with their own role. | given a moderator invited, when they open the event, then they see the moderation queue |
| EVT-6 | Events end at ends_at or by hand; after that, voting and questions close and results stay viewable to the owner. | given an ended event, when a participant votes, then it is refused |

## Examples

- code typed → event shown
- anonymous → no names in export
- switch to Q&A → big screen shows questions
- ended → voting refused
