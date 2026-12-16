# Prompts

**Status:** Draft · **Prefix:** PRM

## Purpose

Reusable prompts with fill-in variables, and assistants that bundle instructions, a model and knowledge.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Prompt | id, owner, title | ids, text | yes | title 1–100 chars |
| Prompt | command | text | yes | `[a-z0-9-]`, 1–32 chars, unique per owner |
| Prompt | body | text | yes | 1–20,000 chars; variables `{{name}}` |
| Prompt | shared | bool | yes | default false: shared with the team |
| Assistant | id, team, owner, name, description | ids, text | yes | name 1–60, description ≤ 300 |
| Assistant | instructions | text | yes | ≤ 20,000 chars |
| Assistant | model, collection | ids | model yes | — |
| Assistant | starters | list of text | no | ≤ 4, each ≤ 200 chars |
| Assistant | visibility | enum | yes | private, team |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PRM-1 | Typing `/` plus a command in the message box offers matching prompts (own and shared), matching on the command prefix. | given prompts "summarize" and "sum-table", when I type "/sum", then both are offered |
| PRM-2 | Choosing a prompt inserts its body; each `{{name}}` asks for a value first, and the same name used twice asks once. | given body "Translate {{text}} to {{lang}}", when I pick it and enter "hi" and "French", then the box says "Translate hi to French" |
| PRM-3 | A variable name is `[a-z_]{1,32}`; any other `{{…}}` is kept as literal text. | given body "{{Bad Name}}", when I pick it, then the text "{{Bad Name}}" is inserted unchanged |
| PRM-4 | A command clashing with one of the user's own prompts is refused with `command_taken`; a shared prompt with the same command as an own one is offered after it. | given my "/sum" and a shared "/sum", when I type "/sum", then mine is first |
| PRM-5 | Chatting with an assistant uses its model and its instructions as the system prompt, and retrieves from its collection per [FILE-5](files.md). | given assistant A with model M, when I start a chat with A, then the chat's model is M and its system prompt is A's instructions |
| PRM-6 | Starters show as buttons in an empty chat with the assistant; clicking one sends it. | given starter "Draft a reply", when I click it, then the message "Draft a reply" is sent |
| PRM-7 | A team assistant is listed for every member allowed to use its model ([MDL-4](models.md)); only its owner or an admin edits or deletes it. | given Ana's team assistant, when Ben edits it, then the error is `forbidden` |
| PRM-8 | Editing an assistant applies to new messages in existing chats; deleting it keeps those chats, which continue as plain chats with the last instructions copied in. | given chat C with assistant A, when A is deleted, then C keeps A's instructions as its system prompt |

## Examples

- "/sum" with [summarize, sum-table] → both offered
- "Translate {{text}} to {{lang}}" + hi, French → "Translate hi to French"
- "{{Bad Name}}" → kept literally
- assistant A (model M) → new chat model M, system prompt = A.instructions
