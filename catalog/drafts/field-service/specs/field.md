# Field

**Status:** Draft · **Prefix:** FLD

## Purpose

Give technicians everything for the job on their phone and capture proof of the work.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Checklist | job or visit, items | ids, list of {text, kind, required, answer} | no | kind: check, text, number, photo |
| Photo | visit, file, caption, before_after | ids, image, text, enum | no | — |
| TimeEntry | visit, technician, start, end | ids, id, time, time | yes | — |
| Signature | visit, signer_name, image, at | ids, text, image, time | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FLD-1 | Technicians see today's visits in order with address, map link, client notes, access notes and job lines. | given 4 visits today, when the app opens, then 4 show in order |
| FLD-2 | Starting and finishing a visit records time; time can also be started and stopped by hand. | given start at 10:00 and finish at 11:30, when saved, then 1.5 h is recorded |
| FLD-3 | Visits with required checklist items can't be completed until those are answered. | given a required photo item empty, when finishing, then it is refused |
| FLD-4 | Photos are tagged before or after and attached to the visit; the client sees them on their page if shared. | given 2 after photos shared, when the client opens the visit, then 2 photos show |
| FLD-5 | The client signs on the phone to confirm the work; the signature is stored with the visit. | given a signature, when saved, then it is on the visit with the time |
| FLD-6 | The app works offline; checklists, photos, times and signatures upload when online. | given offline at a basement job, when back online, then everything uploads |
| FLD-7 | Technicians add extra work or parts to the job's lines on site, if allowed, and they flow to the invoice. | given a part added on site, when the invoice is made, then it includes the part |

## Examples

- 4 visits → 4 in order
- 10:00–11:30 → 1.5 h
- required photo missing → can't finish
- offline → uploads later
