# Durable media transfers — preparation design

This is a proposed implementation contract, not evidence that the system exists.
Read with `durable-media-transfers.md`. Publication safety takes priority over
automatic recovery. No code below authorizes sending historical unknown items.

## Verified deployment and boundaries

- `cmd/telesync/runtime.go:538-559,638,1344-1350` owns a daemon lock, opens
  `<data_dir>/channels.db`, launches the same binary as child processes, and
  addresses account workers through private Unix sockets. `Dockerfile:66-80`
  runs the daemon and its child workers in one non-root container with `/data`
  as a volume. `internal/supervisor/supervisor.go:1-7,84-107` supervises
  individual account processes and restarts within a budget. A disconnected
  Telegram session does not by itself cause a liveness restart.
- `cmd/telesync/runtime.go:1123-1201` also opens the SQLite store for account
  worker startup and loads sealed session state; `internal/runtime/runtime.go`
  `RunWorker` gives one manager and socket to one account. Thus it is incorrect
  to assert only the daemon can open the database. No distributed worker or
  cross-host transport is established by these paths.
- `internal/worker/server.go:88-97` sets 15s read and 60s write timeouts;
  public HTTP in `internal/runtime/runtime.go:358-364` sets 30s read and 120s
  write timeouts. Existing synchronous media paths must not inherit these as a
  total transfer deadline. `internal/staging/staging.go` already owns files,
  owner sidecars, 32KiB copying, randomized names and SHA-256 metadata. Direct
  sends already stage and enqueue (`internal/sending/service.go:1-15,81-96`).
- `uploader.FromFile` obtains a known size from `Stat`; `FromReader` has an
  explicit small-file warning. gotd's `Progress.Chunk` reports confirmed upload
  bytes. This is not a byte-level resume guarantee.

**Supported scope:** a single daemon and local supervised workers as above.
Use daemon-owned durable staging, and bounded byte-range RPC between daemon and
workers; never pass filesystem paths across a worker boundary. Independently
hosted workers are not supported by the current Unix-socket deployment and
must not be advertised as supported: a future authenticated, encrypted remote
transport needs its own deployment/security design. An injected socket dialer
and independently rooted test directories exercise the no-shared-path property.
Durability requires persistent `data_dir` and staging storage; loss of that
volume is not recoverable. Validate that configured paths are on persistent,
writable storage at startup; filesystem mount persistence itself is an operator
responsibility.

## Proposed execution and external side-effect fence

1. The daemon owns a durable transfer record per logical destination publication,
   including one member per album. Existing queue jobs orchestrate or resume a
   parent, but must suspend rather than occupy general-purpose worker slots
   while a child transfer runs. A dedicated bounded transfer executor shares
   the existing durable queue/claim machinery, not a separate in-memory queue.
2. Source RPC exposes bounded range reads. The daemon writes secure stage files
   with bounded buffers. Destination RPC offers bounded, individually timed
   chunks and a durable operation protocol; bytes are staged on the destination
   under an opaque reference, not a path. A chunk is acknowledged only after
   durable write/checkpoint, and retransmission at the same offset verifies hash.
   A control submission returns only after the operation record is committed.
   There is no RPC connection spanning Telegram upload.
3. The destination worker uploads from a known-size file under its own lifecycle
   context. Upload callbacks and worker heartbeats are separately checkpointed.
   Each chunk/RPC has a timeout, not the overall operation. Persist flood-wait
   `not_before` and suspend stall checking while waiting. Enforce per-transfer
   inactivity timeout only on phases requiring byte progress.
4. **Publication permit:** the authoritative database executes a compare-and-set
   transaction requiring the current unique token, generation, unexpired lease,
   no cancellation and `upload_ready`. It atomically records the immutable
   Telegram random IDs and `publish_intent`/permit nonce BEFORE the worker is
   told it may invoke `messages.sendMedia` or an album send. A permit is issued
   at most once for a logical publication. The worker may invoke only once for
   that nonce. After a permit exists, lease loss, worker loss, cancellation,
   missing acknowledgement, or persistence failure means `unknown_delivery`;
   no other owner may issue another permit or send, even if the old worker might
   still be alive. A crash between permit commit and invocation can therefore
   create a false unknown: intentional safety over availability.
5. A confirmed acknowledgement and destination IDs are persisted atomically
   with the publication and parent result. A late result can reconcile an
   unknown only via a separate nonce-bound evidence operation that validates
   the originally issued permit and destination identity; it must not grant
   ownership to the stale worker or authorize another send. If evidence is not
   available, retain unknown for explicit reconciliation. Stable Telegram
   random IDs are defense in depth, not a claim of exactly-once delivery.
6. A lease is not an external side-effect fence. Before permit issuance the
   prior worker may continue read/upload work, but cannot obtain the permit
   after ownership loss. After permit issuance a new owner may monitor/reconcile
   but never publish. An already-issued permit cannot be revoked reliably.

### Claim/fencing contract

Each claim uses a fresh 128-bit random token and a monotonically increasing
generation, in the same transaction as the eligibility/ordering guard. All
mutating operations, including progress, upload-ready, intent, result, retry,
release and terminal completion, compare `(id, token, generation, lease_until
> database_now, status)` and affect exactly one row; zero means `ErrLeaseLost`.
Never reuse process/slot names as a fencing credential. Renew at `lease/3`
independent of byte progress; a missed/failed renewal cancels the operation
context and makes subsequent writes fail closed. Use a monotonic timer locally;
SQLite timestamps use one daemon time authority; avoid clocks from remote
hosts. A transfer executor waking after expiry must not revive an old token.
Heartbeats and progress are different fields. Lease expiry allows recovery of
pre-permit work only; stage files are validated before reuse.

