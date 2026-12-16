# Catalog list

The 100 specs planned by [CAT](../specs/catalog.md), each modeled on what well-known closed-source apps publicly do. Grouped by category; **Rank** is the order of demand for an open alternative (1 = most wanted), and batches of ten go straight down it.

How the ranking was made: from the popularity of the open alternatives each entry names (GitHub stars, downloads) and how prominent the products are in alternative-app directories (AlternativeTo, OpenAlternative, awesome-selfhosted), as known in December 2026. No live counts were collected for this draft; ranks are an estimate, close neighbours could swap. Apps already covered by a published spec (booking pages, CRM, support inbox, issue tracking, to-dos, web analytics, budgets, password manager, habits, fitness log, text editor, archiver, screenshots, clipboard, disk usage) are left out.

Product names appear here and in each spec's inspired-by line only; spec names are generic. Not affiliated with or endorsed by any of the products' owners.

## Batches

1. Ranks 1–10: notes-workspace, ai-chat, workflow-automation, remote-desktop, whiteboard, team-chat, api-client, uptime-monitor, photo-library, database-tables
2. Ranks 11–20: app-hosting, design-canvas, kanban-board, form-builder, file-sync, bi-dashboards, linked-notes, media-server, quick-notes, newsletter
3. Ranks 21–30: team-wiki, internal-tools, product-analytics, image-design, app-backend, video-meetings, ai-search, online-store, notebook, pdf-toolkit
4. Ranks 31–40: email-marketing, e-signature, community-chat, social-scheduler, read-later, rss-reader, async-video, page-change-monitor, authenticator, invoicing
5. Ranks 41–50: accounting, feature-flags, status-page, error-tracking, link-shortener, link-in-bio, music-library, session-replay, recipes, shared-expenses
6. Ranks 51–60: time-tracker, help-desk, help-center, file-transfer, meeting-poll, event-ticketing, diagrams, portfolio-tracker, collaborative-docs, spreadsheet
7. Ranks 61–70: slide-deck, on-call, meeting-notes, feedback-board, messenger, webmail, shared-calendar, bookmarks, snippet-share, subscription-tracker
8. Ranks 71–80: applicant-tracking, hr-records, website-builder, memberships, digital-products, subscription-billing, expenses, point-of-sale, course-platform, flashcards
9. Ranks 81–90: live-quiz, live-polls, community-forum, book-tracker, watch-tracker, trip-planner, shopping-list, family-organizer, activity-tracker, journal
10. Ranks 91–100: cycle-tracker, stock-inventory, it-assets, shift-scheduling, classroom, class-booking, property-management, field-service, restaurant-reservations, gantt-planner

