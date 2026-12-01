# Migration declarations vs runtime

[Ledger by migration](migration-ledger.md) lists created, dropped and renamed objects for all 34 versions. [`catalog.json`](catalog.json) gives the actual final definitions; name survival alone does not guarantee identical keys. Re-inspecting the same fresh fixture through the read-only path produced an identical catalog. This checks the inspection path; it is not independent deployment evidence.

|Area|Source history|Effective result / consequence|
|---|---|---|
|Registration|v1 `(client_key, channel_id)` unique; v21 rebuild preserves local IDs|Unique `(account_id, channel_id)` plus **non-unique** route/remote index. Old server-only lookups can match multiple accounts.|
|Category bridge|v2 reverse category index; v22 copies assignments, drops old table|PK `(account_id, channel_id TEXT, category_id)`. Old category-leading index disappeared with old table. New account-leading index overlaps PK prefix. No FK to a managed registration.|
|Publish|v7 user/key; v21 nullable account; v23 guarded backfill and rebuild|Unique expression on `(user_id, COALESCE(account_id,''), idempotency_key)`; unresolved history remains NULL. No deployed migration needed to establish account-scoped uniqueness.|
|Other operations|v25 replaced send-key index; v27 added copy runs/items|Send, edit, create, copy do **not** all have identical scopes. Do not apply one global idempotency migration.|
|Jobs and triggers|v18/19/27 job rebuilds, v21/32 event rebuilds|Current eight triggers are enumerated in catalog. `automation_jobs.event_id` is not a general FK. Some kinds have insert/cleanup triggers, direct send does not.|
|Category naming|v24 owner; v31 category rebuild|`(name_scope_user_id, name COLLATE NOCASE)` is unique; owner FK can be set NULL. Do not derive name scope on read from a nullable owner.|
|Events|v32 adds revision|A second edit to the same message can be a distinct event. An index or dedup implementation that ignores revision would be wrong.|
|Permissions|Three FK-backed resource tables remain|`PermissionsOf` only loads global permissions. Table existence and historical authorization comments do not prove live assignment semantics.|
|Statistics|v26, v28–29, v33–34|Connection, hardware and WordPress samples are separate; account profile columns exist. A v22 test fixture using today's account writer tries to write a v34-only column before the upgrade.|

**Deployment drift unknown.** Run `tools/catalog_report.py compare --other COPY.json`. Investigate missing triggers, different index predicates, FK actions, unexpected columns and gaps in recorded versions. SQLite-maintained statistics after `ANALYZE` can introduce expected extra objects. A matching `MAX(version)` or a clean FK check alone is insufficient: neither checks polymorphic targets nor the owner behind a valid account FK.
