# Vault

**Status:** Draft · **Prefix:** VLT

## Purpose

Keep notes as ordinary Markdown files the user can open with any other tool.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Vault | path, name, settings_dir | path, text, path | yes | settings in a hidden `.notes/` folder inside the vault |
| Note | path, title, body, modified_at | path, text, Markdown, time | yes | file `<title>.md`; title is the file name without `.md` |
| Properties | note, keys | ids, map | no | YAML front matter; types text, number, date, checkbox, list |
| Attachment | path, kind | path, enum | no | image, audio, video, pdf, other; stored in a chosen folder |
| Index | vault, notes, links, tags, words | cache | yes | rebuilt from files when missing |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VLT-1 | Every note is a `.md` file in the vault folder or its subfolders; the app adds nothing to the note file beyond what the user wrote and its front matter. | given a note typed in the app, when the file is opened in another editor, then it contains just that Markdown |
| VLT-2 | Changes made to files outside the app (edit, add, rename, delete) show in the app within 2 s, and links and the index update. | given a file renamed in the system's file manager, when the app is open, then the note shows under its new name |
| VLT-3 | The app saves each change to disk within 2 s of the last keystroke; there is no save button. | given typing stops, when 2 s pass, then the file on disk has the text |
| VLT-4 | The index (links, tags, words) is a cache: deleting it loses nothing, and it is rebuilt on next start. | given the cache deleted, when the app starts, then backlinks show again after the rebuild |
| VLT-5 | Properties in front matter show as a typed form above the note; editing the form rewrites the YAML; invalid YAML is shown as text with an error and never overwritten. | given broken YAML, when the note opens, then the raw front matter shows with an error and is left unchanged |
| VLT-6 | Pasting or dropping a file copies it into the attachment folder with a unique name and inserts a link `![[name.png]]`. | given image.png already exists, when another image.png is pasted, then it is saved as "image 1.png" |
| VLT-7 | Deleting a note moves it to the system trash or the vault's `.trash` folder, as set. | given trash set to vault, when a note is deleted, then the file is in `.trash/` |
| VLT-8 | Editor modes: live preview (Markdown shown formatted while typing) and source; reading view renders the note. Standard Markdown plus tables, task lists, footnotes, math and fenced code with highlighting. | given "- [ ] task" in reading view, when clicked, then the file changes to "- [x] task" |
| VLT-9 | Several vaults can exist; each keeps its own settings, and opening one never touches another. | given two vaults, when a setting changes in one, then the other is unchanged |

## Examples

- note renamed outside → new name shows in ≤ 2 s
- cache deleted → rebuilt, nothing lost
- second image.png pasted → "image 1.png"
- "- [ ] task" clicked → "- [x] task" on disk
