---
task_id: telegram-channel-history-copy
title: Durable Telegram Channel History Copy
status: VERIFYING
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-26)
---

# Durable Telegram Channel History Copy

## A. Metadata

This handoff prepares a new durable, account-scoped channel-history copy
workflow. It is separate from the existing one-message publishing route.

## B. Requirements

### Problem

The existing account-scoped `POST /api/v1/telegram/accounts/{account_id}/messages/copy`
publishes one selected source message synchronously. There is no operation that
discovers and copies a channel range, records per-message progress/mappings, or
survives a restart. The product workflow needs this without weakening account
isolation or changing the existing one-message route.

### Desired behavior

- Accept a source channel and destination channel on independently selected,
  owner-matched Telegram accounts. Resolve and authorize both local managed
  channel rows before acting; never substitute a worker, account, endpoint, or
  media source.
- Accept either an inclusive message-ID range or an inclusive date range. Date
  values must be RFC3339 timestamps with an explicit UTC offset. An omitted end
  is bounded by a source high-water message ID captured when the operation is
  accepted; later message IDs are excluded from that operation.
- Read source history without marking it read or mutating it. Publish in
  ascending source order, preserving supported text/entities and media, and
  send albums as ordered native groups where supported.
- Persist the operation, progress, retry state, and source-to-destination
  message-ID mappings. Restart/retry must not silently duplicate an uncertain
  delivery.
- Expose queued/running/paused/terminal status and explicit pause, resume, and
  cancel actions. Persist Flood Wait delays and retryable progress. Treat an
  outcome that may have reached Telegram as `unknown`, do not retry it
  automatically, and do not claim the operation completed successfully.
- Provide an authenticated API and a Channel Explorer flow, and keep
  `docs/openapi.yaml` and its contract tests synchronized.

### Acceptance criteria

- [ ] ID/date range boundaries, date offsets, omitted end, and snapshot
  high-water behavior are validated and covered by tests.
- [ ] Source/destination owner, account, local-channel visibility,
  `content.publish`, and Telegram destination-send capability are all checked;
  denied/unavailable accounts do not reach another worker.
- [ ] Messages are copied in ascending order; supported content and album
  member ordering are preserved; every confirmed destination ID is durably
  mapped to its source ID.
- [ ] Restart, lease recovery, retry/Flood Wait, unknown delivery, pause,
  resume, cancel, and idempotent acceptance have deterministic tests.
- [ ] API operation create/status/control behavior and frontend operation
  workflow have tests; OpenAPI accurately describes all routes and schemas.
- [ ] Focused tests, Go regression/static checks, frontend tests/typecheck, and
  docs contract tests are run and recorded honestly. No live Telegram behavior
  is claimed without a live test.

### Out of scope

- Changing or removing the existing one-message publish/copy route.
- WordPress publication, source edits/deletes, or marking source messages read.
- Falling back across accounts, configured clients, custom endpoints, or media
  sources.

### Proposed API contract (review with approval)

- `POST /api/v1/telegram/accounts/{source_account_id}/channels/{source_channel_id}/messages/copy`
  accepts `destination: {account_id, channel_id}` and a discriminated `range`
  (`message_ids` with `start_id`/optional inclusive `end_id`, or `dates` with
  offset-bearing `start_at`/optional inclusive `end_at`). It returns `202`
  with an opaque `operation_id`, `status_url`, and the captured snapshot bound.
- `GET` on the same path plus `/{operation_id}` reads status only.
- `POST` on `.../{operation_id}/pause`, `/resume`, or `/cancel` requests an
  explicit state transition.
