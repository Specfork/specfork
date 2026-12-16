# Objects

**Status:** Draft · **Prefix:** OBJ

## Purpose

What can be placed on a board and how it is moved, resized, connected and grouped.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Object | id, board, type | ids, enum | yes | sticky, text, shape, connector, frame, image, pen, link_card |
| Object | x, y, width, height | decimal | yes | x, y within ±1,000,000; width, height 1–100,000 |
| Object | rotation | decimal | yes | degrees 0–359.99, default 0 |
| Object | z | fractional index | yes | higher draws on top |
| Object | text | rich text | sticky, text, shape, frame | ≤ 6,000 chars; frame: its title |
| Object | style | map | no | fill, stroke, stroke_width 1–24, font_size 8–400, align |
| Object | shape_kind | enum | shape | rectangle, rounded, ellipse, triangle, diamond, star, arrow_block |
| Object | frame, group, locked | ids, bool | no | locked default false |
| Connector | from, to | {object?, anchor?, x?, y?} | yes | anchor: top, right, bottom, left, auto |
| Connector | line, start_cap, end_cap | enum | yes | straight, elbow, curved; none, arrow, dot |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| OBJ-1 | A board holds at most 50,000 objects; adding more is refused with `board_full`. | given 50,000 objects, when I add a sticky, then the error is `board_full` |
| OBJ-2 | Sticky notes are square by default (200 × 200), shrink their font to fit their text down to 8, then grow in height. | given a long text in a 200 × 200 sticky, when the font reaches 8, then the sticky grows taller |
| OBJ-3 | A connector attached to an object follows it when the object moves or resizes; with anchor `auto` it uses the side facing the other end. | given A connected to B at auto, when B moves from A's right to A's left, then the connector leaves A's left side |
| OBJ-4 | Deleting an object deletes connectors attached at both ends to deleted objects; a connector attached at one end keeps the free end at its last position. | given A—B connected, when A is deleted, then the connector stays with its A end fixed in place |
| OBJ-5 | An object whose centre lies inside a frame when dropped belongs to that frame; moving the frame moves its objects; deleting a frame asks whether to delete its contents too. | given a frame with 4 stickies, when I move the frame 100 right, then each sticky's x grows by 100 |
| OBJ-6 | Grouped objects select and move together; ungrouping keeps their positions. | given a group of 3, when I click one, then all 3 are selected |
| OBJ-7 | Locked objects can't be selected by editors other than to unlock; only editors unlock. | given a locked image, when an editor drags it, then it stays put |
| OBJ-8 | Bring to front sets z above the highest object; send to back below the lowest; frames always draw below objects in them. | given z order A, B, C, when I bring A to front, then the order is B, C, A |
| OBJ-9 | Align (left, centre, right, top, middle, bottom) and distribute (horizontal, vertical, even gaps) act on the selection's bounding box. | given stickies at x 0, 50, 300, when I distribute horizontally, then they sit at x 0, 150, 300 |
| OBJ-10 | Copy and paste keeps relative positions and pastes at the pointer; pasting plain text creates one sticky per line; pasting an image creates an image ≤ 25 MB. | given clipboard "a\nb", when I paste, then 2 stickies "a" and "b" appear |
| OBJ-11 | Pasting or dropping a URL creates a link card with the page title and preview image fetched from the page, or just the URL if fetching fails. | given a URL whose page can't be fetched, when I paste it, then a link card shows the URL |
| OBJ-12 | Pen strokes are stored as point lists with width and colour; the eraser removes whole strokes it touches. | given 2 strokes, when I erase across one, then 1 stroke remains |

## Examples

- distribute x 0, 50, 300 → 0, 150, 300
- frame with 4 stickies moved +100 x → each sticky x + 100
- paste "a\nb" → stickies "a", "b"
- delete A of A—B → connector kept, A end fixed
