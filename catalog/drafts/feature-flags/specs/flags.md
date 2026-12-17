# Flags

**Status:** Draft · **Prefix:** FLAG

## Purpose

Define flags once and control them separately in every environment.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Project | id, team, key, name | ids, text, text | yes | key `[a-z0-9-]{1,40}` |
| Environment | id, project, key, name, color, requires_approval | ids, text, text, color, bool | yes | production, staging, development by default |
| Flag | id, project, key, name, description, kind, variations, tags, temporary, archived | ids, text, text, text, enum, list, list, bool, bool | yes | key `[a-zA-Z0-9_.-]{1,100}`; kind: boolean, string, number, json; 2–20 variations |
| FlagEnv | flag, environment, on, off_variation, fallthrough, rules, targets, version | ids, bool, index, rollout, list, list, int | yes | per environment |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FLAG-1 | A boolean flag has variations true and false; other kinds have named variations of their type; JSON variations must be valid JSON. | given a JSON variation "{a:1}", when saved, then the error is `invalid_json` |
| FLAG-2 | Each environment has its own on/off state, rules and targets; changing one never changes another. | given a flag on in staging, when production loads, then it is off |
| FLAG-3 | When a flag is off in an environment, every evaluation returns its off variation, ignoring targeting — the kill switch. | given a flag with rules sending everyone true, when turned off, then all evaluations return the off variation |
| FLAG-4 | Flag keys are unique per project and can't be changed after creation. | given key new-checkout, when another flag uses it, then the error is `key_taken` |
| FLAG-5 | Each FlagEnv change bumps its version; saving over a newer version is refused with `conflict`. | given Ana saved version 5, when Ben saves on version 4, then the error is `conflict` |
| FLAG-6 | Archiving hides a flag from lists and makes evaluations return the fallback default in code; archived flags can be restored. | given an archived flag, when evaluated, then the SDK default is used |
| FLAG-7 | Flags can be copied between environments (rules, targets and state) with a diff shown first. | given staging copied to production, when confirmed, then production has staging's rules |
| FLAG-8 | Flags list by environment state, tag, kind and last change, searchable by key and name. | given tag "checkout", when filtered, then only those flags show |

## Examples

- "{a:1}" as JSON → `invalid_json`
- on in staging → still off in production
- off → off variation for all
- stale save → `conflict`