- This proposal is not yet an owner-approved contract. The high-water mark
  freezes range membership against later message IDs; whether operation
  acceptance must also freeze message bodies/media against subsequent edits is
  unresolved.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gotdclient/dialogs.go` | `Manager.History` calls `messages.getHistory` using `beforeID` as a cursor; no date/range API exists. |
| `internal/tgapi/tgapi.go` | `HistoryPage` has messages/`HasMore`; normalized messages carry dates and content. |
| `internal/worker/worker.go`, `internal/rpc/rpc.go` | Worker history/message/media/send boundary and RPC message DTOs. |
| `internal/gateway/telegram_accounts.go`, `internal/gateway/accounts.go` | Owner-scoped account routing and account-local channel resolution. |
| `internal/gateway/access.go` | `visible()` policy for channel authorization. |
| `internal/automation/publishing/resolve.go`, `send.go`, `telegram.go` | Source/destination account resolution, media transfer, single-message and native-album publishing patterns. |
| `internal/channelstore/send_operations.go` | Durable single-send state, idempotency, stable `RandomID`, and terminal unknown outcome. |
| `internal/automation/queue/queue.go`, `cmd/telesync/runtime.go` | Durable account-bound queue, retry/lease behavior, and background-handler wiring. |
| `internal/gateway/send.go`, `internal/gateway/publish.go` | Existing direct-send and one-message-copy HTTP patterns. |
| `web/apps/web/app/components/channel-explorer/channel-messages-pane.tsx` | Existing history UI and per-message publishing entry point. |
| `docs/openapi.yaml`, `docs/openapi_test.go` | Standalone API contract and structural/security tests. |

### Symbols and contracts

- `(*gotdclient.Manager).History(ctx, channel, beforeID, limit)` is a
  descending, cursor-based history read. The adapter clamps page size to at
  most 100; `tgapi.HistoryPage` reports only `HasMore`.
- `rpc.Message` carries `ID`, `Date`, `Text`, `Entities`, `Media`, and
  `GroupedID`; `rpc.MessagePage` is paginated. Media transfer is bounded by
  `rpc.MaxSendMediaBytes` (32 MiB).
- `publishing.ManagedChannels` resolves a local row and account owner;
  `AccountManagedChannels.GetForAccount` prevents a same-server registration
  from satisfying another account's lookup.
- `publishing.Worker` reads one message/media and sends one message;
  `AlbumWorker.SendAlbum` is optional and returns ordered `Messages`.
- `gateway.visible()` denies by default and resolves permission against local
  managed-channel IDs. Existing publishing additionally requires
  `content.publish` and validates the destination's Telegram send permission.
- `channelstore.SendOperation` is a single-message pattern. It stores a stable
  random ID and does not automatically retry `unknown`; it is not a
  multi-message copy ledger.
- Queue jobs are bound to one account. The daemon registers direct-send/edit
  handlers when send is enabled; no channel-copy job or runner exists.
- `newAccountEnv` uses real SQLite/auth state, and the gateway tests use
  scripted fake workers. These are the preferred authorization/route seams.

### Dependencies and call paths

- Account route: `serveAPI` → `accounts` → `accountsResource` →
  `resolveAccount`/`requireChannelForAccount` → account worker →
  `routeTelegram` → existing handler.
- Existing single-message publish: `copyTelegramMessage` →
  `publishing.Service.PublishTelegram` → resolve local source and exact source
  worker → resolve destination account/worker → transfer media → send.
- Existing durable send: gateway route → `sending.Service.Accept` → SQLite
  operation + durable queue job → `sending.Service.Execute` → publishing
  worker; queue retries after lease/retry policy.
- Proposed copy execution needs both the exact source worker and exact
  destination worker; queue ownership should remain bound to the destination
  account, while source resolution uses the persisted source account ID.

### Graphify findings

- Tried `graphify stats` first; the installed CLI reports `unknown command
  'stats'`. Targeted queries found nodes for `Manager.History`,
  `copyTelegramMessage`, `accountsResource`, `routeTelegram`, `PublishTelegram`,
  RPC message types, and album publishing, but broad traversal was truncated
  and did not provide dependable call edges.
- Saved graph has 12,408 nodes; `graphify-out/GRAPH_REPORT.md` identifies build
  commit `887910fd`, while current `HEAD` is `053a02791a90de7defd51391172d88cf0c51cd39`.
  It is stale for this worktree. The graph output is already dirty/untracked;
  it was not rebuilt or overwritten. Source and tests above are the verified
  authority.

### Constraints that apply

- Use behavior-first tests and stop at this preparation handoff; do not edit
  production code before explicit approval naming this handoff.
- Keep source and destination accounts isolated; unavailable worker is 503,
  unknown client/account is not silently substituted.
- Require local-channel resolution before authorization and use
  `gateway.visible()`; deny by default and require view for writes.
- Preserve the existing uncertain-delivery policy, secret/identifier safety,
  read-only history behavior, and honest partial-failure reporting.
- Route/contract changes require `docs/openapi.yaml` updates and OpenAPI
  contract tests. Schema changes require a new migration, never edits to an
  applied migration.

### Unknowns / risks

- The route/request naming above is a proposal; owner approval should confirm
  it or replace it before implementation.
- “Fixed snapshot” is proposed as a persisted source high-water message ID.
  Freezing message content/media at acceptance versus freezing only membership
  is unresolved; materializing all bodies/media at acceptance may be expensive.
- How to reconcile an `unknown` send (manual skip, inspect destination, or
  terminal operation) needs an explicit product rule; automatic resend is
  prohibited.
- The desired treatment of unsupported message types, deleted/edited source
  posts, replies, reactions, protected/forward-restricted content, and albums
  larger than Telegram's native 2–10 range is not fully specified.
- The worktree is heavily modified. In particular, current user changes include
  gateway account routing, channelstore send operations, daemon runtime,
  frontend tests, and untracked `docs/openapi.yaml`. Do not overwrite or
  regenerate those files/bundles during preparation.
- No authenticated live Telegram session or destination was used; live media,
  Flood Wait, delivery ambiguity, and MTProto behavior remain unverified.

## D. Implementation plan

1. **`internal/channelstore`** — append migration 27 for copy operations and
   per-source-message outcomes/mappings. Add owner/account-bound create/read,
   idempotency, lease/progress, stable per-item random IDs, pause/resume/cancel,
   retry scheduling, and restart-safe transitions. Keep confirmed destination
   IDs and item errors durable.
2. **`internal/channelcopy` (new)** — implement request/range validation and
   an orchestrator using narrow source/destination worker interfaces. Capture
   `snapshot_max_message_id` before accepting work; walk history with bounded
   cursor pages; filter inclusive ID/date boundaries; normalize to ascending
   order; assemble complete albums across page boundaries; persist item state
   before send and source→destination mappings after confirmation. Use source
   worker for all reads/media and destination worker for sends. Unknown delivery
   stops automatic retry and further ordered sends.
3. **`internal/automation` and `internal/automation/queue`** — add an
   account-bound channel-copy job and retry classification for Flood Wait and
   transient failures. A handler must resolve persisted source and destination
   account IDs exactly; pause/cancel checks happen between item sends; resume
   safely schedules remaining work.
4. **`cmd/telesync/runtime.go` and `internal/runtime`** — wire the durable copy
   service, exact account-worker registry, queue handler, and gateway service
   dependency. Preserve startup cleanup/recovery and do not conflate copy
   lifecycle with single-send staging cleanup.
5. **`internal/gateway`** — add the proposed create/status/action routes. Check
   authenticated owner, source and destination account ownership, both local
   channel rows and `visible()` access, `content.publish`, and destination
   Telegram send rights before acceptance. Return 202 only after the operation
   and queue work are durably accepted; status reads must not advance work.
6. **`web/apps/web`** — add a Channel Explorer copy-range dialog/API client,
   destination account/channel selection, ID/date range inputs with timezone
   offset, progress/status, and pause/resume/cancel controls. Preserve existing
   message-level publish behavior.
7. **`docs/openapi.yaml` and tests** — document routes, schemas, statuses,
   permissions, range and snapshot semantics. Run focused Go/store/gateway/docs
   tests, frontend tests/typecheck, then regression/static checks; update
   `PROJECT_BRIEF.md` status only after implementation status changes, and
   record actual outcomes in `STATE.md`/`LOG.md`.

### Must not change

- The existing synchronous single-message `/messages/copy` contract or its
  idempotency records.
- Applied SQLite migrations, account/session isolation, custom-backend routing,
  direct-send/edit semantics, or WordPress security.
- User-owned dirty files/assets except where the approved implementation
  explicitly requires changes; do not discard or regenerate unrelated work.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/channelcopy/range_test.go` | All six `TestMessageIDRange*` / `TestDateRange*` tests | Inclusive ID/date bounds, optional ends, snapshot cap, reversed ID-range rejection, and explicit timezone offsets. | Compile Red: missing `Range` contract (§F) | `go test ./internal/channelcopy -run '^Test(MessageIDRangeUsesInclusiveBoundsAndSnapshot|MessageIDRangeWithoutEndUsesSnapshotAsInclusiveEnd|MessageIDRangeRejectsEndBeforeStart|DateRangeIncludesInstantsAtBothBoundaries|DateRangeWithoutEndUsesSnapshotAsInclusiveEnd|DateRangeJSONRequiresAnExplicitTimezoneOffset)$' -count=1` |
