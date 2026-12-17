---
specfork: 1
name: "@specfork/classroom"
summary: Teachers run classes online with rosters by join code, announcements, assignments with due dates and materials, student submissions, grading with rubrics and feedback, and a gradebook.
license: CC-BY-4.0
tags: [education, classroom, assignments, grading, schools]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Classroom

A teacher creates a class, and students join with a code. The class stream carries
announcements; assignments come with instructions, files and due dates; students hand in their
work, and the teacher grades it with a rubric and comments, returning it with feedback. The
gradebook adds it all up, and guardians can get summaries.

Inspired by apps like Google Classroom and Schoology.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [classes.md](specs/classes.md) | CLS | Classes, join codes, co-teachers, stream, topics, guardians |
| [assignments.md](specs/assignments.md) | ASG | Assignments, materials, due dates, submissions, late work, quizzes |
| [grading.md](specs/grading.md) | GRD | Rubrics, grades, private comments, returning work, gradebook, export |

Teachers, students and guardians sign in with `@specfork/auth`.
