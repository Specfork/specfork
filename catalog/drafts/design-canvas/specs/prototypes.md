# Prototypes

**Status:** Draft · **Prefix:** PROTO

## Purpose

Link frames into a clickable flow and present it like a running app.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Interaction | layer, trigger, action, destination | ids, enum, enum, id | yes | trigger: click, hover, press, drag, after_delay, key; action: navigate, back, overlay, close_overlay, scroll_to, open_url |
| Interaction | delay_ms, key | int, text | per trigger | delay 0–60,000 |
| Transition | kind, duration_ms, easing | enum, int, enum | no | instant, dissolve, slide, push, smart_animate; duration 0–5,000 |
| Flow | page, name, start_frame | ids, text, id | yes | ≤ 50 per page |
| Overlay | position, close_on_outside, background | enum, bool, color | overlay | position: center, top, bottom, manual |
| Device | flow, frame_size, scroll | text, enum | no | scroll on overflowing frames: vertical, horizontal, both |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PROTO-1 | A layer's interaction runs on its trigger; a click on a nested layer runs its own interaction first and none of its parents'. | given a button with navigate and a parent card with navigate, when the button is clicked, then only the button's runs |
| PROTO-2 | `navigate` replaces the screen with the destination frame and keeps a history; `back` returns to the previous one. | given Home → Detail, when back runs, then Home shows |
| PROTO-3 | `after_delay` fires once the frame has shown for the delay, unless the user navigated away. | given a 2,000 ms delay, when the user leaves after 1 s, then it doesn't fire |
| PROTO-4 | `smart_animate` matches layers by name between the two frames and animates position, size, rotation, opacity and fill; unmatched layers fade. | given a layer named Card at y 0 and y 200, when navigating with smart animate, then it moves from 0 to 200 |
| PROTO-5 | Overlays open over the current screen at their position; with `close_on_outside`, a click outside closes them. | given an overlay with close on outside, when the backdrop is clicked, then the overlay closes |
| PROTO-6 | A frame taller than the device scrolls in its scroll direction; layers marked fixed stay in place while scrolling. | given a fixed header, when content scrolls 300 px, then the header doesn't move |
| PROTO-7 | Present mode opens a flow at its start frame in a device frame, with restart and a hotspot hint on clicks that hit nothing. | given a click on empty space, when presenting, then clickable areas flash |
| PROTO-8 | A prototype link can be shared for viewing only; viewers see the latest saved file within 5 s of an edit, without reloading. | given an open presentation, when the designer edits the frame, then the change shows within 5 s |

## Examples

- button and card both navigate; click button → button's link only
- Home → Detail → back → Home
- Card y 0 → y 200 with smart animate → moves
- 2 s delay, left after 1 s → no fire
