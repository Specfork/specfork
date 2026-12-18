# Interviews

**Status:** Draft · **Prefix:** INT

## Purpose

Run fair, consistent interviews and decide on evidence.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| InterviewPlan | job, stage, interviews | ids, list of {name, duration_min, interviewers, scorecard} | yes | — |
| Interview | id, application, name, start, end, interviewers, location or link, status | ids, text, time, time, list, text, enum | yes | status: scheduled, done, cancelled, no_show |
| Scorecard | interview, interviewer, ratings, notes, recommendation, submitted_at | ids, id, map attribute→1–4, text, enum, time | yes | recommendation: strong_no, no, yes, strong_yes |
| Offer | application, salary, start_date, document, status, approvals | ids, Money, date, file, enum, list | no | status: draft, approved, sent, accepted, declined |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| INT-1 | Scheduling shows interviewers' free times from their calendars and proposes slots; candidates can also pick from offered slots by link. | given 3 slots offered, when the candidate picks one, then calendar invites go to all |
| INT-2 | Interviewers get an invite with the candidate's CV and the scorecard to fill in. | given an interview tomorrow, when scheduled, then the interviewer's invite links the scorecard |
| INT-3 | An interviewer can't see others' scorecards for that candidate until they submit their own. | given Ana hasn't submitted, when she opens the candidate, then others' scores are hidden |
| INT-4 | Interviewers are reminded 1 hour after an interview ends if their scorecard is missing, and daily after that. | given no scorecard 1 hour after, when the hour passes, then a reminder is sent |
| INT-5 | The candidate page summarises scorecards: ratings per attribute and recommendations per interviewer. | given 3 scorecards, when shown, then each attribute shows 3 ratings |
| INT-6 | Offers are drafted from a template, need the approvals set for the job, and are sent for e-signature or as a document. | given 2 approvers, when only 1 approved, then the offer can't be sent |
| INT-7 | Marking an offer accepted moves the application to hired and can close the job when all openings are filled. | given 1 opening and an accepted offer, when saved, then the job closes |

## Examples

- candidate picks slot → invites to all
- Ana not submitted → others hidden
- 1 of 2 approvals → can't send
- accepted, 1 opening → job closes
