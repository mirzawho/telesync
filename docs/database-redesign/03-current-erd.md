# Current entity and ownership map

[Catalog keys and foreign-key graph](catalog-keys.md) gives primary identity, natural/unique keys and every parent/action for each table. Children are the inverse edges. `[id]` in the domain map means the local row; an external identifier is meaningful only in its stated namespace. Frequencies below are generating events, not measured traffic rates.

```mermaid
erDiagram
  users ||--o{ telegram_accounts : owns
  telegram_accounts ||--o{ managed_channels : registers
  telegram_accounts ||--o{ channel_categories : scopes
  categories ||--o{ channel_categories : groups
  managed_channels ||--o{ webhook_sources : observed
  webhooks ||--o{ webhook_sources : subscribes
  managed_channels ||--o| workflows : configures
  workflows ||--o{ workflow_destinations : targets
  managed_channels ||--o{ automation_events : observed
  automation_events ||--o{ automation_event_sources : seen_by
  automation_events ||--o{ webhook_deliveries : dispatch
  webhooks ||--o{ webhook_deliveries : receives
  webhook_deliveries ||--o{ webhook_attempts : tries
  workflows ||--o{ workflow_runs : executes
  automation_events ||--o{ workflow_runs : starts
  workflow_runs ||--o{ workflow_publications : publishes
  channel_copy_operations ||--o{ channel_copy_items : copies
```

|Entity|Owner / external reference and common lookup|Writes, growth, lifecycle|
|---|---|---|
|users|Local user ID, NOCASE username for login|Operator CRUD; parent of accounts and grants|
|telegram_accounts|User FK; opaque account ID; conditional owner/server/remote-user uniqueness|Login, profile/session refresh, soft removal and quarantine; not interchangeable with a server definition|
|managed_channels|Account FK; numeric remote channel under account; address local row by ID|Registration/upsert and sync; per subscription, cascading dependants|
|categories / channel_categories|Category owner or operator; membership by account + decimal channel string, category ID|Folder CRUD and assignments; one row per selection even before registration; cascades from category/account|
|user_permissions|User + global permission|Small set replaced per grant change|
|user_channels_permission / user_categories_permission / user_wordpress_permission|User FK and type-specific local FK; action + effect|Legacy rows may survive; not loaded by normal permissions store; cascade on referenced resource/user|
|webhooks / webhook_sources|Config ID, author and execution owner/account; local channel + webhook membership|Settings writes replace subscriptions; dispatch queries by observed channel. A hook can have multiple sources.|
|webhook_deliveries / webhook_attempts|One hook/event; one attempt sequence per delivery; ownership via hook|One delivery per matching event; retry bumps attempt count and appends attempt. History grows with dispatch/retry; do not prune based on age without replay policy.|
|workflows / workflow_destinations|One workflow per source registration; one or more ordered targets scoped independently of source|Settings CRUD, revisions; read by source/ID and load targets. Target deletion semantics differ from workflow deletion.|
|workflow_runs / workflow_publications|One workflow/event; output keyed by run and scoped destination; remote message/post/result are history|Per invocation / per destination; retries update persisted status. History and external-effect dedup are coupled.|
|automation_events / automation_event_sources|Event ID, account/type/network/channel/message/revision; observers keyed by event/route|Per message/edit, repeated observations upsert provenance. FK to registration; account snapshots and source identity not all constrained together.|
|automation_jobs|Local lease ID; kind/target/event uniqueness; bound account and owner checked on claim|One job per unit of work; frequent status/lease updates; terminal rows remain relevant to diagnostics and dedup.|
|publish_operations|User + account-or-NULL + idempotency key; destination and request hash describe what was reserved|One keyed request, retries reopen failed row; success/unknown suppress duplicate remote effects. No safe arbitrary TTL established.|
|message_send_operations / message_edit_operations|Local and public IDs; user/destination/optional key. See respective unique predicates.|Per user operation; update stage, retries and media state. Remote IDs/results survive execution.|
|channel_creation_operations|Local ID; user/client/key; optional account, remote result and local registration|Per create request and partial completion. User ID and local result are not both enforced FKs.|
|channel_copy_operations / channel_copy_items|Public operation ID; user, source/destination account + local registration, remote snapshots; one item per source message per copy|One run can create many items; retries and outcome reconciliation need durable message mapping.|
|wordpress_sites / wordpress_site_categories|Site ID, URL unique; user owner nullable; site/category pair|Settings + categorization. Site data independent of Telegram account. Bridge cascades from both ends.|
|automation_update_states / automation_channel_pts / automation_peer_hashes / automation_checkpoints|Worker update cursor/peer namespace; actual composite keys still contain client key, not uniformly account-first|State overwritten on observation; needed for recovery and access, not interchangeable with registry rows|
|automation_outbound_messages|Network/client/remote channel/message; origin metadata|Append on outgoing message for loop suppression; not owned via a local-channel FK|
|login_attempts / legacy_session_adoptions|Owner-scoped login ID / audit of explicit adoption|Login transitions and expiry; immutable adoption evidence. No blanket deletion policy inferred.|
|connection_telemetry_samples / hardware_resource_samples / wordpress_monitoring_samples|Account/time / host time / site/time; connection account is text with **no FK**|Timer-driven; time-range reads and pruning, details in [benchmarks](13-benchmarks.md)|
|schema_version / sqlite_sequence|Migration ledger / SQLite internal sequence state|One row per applied migration / SQLite-managed. Not API entities.|

Daily/monthly volumes for event-driven tables require event, fan-out, retry and retention distributions. A monthly run count cannot be inferred from how many channels exist.
