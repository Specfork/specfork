# Social

**Status:** Draft · **Prefix:** SOC

## Purpose

Train with friends at a distance without telling the world where you live.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Follow | follower, followee, status | ids, enum | yes | status: active, pending |
| Kudos | activity, athlete | ids | no | one per athlete |
| Comment | activity, athlete, text | ids, text | no | — |
| PrivacyZone | athlete, center, radius_m | ids, point, 200–1,600 | no | ≤ 5 |
| Visibility | athlete, default_activity, profile | ids, enum, enum | yes | everyone, followers, only_me |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SOC-1 | Following is immediate for public profiles and needs approval for private ones. | given a private profile, when followed, then the request is pending |
| SOC-2 | The feed shows followed athletes' activities newest first, with map, distance, time and kudos count. | given Ben ran today, when Ana's feed loads, then Ben's run is on top |
| SOC-3 | Kudos and comments notify the activity owner, grouped per activity. | given 5 kudos in an hour, when notified, then one notification counts 5 |
| SOC-4 | Inside a privacy zone, the start and end of an activity's map are hidden from everyone but the owner, and segment efforts there aren't shown. | given a run starting at home inside a zone, when Ben views it, then the map starts at the zone edge |
| SOC-5 | Each activity has a visibility (everyone, followers, only me), defaulting to the athlete's setting. | given only me, when Ben opens the activity link, then the error is `not_found` |
| SOC-6 | Group activities: athletes recorded together (same time and route) are linked on each other's activities. | given Ana and Ben ran together, when both upload, then each activity shows the other |

## Examples

- private profile → follow pending
- 5 kudos in an hour → one notification
- start inside privacy zone → hidden
- only me → `not_found` for others
