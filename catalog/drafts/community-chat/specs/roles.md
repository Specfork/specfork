# Roles

**Status:** Draft · **Prefix:** ROLE

## Purpose

Decide precisely who can see, say and do what, server-wide and per channel.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Role | id, server, name, color, position, permissions, hoist, mentionable | ids, text, color, int, bitset, bool, bool | yes | ≤ 250; `@everyone` always exists at position 0 |
| Permission | name | enum | yes | view_channel, send_messages, read_history, attach_files, add_reactions, mention_everyone, manage_messages, manage_channels, manage_roles, kick, ban, timeout, connect, speak, stream, mute_members, move_members, administrator |
| Overwrite | channel, role or member, allow, deny | ids, bitset, bitset | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ROLE-1 | A member's server permissions are the union of `@everyone` and all their roles; administrator grants everything and skips overwrites. | given role A with send and role B with attach, when Ben has both, then he can send and attach |
| ROLE-2 | In a channel, permissions are computed in order: server permissions, then the `@everyone` overwrite, then role overwrites (denies then allows, combined across the member's roles), then the member's own overwrite. | given `@everyone` deny send and role Mod allow send, when a Mod posts, then it is allowed |
| ROLE-3 | Without view_channel a channel is invisible: not listed, not searchable, and its messages never sent to the client. | given view denied, when Ben searches a word from that channel, then nothing is found |
| ROLE-4 | Members can only manage roles below their own highest role, and only grant permissions they have. | given Ana's highest role at position 5, when she edits a role at 6, then the error is `forbidden` |
| ROLE-5 | Hoisted roles show their members in a separate group of the member list, by role position. | given a hoisted role Mods, when the list shows, then Mods appear in their own group |
| ROLE-6 | A member's name color is the color of their highest colored role. | given roles red (5) and blue (3), when shown, then the name is red |
| ROLE-7 | Only mentionable roles can be mentioned by members without mention_everyone. | given a non-mentionable role, when a member types it, then it isn't a mention |

## Examples

- send + attach from two roles → both
- `@everyone` deny send, Mod allow → Mod can post
- view denied → not in search
- red (5) and blue (3) → red name