| `internal/channelstore/channel_copy_schema_test.go` | `TestChannelCopyMigrationCreatesOperationAndMappingTables` | Require durable operation and per-message mapping tables/columns. | Assertion Red | `go test ./internal/channelstore -run '^TestChannelCopyMigrationCreatesOperationAndMappingTables$' -count=1` |
| `internal/gateway/channel_copy_route_test.go` | `TestChannelCopyCollectionIsNotParsedAsMessageID` | Collection path is write-only and is not parsed as a Telegram message ID. | Assertion Red | `go test ./internal/gateway -run '^TestChannelCopyCollectionIsNotParsedAsMessageID$' -count=1` |
| `internal/gateway/channel_copy_route_test.go` | `TestChannelCopyRequiresPublishPermission` | Missing `content.publish` is refused before a worker RPC. | Assertion Red | `go test ./internal/gateway -run '^TestChannelCopyRequiresPublishPermission$' -count=1` |
| `docs/channel_copy_openapi_test.go` | `TestOpenAPIContainsProtectedChannelCopyOperations` | Require protected create/status/control API contract entries. | Assertion Red | `go test ./docs -run '^TestOpenAPIContainsProtectedChannelCopyOperations$' -count=1` |

This is a focused preparation Red set, not the complete implementation test
matrix. The implementation handoff plan above additionally requires deterministic
range, worker-isolation, content/album, mapping, retry, restart, uncertainty,
control, and frontend tests before acceptance.

