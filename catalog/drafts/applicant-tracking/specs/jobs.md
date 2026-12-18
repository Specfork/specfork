# Jobs

**Status:** Draft · **Prefix:** JOB

## Purpose

Open a job, publish it where candidates look, and take applications.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Job | id, team, title, department, location, remote, employment_type, description, salary_range, status | ids, text, text, text, enum, enum, rich text, range, enum | yes | status: draft, open, paused, closed |
| HiringTeam | job, user, role | ids, enum | yes | role: hiring_manager, recruiter, interviewer, coordinator |
| ApplicationForm | job, questions | ids, list of {label, type, required, knockout} | yes | CV and email always asked |
| Posting | job, channel, url, posted_at | ids, enum, url, time | no | channel: careers page, job board feed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| JOB-1 | Open jobs appear on the careers page, filterable by department, location and remote; paused and closed jobs don't. | given a paused job, when the careers page loads, then it isn't listed |
| JOB-2 | The careers page and each job page carry structured job posting data so search engines show them, and a feed for job boards. | given an open job, when its page is fetched, then it includes job posting data with the title and location |
| JOB-3 | Applying needs a name, email and CV (PDF or document, ≤ 10 MB) and the job's questions; required questions must be answered. | given a missing required answer, when submitted, then the form shows the error |
| JOB-4 | Knockout questions (for example "Do you have a work permit?") move a failing applicant straight to rejected with a polite email after 2 days. | given a "no" to a knockout question, when applied, then the application is rejected and an email is scheduled |
| JOB-5 | A CV is read into fields (name, email, phone, past roles, education) for the recruiter to check. | given a CV, when uploaded, then the candidate's phone is filled from it |
| JOB-6 | Only the hiring team and admins see a job's candidates; interviewers see only candidates they interview. | given an interviewer, when they open the job, then only their candidates are listed |
| JOB-7 | Closing a job asks what to do with open applications (reject with email, keep in talent pool). | given 12 open applications, when closed with reject, then 12 rejection emails are scheduled |

## Examples

- paused job → not on careers page
- knockout "no" → rejected, email later
- CV → phone filled
- closed with 12 open → 12 rejections
