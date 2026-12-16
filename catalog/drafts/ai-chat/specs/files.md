# Files

**Status:** Draft · **Prefix:** FILE

## Purpose

Images and documents in a chat, reusable knowledge collections, and answers that cite them.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| File | id, owner, name, mime, size | ids, text, int | yes | images ≤ 20 MB; documents ≤ 50 MB |
| File | kind | enum | yes | image (png, jpeg, webp, gif), document (pdf, docx, txt, md, csv) |
| File | text | text | documents | extracted plain text |
| Chunk | id, file, index, text, embedding | ids, int, text, vector | yes | ≈ 800 tokens, 100-token overlap |
| Collection | id, team, name, files | ids, text, list | yes | name 1–60; ≤ 500 files |
| Settings | embedding_model | model id | no | needed for retrieval |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FILE-1 | Files over the limit or of another type are refused with `file_too_large` or `unsupported_type`. | given a 25 MB png, when I attach it, then the error is `file_too_large` |
| FILE-2 | Images go to the model only if it accepts images ([MDL](models.md) `inputs`); else sending is refused with `model_no_images`. | given a text-only model, when I send an image, then the error is `model_no_images` |
| FILE-3 | A document's text is extracted on upload; a document with no extractable text (scanned PDF) is refused with `no_text`. | given a scanned PDF without a text layer, when I attach it, then the error is `no_text` |
| FILE-4 | If all attached documents' text fits in half the model's context, it is sent in full before the user's message, each part headed by its file name. | given a 2,000-token document and a 128,000-token model, when I ask, then the full text is sent |
| FILE-5 | Otherwise the text is split into chunks, the 5 chunks most similar to the question (by `embedding_model`) are sent, and without an `embedding_model` the send is refused with `retrieval_unavailable`. | given a 300-page document, when I ask a question, then 5 chunks are sent with the question |
| FILE-6 | Retrieved chunks are numbered [1]..[5]; the reply's citations show the file name and chunk index, and open the passage. | given a reply citing [2], when I open [2], then I see the file name and that chunk's text |
| FILE-7 | A collection is shared within the team; attaching it to a chat or assistant retrieves from all its files per FILE-5. | given a collection of 3 manuals on assistant A, when I ask A, then chunks may come from any of the 3 |
| FILE-8 | Team members add files to collections; only the file's uploader or an admin removes it; removing deletes its chunks. | given Ben's file in a collection, when Ana (member) removes it, then the error is `forbidden` |
| FILE-9 | Files attached only to chats are deleted with the last chat that uses them. | given file F only in chat C, when C is deleted, then F no longer exists |

## Examples

- 25 MB png → `file_too_large`
- image to text-only model → `model_no_images`
- 2,000-token doc, 128k model → full text sent
- 300-page doc → 5 best chunks [1]..[5]
