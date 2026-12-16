# Models

**Status:** Draft · **Prefix:** MDL

## Purpose

Admins connect model providers and choose which models people can use.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Provider | id, name | id, text | yes | name 1–60 chars, unique per organization |
| Provider | base_url | https URL | yes | — |
| Provider | api_key | secret | yes | stored encrypted, never returned |
| Provider | api_style | enum | yes | `chat_completions` (messages in, streamed text deltas out) |
| Model | id, provider, model_name, display_name | ids, text | yes | model_name as the provider names it |
| Model | context_tokens, max_output_tokens | int | yes | 1,000–2,000,000; 1–200,000 |
| Model | inputs | set | yes | text, plus any of image, document |
| Model | price_in, price_out | decimal per 1M tokens | no | default 0 |
| Model | enabled, min_role | bool, role | yes | defaults false, member |
| Settings | default_model | model id | no | must be enabled |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MDL-1 | Only team admins and owners add, change or remove providers and models. | given a member, when they add a provider, then the error is `forbidden` |
| MDL-2 | Saving a provider runs a test request listing its models; a failed test saves nothing and returns `provider_unreachable` with the provider's status code. | given a provider returning 401, when I save it, then the error is `provider_unreachable` with status 401 |
| MDL-3 | The API key is write-only: reads show only its last 4 characters. | given key "sk-abcd1234", when an admin reads the provider, then the key shows as "…1234" |
| MDL-4 | A user sees only enabled models whose `min_role` is at most their team role (`@specfork/teams:TEAM-2`). | given model M with min_role admin, when a member lists models, then M is absent |
| MDL-5 | A new chat uses the user's last chosen model if still allowed, else `default_model`, else the first allowed model by display name. | given my last model was disabled and default is D, when I start a chat, then it uses D |
| MDL-6 | Disabling or deleting a model keeps existing chats readable; sending in them asks for another model (`model_unavailable`). | given chat C on model M, when M is disabled and I send in C, then the error is `model_unavailable` |
| MDL-7 | A request is sent to the model's provider only; there is no automatic switch to another model on failure. A provider error ends the reply with `provider_error` and keeps the user's message. | given the provider times out, when I send "hi", then my message is saved and the reply shows `provider_error` |
| MDL-8 | Provider requests time out when no data arrives for 60 s. | given a provider silent for 61 s, when waiting for a reply, then the reply ends with `provider_error` |

## Examples

- member lists models [A (member), B (admin)] → [A]
- last model disabled, default D → new chat uses D
- provider 401 on save → `provider_unreachable` 401
- key "sk-abcd1234" read back → "…1234"
