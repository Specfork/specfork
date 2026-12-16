---
specfork: 1
name: "@specfork/uptime-monitor"
summary: Check websites, ports, DNS, certificates and scheduled jobs every minute, confirm outages, alert by email and webhook, track incidents, uptime and response times, with maintenance windows.
license: CC-BY-4.0
tags: [saas, monitoring, devops]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Uptime monitor

A team adds monitors for its websites and services. Each monitor is checked on a schedule;
a failure is confirmed before it counts, an outage opens an incident and alerts the team,
and recovery closes it and alerts again. The app reports uptime percentages and response
times, and pauses alerts during planned maintenance. Public status pages are a separate spec.

Inspired by apps like UptimeRobot and Pingdom.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [monitors.md](specs/monitors.md) | MON | Monitor types, settings, check rules, heartbeats |
| [checks.md](specs/checks.md) | CHK | Check results, confirmation, incidents, uptime, response times, retention |
| [alerts.md](specs/alerts.md) | ALR | Alert contacts, down and up alerts, reminders, maintenance windows, events |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`. All times are
stored in UTC.
