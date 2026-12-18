# Decks

**Status:** Draft · **Prefix:** DECK

## Purpose

Make and organise cards quickly, alone or by reusing others' decks.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Deck | id, owner, title, description, language_front, language_back, visibility, folder | ids, text, text, text, text, enum, id | yes | visibility: private, link, public; ≤ 10,000 cards |
| Card | id, deck, front, back, front_image, back_image, front_audio, back_audio, tags, position | ids, rich text, rich text, image, image, audio, audio, list, index | yes | text ≤ 2,000 chars a side |
| Folder | id, owner, name | ids, text | no | — |
| ClassShare | deck, class | ids | no | shared with a group of students |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DECK-1 | Cards are added in a two-column editor; Tab moves to the next side and Enter on the back adds a new card. | given Enter on the back of card 3, when pressed, then card 4 is added |
| DECK-2 | Text can be pasted in bulk with a chosen separator between front and back and between cards. | given "cat,Katze;dog,Hund" with , and ;, when imported, then 2 cards are made |
| DECK-3 | Text-to-speech reads each side in its set language. | given back language German, when the speaker icon is pressed, then "Katze" is read in German |
| DECK-4 | Public decks are searchable by title and content; copying one makes an independent deck the user owns. | given a public deck copied, when the copy is edited, then the original is unchanged |
| DECK-5 | Decks shared by link open read-only to anyone with the link, who can study but not edit. | given a link deck, when opened by a visitor, then study modes work and editing doesn't |
| DECK-6 | Decks import from and export to CSV and a common flashcard file format, with images and audio. | given a 300-card CSV, when imported, then 300 cards exist |
| DECK-7 | Cards can be flagged as wrong by other users on public decks, notifying the owner. | given a flag on card 12, when sent, then the owner is notified |

## Examples

- Enter on back of card 3 → card 4
- "cat,Katze;dog,Hund" → 2 cards
- copied public deck → independent
- 300-card CSV → 300 cards