Cancellation marks intent transactionally and cancels active lifecycle contexts.
Before permit it prevents publication; after permit it cannot prove delivery
did not happen and must produce or retain unknown. Shutdown stops acceptance,
cancels work, checkpoints, and waits a bounded cleanup period; it does not
rewrite in-flight publish as safe to retry.

### State machine

`pending → resolving_source → downloading → media_ready → transferring →
uploading → upload_ready → publishing → completed`. Stage transitions require
the current fence. `waiting_for_retry` has a persisted `retry_at` and resumes
only its last safe stage; `waiting_for_flood_limit` has Telegram's unshortened
`not_before`; `recovering` verifies the last durable checkpoint. `paused`
retains the checkpoint without a lease; `cancelled` is terminal only before a
permit; `failed` is reserved for classified permanent pre-permit failures.
Once a permit is issued, loss of a confirmed result transitions to
`unknown_delivery` and requires reconciliation. A successful upload alone
never transitions to completed. For an album the stage and permit represent
the whole ordered group, with per-member checkpoints and stable identities.
State changes and parent continuation are atomic within the database, with an
outbox or transactional queue insertion preventing lost wakeups after restart.

## Database contracts

Add forward-only migration after current 39 in
`internal/channelstore/migrate.go`; verify the latest version at implementation.
Do not alter old rows or reset unknown outcomes.

### Phase 1 checkpoint: additive claim columns

The following SQL is an isolated, **partial** migration proposal. It does not
make existing code use fencing and is not the complete migration requested.
It must not be applied to production before the implementation gate.

```sql
ALTER TABLE automation_jobs ADD COLUMN lease_generation INTEGER NOT NULL DEFAULT 0
  CHECK (lease_generation >= 0);
ALTER TABLE automation_jobs ADD COLUMN lease_token TEXT NOT NULL DEFAULT ''
  CHECK (lease_token = '' OR (length(lease_token) = 32 AND lease_token NOT GLOB '*[^0-9a-f]*'));
CREATE INDEX automation_jobs_fenced_lease_idx
  ON automation_jobs (status, locked_until, lease_generation);
```

Legacy rows keep their exact state and have empty token/generation 0. Empty
token is never proof of a valid new claim. During rollout the daemon must stop
old binaries before migration and treat legacy in-flight rows according to the
existing parent-specific unknown/recovery policies; a blanket `pending` reset is
unsafe. Every new claim increments generation and generates a new crypto-random
128-bit lowercase hex token in the same guarded transaction. All renew, finish,
fail and release operations must check token, generation and unexpired lease.
No production schema or old behavior is modified during preparation.

Important concrete gap: migration 27's `automation_jobs.job_type` uses a closed
`CHECK` (see `internal/channelstore/migrate.go:1338-1358`) and contains
cross-table triggers. Adding a `media_transfer` kind requires a full table
rebuild, preserving all rows, indexes and triggers including references from
other tables and ensuring a `media_transfer` ownership-validation trigger.
The prior proposal did not include that rebuild. Its exact statements and
foreign-key behavior remain to be written and verified against the actual
version-39 database; the additive fragment is not enough.

### Queue rebuild candidate (Phase 1, not a complete migration)

This candidate replaces the additive-column fragment above; do not run both.
Migration 40 must set `rebuildsReferencedTable: true`: the existing runner
disables foreign keys and enables `legacy_alter_table` before beginning the
transaction, then runs `PRAGMA foreign_key_check` before writing version 40.
The table-owned triggers are removed by DROP TABLE. The three triggers on other
tables must be explicitly dropped before the table is dropped, then restored.
All other existing indexes and triggers must be checked against the actual v39
database rather than inferred from an older migration. This SQL is a candidate
for the queue-rebuild section only, not a complete migration.

