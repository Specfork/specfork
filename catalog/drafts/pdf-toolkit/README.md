---
specfork: 1
name: "@specfork/pdf-toolkit"
summary: Merge, split, reorder, rotate and compress PDF files, convert to and from office and image formats, recognise text, add watermarks and page numbers, redact, fill forms and protect them.
license: CC-BY-4.0
tags: [pdf, documents, conversion, ocr, utilities]
requires:
  "@specfork/auth": "^0.3.0"
---

# PDF toolkit

A set of single-purpose tools for PDF files, each a page with a drop zone: put files in, set a
few options, get the result. Tools can be chained (merge, then compress, then protect), files
are deleted soon after, and nothing is kept longer than the job needs.

Inspired by apps like Adobe Acrobat, Smallpdf and iLovePDF.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [jobs.md](specs/jobs.md) | JOB | Upload, processing, chaining, download, limits, file deletion |
| [pages.md](specs/pages.md) | PAGE | Merge, split, reorder, rotate, delete, extract pages |
| [convert.md](specs/convert.md) | CONV | Office and images to PDF and back, text recognition, compress |
| [edit.md](specs/edit.md) | EDIT | Watermark, page numbers, redaction, form filling, annotations, protection |

Tools work without an account; signing in with `@specfork/auth` raises limits and keeps a job history.
