# Feedback

**Status:** Draft · **Prefix:** FBK

## Purpose

Let viewers answer at the exact moment, and show the creator whether the video landed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Comment | id, video, author, at_ms, text, parent, resolved | ids, int, text, id, bool | yes | ≤ 5,000 chars; guests give a name |
| Reaction | video, author, at_ms, emoji | ids, int, text | yes | — |
| View | video, viewer, started_at, watched_ms, percent, device | ids, id or anonymous, time, int, 0–100, text | yes | one per viewer per day |
| CallToAction | video, label, url | ids, text, url | no | shown at the end |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FBK-1 | Comments and reactions carry the time in the video; markers show on the timeline and clicking one jumps there. | given a comment at 1:30, when its marker is clicked, then playback jumps to 1:30 |
| FBK-2 | The creator is notified of comments and reactions, grouped, and replies notify the thread. | given 5 reactions in a minute, when notified, then one grouped notification shows |
| FBK-3 | Signed-in viewers are listed by name with how much they watched; anonymous views are counted. | given Ana watched 80 %, when insights open, then Ana shows 80 % |
| FBK-4 | Views are counted once per viewer per day after 5 s of playback. | given a viewer replays 3 times today, when counted, then views grows by 1 |
| FBK-5 | A drop-off chart shows the share of viewers still watching at each point. | given 10 viewers and 5 past the middle, when shown, then the middle reads 50 % |
| FBK-6 | The owner can turn off comments, reactions or viewer names (show counts only). | given viewer names off, when insights open, then only counts show |
| FBK-7 | A call-to-action button shows at the end of the video, and clicks on it are counted. | given a CTA "Book a call", when 3 viewers click, then the count shows 3 |

## Examples

- comment at 1:30 → marker jumps to 1:30
- 3 replays today → 1 view
- 5 of 10 past the middle → 50 %
- CTA clicked 3 times → 3