```sql
CREATE TABLE automation_jobs_v40 (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 event_id TEXT NOT NULL,
 job_type TEXT NOT NULL CHECK(job_type IN ('webhook_delivery','workflow_run','telegram_message_send','telegram_message_edit','telegram_channel_copy','media_transfer')),
 target_id INTEGER NOT NULL CHECK(target_id > 0),
 status TEXT NOT NULL CHECK(status IN ('pending','processing','retry_wait','succeeded','failed','cancelled')),
 attempt_count INTEGER NOT NULL DEFAULT 0 CHECK(attempt_count >= 0),
 max_attempts INTEGER NOT NULL CHECK(max_attempts > 0),
 available_at TEXT NOT NULL,
 locked_by TEXT NOT NULL DEFAULT '',
 locked_until TEXT,
 last_error_code TEXT NOT NULL DEFAULT '',
 last_error_message TEXT NOT NULL DEFAULT '',
 created_at TEXT NOT NULL,
 updated_at TEXT NOT NULL,
 completed_at TEXT,
 account_id TEXT REFERENCES telegram_accounts(id) ON DELETE CASCADE,
 owner_user_id INTEGER,
 paused INTEGER NOT NULL DEFAULT 0 CHECK(paused IN (0,1)),
 lease_generation INTEGER NOT NULL DEFAULT 0 CHECK(lease_generation >= 0),
 lease_token TEXT NOT NULL DEFAULT '' CHECK(lease_token = '' OR (length(lease_token) = 32 AND lease_token NOT GLOB '*[^0-9a-f]*')),
 UNIQUE(job_type,target_id,event_id)
);
INSERT INTO automation_jobs_v40
 (id,event_id,job_type,target_id,status,attempt_count,max_attempts,available_at,
  locked_by,locked_until,last_error_code,last_error_message,created_at,updated_at,
  completed_at,account_id,owner_user_id,paused)
 SELECT id,event_id,job_type,target_id,status,attempt_count,max_attempts,available_at,
  locked_by,locked_until,last_error_code,last_error_message,created_at,updated_at,
  completed_at,account_id,owner_user_id,paused FROM automation_jobs;
DROP TRIGGER automation_jobs_event_delete;
DROP TRIGGER message_edit_operations_job_delete;
DROP TRIGGER channel_copy_operation_job_delete;
DROP TABLE automation_jobs;
ALTER TABLE automation_jobs_v40 RENAME TO automation_jobs;
CREATE INDEX automation_jobs_claim_idx ON automation_jobs(status,available_at);
CREATE INDEX automation_jobs_lease_idx ON automation_jobs(status,locked_until);
CREATE INDEX automation_jobs_target_idx ON automation_jobs(job_type,target_id,id);
CREATE INDEX automation_jobs_account_idx ON automation_jobs(account_id);
CREATE INDEX automation_jobs_fenced_lease_idx ON automation_jobs(status,locked_until,lease_generation);
CREATE TRIGGER automation_jobs_event_insert BEFORE INSERT ON automation_jobs
 WHEN NEW.job_type IN ('webhook_delivery','workflow_run')
 AND NOT EXISTS (SELECT 1 FROM automation_events WHERE id=NEW.event_id)
 BEGIN SELECT RAISE(ABORT,'automation_jobs.event_id names no automation event'); END;
CREATE TRIGGER automation_jobs_event_delete AFTER DELETE ON automation_events
 BEGIN DELETE FROM automation_jobs WHERE event_id=OLD.id
 AND job_type IN ('webhook_delivery','workflow_run'); END;
CREATE TRIGGER automation_jobs_edit_operation_insert BEFORE INSERT ON automation_jobs
 WHEN NEW.job_type='telegram_message_edit'
 AND NOT EXISTS (SELECT 1 FROM message_edit_operations WHERE public_id=NEW.event_id)
 BEGIN SELECT RAISE(ABORT,'automation_jobs.event_id names no message edit operation'); END;
CREATE TRIGGER message_edit_operations_job_delete AFTER DELETE ON message_edit_operations
 BEGIN DELETE FROM automation_jobs
 WHERE event_id=OLD.public_id AND job_type='telegram_message_edit'; END;
CREATE TRIGGER automation_jobs_channel_copy_insert BEFORE INSERT ON automation_jobs
 WHEN NEW.job_type='telegram_channel_copy' AND NOT EXISTS (
 SELECT 1 FROM channel_copy_operations o
 WHERE NEW.event_id=o.public_id || '#run-' || o.run_number
 AND NEW.account_id=o.destination_account_id AND NEW.owner_user_id=o.user_id
 AND NEW.target_id=o.destination_channel_id)
 BEGIN SELECT RAISE(ABORT,'automation_jobs.event_id names no matching channel copy run'); END;
CREATE TRIGGER channel_copy_operation_job_delete AFTER DELETE ON channel_copy_operations
 BEGIN DELETE FROM automation_jobs WHERE job_type='telegram_channel_copy'
 AND event_id LIKE OLD.public_id || '#run-%'; END;
```

The new `media_transfer` insertion validation trigger is deliberately absent
from this fragment: its owning transfer table and final parent-creation
transaction are not yet finalized. The fragment by itself must not be used as
the production migration or presented as preserving security semantics.

**Isolated candidate validation:** A database made by `channelstore.Open` at
version 39 was populated with six `telegram_message_send` jobs, one per
existing status, retaining their IDs. Python `sqlite3` executed this fragment
with `foreign_keys=OFF` and `legacy_alter_table=ON`. Comparing all original
queue columns showed all six rows unchanged; all pre-existing queue-related
index and trigger **names** remained; the two new columns had defaults
`(0,'')`; `foreign_key_check` returned no rows; `integrity_check` returned `ok`;
and an invalid job type was rejected. This is not validation of trigger
functionality, all job types, real owner relations, migration version handling,
rollback, or the complete migration. The SQL was executed only against the
temporary database at `.../telesync-phase1-rebuild.qkIc9Aj2/channels.db`.

### Phase 1 checkpoint: transfer tables

This is a second isolated SQL draft, **not final** until the queue rebuild,
parent integration and transactional operations are completed. `*_at` fields
are UTC RFC3339Nano text as used by the store. Sensitive worker references are
not public API values. The logical `parent_kind` and `parent_ref` are
polymorphic and intentionally have no SQL foreign key; application acceptance
must verify the real parent and owner in the same transaction. `job_id` may
only become non-null after a valid transfer queue kind is added.

