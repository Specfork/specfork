---
specfork: 1
name: "@specfork/course-platform"
summary: Create and sell online courses with video and text lessons, modules released on a schedule, quizzes, progress tracking, certificates, coupons and student accounts.
license: CC-BY-4.0
tags: [education, courses, e-learning, creators, video]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Course platform

An expert turns what they know into an online course and sells it from their own school site.
Courses are built from modules and lessons (video, text, downloads, quizzes) and can be
released step by step. Students buy, learn at their own pace with progress saved, pass
quizzes, and get a certificate at the end.

Inspired by apps like Teachable, Thinkific and Kajabi.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [courses.md](specs/courses.md) | CRS | Schools, courses, modules, lessons, video, drip release |
| [learning.md](specs/learning.md) | LRN | Student view, progress, quizzes, comments, certificates |
| [selling.md](specs/selling.md) | SELL | Pricing, checkout, bundles, coupons, enrolment, student management |

Creators and students sign in with `@specfork/auth`; payments go through `@specfork/payments`.
