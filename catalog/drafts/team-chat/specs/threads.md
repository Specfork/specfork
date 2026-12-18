# Threads

**Status:** Draft · **Prefix:** THR

## Purpose

Replies to one message, kept apart from the channel, with their own followers and unread state.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Thread | root | message id | yes | one level: replies can't have replies |
| Thread | reply_count, last_reply_at | int, time | yes | — |
| Reply | also_in_channel | bool | yes | default false |
| ThreadFollower | root, user, last_read | ids | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| THR-1 | Replying to a top-level message starts or continues its thread; replying to a reply adds to the same thread. | given a reply R in thread T, when I reply to R, then my message is in T |
| THR-2 | The channel shows the root with reply count, last reply time and the faces of the last 3 repliers, not the replies. | given a root with 5 replies, when the channel loads, then it shows "5 replies" and no reply text |
| THR-3 | With "also send to channel", the reply is also shown in the channel, marked as a reply with a link to the thread. | given a reply with also_in_channel, when the channel loads, then the reply shows there with a link to its thread |
| THR-4 | The root author, everyone who replied and everyone mentioned in the thread follow it; anyone can follow or unfollow. | given Ben replied in T, when he unfollows T and Cleo replies, then Ben gets no notification |
| THR-5 | Followers are notified of new replies (`@specfork/notifications`, type `thread_reply`), grouped per thread (`@specfork/notifications:NTFY-2`), never for their own replies. | given Ana follows T, when Ben and Cleo reply, then Ana has one unread `thread_reply` notification with count 2 |
| THR-6 | A "Threads" view lists followed threads with new replies first, then by last reply, newest first. | given threads A (unread) and B (read, newer), when I open Threads, then A is first |
| THR-7 | Replies don't count toward the channel's unread count unless sent to the channel too. | given 3 replies in a thread, when the sidebar loads, then the channel's unread count is unchanged |
| THR-8 | A thread is open to everyone who can read its channel; leaving the channel stops following its threads. | given Ana follows T in channel c, when Ana leaves c, then she no longer follows T |

## Examples

- reply to reply in T → message in T
- root with 5 replies → "5 replies" in channel
- Ben and Cleo reply, Ana follows → 1 notification, count 2
- 3 thread replies → channel unread unchanged