```sql
CREATE TABLE media_transfers (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 public_id TEXT NOT NULL UNIQUE CHECK(length(public_id) = 32),
 owner_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 source_account_id TEXT REFERENCES telegram_accounts(id) ON DELETE RESTRICT,
 destination_account_id TEXT NOT NULL REFERENCES telegram_accounts(id) ON DELETE RESTRICT,
 source_local_channel_id INTEGER REFERENCES managed_channels(id) ON DELETE RESTRICT,
 destination_local_channel_id INTEGER NOT NULL REFERENCES managed_channels(id) ON DELETE RESTRICT,
 source_message_id INTEGER CHECK(source_message_id IS NULL OR source_message_id > 0),
 destination_channel_id INTEGER NOT NULL CHECK(destination_channel_id > 0),
 parent_kind TEXT NOT NULL CHECK(parent_kind IN ('direct_send','manual_copy','channel_copy','workflow')),
 parent_ref TEXT NOT NULL CHECK(length(parent_ref) > 0),
 parent_item TEXT NOT NULL DEFAULT '',
 request_fingerprint TEXT NOT NULL CHECK(length(request_fingerprint) = 64),
 publication_identity TEXT NOT NULL CHECK(length(publication_identity) > 0),
 job_id INTEGER REFERENCES automation_jobs(id) ON DELETE RESTRICT,
 status TEXT NOT NULL CHECK(status IN ('pending','running','waiting_for_retry','waiting_for_flood_limit','recovering','paused','completed','failed','unknown_delivery','cancelled')),
 phase TEXT NOT NULL CHECK(phase IN ('resolving_source','downloading','media_ready','transferring','uploading','upload_ready','publishing','done')),
 cancel_requested INTEGER NOT NULL DEFAULT 0 CHECK(cancel_requested IN (0,1)),
 attempt_count INTEGER NOT NULL DEFAULT 0 CHECK(attempt_count >= 0),
 next_attempt_at TEXT,
 expected_bytes INTEGER CHECK(expected_bytes IS NULL OR expected_bytes >= 0),
 downloaded_bytes INTEGER NOT NULL DEFAULT 0 CHECK(downloaded_bytes >= 0),
 transferred_bytes INTEGER NOT NULL DEFAULT 0 CHECK(transferred_bytes >= 0),
 uploaded_bytes INTEGER NOT NULL DEFAULT 0 CHECK(uploaded_bytes >= 0),
 heartbeat_at TEXT,
 last_progress_at TEXT,
 trace_id TEXT NOT NULL DEFAULT '',
 last_error_code TEXT NOT NULL DEFAULT '',
 last_error_message TEXT NOT NULL DEFAULT '',
 created_at TEXT NOT NULL,
 updated_at TEXT NOT NULL,
 completed_at TEXT,
 UNIQUE(parent_kind,parent_ref,parent_item),
 UNIQUE(owner_user_id,destination_account_id,publication_identity)
);
CREATE INDEX media_transfers_owner_created_idx ON media_transfers(owner_user_id,created_at DESC,id DESC);
CREATE INDEX media_transfers_due_idx ON media_transfers(status,next_attempt_at,id);
CREATE INDEX media_transfers_job_idx ON media_transfers(job_id);
CREATE TABLE media_transfer_parts (
 transfer_id INTEGER NOT NULL REFERENCES media_transfers(id) ON DELETE CASCADE,
 ordinal INTEGER NOT NULL CHECK(ordinal BETWEEN 0 AND 9),
 source_message_id INTEGER CHECK(source_message_id IS NULL OR source_message_id > 0),
 media_kind TEXT NOT NULL CHECK(length(media_kind) > 0),
 mime_type TEXT NOT NULL DEFAULT '',
 original_name TEXT NOT NULL DEFAULT '',
 expected_bytes INTEGER CHECK(expected_bytes IS NULL OR expected_bytes >= 0),
 staged_bytes INTEGER NOT NULL DEFAULT 0 CHECK(staged_bytes >= 0),
 transferred_bytes INTEGER NOT NULL DEFAULT 0 CHECK(transferred_bytes >= 0),
 uploaded_bytes INTEGER NOT NULL DEFAULT 0 CHECK(uploaded_bytes >= 0),
 stage_ref TEXT NOT NULL DEFAULT '',
 stage_sha256 TEXT NOT NULL DEFAULT '' CHECK(stage_sha256 = '' OR length(stage_sha256)=64),
 worker_stage_ref TEXT NOT NULL DEFAULT '',
 random_id INTEGER NOT NULL CHECK(random_id <> 0),
 destination_message_id INTEGER CHECK(destination_message_id IS NULL OR destination_message_id > 0),
 PRIMARY KEY(transfer_id,ordinal),
 UNIQUE(transfer_id,random_id)
);
CREATE TABLE media_transfer_attempts (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 transfer_id INTEGER NOT NULL REFERENCES media_transfers(id) ON DELETE CASCADE,
 job_generation INTEGER NOT NULL CHECK(job_generation > 0),
 worker_operation_id TEXT NOT NULL UNIQUE CHECK(length(worker_operation_id)=32),
 worker_name TEXT NOT NULL,
 phase TEXT NOT NULL,
 heartbeat_at TEXT,
 last_progress_at TEXT,
 started_at TEXT NOT NULL,
 ended_at TEXT,
 error_code TEXT NOT NULL DEFAULT '',
 error_message TEXT NOT NULL DEFAULT '',
 UNIQUE(transfer_id,job_generation)
);
CREATE TABLE media_publication_intents (
 transfer_id INTEGER PRIMARY KEY REFERENCES media_transfers(id) ON DELETE RESTRICT,
 attempt_id INTEGER NOT NULL REFERENCES media_transfer_attempts(id) ON DELETE RESTRICT,
 permit_nonce TEXT NOT NULL UNIQUE CHECK(length(permit_nonce)=32),
 state TEXT NOT NULL CHECK(state IN ('issued','confirmed','rejected','unknown')),
 issued_at TEXT NOT NULL,
 resolved_at TEXT,
 evidence_json TEXT NOT NULL DEFAULT '',
 CHECK((state='issued' AND resolved_at IS NULL) OR (state<>'issued' AND resolved_at IS NOT NULL))
);
CREATE INDEX media_publication_intents_state_idx ON media_publication_intents(state,issued_at);
```

