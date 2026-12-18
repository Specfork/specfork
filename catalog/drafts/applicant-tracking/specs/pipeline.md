# Pipeline

**Status:** Draft · **Prefix:** PIPE

## Purpose

Track every candidate through hiring, keep the conversation in one place, and respect their data.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Candidate | id, team, name, email, phone, links, cv, tags, source, consent_until | ids, text, email, text, list, file, list, enum, date | yes | source: careers page, referral, job board, sourced, agency |
| Application | id, candidate, job, stage, status, applied_at, rejected_reason | ids, id, id, id, enum, time, enum | yes | status: active, rejected, hired, withdrawn |
| Stage | job, name, kind, position | ids, text, enum, index | yes | kind: review, screen, interview, offer, hired |
| Message | candidate, direction, subject, body, at | ids, enum, text, text, time | no | emails in and out |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PIPE-1 | Each job shows a board of stages with application cards; dragging a card moves it and records who moved it and when. | given an application dragged to Interview, when dropped, then its stage is Interview and the move is logged |
| PIPE-2 | A candidate applying twice (same email) is one candidate with two applications; duplicates found by phone or name are suggested for merging. | given the same email applying to two jobs, when stored, then one candidate has two applications |
| PIPE-3 | Rejecting asks for a reason and an email template; the email can be sent at once or after a delay. | given reject with a 2-day delay, when saved, then the email is sent 2 days later |
| PIPE-4 | Emails to and from candidates are kept on their profile; replies to recruiter emails are matched back. | given a candidate replies, when received, then the reply is on their profile |
| PIPE-5 | Search finds candidates by name, email, tags, CV text and past applications. | given "forklift licence" in a CV, when searched, then the candidate is found |
| PIPE-6 | Candidates are kept until consent_until (default 6 months after their last application ends); before that they are asked to extend, and otherwise anonymised. | given consent ending tomorrow without renewal, when it ends, then the candidate is anonymised |
| PIPE-7 | Reports show applications per source, time in each stage, and time to hire per job. | given 10 hires, when reported, then the average time to hire shows |
| PIPE-8 | Employees submit referrals with a CV; the referrer sees the status of their referral but not the evaluations. | given Ana referred Ben, when Ana looks, then she sees Ben's stage only |

## Examples

- dragged to Interview → logged
- same email, two jobs → one candidate
- reject with 2-day delay → email later
- consent ends → anonymised
