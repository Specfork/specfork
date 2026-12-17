# Users

**Status:** Draft · **Prefix:** USR

## Purpose

Let a household share the server, each with their own history and limits, at home and away.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ServerUser | user, role, libraries, max_content_rating, pin_hash | ids, enum, set, text, hash | yes | role: owner, admin, member, kid; PIN 4 digits |
| RemoteAccess | enabled, public_port, bandwidth_limit_kbps | bool, int, int | yes | off by default |
| Session | user, device, ip, item, started_at, method | ids, text, ip, id, time, enum | yes | shown live to admins |
| WatchHistory | user, item, at | ids, time | yes | kept until deleted |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| USR-1 | The owner invites people and gives each access to chosen libraries; items in other libraries never show to them, in browsing or search. | given Ben without access to library Films, when he searches a film title, then nothing is found |
| USR-2 | Kid and member profiles can be limited to a maximum content rating; items rated above it, or with no rating, are hidden. | given max rating 12 and a film rated 16, when a kid browses, then it isn't shown |
| USR-3 | Switching between profiles on a shared device asks for the profile's PIN when one is set. | given a PIN on Ana's profile, when Ben switches to it, then the PIN is asked |
| USR-4 | Each profile has its own progress, watched state, history and continue watching. | given Ana watched episode 3, when Ben opens the show, then episode 1 is next for him |
| USR-5 | Admins see live sessions (who, what, device, method, bitrate) and can stop one with a message to the viewer. | given a running session, when an admin stops it, then playback ends on the device with the message |
| USR-6 | Remote access is off until the owner turns it on; then streams from outside the home network are limited to the set bandwidth. | given limit 8 Mbps and a remote client, when playing a 20 Mbps file, then it is transcoded to ≤ 8 Mbps |
| USR-7 | Admins limit concurrent streams per user (1–10); a stream over the limit is refused with `too_many_streams`. | given limit 1 and Ben watching, when Ben starts a second stream, then the error is `too_many_streams` |
| USR-8 | Users can remove items from their history and clear it all; this also removes their progress for those items. | given an item removed from history, when continue watching loads, then it isn't there |

## Examples

- no access to Films → not found in search
- max rating 12, film rated 16 → hidden
- remote, limit 8 Mbps → transcoded ≤ 8 Mbps
- limit 1, second stream → `too_many_streams`