Outstanding integrity requirements before finalizing: validate account
ownership and local-channel/account bindings during acceptance and before
publication; enforce that an intent's `attempt_id` belongs to the same transfer
and is the currently fenced attempt; define safe deletion/retention around
`ON DELETE RESTRICT`; add durable per-chunk checkpoints, stage quota reservation
and replay-safe worker operation fields; and define atomic parent-result
continuations. These are not provided by the SQL above. In particular a field
or CHECK constraint alone is not fencing.

**Actual validation:** on an isolated temporary database created by
`channelstore.Open` at migration 39, both SQL draft blocks executed successfully
under SQLite; `PRAGMA foreign_key_check` returned `[]` and
`PRAGMA integrity_check` returned `ok`. Only empty-schema syntax and integrity
were checked; the full migration, upgrades with rows, constraints, concurrency
and rollback were not validated. No production database was accessed.

* Extend `automation_jobs` with `lease_generation INTEGER NOT NULL DEFAULT 0`
  and `lease_token TEXT NOT NULL DEFAULT ''`. Atomic claim increments generation
  and replaces token. Change all completion/failure/release/renewal predicates
  together; old pre-migration claims are expired/quarantined on startup rather
  than treated as valid tokens.
* Add `media_transfers` with opaque unique public ID; owner user/account;
  source account/local channel/message and destination account/local channel;
  parent kind/public ID/item ID; request fingerprint; status, phase, attempts,
  retry_at, progress counters, expected bytes, last_progress_at, heartbeat_at,
  current token/generation/lease; stage reference, SHA-256 and size; trace ID,
  sanitized error, created/updated/completed times; one logical idempotency key
  bound to destination. `CHECK` counters >= 0 and valid states; index owner +
  created, runnable phase + retry_at, lease expiry, parent identity. Use actual
  existing local foreign keys where their deletion policy is compatible.
* Add `media_transfer_parts` keyed by `(transfer_id, ordinal)`, with metadata,
  size, digest, checkpoint and stable random ID per album member. Enforce
  ordinal and identity uniqueness; existing album ordering remains unchanged.
* Add bounded `media_transfer_attempts` with `(transfer_id, generation)` unique,
  worker identifier, phase times, sanitized errors and progress snapshots;
  retention must never erase a live permit or result.
* Add one `media_publication_intents` row per transfer with unique transfer ID,
  permit nonce, stable identities, immutable destination, invocation/ack
  evidence and remote IDs. No update can erase intent or create a second permit.
  Progress/intent/result and parent transitions are transactional when they
  share SQLite; Telegram and the database remain nontransactional.
* Persist stage reference, hash, size and reservation under owner; quota
  reservation and adoption are transactional. File fsync + atomic rename precedes
  publication of a usable stage record. Reconcile orphan files and reservations
  only after proving no live transfer references them.

## Failure matrix

`P` means permit durably issued; all P cases can have published even if the
worker reports no acknowledgement. `S` means a fully verified staged file.

| Event | Checkpoint and state | Side effect / takeover / retry | Reuse |
|---|---|---|---|
| Download interrupted | committed bytes/hash boundary; retry_wait | No P; takeover and stage retry safe | Resume only if range and integrity validate; otherwise restart download |
| Upload interrupted | S; upload checkpoint diagnostic | No P; takeover and upload restart safe | S yes; no claimed byte resume |
| Worker restart | last fenced checkpoint | No P: recover; P: unknown, no resend | Validate S |
| Daemon restart | SQLite + committed stages | No P: recover; P: unknown, no resend | Validate S |
| Lease expires while healthy | last durable checkpoint; old ctx cancelled | No P: fenced takeover; P: quarantine; heartbeat cannot extend expired claim | Verify S |
| Lease expires while stalled | same; stall failure then retry_wait | No P: retry with backoff; P: unknown | Verify S |
| Stale worker resumes | its writes and new permit rejected | Cannot obtain P; old issued P remains uncertain | Never trust its stage without validation |
| Ownership lost before permit | persisted pre-permit checkpoint | CAS refuses P; safe takeover | Verify S |
| Ownership lost with send in flight | P persisted | unknown, no automatic resend or second permit | Keep S until retention permits cleanup |
| Telegram success, DB write fails | P, no confirmed durable result | unknown; reconcile original nonce/response if evidence survives | Keep S; never resend |
| Flood wait | not_before and stage | No P: scheduled retry, no stall; P: only definitive rejection may be classified | S if valid |
| Unknown result | P | quarantine; manual or reliable evidence reconciliation | Retention-limited |
| Disk full | last committed stage/checkpoint | No P: waiting retry or deterministic quota failure | Valid earlier S only |
| User cancels | cancel flag committed | No P: cancel; P: unknown until resolved | Delete only when no live reader |
| Shutdown | last committed checkpoint | No P: recover; P: unknown absent durable ack | Validate S |

## Candidate file-level work and contracts

These are proposal contracts, not existing interfaces. Each error is typed and
sanitized at public boundaries; all new methods accept `context.Context`, and
an operation context derives from the service lifecycle plus explicit job
cancellation, never from the submitting request.

1. `internal/channelstore/automation_jobs.go`: add `ClaimIdentity{Worker,
   Token, Generation}`, `RenewAutomationJob(ctx,id,identity,lease) error`; pass
   identity to complete/fail/release. Claim, renewal and guarded finish are
   individual SQLite transactions. Preserve account and target ordering.
   Tests `internal/automation/queue/queue_test.go` and
   `internal/channelstore/automation_jobs_test.go` cover renewal, ABA, expired
   takeover, cancellation and shutdown.