## Notes, docs and knowledge

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 1 | notes-workspace | Notion, Coda | Pages built from blocks, nested pages, inline databases with table, board and calendar views, templates, sharing and live co-editing. | AppFlowy, AFFiNE, Docmost |
| 17 | linked-notes | Obsidian, Roam Research | Local-first Markdown notes with wiki links, backlinks, tags, daily notes, a graph view and full-text search. | Logseq, SiYuan, Trilium |
| 19 | quick-notes | Google Keep, Apple Notes | Short notes and checklists as cards, with colours, labels, pins, reminders and an archive. | Memos, Joplin |
| 21 | team-wiki | Confluence, Slab | A team knowledge base: spaces, page trees, page history, permissions, comments, templates and search. | Outline, BookStack, Wiki.js |
| 29 | notebook | Evernote, Microsoft OneNote | Notebooks of rich notes with attachments, tags, a web clipper, search inside attachments and offline sync. | Joplin, Notesnook, Standard Notes |
| 30 | pdf-toolkit | Adobe Acrobat, Smallpdf, iLovePDF | Merge, split, reorder, rotate, compress, convert, watermark, redact and fill in PDF files. | Stirling-PDF, PDF Arranger |
| 35 | read-later | Pocket, Instapaper | Save articles to read later in a clean reader, with highlights, tags, archive and offline reading. | wallabag, Karakeep, Readeck |
| 36 | rss-reader | Feedly, Inoreader | Subscribe to feeds in folders, unread counts, read and star, filter rules, OPML import and export. | FreshRSS, Miniflux, Tiny Tiny RSS |
| 59 | collaborative-docs | Google Docs, Word for the web | Rich-text documents edited together live, with comments, suggestion mode, version history, sharing and export. | Etherpad, CryptPad, ONLYOFFICE Docs |
| 60 | spreadsheet | Google Sheets, Microsoft Excel | Shared spreadsheets: cells, formulas, formatting, sort and filter, charts, co-editing, import and export. | EtherCalc, ONLYOFFICE, Collabora Online |
| 61 | slide-deck | Google Slides, Microsoft PowerPoint, Pitch | Presentations from slides with layouts, text, images and shapes, a presenter view, sharing and export. | reveal.js, ONLYOFFICE, LibreOffice Impress |
| 68 | bookmarks | Raindrop.io, Pinboard | Save links with tags and collections, archived page copies, dead-link checks and browser import. | linkding, Linkwarden, Shiori |
| 69 | snippet-share | Pastebin, GitHub Gist | Share text and code snippets with syntax highlighting, expiry, burn after reading and optional passwords. | PrivateBin, Opengist, MicroBin |

## Work management and no-code

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 3 | workflow-automation | Zapier, Make | Workflows of a trigger and steps across apps, data mapping, branches, schedules, retries and run history. | n8n, Activepieces, Huginn |
| 5 | whiteboard | Miro, FigJam | An endless shared canvas with sticky notes, shapes, connectors, frames, comments, live cursors and templates. | Excalidraw, tldraw |
| 10 | database-tables | Airtable, Smartsheet | Tables with typed fields, links between tables, grid, kanban, calendar and gallery views, forms and an API. | NocoDB, Baserow, Teable |
| 13 | kanban-board | Trello | Boards of lists and cards with members, labels, due dates, checklists, attachments, comments and simple automation rules. Unlike `@specfork/projects` (software issue tracking) and `@specfork/todo` (personal tasks), it is a general shared board. | Wekan, Planka, Kanboard |
| 14 | form-builder | Typeform, Google Forms, Jotform | Forms and surveys with many field types, one-question-at-a-time mode, conditional logic, file uploads, responses and export. | Formbricks, OpnForm, HeyForm |
| 22 | internal-tools | Retool | Build admin panels from tables, forms and buttons bound to database queries and APIs, with roles and an audit log. | Appsmith, ToolJet, Budibase |
| 51 | time-tracker | Toggl Track, Harvest, Clockify | Timers and manual entries per project and client, billable rates, timesheets, approvals and reports. | Kimai, solidtime, Traggo |
| 57 | diagrams | Lucidchart, Microsoft Visio | Flowcharts and diagrams from shape libraries and connectors, layers, alignment, export to SVG and PNG. | draw.io |
| 100 | gantt-planner | Microsoft Project, TeamGantt | Project plans as tasks on a timeline with dependencies, milestones, critical path, baselines and resource load. | OpenProject, ProjectLibre, GanttProject |

