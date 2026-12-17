# Predictions

**Status:** Draft · **Prefix:** PRED

## Purpose

Estimate what comes next from the user's own history, and say how sure that estimate is.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Prediction | next_start, range_days, fertile_start, fertile_end, ovulation, confidence | date, int, date, date, date, enum | yes | confidence: low (< 3 cycles), medium, high |
| Settings | average_cycle_days, average_period_days, irregular, contraception | int, int, bool, enum | no | defaults 28 and 5 until 3 cycles are logged |
| Reminder | kind, days_before, time | enum, int, time | no | kind: period, fertile_window, pill, log_symptoms |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PRED-1 | The next start = last start + the average length of the last 6 complete cycles (or the settings' default with fewer than 3), shown with a range of ± the standard deviation rounded up. | given cycles of 27, 29 and 28 days, when predicted, then the next start is the last start + 28 ± 1 |
| PRED-2 | Ovulation is estimated 14 days before the predicted next start; the fertile window is the 5 days before ovulation and the day of it. | given a predicted start on 29 March, when computed, then ovulation is 15 March and the window 10–15 March |
| PRED-3 | Cycles whose lengths vary by more than 7 days are marked irregular, and predictions say confidence is low. | given cycles of 24 and 35 days, when predicted, then it is marked irregular with low confidence |
| PRED-4 | With hormonal contraception set, fertile window predictions are turned off. | given contraception pill, when the calendar shows, then no fertile window appears |
| PRED-5 | A period more than 7 days later than predicted shows a "late" notice with the number of days. | given 9 days late, when today opens, then it says 9 days late |
| PRED-6 | Reminders notify before the predicted period, at the fertile window, and daily for pills, without showing health words on the lock screen if the user chooses discreet notifications. | given discreet on, when a period reminder fires, then the lock screen shows only "Reminder" |
| PRED-7 | Every prediction screen says predictions are estimates and not a form of contraception. | given the predictions screen, when opened, then the notice is visible |

## Examples

- 27, 29, 28 → +28 ± 1
- start 29 March → ovulation 15 March, window 10–15
- 24 and 35 → irregular
- discreet → "Reminder" only
