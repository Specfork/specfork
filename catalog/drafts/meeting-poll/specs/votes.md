# Votes

**Status:** Draft · **Prefix:** VOTE

## Purpose

Let anyone with the link answer in seconds, and show which options work best.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Participant | poll, name, email, edit_token, user | ids, text, email, text, id | yes | name 1–100 |
| Vote | participant, option, answer | ids, enum | yes | answer: yes, if_need_be, no |
| Comment | poll, author_name, text, at | ids, text, text, time | no | ≤ 2,000 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VOTE-1 | Participants enter a name (and email if required) and mark each option yes, if need be or no; unmarked options count as no. | given 5 options and 2 marked yes, when submitted, then the other 3 are no |
| VOTE-2 | Participants can change their votes later from the same browser or from a personal edit link emailed to them. | given the edit link, when opened on another device, then the votes can be changed |
| VOTE-3 | The grid shows each participant's answers and per option the count of yes and if need be; the best options (most yes, then most if need be) are highlighted. | given options with 4 yes and 3 yes + 2 if need be, when shown, then the 4-yes option is best |
| VOTE-4 | With hidden votes, participants see only their own answers; the organizer sees all. | given hidden votes, when Ben opens the poll, then he doesn't see Ana's answers |
| VOTE-5 | Signed-in participants can see their calendar's busy times next to options while voting (read only, never stored). | given a connected calendar busy Tuesday 10:00, when voting, then that option shows "busy" |
| VOTE-6 | Comments are shown on the poll; the organizer is notified of new votes and comments, grouped hourly. | given 5 votes in an hour, when notified, then one grouped notification is sent |
| VOTE-7 | After the deadline or when closed, voting and editing stop. | given a passed deadline, when someone votes, then it is refused |

## Examples

- 2 of 5 marked → rest are no
- 4 yes vs 3 yes + 2 if need be → 4 yes best
- hidden votes → only own answers
- 5 votes in an hour → one notification
