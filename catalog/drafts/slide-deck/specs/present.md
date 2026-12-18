# Present

**Status:** Draft · **Prefix:** PRES

## Purpose

Present confidently: slides for the audience, notes and time for the speaker.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Session | deck, presenter, started_at, current_slide, step | ids, id, time, int, int | yes | — |
| AudienceLink | session, token, enabled | ids, text, bool | no | follows the presenter's slide |
| Question | session, author_name, text, upvotes, at | ids, text, text, int, time | no | audience Q&A |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PRES-1 | Present mode shows slides full screen; arrow keys, space, clicks and a remote move forward and back through animation steps and slides. | given the right arrow, when pressed on the last step of slide 3, then slide 4 shows |
| PRES-2 | The presenter view on a second screen shows the current and next slide, speaker notes, elapsed time and the clock. | given two screens, when presenting, then the audience screen shows only the slide |
| PRES-3 | Typing a slide number and Enter jumps to that slide; B blacks out the screen. | given "7" and Enter, when presenting, then slide 7 shows |
| PRES-4 | An audience link lets viewers follow the presenter's current slide on their own device in real time, without editing access. | given an audience link, when the presenter moves to slide 5, then viewers see slide 5 within 1 s |
| PRES-5 | Audience members can ask questions through the link; others upvote; the presenter sees them sorted by votes. | given 3 questions with 1, 5 and 2 votes, when shown, then the order is 5, 2, 1 |
| PRES-6 | Videos on slides play in present mode on click or automatically, as set per video. | given autoplay on, when the slide shows, then the video starts |
| PRES-7 | A rehearse mode times each slide and saves the timings for automatic advance. | given slide 1 rehearsed for 40 s, when auto-advance runs, then slide 1 shows 40 s |

## Examples

- right arrow on last step → next slide
- "7" Enter → slide 7
- audience link follows to slide 5 in ≤ 1 s
- questions by votes → 5, 2, 1