## F. Red-phase evidence

- `go test ./internal/channelcopy -run '^Test(MessageIDRangeUsesInclusiveBoundsAndSnapshot|MessageIDRangeWithoutEndUsesSnapshotAsInclusiveEnd|MessageIDRangeRejectsEndBeforeStart|DateRangeIncludesInstantsAtBothBoundaries|DateRangeWithoutEndUsesSnapshotAsInclusiveEnd|DateRangeJSONRequiresAnExplicitTimezoneOffset)$' -count=1`
  - Exit code: `1` (compile Red).
  - Failure excerpt:
    ```
    internal/channelcopy/range_test.go:13:7: undefined: Range
    internal/channelcopy/range_test.go:13:19: undefined: RangeMessageIDs
    ```
  - This compile Red is permitted only with the exact required API contract
    below: package `channelcopy` must declare
    `type Range struct { Kind string; StartID int; EndID *int; StartAt time.Time; EndAt *time.Time }`,
    constants `RangeMessageIDs == "message_ids"` and `RangeDates == "dates"`,
    and methods `Validate() error` and
    `Contains(rpc.Message, snapshotMaxMessageID int) bool`. JSON field names
    are `kind`, `start_id`, `end_id`, `start_at`, and `end_at`; absent end
    fields are allowed. Date `time.Time` decoding must reject values without
    RFC3339 timezone offsets. Do not weaken these tests to avoid the missing
    contract.
- `go test ./internal/channelstore -run '^TestChannelCopyMigrationCreatesOperationAndMappingTables$' -count=1`
  - Exit code: `1` (assertion Red; package compiled and the test ran).
  - Failure excerpt:
    ```
    durable copy table "channel_copy_operations" is missing
    durable copy table "channel_copy_items" is missing
    ```
  - Genuine Red: current SQLite schema has no durable copy operation or
    source/destination mapping tables.
- `go test ./internal/gateway -run '^TestChannelCopy(CollectionIsNotParsedAsMessageID|RequiresPublishPermission)$' -count=1`
  - Exit code: `1` (assertion Red; package compiled and both tests ran).
  - Failure excerpt:
    ```
    GET collection status = 400, want 405
    error code = "invalid_input", want method_not_allowed
    status = 405, want 403 without content.publish
    ```
  - Genuine Red: the proposed nested path is currently treated as a malformed
    single-message ID for GET and as an unsupported method for POST; it does not
    reach the proposed copy route or its publish-permission check. The
    no-worker-RPC assertion passed.
- `go test ./docs -run '^TestOpenAPIContainsProtectedChannelCopyOperations$' -count=1`
  - Exit code: `1` (assertion Red; document parsed and test ran).
  - Failure excerpt:
    ```
    OpenAPI path .../messages/copy is missing
    OpenAPI path .../messages/copy/{operation_id}/cancel is missing
    ```
  - Genuine Red: the current standalone OpenAPI document has none of the
    proposed create/status/control paths.
- Environment/unrelated failures: none in these focused runs. No production
  source was edited. The OpenAPI test read the existing dirty/untracked spec;
  it was not changed.

## G. Implementation instructions

