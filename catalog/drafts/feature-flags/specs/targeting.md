# Targeting

**Status:** Draft · **Prefix:** TGT

## Purpose

Decide which users get which variation, step by step and predictably.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Context | key, kind, attributes | text, text, map | yes | kind: user by default; attributes: country, email, plan, version… |
| Target | flag_env, variation, keys | ids, index, list | no | ≤ 10,000 keys per variation |
| Rule | flag_env, clauses, serve, position | ids, list, variation or rollout, index | no | ≤ 100 rules |
| Clause | attribute, operator, values, negate | text, enum, list, bool | yes | in, starts_with, ends_with, contains, matches, lt, gt, before, after, semver_lt, semver_gt, in_segment |
| Rollout | weights, bucket_by, seed | map variation→0–100,000, attribute, int | yes | weights sum to 100,000 |
| Segment | id, project, environment, key, included, excluded, rules | ids, text, lists, list | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TGT-1 | Evaluation order: off → off variation; prerequisites not met → off variation; individual targets; rules top to bottom (first match wins); otherwise fallthrough. | given Ana targeted to false and a rule serving true to everyone, when Ana is evaluated, then she gets false |
| TGT-2 | A rule matches when all its clauses match; a clause matches when the attribute equals any of its values under the operator (negate flips it). | given country in [DE, AT], when country is AT, then it matches |
| TGT-3 | Percentage rollouts put a context in a bucket from a hash of flag key, seed and the bucket_by attribute (key by default) into 0–99,999, so the same user always gets the same variation. | given a 10 % rollout, when Ana is evaluated twice, then she gets the same result both times |
| TGT-4 | Raising a rollout from 10 % to 20 % keeps everyone in the first 10 % in the new variation. | given Ana in the 10 % group, when it becomes 20 %, then Ana keeps the new variation |
| TGT-5 | Segments list included and excluded keys and rules, and are reused across flags by `in_segment`. | given segment beta with Ana included, when a rule targets beta, then Ana matches |
| TGT-6 | A prerequisite requires another flag to return a given variation for the same context first. | given prerequisite new-api = true and new-api false for Ana, when evaluated, then Ana gets the off variation |
| TGT-7 | Semver operators compare versions numerically (1.10.0 > 1.9.0). | given semver_gt 1.9.0, when version is 1.10.0, then it matches |
| TGT-8 | A context without the attribute a clause uses doesn't match that clause. | given a rule on plan and no plan attribute, when evaluated, then the rule doesn't match |

## Examples

- Ana targeted false, rule true → false
- country AT in [DE, AT] → match
- 10 % → 20 % → first 10 % stay in
- 1.10.0 vs 1.9.0 → greater
