# Sources

**Status:** Draft · **Prefix:** SRC

## Purpose

Connect databases safely and describe their tables so people can ask questions without knowing the schema.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Source | id, team, name, engine, host, port, database, user, secret | ids, text, enum, text, int, text, text, encrypted | yes | engine: any SQL database with a driver; secret encrypted at rest |
| Source | ssl, tunnel, sync_every_hours | bool, {host, user, key}, int | no | sync 1–168 h |
| Table | source, schema, name, display_name, description, visible | ids, text | yes | hidden tables don't appear in the builder |
| Column | table, name, type, semantic_type, display_name, visible | ids, text, enum, enum, text, bool | yes | semantic: id, foreign_key, category, currency, email, url, created_at, latitude, longitude |
| Column | foreign_key_to | column id | no | used for joins and drill-through |
| Access | source, group, level | ids, enum | yes | level: none, builder (query builder only), sql |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRC-1 | Admins add a source by testing the connection first; a failing test shows the driver's error and nothing is saved. | given a wrong password, when tested, then the error is shown and the source isn't saved |
| SRC-2 | Every query to a source runs in a read-only transaction, so no question can change data. | given an SQL question "DELETE FROM t", when run, then the database refuses it and nothing is deleted |
| SRC-3 | Schema sync lists tables and columns on a schedule and on demand; new ones appear, dropped ones are marked missing and questions using them show an error. | given a dropped column used by a question, when the question runs, then it shows "column missing" |
| SRC-4 | Semantic types are guessed from names and values (an `email` column with @ values → email; `*_id` → foreign key when a matching table exists) and can be changed by admins. | given column customer_id and table customers, when synced, then it is a foreign key to customers.id |
| SRC-5 | Group access decides per source who sees nothing, who uses only the builder and who writes SQL; a person in several groups gets the highest level. | given Ana in groups with builder and sql, when she opens the SQL editor on that source, then it is allowed |
| SRC-6 | Row-level rules limit a group to rows where a column equals a user attribute (for example `region = user.region`), applied to every builder question. | given Ben with region EU and a rule on orders.region, when he counts orders, then only EU orders count |
| SRC-7 | People with only builder access can't see SQL or questions written in SQL on that source. | given a builder-only user, when they open an SQL question, then the error is `forbidden` |
| SRC-8 | Connection secrets are never shown again after saving; changing them needs the full value. | given a saved source, when an admin opens it, then the password field is empty |

## Examples

- wrong password → error, not saved
- "DELETE FROM t" → refused, read-only
- customer_id + customers table → foreign key
- Ben (EU) counts orders → EU rows only
