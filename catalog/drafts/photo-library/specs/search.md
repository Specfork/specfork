# Search

**Status:** Draft · **Prefix:** SRCH

## Purpose

Find photos by when, where, who and what, and see them on a map.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Place | asset, city, region, country | id, text | no | from reverse geocoding lat, lon |
| Label | asset, label, score | id, text, decimal | yes | from the configured image-labelling model; score 0–1 |
| Face | id, asset, box, embedding, person | ids, rect, vector, id | yes | person null until clustered |
| Person | id, owner, name, hidden, cover_face | ids, text, bool, id | yes | name ≤ 100, may be empty |
| Settings | labeller, face_model | model refs | no | features off when unset |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRCH-1 | Search covers the user's own assets and assets in albums shared with them, never the trash. | given a trashed photo labelled beach, when I search "beach", then it is not found |
| SRCH-2 | Filters combine with AND: date range, place (city, region or country), camera, kind, favorite, person (all chosen people present). | given Ana and Ben chosen, when I filter, then only photos with both faces are shown |
| SRCH-3 | A text query matches labels with score ≥ 0.5, place names, file names, album titles and descriptions, case and accent insensitive. | given a photo labelled "dog" with score 0.8, when I search "Dog", then it is found |
| SRCH-4 | Locations are turned into place names after upload; changing an asset's location updates its place. | given lat 48.86, lon 2.35, when processed, then the place is Paris, France |
| SRCH-5 | Faces are detected after upload and grouped into people by similarity; a new face joins the nearest person within the model's threshold, else starts a new one. | given 3 photos of the same face, when processed, then one person holds 3 faces |
| SRCH-6 | The user names people, merges two into one, moves a face to another person, and hides a person from the people list. | given persons P1 and P2, when I merge P2 into P1, then P1 holds both sets of faces and P2 is gone |
| SRCH-7 | Without a configured labeller or face model, label and people search are not offered and nothing is sent elsewhere. | given no face model set, when I open search, then there is no people filter |
| SRCH-8 | The map shows assets with a location as clusters with counts; selecting a cluster lists its assets by taken_at. | given 12 photos in one city, when zoomed out, then one cluster shows 12 |

## Examples

- trashed photo labelled beach, search "beach" → none
- label dog 0.8, search "Dog" → found
- 48.86, 2.35 → Paris, France
- merge P2 into P1 → P1 holds all faces, P2 gone
