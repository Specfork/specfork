# Envelopes

**Status:** Draft · **Prefix:** ENV

## Purpose

Prepare what must be signed, by whom, where and in what order.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Envelope | id, team, sender, title, message, status, expires_at | ids, text, text, enum, time | yes | status: draft, sent, completed, declined, voided, expired; expiry default 120 days |
| Document | envelope, file, pages, position | ids, PDF, int, index | yes | uploads converted to PDF; ≤ 25 MB each, ≤ 10 per envelope |
| Recipient | id, envelope, name, email, role, order, auth | ids, text, email, enum, int, enum | yes | role: signer, approver, cc; auth: email, access_code, sms_code |
| Field | id, recipient, document, page, x, y, w, h, kind, required, label | ids, int, numbers, enum, bool, text | yes | kind: signature, initials, date_signed, name, email, text, checkbox, dropdown, radio, attachment |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ENV-1 | Office files and images are converted to PDF on upload; the sender sees the pages to place fields on. | given a word-processing file, when uploaded, then it shows as PDF pages |
| ENV-2 | Each field belongs to one recipient and is colored by recipient; signers must have at least one signature field. | given a signer without fields, when sending, then the error is `signer_without_signature` |
| ENV-3 | Routing order: recipients with the same order number get it at once; the next number gets it only when all before have finished. | given Ana (1), Ben (2), Cai (2), when Ana signs, then Ben and Cai both get it |
| ENV-4 | Text fields can be validated as number, date, email or a pattern, and fields can be shown only when a checkbox or dropdown has a value. | given a text field shown when "Other" is picked, when Other isn't picked, then the field is hidden and not required |
| ENV-5 | Sending locks the documents and fields; the sender can still correct recipients who haven't acted yet (name, email) and resend. | given Ben's email mistyped and Ben hasn't signed, when corrected, then the link goes to the new address and the old one stops working |
| ENV-6 | Voiding a sent envelope with a reason stops it; everyone who received it is told. | given a voided envelope, when Ben opens his link, then he sees it was voided with the reason |
| ENV-7 | Envelopes not completed by expires_at become `expired`; the sender is warned 3 days before. | given an envelope expiring in 3 days, when the check runs, then the sender is warned |
| ENV-8 | Cc recipients get the completed document but don't act. | given a cc, when the envelope completes, then they get the PDF |

## Examples

- Ana (1), Ben (2), Cai (2) → Ana, then Ben and Cai together
- signer without fields → `signer_without_signature`
- mistyped email corrected → old link stops
- voided → recipients told
