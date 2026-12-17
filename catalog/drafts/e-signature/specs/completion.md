# Completion

**Status:** Draft · **Prefix:** DONE

## Purpose

Produce a final document anyone can trust and check later.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Completed | envelope, file, hash, completed_at | ids, PDF, hex, time | yes | — |
| Certificate | envelope, events, file | ids, list, PDF | yes | appended to or alongside the PDF |
| Retention | team, days | ids, int | yes | default forever; 0 = delete after all got their copy |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DONE-1 | When the last signer finishes, the fields are flattened into the PDF and the file is sealed with a digital signature of the platform, so any later change shows as invalid in PDF readers. | given a completed PDF edited elsewhere, when opened, then the reader shows the signature as invalid |
| DONE-2 | The certificate lists every recipient with email, auth method, IP, device and times of sending, opening, viewing, signing, and the document hash. | given a completed envelope, when the certificate opens, then each signer's signed time and IP are listed |
| DONE-3 | All recipients and the sender get the completed PDF and certificate by email (as attachment or link by size). | given completion, when done, then each recipient gets one email with the documents |
| DONE-4 | Anyone can upload a PDF to a verify page to check it was completed on the platform and unchanged, by its hash. | given an unchanged completed PDF, when verified, then the page shows its envelope and signers |
| DONE-5 | The envelope list shows status and who it is waiting for, and filters by status, sender and date. | given an envelope waiting for Ben, when listed, then it shows "waiting for Ben" |
| DONE-6 | Envelope events (sent, viewed, signed, completed, declined, voided) go out as webhook events. | given completion, when done, then `envelope.completed` is delivered |
| DONE-7 | Retention deletes completed documents after the team's days; the audit trail stays without the document content. | given retention 365 days, when a completed envelope is 366 days old, then its PDF is deleted and the trail kept |

## Examples

- completed PDF edited → signature invalid
- certificate → each signer's time and IP
- unchanged PDF on verify page → its envelope shown
- retention 365, day 366 → PDF gone, trail kept
