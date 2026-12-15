# Catalog list

The categories planned by [CAT](../specs/catalog.md): one spec per category, built from what the best-known open-source apps in it do, with core areas (what they share) and optional modules (standout features). **Order** is the order of work, most wanted first.

How the list was made: categories by how often people look for an open alternative, apps by how famous and widely used they are (GitHub stars, downloads, years in use), as known in December 2026. Licences are as expected and are checked when each repo is cloned; an app without an OSI licence is described from its public docs only.

Product names appear here and in each spec's inspired-by line, Sources and Features tables only; spec names are generic. Not affiliated with or endorsed by any of the products' owners.

## Work and knowledge

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 1 | docs-workspace | Notion, Confluence | AppFlowy (AGPL-3.0), AFFiNE (MIT), Docmost (AGPL-3.0), BookStack (MIT) | — |
| 5 | projects | Jira, Linear, Asana, Trello | Plane (AGPL-3.0), OpenProject (GPL-3.0), Taiga (MPL-2.0), Wekan (MIT) | `@specfork/projects` (from Plane) |
| 6 | todo | Todoist, TickTick, Microsoft To Do | Vikunja (AGPL-3.0), Super Productivity (MIT), Tasks.org (GPL-3.0) | `@specfork/todo` (from Vikunja) |
| 9 | form-builder | Typeform, Google Forms, SurveyMonkey | Formbricks (AGPL-3.0, without `ee/`), LimeSurvey (GPL-2.0), OpnForm (AGPL-3.0), HeyForm (AGPL-3.0) | — |

## Communication

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 2 | team-chat | Slack, Microsoft Teams, Discord | Mattermost (AGPL-3.0, without enterprise code), Rocket.Chat (MIT, without `ee/`), Zulip (Apache-2.0) | — |
| 3 | ai-chat | ChatGPT, Gemini | LibreChat (MIT), AnythingLLM (MIT), Open WebUI (own licence: public docs only) | — |
| 10 | support-inbox | Zendesk, Intercom, Help Scout | Chatwoot (MIT, without `enterprise/`), Zammad (AGPL-3.0), FreeScout (AGPL-3.0) | `@specfork/support-inbox` (from Chatwoot) |
| 11 | scheduling | Calendly, Doodle | Cal.com (MIT/AGPL-3.0 public repo), Easy!Appointments (GPL-3.0), Rallly (AGPL-3.0) | `@specfork/scheduling` (from Cal.com) |

## Files and media

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 7 | file-sync | Dropbox, Google Drive | Nextcloud (AGPL-3.0), Seafile (AGPL-3.0/GPL-2.0), ownCloud Infinite Scale (Apache-2.0) | — |
| 8 | photo-library | Google Photos, iCloud Photos | Immich (AGPL-3.0), PhotoPrism (AGPL-3.0), Ente (AGPL-3.0) | — |

## Business

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 12 | crm | Salesforce, HubSpot, Pipedrive | Twenty (AGPL-3.0), EspoCRM (AGPL-3.0), SuiteCRM (AGPL-3.0) | `@specfork/crm` (from Twenty) |
| 13 | online-store | Shopify, BigCommerce | Medusa (MIT), Saleor (BSD-3-Clause), WooCommerce (GPL-3.0) | — |

## Developer and operations

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 4 | workflow-automation | Zapier, Make | Activepieces (MIT, without `ee/`), Node-RED (Apache-2.0), Huginn (MIT), n8n (own licence: public docs only) | — |
| 14 | uptime-monitor | UptimeRobot, Pingdom, Statuspage | Uptime Kuma (MIT), Gatus (Apache-2.0), OpenStatus (AGPL-3.0) | — |
| 15 | web-analytics | Google Analytics | Umami (MIT), Plausible (AGPL-3.0), Matomo (GPL-3.0) | `@specfork/web-analytics` (from Umami) |

## Reserve

Spares, to swap in if the owner drops a category. Not planned yet.

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 16 | notes | Evernote, Obsidian, Google Keep | Joplin (AGPL-3.0), Logseq (AGPL-3.0), Memos (MIT) | — |
| 17 | database-tables | Airtable | NocoDB, Baserow (MIT core), Teable (AGPL-3.0) | — |
| 18 | bi-dashboards | Tableau, Power BI, Looker | Metabase (AGPL-3.0), Apache Superset (Apache-2.0), Redash (BSD-2-Clause) | — |
| 19 | whiteboard | Miro, Lucidchart | Excalidraw (MIT), draw.io (Apache-2.0) | — |
| 20 | api-client | Postman | Hoppscotch (MIT), Bruno (MIT), Insomnia (MIT) | — |
| 21 | media-server | Plex, Spotify | Jellyfin (GPL-2.0), Navidrome (GPL-3.0) | — |
| 22 | email-marketing | Mailchimp, Substack | listmonk (AGPL-3.0), Mautic (GPL-3.0), Ghost (MIT) | — |
| 23 | e-signature | DocuSign | Documenso (AGPL-3.0), DocuSeal (AGPL-3.0) | — |
| 24 | accounting | QuickBooks, Xero | ERPNext (GPL-3.0), Bigcapital (AGPL-3.0), Odoo Community (LGPL-3.0) | — |
