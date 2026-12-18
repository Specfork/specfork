# Publishing

**Status:** Draft · **Prefix:** PUB

## Purpose

Get the form to respondents, close it at the right time, and pass responses on.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Link | form, slug | ids, text | yes | slug `[a-z0-9-]{4,60}`, unique |
| Embed | form, kind | ids, enum | no | inline, popup, slider, full_page |
| Closing | form, max_responses, close_at, closed_message | ids, int, time, text | no | — |
| Access | form, password_hash, require_sign_in | ids, hash, bool | no | — |
| EmailAlert | form, recipients, on | ids, list of emails, enum | no | on: every_response, daily_digest |
| Autoresponder | form, email_field, subject, body | ids, field key, text, text | no | body may pipe answers |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PUB-1 | Publishing gives the form a public link; a draft form's link answers "This form is not published yet". | given a draft form, when its link opens, then the not-published message shows |
| PUB-2 | An embed snippet shows the form inside another page in the chosen style; it resizes to its content and passes the page's query parameters to hidden fields. | given an inline embed on a page with ?source=x, when submitted, then source = x is stored |
| PUB-3 | A form closes when it reaches max_responses or close_at, or when closed by hand, and then shows the closed message. | given max 100 and 100 complete responses, when the link opens, then the closed message shows |
| PUB-4 | A password, if set, is asked before the form shows; sign-in, if required, uses `@specfork/auth` and stores the respondent's user id. | given a password, when a wrong one is entered, then the form doesn't show |
| PUB-5 | Email alerts go to the listed addresses on every complete response (with the answers) or as one daily digest. | given daily digest and 12 responses, when the digest runs, then one email lists 12 responses |
| PUB-6 | The autoresponder emails the address given in a chosen email field, at most once per response. | given an email field answered "a@b.co", when submitted, then one email goes to a@b.co |
| PUB-7 | Every complete response is sent as a `response.completed` webhook event with answers keyed by field key; partial and spam ones aren't. | given a spam response, when stored, then no webhook is sent |
| PUB-8 | Responses can be synced row by row to a table in another tool through a connector the team sets up; a failed sync retries per `@specfork/webhooks` and shows on the form. | given the target down, when a response arrives, then the sync shows as failing and retries |
| PUB-9 | A QR code of the link can be downloaded as PNG or SVG. | given a published form, when the QR is downloaded as SVG, then it encodes the form link |

## Examples

- draft form link → "not published yet"
- 100 of max 100 → closed message
- daily digest of 12 → one email
- spam response → no webhook
