# Classes

**Status:** Draft · **Prefix:** CLS

## Purpose

Bring a teacher and their students into one space and keep everyone informed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Class | id, name, section, subject, room, owner, co_teachers, join_code, join_enabled, archived | ids, text, text, text, text, id, ids, text, bool, bool | yes | join code 7 characters; ≤ 1,000 students |
| Enrolment | class, student, joined_at | ids, time | yes | — |
| Post | class, author, kind, body, attachments, topic, scheduled_at | ids, id, enum, rich text, list, id, time | yes | kind: announcement, material, question |
| Guardian | student, email, summary | ids, email, enum | no | summary: none, daily, weekly |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CLS-1 | Students join with the class code or an invite link; the teacher can turn joining off and reset the code. | given joining off, when a student enters the code, then it is refused |
| CLS-2 | Teachers and co-teachers post announcements and materials to the stream, now or scheduled, for the whole class or chosen students. | given an announcement for 3 students, when posted, then only they see it |
| CLS-3 | The teacher decides whether students can post, comment, or only read on the stream. | given students can only comment, when a student posts, then it is refused |
| CLS-4 | Topics group assignments and materials on the classwork page. | given topic "Unit 1", when classwork opens, then its items are grouped |
| CLS-5 | Guardians invited by email get daily or weekly summaries of missing and upcoming work, and announcements. | given a weekly summary, when the week ends, then the guardian gets one email |
| CLS-6 | Archived classes are read-only for everyone and leave the main list. | given an archived class, when a student submits, then it is refused |

## Examples

- joining off → refused
- announcement for 3 → only they see it
- comment-only students → posting refused
- weekly guardian summary → one email