1. Verify explicit user approval names `telegram-channel-history-copy.md`;
   otherwise stop at `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   and `.agents/skills/tdd-go/SKILL.md`.
3. Confirm the baseline commit and worktree. Re-run the recorded Red tests
   against unchanged production code before implementing.
4. Execute §D in order. Preserve and inspect all pre-existing dirty changes.
5. Complete §H validation and record exact commands/outcomes in §J and
   `.agents/memory/STATE.md`/`LOG.md`.

## H. Validation

- Targeted: the §E test commands, then focused store, channelcopy, queue,
  gateway, docs, and panel suites.
- Regression: `go test ./... -count=1` and `npm test --workspace web`;
  `npm run typecheck` in `web/`.
- Static/contract: `gofmt -l .`, `go vet ./...`, `go build ./...`,
  `git diff --check`, and the OpenAPI contract tests.
- Do not mark a sandbox/infrastructure skip as pass. Distinguish unit/build,
  authorization, handshake, and live Telegram verification.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user (user, 2026-11-26)
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implementation resumed after the user restored the approved worktree. HEAD is
the recorded baseline. The worktree has extensive unrelated and overlapping
changes; preserve them. Existing migrations 24–26 and canonical account-route
changes are user work, so channel-copy schema work must append migration 27 and
integrate with the current account API without replacing those changes.

Implementation adds migration 27 and durable operation/item storage; validated
inclusive ID/date ranges with explicit offsets; persisted discovery, stable
random IDs, ordered sends/albums, source-to-destination mappings, retry delays,
and terminal unknown delivery; and account-bound queue execution. Gateway routes
require the authenticated owner, both local visible channels, `content.publish`,
and the exact destination account's Telegram send capability. The daemon only
exposes the copy service when automation or direct-send configuration will start
the shared queue runner. The existing single-message copy route was not changed.

The Channel Explorer now has a read-permission-gated range-copy action, separate
destination-account/channel selection, inclusive ID/date inputs, RFC3339 offset
validation, idempotent acceptance, durable status polling, item mappings, and
pause/resume/cancel controls. The account channel picker retains Telegram IDs as
decimal strings. OpenAPI includes the create/status/control operations and
range/operation schemas. `Range.MarshalJSON` omits fields from the other
discriminator variant, matching the strict `oneOf` contract.

Verified:
- `go test ./internal/channelcopy ./internal/channelstore -run 'Test(ChannelCopy|MessageIDRange|DateRange|RangeJSON)' -count=1`
- `go test ./internal/gateway -run '^TestChannelCopy' -count=1`
- `go test ./internal/runtime ./cmd/telesync -run 'Test.*(Daemon|ChannelCopy|Runtime|Account)' -count=1`
- `go test ./docs -run 'TestOpenAPIContainsProtectedChannelCopyOperations|TestOpenAPIDocumentIsValidAndReferencesDeclaredComponents' -count=1`
- `node scripts/test-panel.mjs` in `web/apps/web`: 207/207 pass.
- `go vet ./...`, `go build ./...`, `git diff --check`, and scoped Prettier
  checks pass. Changed Go files are formatted.

Broader validation is not green in this heavily modified worktree:
- `go test ./... -count=1` fails in existing docs canonical-local-channel
  assertions, numerous gateway authz/route/fixture cases, and the gotdclient
  sticker readback test. No channel-copy package or focused contract test failed.
- `npm test --workspace web` stops in the automation suite: 206/212 pass and
  six existing source-server-picker assertions fail.
- `npm run typecheck --workspace web` reports two existing
  `WorkflowDraft.sourceChannels` errors in `workflow-form.test.tsx`; no errors
  were reported in the channel-copy UI/API.
- `npm run build --workspace web` succeeds. This builds the frontend output but
  does not run the separate `web/scripts/build-panel.mjs` embed/mirror step.
- `gofmt -l .` lists `.claude/worktrees/full-message-replacement-api-b6e9bd/internal/rpc/rpc.go`
  and six repository files outside this change.

The embedded panel mirror was not run: `web/scripts/build-panel.mjs` mirrors and
prunes `internal/panel/files`, whose assets already contain unrelated dirty
user changes, and there is no additive staging mode. Static inspection shows
the existing dirty embedded channel-messages chunk contains the copy trigger
and dialog, but that generated chunk predates the latest frontend production
build and is not verified to match the current source/API client. No live
Telegram, MTProto handshake, browser, or authenticated daemon verification was
performed. Status remains `VERIFYING`; broader regression and safe embedded
asset synchronization are outstanding.
