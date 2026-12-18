# Campaigns

**Status:** Draft · **Prefix:** CMP

## Purpose

Design an email once and send it to the right segment at the right time.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Template | id, team, name, design | ids, text, json | yes | blocks: text, image, button, columns, divider, social, footer |
| Campaign | id, list, segment, subject, preview_text, from, design, status, send_at | ids, text, text, text, json, enum, time | yes | status: draft, scheduled, sending, sent, cancelled |
| Variant | campaign, subject or design, share, winner_metric | ids, text or json, percent, enum | no | A/B: 2–4 variants; metric: opens, clicks |
| MergeTag | key, fallback | field key, text | no | written `{{field}}` or `{{field\|fallback}}` |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CMP-1 | The drag-and-drop editor builds responsive emails that stack columns on narrow screens and include a required footer with the sender's postal address and an unsubscribe link. | given a campaign without a footer, when sending is tried, then the error is `footer_required` |
| CMP-2 | `{{field}}` merges a contact field; `{{field\|fallback}}` uses the fallback when it is empty. | given name empty and "Hi {{name\|there}}", when sent, then it reads "Hi there" |
| CMP-3 | A test send goes to up to 10 addresses, marked "[Test]", and isn't counted. | given a test to 2 addresses, when sent, then reports show 0 sends |
| CMP-4 | A campaign goes to subscribed contacts of the list (or segment) at send time; contacts added after it started don't get it. | given a contact subscribing during sending, when sending ends, then they didn't get it |
| CMP-5 | Scheduled campaigns send at their time; "send in recipient's time zone" sends at that local time for each contact whose zone is known. | given 09:00 local and contacts in Berlin and New York, when sent, then each gets it at 09:00 their time |
| CMP-6 | An A/B test sends variants to a share of the audience, waits the set time, then sends the winner (by opens or clicks) to the rest. | given 20 % test, 4 hours, by clicks, when 4 hours pass, then the variant with more clicks goes to the other 80 % |
| CMP-7 | A sending campaign can be paused or cancelled; those already sent stay sent. | given 5,000 of 10,000 sent, when cancelled, then the other 5,000 aren't sent |
| CMP-8 | Every campaign has a web version link and can be listed in a public archive page if chosen. | given archive on, when the archive opens, then the campaign is listed |

## Examples

- no footer → `footer_required`
- "Hi {{name|there}}" with no name → "Hi there"
- 09:00 local → Berlin and New York each at 09:00
- cancel at 5,000 of 10,000 → rest not sent