2. New `internal/channelstore/media_transfers.go`: transactional
   `CreateTransfer`, `ClaimTransfer`, `CheckpointTransfer`, `IssuePublishPermit`,
   `RecordPublishResult`, `CancelTransfer`, `GetTransfer`, and `RecoverTransfers`.
   Check ownership and fence on every mutation; return `ErrLeaseLost`,
   `ErrPublishUnknown`, quota/conflict typed errors. `CreateTransfer` atomically
   inserts the transfer and its durable job or rolls both back. Store tests use
   real SQLite, migrated legacy records and concurrent claims.
3. `internal/automation/queue/queue.go`: renew claims independently, cancel
   handler on lost ownership, use token/generation in all finalization calls.
   Extend `automation.Job` so the fence reaches handlers; adapt every existing
   call site and fake. Ensure provider flood waits are not shortened by the
   existing `MaxBackoff` cap.
4. `internal/staging/staging.go`: add owner-scoped bounded random-access open,
   append/checkpoint/finalize with digest and disk reservation; no exposed path.
   Keep existing direct-send staging compatibility. `staging_test.go` covers
   traversal, no-follow, truncation, fsync/restart, quota and cleanup races.
5. New `internal/mediatransfer/service.go`: `Submit(ctx, actor, input)` validates
   owner/permissions and commits; `Execute(ctx, claim)` drives stages under
   lifecycle context; `Get`, `Cancel`, `Retry` expose owner-scoped state. Store
   and worker interfaces must implement contracts above. Distinguish stage
   failure from P uncertainty; throttle persisted progress to >=1s or >=1MiB
   and flush on transitions. Per-account/global concurrency and fair scheduling
   are enforced before work is claimed, with a separately bounded pool.
6. `internal/rpc/rpc.go`, `internal/rpc/client.go`, `internal/worker/worker.go`
   and `internal/worker/server.go`: add private bounded chunk/operation DTOs,
   worker `Submit`, `Status`, `Cancel`, `WriteChunk`, `Seal`, returning a durable
   operation ID only after commit. Authenticate via existing private socket;
   reject unexpected account, stale fence, invalid offset/hash. Ensure distinct
   bounded request deadlines for chunks and ordinary control; do not increase
   server-wide read/write deadlines. Worker restart reconstructs state.
7. `internal/tgapi` and `internal/gotdclient/send.go`/`album.go`: split upload
   preparation from publication; use file-backed gotd `FromFile` with bounded
   threads and `WithProgress`, and gate the final invocation using the permit.
   Capture member random IDs and confirmed response IDs. Treat upload references
   as short-lived and non-resumable absent proven library support. Adapter tests
   must exercise real gotd uploader against the existing tgtest transport.
8. `internal/automation/publishing/{telegram,send,direct,automation}.go`,
   `internal/sending/service.go`, `internal/channelcopy/service.go`, and
   `internal/automation/workflows/{engine,publish}.go`: converge on Submit/Get;
   persist parent-child relationships and continuation, preserve per-copy item
   ordering, existing replay and unknown states, author reauthorization, album
   semantics and workflow partial outcomes. Existing synchronous routes remain
   synchronous and compatible; add a distinct async route for long media.
   `internal/automation/webhooks/delivery.go` remains outbound webhook delivery,
   not a Telegram publisher; cover event fanout and any documented webhook
   triggers in integration tests rather than inventing inbound semantics.
9. `internal/gateway/publish.go`, `internal/gateway/channel_copy.go`,
   `internal/gateway/gateway.go`: introduce `POST /api/v1/telegram/{client_key}/
   media-transfers` returning 202 only after commit; owner-scoped GET and POST
   cancel/retry under `/api/v1/media-transfers/{id}`. Preserve existing routes;
   use `visible()` on local channel IDs. Never expose stage paths, tokens or
   secrets. Specify exact DTOs and errors in `docs/openapi.yaml`; verify route
   registration and permission tests before implementation.
10. `internal/appconfig/config.go`, `internal/appconfig/starter.go` and config
    docs: separate capacity, retention, lease/heartbeat, progress inactivity,
    request/chunk deadlines, retry, staging quota and max file limits; no
    maximum total duration. Validate positive relationships and defaults.
11. `web/apps/web/app/routes/_panel/copy-queue-detail.tsx` and existing API
    helpers: show owner-scoped real progress and unknown state; do not claim
    completion after upload. Add corresponding tests; avoid rebuilding embedded
    panel assets without inspecting user changes.
12. `cmd/telesync/runtime.go` wires the service, persistent staging, lifecycle
    and executor. `internal/runtime/runtime.go` and `internal/worker/server.go`
    preserve normal control deadlines; media chunk endpoints each have bounded
    exchanges, and user uploads use resumable chunked staging rather than a
    single long HTTP request.

## Acceptance test inventory

Existing Red: `TestExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim` in
`internal/automation/queue/queue_test.go`. The following names are proposed,
not yet written or executed; use `go test ./<package> -run '^<name>$' -count=1`.

