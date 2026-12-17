# Page

**Status:** Draft · **Prefix:** PAGE

## Purpose

Show at a glance what works and what doesn't, now and over the last 90 days.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Page | id, team, name, slug, domain, logo, timezone, visibility | ids, text, text, hostname, image, tz, enum | yes | visibility: public, private (sign-in or IP allow list) |
| Component | id, page, group, name, description, state, position, show_uptime | ids, text, text, enum, index, bool | yes | state: operational, degraded, partial_outage, major_outage, maintenance; ≤ 200 |
| Group | id, page, name, collapsed | ids, text, bool | no | one level |
| StateChange | component, state, at, source | ids, enum, time, enum | yes | source: incident, maintenance, api, manual |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAGE-1 | The top banner shows the worst current state of all components ("All systems operational" when all are operational), and lists active incidents and maintenance. | given one component degraded, when the page loads, then the banner shows degraded |
| PAGE-2 | A group shows the worst state of its components. | given a group with one partial outage, when shown, then the group shows partial outage |
| PAGE-3 | Uptime bars show each of the last 90 days per component, colored by the worst state that day, with the uptime percentage = time not in partial or major outage ÷ time, maintenance excluded. | given 72 minutes of major outage in a day, when shown, then that day reads 95 % |
| PAGE-4 | Times show in the viewer's time zone with the page's zone as a fallback. | given a viewer in Tokyo, when an incident shows, then its times are in Tokyo time |
| PAGE-5 | The page loads without scripts and stays up when the team's own systems are down (served from separate hosting and a CDN cache). | given scripts disabled, when loaded, then states and incidents are visible |
| PAGE-6 | Custom domains are served with HTTPS once the DNS record points to the service. | given status.example.test with CNAME set, when verified, then the page answers there with a certificate |
| PAGE-7 | Private pages need a team sign-in, a password or a request from an allowed IP range. | given a private page, when an anonymous visitor opens it, then they see the sign-in |
| PAGE-8 | The API sets a component's state with a team API key, so monitors can mark components down and up. | given the API sets api to major_outage, when the page loads, then the component shows major outage |
| PAGE-9 | Past incidents are listed by month for the last 12 months on a history page. | given 3 incidents in March, when history opens, then March lists 3 |

## Examples

- one degraded component → degraded banner
- 72 min outage → 95 %
- Tokyo viewer → Tokyo times
- API sets major_outage → shown
