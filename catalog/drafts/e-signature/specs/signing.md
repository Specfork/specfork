# Signing

**Status:** Draft · **Prefix:** SIGN

## Purpose

Let each signer prove who they are and sign quickly on any device.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| SigningLink | recipient, token, expires_at | ids, text, time | yes | token ≥ 128 random bits |
| Signature | recipient, kind, image, adopted_at | ids, enum, image, time | yes | kind: drawn, typed, uploaded |
| Consent | recipient, accepted_at, text_version | ids, time, int | yes | consent to sign electronically |
| Reminder | envelope, first_after_days, every_days | ids, int, int | no | default 2, 2 |
| Event | recipient, kind, at, ip, user_agent | ids, enum, time, ip, text | yes | sent, opened, viewed, signed, declined, authenticated |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SIGN-1 | Signers open their link from email; with access_code or sms_code they must also enter the code the sender shared or that is texted. | given auth sms_code, when the link opens, then a code is texted and must be entered |
| SIGN-2 | Before signing, the signer accepts the consent to do business electronically; without it nothing can be filled. | given consent not accepted, when a field is clicked, then nothing happens and consent is asked |
| SIGN-3 | The signer is guided field by field ("next"); only their fields are editable; required fields must be filled before finishing. | given one required field empty, when "finish" is pressed, then it scrolls to that field |
| SIGN-4 | A signature is drawn, typed in a script font, or uploaded, and the same one fills every signature field of that signer; initials likewise. | given 3 signature fields, when one signature is adopted, then all 3 use it |
| SIGN-5 | date_signed fills with the date of finishing in the sender's chosen format. | given format DD.MM.YYYY, when finished on 5 March 2027, then it shows 05.03.2027 |
| SIGN-6 | A signer can decline with a reason, which stops the envelope and tells the sender. | given Ben declines, when done, then status is declined and the sender sees Ben's reason |
| SIGN-7 | Reminders go to recipients whose turn it is and who haven't finished, on the envelope's schedule. | given first after 2 days, every 2, when 6 days pass, then 3 reminders were sent |
| SIGN-8 | Signing works on phone screens with zoom and field-to-field navigation. | given a phone-width screen, when signing, then each field can be reached with "next" |
| SIGN-9 | A signer can hand their part to someone else if the sender allowed it, entering the new name and email. | given reassignment allowed, when Ben assigns Dee, then Dee gets the link and Ben's stops |

## Examples

- sms_code → code texted, must be entered
- one signature adopted → fills all 3 fields
- declined by Ben → declined, reason shown
- first after 2, every 2, 6 days → 3 reminders
