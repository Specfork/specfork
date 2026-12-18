# Connectors

**Status:** Draft · **Prefix:** CON

## Purpose

Connect shapes with lines that stay attached and tidy as the diagram changes.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Connector | id, page, source, target, source_point, target_point, routing, waypoints, style | ids, ids, point id or floating, enum, list, json | yes | routing: straight, orthogonal, curved |
| Arrowhead | connector, start, end | ids, enum, enum | no | none, arrow, open, diamond, circle, crow's foot variants |
| Label | connector, text, position | ids, text, 0–1 | no | position along the line |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CON-1 | Dragging from a shape's connection point to another shape creates a connector glued to both; moving either shape keeps it attached. | given A connected to B, when B moves 200 px right, then the connector still ends at B |
| CON-2 | A connector glued to a fixed point stays on that point; a floating end moves to the nearest side of the shape. | given a floating end, when the target moves above the source, then the end moves to the target's bottom side |
| CON-3 | Orthogonal connectors route with right angles around other shapes and keep a margin of 10 px from them. | given a shape between A and B, when connected orthogonally, then the line goes around it |
| CON-4 | Dragging a connector segment adds waypoints that are kept when shapes move. | given a waypoint added, when a shape moves, then the waypoint stays |
| CON-5 | Labels sit on the line at their position and move with it. | given a label at 0.5, when the line gets longer, then the label stays in the middle |
| CON-6 | Crossing connectors can show a small jump where they cross. | given line jumps on and two crossing lines, when drawn, then one shows a jump at the crossing |
| CON-7 | Deleting a shape deletes the connectors glued to it, after a prompt when there are more than 5. | given a shape with 6 connectors, when deleted, then a prompt asks to confirm |

## Examples

- B moves → connector stays glued
- orthogonal around a shape → right angles, 10 px margin
- label at 0.5 → stays centered
- shape with 6 connectors deleted → prompt
