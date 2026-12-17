# Encryption

**Status:** Draft · **Prefix:** E2E

## Purpose

Make sure only the people in a chat can read it, not the server and not an attacker on the network.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| IdentityKey | device, public_key | ids, bytes | yes | private key never leaves the device |
| PreKey | device, id, public_key, signed | ids, int, bytes, bool | yes | one-time prekeys replenished below 20 |
| Envelope | to_device, ciphertext, sent_at | ids, bytes, time | yes | server keeps undelivered envelopes ≤ 30 days |
| SafetyNumber | pair, value | ids, digits | yes | derived from both identity keys |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| E2E-1 | Every message, attachment key, reaction, receipt and group update is encrypted on the sender's device for each recipient device with an open, peer-reviewed protocol giving forward secrecy. | given a message, when the server's copy is inspected, then it is ciphertext only |
| E2E-2 | The server stores only what it needs to deliver: undelivered ciphertext (deleted on delivery or after 30 days), public keys and account data, never message content or contact lists. | given a message delivered, when delivery completes, then the server's copy is deleted |
| E2E-3 | A message to a person is encrypted separately for each of their devices and the sender's other devices. | given Ana with phone and laptop, when Ben sends, then two envelopes are made for Ana |
| E2E-4 | Each chat shows a safety number both people can compare in person or by scanning a QR code to verify no one is in between; after verifying, a key change shows a warning. | given a verified contact whose key changes, when the chat opens, then a warning shows |
| E2E-5 | When a contact's identity key changes (new phone), a notice appears in the chat. | given Ben re-registered, when Ana opens the chat, then "Ben's safety number changed" shows |
| E2E-6 | Push notifications carry no content, only a wake-up; the app fetches and decrypts messages itself. | given a push, when inspected, then it holds no message text or sender name |

## Examples

- server copy → ciphertext only
- delivered → server copy deleted
- Ana's 2 devices → 2 envelopes
- key change → notice in chat
