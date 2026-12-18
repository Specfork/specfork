---
specfork: 1
name: "@specfork/applicant-tracking"
summary: Post jobs on a careers page, collect applications, move candidates through hiring stages, schedule interviews, gather scorecards from interviewers, and send offers, with candidate privacy built in.
license: CC-BY-4.0
tags: [hr, recruiting, hiring, jobs, ats]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/privacy": "^0.1.0"
---

# Applicant tracking

A company hires in a structured way. Recruiters publish jobs on a careers page and job
boards, candidates apply with a CV, and every application moves through stages from review to
hire. Interviews are scheduled with the panel, each interviewer fills in a scorecard, and the
hiring team decides and sends an offer. Candidates' data is kept only as long as allowed.

Inspired by apps like Greenhouse, Lever and Workable.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [jobs.md](specs/jobs.md) | JOB | Jobs, hiring team, careers page, application forms, job boards |
| [pipeline.md](specs/pipeline.md) | PIPE | Candidates, applications, stages, emails, duplicates, search |
| [interviews.md](specs/interviews.md) | INT | Interview plans, scheduling, scorecards, decisions, offers |

A company is a team (`@specfork/teams`); candidates' rights follow `@specfork/privacy`.
