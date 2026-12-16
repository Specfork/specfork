# Chats

**Status:** Draft · **Prefix:** CHAT

## Purpose

Conversations with a model: messages, streamed replies, branches, context, sharing.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Chat | id, owner | ids | yes | private to the owner |
| Chat | title | text | yes | 1–100 chars |
| Chat | model, assistant | ids | model yes, assistant no | — |
| Chat | system_prompt | text | no | ≤ 20,000 chars |
| Chat | pinned, archived | bool | yes | default false |
| Chat | current_leaf | message id | no | the branch shown |
| Message | id, chat, parent | ids | id, chat yes | parent null = first message |
| Message | role | enum | yes | user, assistant |
| Message | content | text | yes | user ≤ 100,000 chars |
| Message | attachments | list of file ids | no | ≤ 10 |
| Message | model, tokens_in, tokens_out, status | id, int, int, enum | assistant only | status: streaming, done, stopped, error |
| Share | token, chat, up_to_message, created_at | text, ids, time | yes | token ≥ 128 random bits |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHAT-1 | Sending a message stores it, then streams the assistant reply into a new child message, visible as it arrives. | given an empty chat, when I send "hi", then a user message and an assistant message with status `streaming` exist |
| CHAT-2 | Stop ends a streaming reply, keeps the text so far and sets status `stopped`. | given a streaming reply with "Hel", when I stop, then the reply is "Hel" with status `stopped` |
| CHAT-3 | The first reply sets the title to the first 60 characters of the user's first message, cut at a word boundary; the user can rename any time. | given the first message "Plan a trip to Lisbon in May", when the reply ends, then the title is "Plan a trip to Lisbon in May" |
| CHAT-4 | Regenerate creates a sibling assistant message under the same user message; editing a user message creates a sibling user message and a new reply. Both switch `current_leaf`, and earlier branches stay reachable by arrows "2 / 2". | given a reply R1, when I regenerate, then R2 is shown as "2 / 2" and R1 is reachable as "1 / 2" |
| CHAT-5 | The model receives the system prompt (chat's, else the assistant's), then the messages on the path from the first message to the new one. | given a branch A→B→C and a sibling B', when I reply after C, then the model gets A, B, C and not B' |
| CHAT-6 | If that input exceeds `context_tokens − max_output_tokens`, the oldest messages after the first user message are left out one by one until it fits; the system prompt and the newest user message are never left out. | given 10 messages that fit only from message 4 on, when I send, then the model gets the system prompt, message 1 and messages 4–10 |
| CHAT-7 | Only the owner reads a chat; a share link shows a read-only copy of the chat up to `up_to_message`, and later messages are never shown through it. | given a share made at message 4, when I add message 5 and open the link, then it shows 4 messages |
| CHAT-8 | Deleting a share link makes it return "not found"; deleting a chat deletes its shares. | given a deleted chat with a share, when the link is opened, then the response is not found |
| CHAT-9 | The chat list shows pinned chats first, then the rest by last message time, newest first; archived chats appear only under Archived. | given pinned P (old) and chat Q (new), when I list chats, then the order is P, Q |
| CHAT-10 | Search matches words in titles and message text of the user's own chats, newest first, 20 per page. | given chats "Paris" and "Rome", when I search "rome", then only "Rome" is returned |
| CHAT-11 | Changing the chat's model applies from the next message; earlier messages keep the model that wrote them. | given 2 replies by model A, when I switch to B and send, then the third reply records model B |

## Examples

- send "hi" → user msg + assistant msg (streaming → done)
- stop at "Hel" → content "Hel", status stopped
- branch A→B→C, sibling B'; reply after C → model input [system, A, B, C]
- share at message 4, chat now 6 messages → link shows 4
