# Games

**Status:** Draft · **Prefix:** GAME

## Purpose

Run a live game everyone can join in seconds, fairly scored and fun to watch.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Game | id, quiz, host, pin, status, current_question, settings | ids, id, 6 digits, enum, int, json | yes | status: lobby, question, results, finished; ≤ 2,000 players |
| Player | game, nickname, team, score, streak, connected | ids, text, text, int, int, bool | yes | nickname 1–15 chars, unique in the game |
| PlayerAnswer | player, question, answer, correct, time_ms, points | ids, value, bool, int, int | yes | one per question |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| GAME-1 | Players join by entering the PIN and a nickname; names are filtered for rude words and must be unique, and the host can remove a player. | given a taken nickname, when joining, then the error is `nickname_taken` |
| GAME-2 | The host's screen shows the question and answers with colors and shapes; players' phones show only the colored shapes to tap. | given a question, when shown, then phones show 4 shapes without text |
| GAME-3 | A correct answer earns points = round(1,000 × (1 − (time taken ÷ time limit) ÷ 2)), doubled for double-points questions; wrong or no answer earns 0. | given a 20 s limit answered right in 5 s, when scored, then 875 points |
| GAME-4 | Answer streaks of 3 or more add a bonus of 100 per answer in the streak beyond 2, capped at 500. | given a 4-answer streak, when scored, then the bonus is 200 |
| GAME-5 | The question ends when time runs out or everyone answered; the host's screen shows how many chose each answer and the correct one, then the top 5. | given all players answered after 8 s, when the last answers, then the results show |
| GAME-6 | Each player sees on their phone whether they were right, their points and their rank. | given Ana right and ranked 3rd, when results show, then her phone says correct and 3rd |
| GAME-7 | Players who lose connection rejoin with the same PIN and nickname and keep their score. | given Ana disconnects at question 4, when she rejoins, then her score is kept |
| GAME-8 | Team mode groups players into teams whose score is the average of members' points per question. | given a team of 3 scoring 900, 600 and 0, when scored, then the team gets 500 |
| GAME-9 | The final podium shows the top 3; the host can download the results. | given the game ends, when shown, then the top 3 are on the podium |

## Examples

- taken nickname → `nickname_taken`
- right in 5 s of 20 → 875
- 4 in a row → +200
- team 900, 600, 0 → 500
