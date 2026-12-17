# Transcripts

**Status:** Draft · **Prefix:** TRN

## Purpose

Turn speech into accurate, readable text that is tied to the audio.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Segment | meeting, speaker, start_ms, end_ms, text, confidence | ids, id, int, int, text, 0–1 | yes | — |
| Speaker | meeting, label, user, voice_profile | ids, text, id, id | yes | — |
| Vocabulary | team, words | ids, list | no | names and terms to recognise; ≤ 1,000 |
| Highlight | meeting, start_ms, end_ms, by | ids, int, int, id | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TRN-1 | Transcripts are ready within half the meeting's length after it ends, split into segments by speaker with timestamps. | given a 60-minute meeting, when it ends, then the transcript is ready within 30 minutes |
| TRN-2 | Speakers are told apart by voice; naming one speaker names all their segments, and voices of known team members are recognised in later meetings. | given "Speaker 2" renamed Ana, when saved, then all of Speaker 2's segments read Ana |
| TRN-3 | Team vocabulary words are preferred in recognition. | given "Specfork" in the vocabulary, when said, then it is spelled Specfork |
| TRN-4 | Clicking a word plays the audio from there; during playback the current word is highlighted. | given a word at 12:04 clicked, when played, then audio starts at 12:04 |
| TRN-5 | Owners edit the text of segments; edits keep timestamps. | given a word corrected, when saved, then the segment keeps its times |
| TRN-6 | Search across all meetings the user can see matches transcript words and titles and jumps to the moment. | given "budget" said in two meetings, when searched, then both are listed with the moments |
| TRN-7 | Transcripts export as text, subtitles (SRT, VTT) and documents with speakers and times. | given an SRT export, when opened, then cues have times and text |

## Examples

- 60-minute meeting → transcript in ≤ 30 min
- Speaker 2 → Ana everywhere
- word at 12:04 → plays from 12:04
- "budget" → two meetings found