## Communication

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 6 | team-chat | Slack, Microsoft Teams | Workspaces with channels, direct messages, threads, mentions, reactions, file sharing, search and integrations. | Mattermost, Rocket.Chat, Zulip |
| 26 | video-meetings | Zoom, Google Meet | Video calls by link with a waiting room, screen sharing, chat, hand raising, recording and host controls. | Jitsi Meet, BigBlueButton |
| 33 | community-chat | Discord | Community servers with text and voice channels, roles and permissions, invites, moderation and bots. | Revolt, Element (Matrix) |
| 37 | async-video | Loom | Record screen and camera, share a link at once; viewers comment at timestamps; the owner sees who watched. | Cap |
| 55 | meeting-poll | Doodle, When2meet | Propose time options; invitees vote yes, if need be or no without an account; the organizer picks the final time. Unlike `@specfork/scheduling`, no one publishes availability. | Rallly, Framadate |
| 65 | messenger | WhatsApp, Viber | End-to-end encrypted one-to-one and group messaging with media, voice notes, read receipts and linked devices. | Signal, Element (Matrix) |
| 66 | webmail | Gmail, Outlook, Superhuman | A mail client for IMAP and SMTP accounts: threads, labels, search, snooze, send later, filters and keyboard shortcuts. | Roundcube, SnappyMail, Thunderbird |
| 67 | shared-calendar | Google Calendar, Outlook Calendar | Personal and shared calendars with events, recurrence, invitations and replies, free/busy, reminders and calendar feeds. | Nextcloud Calendar, SOGo |
| 82 | live-polls | Slido, Mentimeter | The audience joins with a code; live polls, word clouds and moderated Q&A with upvotes on a presenter screen. | Claper |
| 83 | community-forum | Circle, Skool | A member community with spaces, posts and comments, events, a member directory and paid access. | Discourse, Flarum |

## AI

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 2 | ai-chat | ChatGPT, Gemini | Chat with language models: conversations, model choice, file and image input, saved prompts, shared chats and per-user usage limits. | Open WebUI, LobeChat, LibreChat |
| 27 | ai-search | Perplexity | Ask a question; the app searches the web, reads the sources and answers with numbered citations and follow-up questions. | Perplexica, Morphic |
| 63 | meeting-notes | Otter.ai, Fireflies.ai | Record or upload a meeting and get a transcript with speakers, a summary, action items and search across meetings. | Meetily, Scriberr |

## Design, media and files

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 9 | photo-library | Google Photos, iCloud Photos | Back up photos and videos from phones: timeline, albums, sharing, map, face grouping and search by content. | Immich, PhotoPrism, Ente |
| 12 | design-canvas | Figma | Vector design files with frames, components and variants, auto layout, prototype links, comments and live co-editing. | Penpot |
| 15 | file-sync | Dropbox, Google Drive, OneDrive | Files and folders synced across devices, share links with expiry and password, version history and trash. | Nextcloud, Seafile, ownCloud |
| 18 | media-server | Plex | Stream your own films and series to any device: library scan, metadata, watch progress, users and transcoding. | Jellyfin |
| 24 | image-design | Canva | Social posts, flyers and banners from templates, with text, photos, brand kits, resize to other formats and export. | Penpot, Polotno Studio |
| 47 | music-library | Spotify, Apple Music | Stream your own music collection: artists, albums, playlists, favourites, play history and offline downloads. | Navidrome, Funkwhale, Ampache |
| 54 | file-transfer | WeTransfer | Send large files by link or email without an account, with expiry, download limits and an optional password. | Pingvin Share, PsiTransfer |

