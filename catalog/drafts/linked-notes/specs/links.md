# Links

**Status:** Draft · **Prefix:** LINK

## Purpose

Connect notes and see the connections from both sides.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Link | source, target_text, target, heading, block, alias, embed | ids, text, path or none, text, id, text, bool | yes | form `[[target#heading\|alias]]`, `[[target#^block]]`, `![[target]]` |
| BlockId | note, id, line | ids, `[a-z0-9-]{1,32}`, int | no | written as ` ^id` at the end of a paragraph |
| Backlink | target, source, context | ids, text | yes | context is the source line |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LINK-1 | `[[Name]]` links to the note whose title is Name, ignoring case; if several notes share the name, the one with the shortest path wins and the link can use a path to choose. | given notes a/Plan.md and b/c/Plan.md, when [[Plan]] is followed, then a/Plan.md opens |
| LINK-2 | A link to a note that doesn't exist is shown as unresolved; following it creates the note in the default folder. | given [[New idea]] with no such note, when clicked, then "New idea.md" is created and opened |
| LINK-3 | `[[Name#Heading]]` opens at that heading; `[[Name#^id]]` opens at the block with that id; typing `[[Name#^` offers to create a block id on a chosen paragraph. | given [[Plan#Budget]], when followed, then Plan opens scrolled to Budget |
| LINK-4 | `![[Name]]` embeds a note, heading section or block in place, read-only, and embeds images, audio, video and PDFs by type. | given ![[Plan#Budget]], when rendered, then the Budget section shows inline |
| LINK-5 | Each note shows its backlinks with the line they come from, and "unlinked mentions": other notes containing its title as plain text, with a button to turn one into a link. | given note Rome mentioned as text in Trip, when Rome's backlinks open, then Trip shows under unlinked mentions |
| LINK-6 | Renaming or moving a note updates every link to it in the vault, keeping headings, blocks and aliases. | given [[Plan#Budget\|money]] in 3 notes, when Plan is renamed Roadmap, then all 3 read [[Roadmap#Budget\|money]] |
| LINK-7 | Typing `[[` opens a list of notes matching the typed text, by title and aliases (`aliases` property), and inserts the chosen link. | given aliases [Rome trip] on Italy.md, when "[[rome tr" is typed, then Italy is offered |
| LINK-8 | Standard Markdown links `[text](path.md)` count as links too, and can be chosen as the format new links are written in. | given [a](Plan.md), when Plan's backlinks open, then this note is listed |

## Examples

- [[Plan]] with a/Plan.md and b/c/Plan.md → a/Plan.md
- rename Plan → Roadmap → [[Roadmap#Budget|money]] everywhere
- "Rome" as text in Trip → unlinked mention
- [[New idea]] clicked → New idea.md created