| Intended test file | Test names / contract |
|---|---|
| `internal/automation/queue/queue_test.go` | `TestLeaseRenewalAcrossMultipleIntervals`, `TestExpiredClaimCanBeRecovered`, `TestLostLeaseCancelsHandler` |
| `internal/channelstore/automation_jobs_test.go` | `TestSameWorkerNameCannotFinishOldGeneration`, `TestStaleLeaseCannotRenewOrComplete` |
| new `internal/channelstore/media_transfers_test.go` | `TestConcurrentClaimsAndFencedUpdates`, `TestPermitIssuedOnce`, `TestOldGenerationCannotPublish`, `TestUnknownCannotBeRequeued`, `TestMigrationPreservesCopyHistory` |
| new `internal/mediatransfer/service_test.go` | `TestSlowProgressOutlivesRPCAndLease`, `TestHeartbeatDoesNotMaskStall`, `TestFloodWaitIsNotStall`, `TestRequestCancellationDoesNotCancelAcceptedJob`, `TestRestartRecoversVerifiedStaging` |
| `internal/staging/staging_test.go` | `TestLargeFileBoundedMemory`, `TestQuotaReservation`, `TestTruncatedStageCannotBeReused`, `TestActiveFileNotSwept` |
| `internal/rpc/send_test.go` or new `internal/rpc/media_transfer_test.go` | `TestChunkedTransferIndependentFilesystems`, `TestAcceptedOperationOutlivesSubmission`, `TestControlResponsiveDuringUpload`, `TestChunkRetryChecksDigest` |
| `internal/gotdclient/media_stream_test.go` and `send_media_internal_test.go` | `TestFileBackedUploadAbove32MiB`, `TestUploadFailureBeforePermit`, `TestAcknowledgedChunkProgress`, `TestSendResultMessageID` |
| `internal/channelcopy/service_test.go` | `TestBulkCopyWaitsForTransferAndKeepsOrder`, `TestUnknownTransferNotResent`, `TestCopyProgressPersists` |
| `internal/automation/workflows/engine_test.go` | `TestWorkflowResumesAfterTransfer`, `TestOtherWorkflowNotBlocked`, `TestPartialAndUnknownPublication` |
| `internal/sending/service_test.go`, `internal/gateway/publish_media_test.go` | `TestDirectAndManualCopyShareTransfers`, `TestAsyncAcceptanceAndOwnerIsolation`, `TestExistingSyncContract` |
| `internal/automation/webhooks/delivery_test.go` | `TestWebhookFanoutUnaffectedBySlowTransfer`; assert existing outbound contract |

Add a real 28,023,134-byte file, below/at/above 32MiB, sparse/larger files and
allocation bounds; do not allocate one huge byte slice in the test. Test disk
exhaustion, partial chunks, crash at each permit boundary, application and
worker restart, source/destination separate directories, cancellation, and
publication acknowledgement persistence failure. User message 3427 is live
test data only: never resend to its original destination without reconciliation.

## Outstanding preflight work

**Deferred manual-publication gap (2026-12-03):** The focused active-upload
deadline repair does not provide durable manual acceptance or survive browser
disconnect. A future durable manual operation must atomically persist the
complete edited publication request and executable job, and define recovery,
owner-scoped status/cancellation, idempotency, permissions and synchronous API
compatibility. Existing `PublishOperation` stores a hash/result rather than
the request; bulk-copy range storage does not preserve manual text, entities
and options. Do not treat either record as a complete substitute.

The contracts above do not yet specify all DTO fields, store signatures,
schema SQL, full route and config defaults, or continuation transitions for
every feature. Test inventory is a plan rather than comprehensive written Red
tests. In particular asynchronous manual API compatibility, scheduled publishing
entry points, resumable inbound user upload, worker operation durable ownership
and per-account fairness need source-verified executable detail. Therefore this
document is useful preparation, but does not by itself pass the mandatory
implementation preflight.

## Preparation continuation: protocol decisions

The following is a proposed wire contract, not an existing route. All private
routes are reachable only through the existing account-bound 0600 Unix socket.
Each JSON control response uses the existing RPC error envelope; all control
and chunk exchanges retain `api.request_timeout`. Background execution is not
the request context. The daemon is the authoritative owner of SQLite transfer,
permit, result and attempt state; the account worker is the only Telegram
session owner. The private operation ID is an opaque UUID generated by the
daemon and unique per `(transfer, generation)`; no public endpoint exposes
claim tokens, permit nonces or staged paths.

| Route and method | Required request | Response / behavior |
|---|---|---|
| `POST /media-operations` | JSON `operation_id` string, `transfer_id` string, `generation` int64, `claim_token` string, `account_id` string, `parts` array `{ordinal:int, size:int64, sha256:string}` | 200 `{operation_id, state, offsets:[int64]}` after the daemon's acceptance record is committed; same identity/fingerprint replays, mismatch is conflict. On daemon crash the daemon can repeat submission, never interpret transport failure as publication. |
| `PUT /media-operations/{id}/parts/{ordinal}?offset=N` | raw binary <= 512KiB; `X-Chunk-SHA256`, `X-Claim-Generation`, `X-Claim-Token`; offset >= 0 | 200 `{next_offset:int64}` after write and checkpoint; exact replay with matching hash returns prior offset; overlap, gap, stale fence or different hash conflicts. |
| `POST /media-operations/{id}/seal` | JSON `{generation,claim_token}` | 200 `{state:"ready"}` only after all lengths and SHA-256s verify; mismatch is deterministic `media_integrity_error`. |
| `POST /media-operations/{id}/start` | JSON `{generation,claim_token}` | 202 `{operation_id,state:"uploading"}` after durable operation transition, not after Telegram publication. Executor uses worker lifetime plus operation cancellation. |
| `GET /media-operations/{id}` | query generation/token for internal access | `{operation_id,state,uploaded_bytes,total_bytes,last_progress_at,heartbeat_at,error_code,result}`; never fabricate unknown byte totals or expose local paths. |
| `POST /media-operations/{id}/cancel` | JSON `{generation,claim_token}` | pre-permit cancellation records `cancelled`; post-permit reports `unknown_delivery` if no proven outcome. |