## Developer and IT tools

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 4 | remote-desktop | TeamViewer, AnyDesk | See and control another computer by ID and one-time code, with unattended access, file transfer and a session log. | RustDesk |
| 7 | api-client | Postman | Send HTTP requests, keep them in collections with environments and variables, assertions on responses, history and sharing. | Hoppscotch, Bruno, Yaak |
| 8 | uptime-monitor | UptimeRobot, Pingdom | Check websites, ports and keywords every minute, alert when down and up again, response times and uptime percentages. | Uptime Kuma, Gatus |
| 11 | app-hosting | Heroku, Vercel, Netlify | Deploy apps from a git repo on push, preview deploys, custom domains with TLS, environment variables, logs and rollbacks. | Coolify, Dokploy, CapRover |
| 25 | app-backend | Firebase | A ready backend for apps: collections with access rules, user accounts, file storage, live subscriptions and an admin console. | Supabase, Appwrite, PocketBase |
| 38 | page-change-monitor | Visualping, Distill.io | Watch web pages, or a chosen part of them, for changes on a schedule and send a notification with the difference. | changedetection.io |
| 39 | authenticator | Authy, Google Authenticator | Keep two-factor accounts, show time-based codes, add by QR code, encrypted backup, import and export. | Aegis, 2FAS, Ente Auth |
| 42 | feature-flags | LaunchDarkly, Statsig | Flags per environment, targeting rules, percentage rollouts, a kill switch, an audit log and an evaluation API. | Unleash, Flagsmith, GrowthBook |
| 43 | status-page | Atlassian Statuspage, Instatus | A public status page with components, incidents and updates, scheduled maintenance and subscriber notifications. | Cachet, OpenStatus |
| 44 | error-tracking | Bugsnag, Rollbar | Collect errors from apps, group them into issues with stack traces and releases, alert, resolve or ignore. | GlitchTip, Exceptionless |
| 62 | on-call | PagerDuty, Opsgenie | On-call schedules and rotations, escalation policies, alerts from monitors, acknowledgement and incident timelines. | Grafana OnCall, Keep |
| 93 | it-assets | Asset Panda, Lansweeper | Track hardware and licences: check out to people, locations, maintenance, depreciation and audits. | Snipe-IT, GLPI |

## Analytics

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 16 | bi-dashboards | Tableau, Power BI, Looker | Connect databases, ask questions with a query builder or SQL, build charts and dashboards with filters, schedules and sharing. | Metabase, Apache Superset, Redash |
| 23 | product-analytics | Mixpanel, Amplitude | Track user events and properties: funnels, retention, cohorts and user paths. Unlike `@specfork/web-analytics`, it follows users and events, not page views. | PostHog |
| 48 | session-replay | Hotjar, FullStory | Record user sessions in the browser and replay them, click and scroll heatmaps, with privacy masking. | OpenReplay, PostHog |

## Marketing

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 20 | newsletter | Substack, Beehiiv | Publish posts to a website and subscribers' inboxes, free and paid subscriptions, an archive and growth stats. | Ghost |
| 31 | email-marketing | Mailchimp, Brevo | Lists and segments, campaigns from templates, double opt-in, scheduled sends, bounces and unsubscribes, open and click stats. | listmonk, Mautic, Keila |
| 34 | social-scheduler | Hootsuite, Buffer | Plan posts for several social accounts on a calendar, with a queue, approvals, publishing on time and post stats. | Postiz, Mixpost |
| 45 | link-shortener | Bitly, Rebrandly | Short links on your own domain, custom slugs, QR codes, expiry, and click stats by country, referrer and device. | Shlink, YOURLS, Kutt |
| 46 | link-in-bio | Linktree | One public profile page with links, social icons, themes, scheduled links and click stats. | LinkStack, LittleLink |
| 73 | website-builder | Wix, Squarespace | Websites from page templates and sections, a visual editor, navigation, a blog, forms, custom domain and SEO settings. | WordPress, Webstudio |

## Commerce

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 28 | online-store | Shopify, BigCommerce | Products with variants and stock, cart and checkout, discounts, shipping and taxes, orders, refunds and a storefront. | Medusa, Saleor, WooCommerce |
| 56 | event-ticketing | Eventbrite | Event pages, ticket types and quotas, promo codes, checkout, e-tickets with QR codes and check-in at the door. | pretix, Hi.Events |
| 74 | memberships | Patreon, Buy Me a Coffee | Creators offer paid tiers; members get gated posts and perks; one-off tips, payouts and messages to members. | Ghost (members) |
| 75 | digital-products | Gumroad, Lemon Squeezy | Sell downloads, licence keys and pay-what-you-want products, with checkout, receipts, discount codes and affiliates. | few; mostly store plugins |
| 76 | subscription-billing | Chargebee, Recurly | Plans and subscriptions, trials, proration, usage-based charges, invoices, failed-payment retries and a customer portal. | Lago, Kill Bill |
| 78 | point-of-sale | Square Point of Sale, Lightspeed | Ring up sales on a tablet: product grid, barcodes, cash and card, receipts, refunds, shifts and daily reports. | Odoo Point of Sale, uniCenta oPOS |
| 99 | restaurant-reservations | OpenTable, Resy | Book a table online by party size and time, a table plan, deposits, a waitlist and guest notes. | few |

