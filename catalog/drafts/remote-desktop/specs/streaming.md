# Streaming

**Status:** Draft · **Prefix:** STR

## Purpose

What the viewer sees and how their input reaches the host.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| StreamSettings | quality | enum | yes | balanced (default), quality, speed |
| StreamSettings | display | int | yes | index of the host display shown, default the primary |
| StreamSettings | max_fps | int | yes | 1–60, default 30 |
| InputEvent | kind, data, at | enum, json, time | yes | kind: mouse_move, mouse_button, wheel, key, text |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| STR-1 | The viewer sees the chosen host display; with several displays it can switch to any one or show all side by side. | given a host with 2 displays, when the viewer selects display 2, then only display 2 is shown |
| STR-2 | Only changed parts of the screen are sent; an unchanged screen sends no image data. | given a static host screen for 10 s, when measured, then no image data was sent in that time |
| STR-3 | `speed` lowers resolution and colour first to keep frame rate; `quality` keeps full resolution and lowers frame rate first; `balanced` adjusts both to keep delay under 200 ms. | given `speed` on a slow link, when bandwidth drops, then resolution drops before frame rate |
| STR-4 | With `control`, mouse and keyboard events from the viewer are applied on the host in order; without it they are dropped. | given control not granted, when the viewer clicks, then nothing happens on the host |
| STR-5 | Keys are sent by physical key code so shortcuts work across keyboard layouts; typed text in another script is sent as text. | given a viewer layout differing from the host's, when the viewer presses the key in the Q position, then the host receives that same physical key |
| STR-6 | Special combinations the viewer's own system would catch (secure attention, switch window, lock) are sent from a menu. | given the menu item "send secure attention", when chosen, then the host receives that combination |
| STR-7 | With `clipboard`, text copied on either side is available to paste on the other within 1 s; text over 10 MB is not synced. | given clipboard granted, when the host copies "abc", then the viewer can paste "abc" |
| STR-8 | The host's mouse pointer shape and position are shown on the viewer; with view-only, the viewer's own pointer doesn't move the host's. | given view-only, when the viewer moves the mouse, then the host pointer stays put |

## Examples

- 2 displays, select 2 → display 2 shown
- static screen 10 s → 0 bytes of image data
- no control, click → ignored
- host copies "abc" → viewer pastes "abc"
