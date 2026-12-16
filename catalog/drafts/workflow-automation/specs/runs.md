# Runs

**Status:** Draft · **Prefix:** RUN

## Purpose

Every run is recorded step by step, retried on failure, and can be replayed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Run | id, workflow, version | ids, int | yes | — |
| Run | trigger_data | json | yes | ≤ 5 MB |
| Run | status | enum | yes | queued, running, waiting, succeeded, failed, filtered, cancelled |
| Run | started_at, ended_at | time | started yes | — |
| StepResult | run, step, iteration, attempt | ids, int, int | yes | iteration for loops |
| StepResult | input, output, error | json, json, text | no | each ≤ 1 MB, larger is cut and marked `truncated` |
| StepResult | status, duration_ms | enum, int | yes | succeeded, failed, skipped |
| Settings | retries, max_concurrent | int | yes | per step 0–5, default 2; per workflow 1–100, default 10 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RUN-1 | A failed action or HTTP step is retried `retries` times after 30 s, 2 min and 8 min (×4 each time); each attempt is a StepResult. | given retries 2 and a step failing twice then passing, when the run ends, then the step has 3 attempts and the run succeeded |
| RUN-2 | Errors that can't succeed on retry (`invalid_input`, `blocked_address`, HTTP 400, 401, 403, 404, 422) are not retried. | given a 404, when the step fails, then it has 1 attempt |
| RUN-3 | When a step fails for good, the run ends `failed`, later steps are `skipped`, and the workflow's owner is notified (`@specfork/notifications`, type `run_failed`), at most once per workflow per hour. | given 5 failed runs in 10 minutes, when they fail, then the owner has 1 notification |
| RUN-4 | At most `max_concurrent` runs of a workflow are `running`; more are `queued` and start in trigger order. | given max 1 and 3 webhook calls at once, when they arrive, then they run one after another in arrival order |
| RUN-5 | Waiting runs don't count toward `max_concurrent`. | given max 1 and a run waiting in a delay, when a new trigger arrives, then the new run starts |
| RUN-6 | A run is cancelled after 24 hours of running time, not counting time spent `waiting`. | given a run running 24 h without waiting, when the limit passes, then its status is `cancelled` |
| RUN-7 | A person can cancel a queued, running or waiting run; the current step finishes, the rest are skipped. | given a waiting run, when I cancel it, then it ends `cancelled` and its next step never runs |
| RUN-8 | Replay starts a new run of the current published version with the original trigger data, linked to the original. | given failed run R on version 2 and version 3 published, when I replay R, then a new run on version 3 with R's trigger data starts |
| RUN-9 | The run list shows runs newest first, filterable by status and date; a run shows each step's input, output, error and duration. | given 3 failed and 7 succeeded runs, when I filter `failed`, then 3 runs are listed |
| RUN-10 | Runs and their step results are deleted 30 days after they end. | given a run ended 31 days ago, when cleanup runs, then it is gone |

## Examples

- retries 2, fail, fail, pass → 3 attempts at +30 s, +2 min; run succeeded
- HTTP 404 → 1 attempt, run failed
- max_concurrent 1, 3 calls → sequential in arrival order
- 5 failures in 10 min → 1 owner notification