The worker requests a permit via a separate daemon-owned private control socket,
not by directly trusting a worker-provided SQLite clock. `POST
/media-transfer-permits/{id}/consume` takes `{operation_id,generation,
claim_token,publication_identity}` and returns `{permit_nonce,random_ids}`.
Its transaction validates transfer, operation/account, the exact current claim,
unexpired lease, no cancellation and no prior permit, then inserts the permanent
intent and commits **before** returning. Duplicate consume never returns a
fresh permit and must not cause another invocation. Once the worker receives a
permit, it invokes at most once; a dropped permit response is conservatively
unknown, because the caller cannot prove whether the worker received it.
Confirmed result reporting uses a second nonce-bound daemon endpoint with
validated destination/account and all album IDs. The daemon records confirmed
result atomically with continuation; a lost or unpersisted response remains
unknown. This provides at-most-one local permit, not exactly-once Telegram
delivery. No TCP or remote-worker capability is introduced.

The chunk endpoint only admits offsets aligned to 512KiB except the final part,
and rejects any chunk exceeding remaining declared bytes. Durability order is
`pwrite → fdatasync → record offset+chunk digest → acknowledge`; recovery
truncates bytes after the last committed offset and revalidates recorded data.
Files are created 0600 below 0700 staging roots with random names and no-follow
opening. Source fetch uses the existing `MediaSlice` offset where source length
is known and verifies final digest/size; changed/expired source invalidates the
partial. `uploader.FromFile` restarts Telegram upload after interruption; it
does not promise upload byte resume.

### Proposed configuration defaults

All keys are under JSON `media_transfer`; duration values follow the existing
duration-string convention. These are new defaults, not current behavior.

| Key | Type | Default | Validation / behavior |
|---|---|---|---|
| `max_active` | int | 4 | 1..64; dedicated transfer capacity |
| `max_per_account` | int | 2 | 1..max_active |
| `max_per_user` | int | 2 | 1..max_active |
| `chunk_bytes` | int | 524288 | 4096..1048576, multiple of 4096 |
| `max_inflight_chunks` | int | 1 | exactly 1 in first implementation |
| `copy_buffer_bytes` | int | 32768 | 4096..chunk_bytes |
| `staging_dir` | string | `<runtime.data_dir>/media-transfers` | resolved absolute path; persistent, owner-only |
| `max_disk_bytes` | int64 | 21474836480 | >0; reservations cover daemon and worker staged copies |
| `max_file_bytes` | int64 | 2147483648 | >0, <= max_disk_bytes/2; application policy, not a Telegram limit |
| `heartbeat_interval` | duration | `10s` | >0 |
| `lease_duration` | duration | `60s` | >=3 × renewal interval |
| `lease_renew_interval` | duration | `15s` | >0 and <= lease_duration/3 |
| `progress_interval` | duration | `1s` | >0; flush at stage transitions |
| `stall_interval` | duration | `2m` | > heartbeat interval; bytes/stage advancement only |
| `chunk_timeout` | duration | `60s` | >0; per chunk, never total transfer |
| `connect_timeout` | duration | `30s` | >0; per connection |
| `max_attempts` | int | 5 | 1..100; only failed stage attempts |
| `initial_backoff` | duration | `5s` | >0 |
| `max_backoff` | duration | `5m` | >= initial; do not cap Telegram flood waits |
| `cleanup_interval` | duration | `10m` | >0 |
| `completed_retention` | duration | `1h` | >=0; staged bytes only |
| `abandoned_retention` | duration | `24h` | >0; no deletion while referenced |
| `diagnostic_retention` | duration | `2160h` | >0; preserve unresolved permit/result |

There is deliberately no total transfer timeout. Admission reserves both local
copies and rejects if quota/free-space checks fail; reservations are reconciled
after restart. A fair round-robin over eligible owner IDs, then account IDs,
selects oldest eligible transfer, with per-user/account and global caps checked
atomically at claim. Keep copy-item order by admitting at most one item of each
copy parent at a time. Flood waits relinquish capacity and wake no earlier than
provider time. Stall detection cancels and releases the pre-permit attempt; it
does not interpret heartbeats as bytes.

### Existing entry-point observations

`internal/sending/service.go` `Accept` persists and enqueues, and `Execute`
currently performs the send. `internal/gateway/publish.go`
`copyTelegramMessage` is synchronous; a new async route must not silently
change its 200 success contract. `internal/channelcopy/service.go` `Accept`
and `Execute` own bulk ordering and unknown items; `workflows/engine.go`
`HandleJob` and `workflows/publish.go` own prepared content and per-destination
continuation. Outbound webhooks are not a media publishing entry point. A search
for `scheduled_at`, `schedule_at`, `publish_at`, `scheduled_for`, `send_at`,
and `schedule_date` under `internal/` found no scheduled-publishing field; this
is not proof that all possible scheduling routes were exhaustively inventoried.

### Existing test contract correction

The existing `TestExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName`
passes only `old.ID` and the reused string to `CompleteAutomationJob`. After
fencing is implemented, that call must pass the **old claim token and generation**;
the current API cannot distinguish the two claims. Updating this test to use
the old claim identity is a necessary test-interface repair, not permission to
weaken its behavior assertion. A separate test must prove the new claim can
complete using its own identity. `TestExpiredClaimCannotCompleteBeforeTakeover`
proves independently that an already expired lease is insufficient even before
another worker claims it.
