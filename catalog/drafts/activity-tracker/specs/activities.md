# Activities

**Status:** Draft · **Prefix:** ACT

## Purpose

Capture an activity from any device and show what happened in it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Activity | id, athlete, sport, name, start, timezone, distance_m, moving_s, elapsed_s, elevation_gain_m, avg_hr, calories, gear, visibility | ids, enum, text, time, tz, number, int, int, number, int, int, id, enum | yes | sport: run, ride, walk, hike, swim, ski, other |
| Stream | activity, kind, samples | ids, enum, list | yes | kind: latlng, time, altitude, heartrate, cadence, power, speed |
| Split | activity, index, distance_m, time_s, elevation_m, avg_hr | ids, int, number, int, number, int | yes | per km or mile |
| Gear | id, athlete, name, kind, distance_m, retired | ids, text, enum, number, bool | no | shoes, bike |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ACT-1 | Activities are recorded with the phone's GPS or uploaded as standard GPS and fitness files (GPX, TCX, FIT), keeping every recorded stream. | given a FIT file with heart rate, when uploaded, then the activity has a heart rate stream |
| ACT-2 | Moving time leaves out stops (speed under 0.5 m/s for runs, 1 m/s for rides, for more than 5 s); pace and speed use moving time. | given a 10-minute stop in a run, when computed, then moving time excludes it |
| ACT-3 | Splits are computed per whole kilometre or mile, by the athlete's units, with a final partial split. | given 5.3 km, when split by km, then 5 full splits and one of 0.3 km |
| ACT-4 | Elevation gain sums climbs from smoothed altitude, ignoring changes under 3 m, to avoid GPS noise. | given altitude wobbling ± 2 m on flat ground, when computed, then gain is 0 |
| ACT-5 | The activity page shows the route on a map, charts of pace, heart rate and elevation over distance, and heart rate zones time. | given heart rate data, when shown, then time in each zone is listed |
| ACT-6 | Uploading the same file twice (same start time and device) is refused as a duplicate. | given a file uploaded again, when submitted, then the error is `duplicate_activity` |
| ACT-7 | Gear adds each activity's distance; shoes warn at a set distance (default 700 km). | given shoes at 690 km and a 12 km run, when saved, then a replace-shoes notice shows |
| ACT-8 | Activities sync automatically from connected watch makers' services when the athlete links them. | given a linked watch account, when a run is saved on the watch, then it appears here |

## Examples

- FIT with HR → HR stream kept
- 10-minute stop → excluded from moving time
- 5.3 km → 5 + 0.3 splits
- duplicate file → `duplicate_activity`