## Finance and paperwork

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 32 | e-signature | DocuSign, Dropbox Sign | Upload a document, place fields, send to signers in order, sign in the browser, with an audit trail and a sealed PDF. | Documenso, DocuSeal, OpenSign |
| 40 | invoicing | FreshBooks, Zoho Invoice | Clients, quotes, invoices with taxes, recurring invoices, online payment, reminders and payment tracking. | Invoice Ninja, InvoiceShelf |
| 41 | accounting | QuickBooks, Xero | Double-entry books: chart of accounts, journals, bank reconciliation, sales and purchases, VAT and financial statements. | Akaunting, Bigcapital, GnuCash |
| 50 | shared-expenses | Splitwise | Groups share costs with equal or custom splits, balances, simplified debts, settling up and several currencies. | Spliit, IHateMoney |
| 58 | portfolio-tracker | Empower, Kubera, Sharesight | Accounts and holdings, transactions and prices, net worth over time, allocation, dividends and performance. | Ghostfolio, Wealthfolio |
| 70 | subscription-tracker | Rocket Money | Track recurring subscriptions, monthly and yearly cost, renewal reminders and categories. | Wallos |
| 77 | expenses | Expensify, Zoho Expense | Employees capture receipts into expense reports, with approvals, reimbursement, spending policies and mileage. | Odoo Expenses |

## People and operations

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 71 | applicant-tracking | Greenhouse, Lever, Workable | Job posts, a careers page, applications, pipeline stages, interview scorecards and offers. | OpenCATS, Odoo Recruitment |
| 72 | hr-records | BambooHR, Personio | Employee records, an org chart, time-off policies and requests, documents and onboarding checklists. | OrangeHRM, Frappe HR |
| 92 | stock-inventory | Sortly, inFlow, Zoho Inventory | Items, locations and stock levels, receipts and moves, low-stock alerts, barcodes and stock counts. | InvenTree |
| 94 | shift-scheduling | When I Work, Deputy, Homebase | Plan staff shifts by role and location, availability, swaps and open shifts, clock in and out, timesheets. | few |
| 96 | class-booking | Mindbody, Glofox | Studios and gyms publish a class timetable; members book places with passes or memberships, waitlists and check-in. | few |
| 97 | property-management | Buildium, AppFolio | Properties and units, tenants and leases, rent charges and payments, maintenance requests and owner statements. | few |
| 98 | field-service | Jobber, Housecall Pro | Quotes, jobs and visits on a dispatch calendar, technician checklists on the phone, invoices and a client page. | few |

## Support and feedback

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 52 | help-desk | Zendesk, Freshdesk | Tickets from email and web forms with priorities, SLAs, assignment rules, macros, a customer portal and satisfaction ratings. Unlike `@specfork/support-inbox` (conversations and chat widget), it is ticket- and SLA-centred. | Zammad, osTicket, FreeScout |
| 53 | help-center | Zendesk Guide, Help Scout Docs | Public help articles in categories, search, several languages, article feedback and suggested articles on the contact form. | few; wikis are used instead |
| 64 | feedback-board | Canny, UserVoice | Users post and upvote ideas; the team sets statuses, merges duplicates, and shows a public roadmap and changelog. | Fider, ClearFlask |

## Education

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 79 | course-platform | Teachable, Thinkific, Kajabi | Sell online courses: video and text lessons, drip schedules, quizzes, progress, certificates and student accounts. | Moodle, Open edX |
| 80 | flashcards | Quizlet, Brainscape | Card decks, study modes, spaced-repetition scheduling, shared decks and progress stats. | Anki |
| 81 | live-quiz | Kahoot!, Quizizz | Host a timed quiz game; players join with a PIN on their phones, score by speed and accuracy, and see a leaderboard. | ClassQuiz |
| 95 | classroom | Google Classroom, Schoology | Teachers run classes: rosters by join code, assignments with due dates, submissions, grading with rubrics and announcements. | Moodle, Canvas LMS |

