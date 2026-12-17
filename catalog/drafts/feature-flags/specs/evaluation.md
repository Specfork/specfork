# Evaluation

**Status:** Draft · **Prefix:** EVAL

## Purpose

Give apps the right variation fast, even when the service is unreachable.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Key | environment, kind, value, revoked | ids, enum, secret, bool | yes | kind: server (full rules), client (evaluated results only), mobile |
| EvalRequest | key, context, flags | text, Context, list | yes | — |
| EvalResult | flag, value, variation, reason | text, json, index, enum | yes | reason: off, target_match, rule_match, fallthrough, prerequisite_failed, error |
| RuleSet | environment, version, flags, segments | ids, int, json, json | yes | delivered to server SDKs |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EVAL-1 | Server SDKs download the whole rule set for their environment and evaluate locally, with no network call per evaluation. | given a server SDK initialised, when 10,000 evaluations run, then no network request is made |
| EVAL-2 | Rule set changes stream to connected SDKs within 5 s; SDKs that can't stream poll every 30 s. | given a flag turned off, when 5 s pass, then streaming SDKs return the off variation |
| EVAL-3 | Client keys get only the evaluated values for a given context, never the rules or other users' targets. | given a client key, when a context is evaluated, then the response holds values only |
| EVAL-4 | If the SDK has no rule set (not yet loaded or service down), it returns the default given in code with reason error. | given the service unreachable at start, when evaluated, then the code default is returned |
| EVAL-5 | The last good rule set is kept in memory and optionally on disk, so a restart while the service is down uses it. | given a cached rule set on disk, when the app restarts offline, then evaluations use it |
| EVAL-6 | An HTTP evaluation API answers for one or all flags for a context in under 50 ms at the 95th percentile. | given 1,000 requests, when measured, then p95 < 50 ms |
| EVAL-7 | Evaluations are summarised by the SDK (flag, variation, count per minute) and sent in batches, showing which flags are used. | given 100 evaluations of one flag in a minute, when summarised, then one count of 100 is sent |
| EVAL-8 | Revoking a key stops it within 60 s. | given a revoked server key, when the SDK reconnects, then it is refused |

## Examples

- 10,000 local evaluations → no requests
- flag off → streaming SDKs in ≤ 5 s
- service down at start → code default
- client key → values only
