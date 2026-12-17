# Courses

**Status:** Draft · **Prefix:** CRS

## Purpose

Build a course from lessons and decide when students get each part.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| School | id, owner, name, domain, logo, colors | ids, text, hostname, image, palette | yes | — |
| Course | id, school, title, slug, description, cover, instructors, status | ids, text, text, rich text, image, ids, enum | yes | status: draft, published, archived |
| Module | id, course, title, position, release | ids, text, index, {kind, days or date} | yes | release kind: immediately, days_after_enrolment, on_date |
| Lesson | id, module, title, kind, content, video, duration_s, downloads, preview, position | ids, text, enum, rich text, id, int, files, bool, index | yes | kind: video, text, quiz, download, assignment |
| Video | id, school, file, renditions, captions | ids, file, list, list | no | ≤ 5 GB upload |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CRS-1 | Courses are built from modules and lessons that are reordered by drag; lessons can be duplicated or moved between modules. | given a lesson dragged to module 2, when dropped, then it is in module 2 |
| CRS-2 | Uploaded videos are converted to several qualities for adaptive streaming, get an auto-generated caption track that can be edited, and can't be downloaded from the player. | given a video uploaded, when processed, then the player switches quality by bandwidth |
| CRS-3 | Drip release unlocks a module a set number of days after the student's enrolment or on a fixed date; locked modules show when they open. | given 7 days after enrolment, when a student enrolled 5 days ago looks, then it says opens in 2 days |
| CRS-4 | Students are emailed when a dripped module unlocks. | given a module unlocking today, when it opens, then enrolled students are emailed |
| CRS-5 | Preview lessons are open to anyone on the course page, to show what the course is like. | given a preview lesson, when a visitor opens it, then it plays without enrolment |
| CRS-6 | Draft courses are visible only to the school's team; publishing makes the course page live. | given a draft course, when a visitor opens its URL, then the response is not found |
| CRS-7 | The school site has a course catalog, course pages with curriculum and instructor, and the school's domain and branding. | given 3 published courses, when the catalog loads, then 3 are listed |

## Examples

- lesson dragged → moved
- 7-day drip, enrolled 5 days ago → opens in 2 days
- preview lesson → open to visitors
- draft course URL → not found