## Personal and home

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 49 | recipes | Paprika, Whisk | Save recipes from web pages, scale servings, plan meals for the week and turn the plan into a shopping list. | Mealie, Tandoor, KitchenOwl |
| 84 | book-tracker | Goodreads, StoryGraph | Shelves of books read and to read, progress, ratings and reviews, reading goals and stats. | BookWyrm |
| 85 | watch-tracker | Letterboxd, Trakt, TV Time | Log films and episodes watched, ratings, lists, a watchlist, upcoming episodes and yearly stats. | Yamtrack |
| 86 | trip-planner | TripIt, Wanderlog | Trips with dates, bookings forwarded by email, a day-by-day itinerary, a map, shared editing and a budget. | AdventureLog |
| 87 | shopping-list | AnyList, OurGroceries | Shared lists that update live, items sorted by aisle, quantities, history and favourite items. | Grocy, KitchenOwl |
| 88 | family-organizer | Cozi, FamilyWall | A family calendar, to-dos, chores, shopping lists and a meal plan shared by the household. | few |
| 89 | activity-tracker | Strava, Garmin Connect | Upload GPS activities: maps, splits, pace and heart rate, personal records, segments and followers. | FitTrackee, Endurain |
| 90 | journal | Day One | Dated entries with photos, place and weather, tags, on-this-day memories, encryption and export. | few |
| 91 | cycle-tracker | Flo, Clue | Log periods and symptoms, predict the next period and fertile window, reminders, data kept private on the device. | drip |

## Reserve

Spares, next in demand order, to swap in if the owner drops an entry. Not part of the 100.

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 101 | product-roadmap | Productboard, Aha! | Product ideas and features, prioritisation scores and roadmap timelines. | few |
| 102 | mind-map | MindMeister, XMind | Mind maps with branches, notes, icons, collaboration and outline export. | Wisemapping |
| 103 | ab-testing | Optimizely, VWO | Experiments with variants, traffic split, goals and statistical results. | GrowthBook |
| 104 | log-search | Papertrail, Loggly | Collect app logs, live tail, search, saved queries and alerts. | Graylog, OpenObserve |
| 105 | cron-monitor | Cronitor, Dead Man's Snitch | Scheduled jobs ping in; alert when a run is late or fails. | Healthchecks |
| 106 | secrets-manager | Doppler, 1Password Secrets Automation | Secrets per project and environment, access control, versions and injection into apps. | Infisical |
| 107 | video-hosting | Vimeo, Wistia | Upload and stream videos with an embeddable player, privacy settings and view stats. | PeerTube |
| 108 | podcast-hosting | Buzzsprout, Transistor | Host episodes, publish the RSS feed, a show website and download stats. | Castopod |
| 109 | proposals | PandaDoc, Proposify | Proposals and quotes from templates, pricing tables, e-signature and view tracking. | few |
| 110 | changelog | Beamer, Headway | Product update posts in an in-app widget, with reactions and email digests. | few |
| 111 | desk-booking | Robin, Skedda | Book desks and rooms on a floor plan, check-in and release of no-shows. | few |
| 112 | sports-team | TeamSnap, Spond | Team rosters, game and practice schedule, availability replies and fees. | few |
| 113 | donations | Donorbox, Givebutter | Donation forms, recurring gifts, campaigns, donor records and receipts. | few |
| 114 | vehicle-log | Fuelly, Drivvo | Fuel, service and expenses per vehicle, consumption and service reminders. | LubeLogger |
| 115 | medication-tracker | Medisafe | Medication schedule, dose reminders, taken or skipped log and refill alerts. | few |
