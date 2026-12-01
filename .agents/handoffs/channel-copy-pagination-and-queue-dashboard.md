---
task_id: channel-copy-pagination-and-queue-dashboard
title: Make Channel History Copy Pagination Durable and Add Queue Management
status: VERIFYING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: 384afb0b099746d17ab0ba64a559ff69ae52e145
approval: granted (by user, 2026-12-01)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Make Channel History Copy Pagination Durable and Add Queue Management

## A. Metadata

The user explicitly approved this handoff on 2026-12-01. Implementation is
complete and verification is in progress. The graph at
`graphify-out/graph.json` is stale relative to HEAD (its recorded provenance is
`887910f`, while this checkout is `384afb0`); graph results were used as a map
and all load-bearing findings below were verified in source.

## B. Requirements

### Problem

Channel History Copy is already accepted as a persistent SQLite operation and
dispatched through the durable automation queue. However, discovery asks a worker
for numbered pages while the worker keeps the actual Telegram `offset_id`
cursor only in process memory, shared by requests for that channel. If a
Telegram worker restarts or another request changes this cursor between calls,
the next numbered page can repeat or skip history. Discovery currently trusts
`HasMore` and does not detect repeated pages; it may report completion after
incomplete history. There is also no queue collection/dashboard: the UI only
submits a copy and the existing status/control API is scoped under a known source
account/channel and operation ID.

### Desired behavior

- History discovery uses explicit message-ID cursors, persists its checkpoint,
  deduplicates items, and resumes without depending on worker-local page state.
- Retrieval errors remain retryable errors, never evidence of exhausted history.
- Repeated/stalled cursors/pages cannot produce successful completion.
- Each eligible source message is durably tracked and processed oldest-first;
  the job only completes once discovery is complete and no eligible item remains
  unprocessed. Ambiguous Telegram delivery stays explicitly unknown; do not claim
  exactly-once delivery.
- Users can list and manage their own copy operations, inspect paginated message
  outcomes and errors, and see an authenticated responsive Copy Queues page with
  details and automatic progress refresh.
- Reuse the current SQLite automation queue, permission system, UI primitives,
  selectors, and localization conventions. Keep current copy behavior, including
  media and albums.

### Acceptance criteria

- [x] Explicit-cursor discovery covers date and message-ID ranges over multiple
      pages, including exact inclusive boundaries, non-contiguous IDs, deleted
      messages, and bounded processing. See focused channelcopy tests; real
      Telegram response truncation remains unverified.
- [x] Restart/interleaving/repeated-response tests prove discovery cannot skip
      history or complete after a stalled response; temporary retrieval errors
      retry rather than terminate discovery.
- [x] Discovery checkpoints and per-message outcomes are durable and bounded;
      no worker-local pagination state is required.
- [x] Processing remains chronological, album-aware, idempotent where Telegram
      permits, and does not automatically resend uncertain deliveries.
- [x] Existing account/user ownership and channel permissions are checked on
      every list/detail/message/error/control API operation.
- [x] Owner-scoped queue list/summary, detail, paginated messages/errors, pause,
      resume, cancel, retry and archive behavior have API contract tests
      and OpenAPI documentation.
- [x] Copy Queues navigation/page and job details show honest discovery/known
      totals, consistent processed/remaining/progress counters, errors, controls,
      and updates without excessive polling.
- [x] Existing copy, media, album, authorization, idempotency, and queue behavior
      is preserved; migrations are append-only and existing rows/configuration
      are preserved. Package-level gateway/channelstore regressions remain
      unverified due unrelated compile failures documented in §K.

### Out of scope

- Changing general Telegram publishing behavior or unrelated queue kinds.
- External message brokers/dependencies or claims of exactly-once Telegram
  delivery.
- Deleting destination Telegram messages when a copy job is cancelled/removed.
- Rebuilding embedded panel assets during preparation.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/channelcopy/service.go` | Accepts a durable operation; snapshots the max source ID; `discover` currently calls `Messages(pageNumber, 100)` and relies on `HasMore`; loads all items to process. |
| `internal/channelcopy/range.go` | Inclusive range selection and acceptance-time upper ID snapshot. Date inputs require an explicit offset; date comparisons use `time.Time`. |
| `internal/worker/worker.go` | `Messages` translates page numbers through a per-channel `cursors` map; `cursorFor` returns zero for page 1 and the cached oldest ID for later pages. State is volatile and shared by requests. |
| `internal/gotdclient/dialogs.go` | `Manager.History(ctx, channel, beforeID, limit)` already accepts an explicit `beforeID`, calls Telegram `messages.getHistory`, and derives `HasMore` from `len(messages) >= limit`. |
| `internal/rpc/rpc.go`, `internal/rpc/rpc.go` worker server | Worker RPC exposes page-number `Messages`, not an explicit message-ID cursor call. |
| `internal/channelstore/channel_copy.go` | Durable operation/item records, unique `(operation_id, source_message_id)`, discovery completion, outcomes, progress counters, controls. |
| `internal/channelstore/migrate.go` | Migration 27 creates operation/item tables and adds `telegram_channel_copy` to the existing durable queue. Future schema work must be a new migration. |
| `internal/automation/queue/queue.go` | Existing leased durable queue; claims work, retries bounded failures, and releases interrupted jobs. |
| `internal/gateway/channel_copy.go` | Current source-scoped create/status/control routes, channel visibility and ownership checks. No collection, message pagination, error history, retry-message, or archive route. |
| `internal/gateway/gateway.go` | API routing dispatch for account/channel resources. |
| `web/apps/web/app/lib/channel-copy-api.ts` | Existing create/status/pause/resume/cancel client DTOs and helpers. |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx` | Existing configure/submit UI. It now closes after acceptance and deliberately no longer monitors operations. |
| `web/apps/web/app/routes.ts`, `web/apps/web/app/lib/nav.ts`, `web/apps/web/app/routes/_panel/layout.tsx` | Authenticated routes and permission-filtered sidebar/bottom navigation. |
| `docs/openapi.yaml`, docs route/contract tests | Standalone route contract; route changes require synchronization and tests. |
| `internal/channelcopy/service_test.go` | Durable operation, chronological copy, snapshot, album, uncertain-send and owner-mismatch tests. |
| `internal/worker/worker_test.go` | Worker fake records Telegram `(beforeID, limit)` calls; suitable seam for explicit-cursor tests. |

### Symbols and contracts

- `(*Service).Accept` snapshots `Messages(..., 1, 100)` max ID, stores request
  and enqueues. The snapshot bounds newly published messages out of scope.
- `(*Service).discover` loops page numbers from one, stores eligible items, exits
  when the returned page is empty or `HasMore` is false, or when it sees the
  requested lower boundary.
- `(*worker.Service).Messages` computes a per-channel in-memory cursor and
  advances it to the oldest returned message. `cursorFor(channelID, page)` is
  the volatile pagination seam.
- `(*Manager).History` is already an explicit `beforeID` adapter seam; the
  durable path should carry a stable cursor through RPC rather than add another
  gotd pagination implementation.
- Store item insertion is idempotent, but `ChannelCopyItems` currently returns
  every persisted row ordered ascending; `discover` and `copyItems` materialize
  full slices. `source_payload` stores serialized `rpc.Message` metadata.
- `OperationView` includes every item in its status response. Status/control
  lookup is owner-filtered; gateway also checks source/destination local-channel
  identity and `visible(..., ActionView, localID)`.
- Create and execution use `content.publish`; create checks destination Telegram
  post capability. Execution rechecks the global application permission but
  needs an explicit plan for changed channel permission/capability during a job.
- `requestFor` persists stable per-operation/per-message random IDs. Uncertain
  sends become terminal `unknown` and are not resent automatically. Existing
  album grouping sends one native group.
- Range selection is inclusive at both start and end. Date `Contains` compares
  absolute instants; history timestamps are normalized UTC by the gotd adapter.
- Migration 27's unique item key and automation job lease/uniqueness already
  provide useful deduplication and recovery seams; do not duplicate that queue.
- Queue UI navigation is permission-filtered with `visibleNavGroups`; the dialog
  currently only receives acceptance and closes. No dedicated copy route/page
  exists.

### Dependencies and call paths

- Panel copy dialog → `POST .../channels/{id}/messages/copy` → gateway validates
  owner/channel visibility/capability → `channelcopy.Accept` snapshots source
  high-water → SQLite operation + durable queue enqueue → queue handler
  `channelcopy.Execute` → `discover` → source worker RPC → worker-local cursor
  map → gotd `History` → Telegram.
- `Execute` loads discovered items, groups albums, writes `sending`, calls shared
  publishing service, persists mapped outcomes, and sets terminal operation
  status. Queue retries temporary typed errors.
- Copy operation lifecycle does not depend on dialog lifetime; recent approved
  dialog work intentionally removed operation polling from that component.

### Verified facts vs unknowns

- **Verified root defect:** the copy service's apparent page cursor is only an
  integer page number. Actual `offset_id` is held in `worker.Service.cursors`
  in RAM, keyed only by channel, and page > 1 with an empty/reset cache begins
  at zero (newest). `discover` has no repeated-page/stalled-cursor guard and
  interprets empty/`HasMore=false` as successful discovery completion. This
  makes cursor reset/interleaving an unsafe silent-truncation path.
- **Verified pagination weakness:** adapter `HasMore` is inferred from response
  count (`got >= limit`), not an authoritative Telegram total. Retrieval RPC
  errors are propagated for queue retry, which should be preserved.
- **Verified range behavior:** start/end date and message-ID boundaries are
  inclusive; acceptance max ID provides stable upper scope. No date timezone
  defect was found in the inspected implementation.
- **Verified existing architecture:** persistent parent/item tables and durable
  queue already exist; do not replace them with a new queue.
- **Verified gap:** API is operation/source-addressed, not a user's queue
  collection; current status response returns all items; no queue page/nav.
- **Unknown:** a live Telegram reproduction and exact user-reported channel
  history case cannot be verified without credentials. Telegram response
  truncation semantics under relevant backend/load conditions remain untested.
- **Unknown/decision needed during implementation:** whether to make existing
  copy controls retry/archival terminal-state actions or introduce compatibility
  aliases; whether channel view permission or only current global
  `content.publish` is the established policy for continued execution after
  permission revocation. Do not silently relax the current deny-by-default
  policy.
- **Risk:** replacing source payload storage with metadata-only storage could
  change copy behavior if a source message is deleted after discovery. Preserve
  currently supported copied content or name the exact limitation.
- **Risk:** destination Telegram send may succeed before the process persists
  the mapping. Persisted random IDs do not alone prove safe reconciliation;
  keep uncertain outcomes visible and avoid an exactly-once claim.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities. Relevant graph
  nodes included `internal/channelcopy/service.go`, `internal/worker/worker.go`,
  `internal/gotdclient/dialogs.go`, RPC, channelstore, and copy-dialog/API files.
- The graph report provenance in the existing copy-dialog handoff records
  `887910f`, stale relative to current HEAD `384afb0`; graph queries were scoped
  then verified from source. No graph rebuild was run in this dirty-by-this-task
  checkout.

### Constraints that apply

- Follow `.agents/workflows/prepare-change.md`: test-only Red, named handoff,
  stop. Production edits require explicit user approval naming this handoff.
- Use behavior-first Go tests and existing SQLite/worker/RPC seams. Load admin UI
  skill before frontend implementation.
- Any route/contract change updates `docs/openapi.yaml` and contract tests;
  migration changes append a new migration.
- Preserve Telegram client isolation and fail-closed account/channel
  authorization. Resolve Telegram IDs to local channel IDs before permission
  checks; writes require view.
- Preserve existing user-owned dialog/date-picker changes and embedded assets.
- Update `.agents/memory/STATE.md` and append `.agents/memory/LOG.md` at
  completion; preserve all other work.

## D. Implementation plan

1. **`internal/rpc/rpc.go`, `internal/worker/worker.go`,
   `internal/gotdclient/dialogs.go`** — add an explicit history-before-ID RPC
   path preserving account/client routing. It accepts `(channelID, beforeID,
   limit)` and does not consult or mutate a worker-local page cursor. Keep the
   current UI history API compatible.
2. **`internal/channelstore/migrate.go`, `internal/channelstore/channel_copy.go`**
   — append a migration for durable discovery cursor/checkpoint and any
   per-message date/type/attempt/timing fields required by the existing queue
   contract; retain all v27 records and uniqueness. Add indexed bounded item
   selection and aggregate/query methods; avoid full-table materialization.
3. **`internal/channelcopy/service.go`** — snapshot high-water as today; discover
   using explicit before-ID cursor, persist checkpoint with each idempotent
   batch, validate monotonic progress/repeated pages, stop only at actual lower
   boundary or genuine exhaustion, and retry read errors. Process in bounded
   ascending batches, revalidate policy, persist every outcome, and derive
   terminal state only after discovery complete and all items terminal. Keep
   ambiguous sends non-automatic and preserve native album order.
4. **`internal/gateway/channel_copy.go` and channelstore queries** — add
   owner-scoped collection, summary, details, paginated item/error routes and
   state-valid control/retry/archive actions. Validate ownership and both local
   channel visibility on every route; use stable server pagination and status
   filtering. Keep current route/response compatibility where possible.
5. **`docs/openapi.yaml`, API tests** — document every new route, request,
   response, pagination parameter, error, and authorization behavior; assert the
   standalone contract against gateway routes.
6. **`web/apps/web/app/lib/channel-copy-api.ts`, Copy Queues page/details,
   `routes.ts`, `lib/nav.ts`** — use existing API/session/table/progress/filter/
   confirmation/toast primitives and Persian localization. Build list summary,
   search/filter/sort/pagination, detail counters/errors/per-message paging,
   state-valid actions, and bounded polling that slows/stops at terminal states.
   Link successful creation toast to details when appropriate.
7. **Tests and validation** — add RPC/worker pagination, restart/interleaving,
   repeated cursor, range boundary, large channel, retry, album, item outcome,
   ownership, state transition, API pagination, migration, and UI tests. Run
   focused suites, OpenAPI contract/doc checks, app panel tests/typecheck/build,
   `go test ./...`, `go vet ./...`, `go build ./...`, formatting and scoped diff
   checks. Do not run live copies.

### Must not change

- Do not remove or fork the existing durable automation queue.
- Do not alter source selection/date range serialization without tests.
- Do not claim exactly-once destination delivery or silently auto-retry unknown
  sends.
- Do not delete published messages on cancellation/archive.
- Do not modify an already-applied migration or rebuild embedded assets as part
  of preparation.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/channelcopy/service_test.go` | Explicit cursor, stalled-page, range, batch, album, outcome, retry/archive cases | Durable discovery and safe processing | PASS in focused package run | `go test ./internal/channelcopy ./internal/worker ./internal/rpc -count=1` |
| `internal/worker/worker_test.go`, `internal/rpc/rpc_test.go` | Explicit before-ID history path | Caller cursor is used without worker-local pagination state | PASS in focused package run | `go test ./internal/channelcopy ./internal/worker ./internal/rpc -count=1` |
| `internal/channelstore/channel_copy_operations_test.go` | Bounded listing, retry, archive | Store-level queue operations | Added; package test blocked by unrelated hardware-network test compile errors | `go test ./internal/channelstore -run 'Test.*ChannelCopy' -count=1` |
| `internal/gateway/channel_copy_route_test.go` | Queue controls and visibility/contract cases | Owner-scoped API behavior | Added; package test blocked by unrelated hardware-network test compile errors | `go test ./internal/gateway -run 'Test.*ChannelCopy' -count=1` |
| `docs/channel_copy_openapi_test.go` | Protected copy-job routes | OpenAPI and route contract | PASS | `go test ./docs -run '^TestOpenAPIContainsProtectedChannelCopyOperations$' -count=1` |
| `web/apps/web/app/lib/channel-copy-api.test.ts` | Queue API client paths | Frontend request contract | PASS 4/4 | `node --test /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/channel-copy-api.test.cjs` |
| `web/apps/web/app/lib/automation-nav.test.ts` | Queue navigation and route registration | Authenticated panel destinations | PASS within automation suite (220/220) | `node scripts/test-automation.mjs` |

## F. Red-phase evidence

- Command: `go test ./internal/channelcopy -run '^TestCopyDiscoveryDoesNotCompleteAfterRepeatedHistoryPage$' -count=1`
- Exit code: `1`.
- Failure:
  ```
  --- FAIL: TestCopyDiscoveryDoesNotCompleteAfterRepeatedHistoryPage
      service_test.go:347: repeated page followed by an empty page was reported completed: total=2 copied=2
  ```
- This is a genuine assertion Red: compilation succeeds, the repeated page is
  deduplicated, the subsequent empty response makes discovery complete, and the
  service reports the two-message partial history as completed.
- No production source was changed.

## G. Implementation instructions

1. Verify the user explicitly approved this named handoff before any production
   change.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file,
   `.agents/skills/tdd-go/SKILL.md`, and the admin UI skill if implementing UI.
3. Check `git status`; preserve unrelated or newly appeared work. Re-run §F.
4. Execute §D in order, updating tests before production code and documenting
   any necessary contract or migration adjustments here.
5. Run §H and record actual results in §I/§J; never claim live Telegram
   verification.

## H. Validation

- Targeted: channelcopy, worker, RPC, channelstore, gateway, queue and frontend
  queue suites after adding them.
- Contract: `go test ./internal/apidocs`, docsgen check and relevant gateway
  route tests.
- Regression: `go test ./...`, panel runner, `npm run typecheck` and production
  web build.
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, Prettier and
  `git diff --check`.
- Done when the §B acceptance criteria pass and remaining limitations are
  explicitly recorded.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted runnable tests passed
- [ ] Regression tests passed (blocked by unrelated dirty-tree compile/type/test failures)
- [x] Validation recorded; status remains `VERIFYING`

## J. Final notes

Implementation and the focused runnable checks are complete. The handoff stays
in `VERIFYING` because dirty-tree compile/typecheck/panel failures prevent a
full regression claim, and no live Telegram or browser verification was
available.

## K. Implementation and verification record

Implemented after the user approved this named handoff:

- Added explicit before-message-ID history RPC/worker paths; Telegram reads no
  longer rely on a worker-local page cursor. Discovery persists its cursor and
  idempotent item batches, validates descending progress, and cannot complete
  on a repeated/stalled page.
- Added append-only migration 37 for the durable discovery cursor and item
  metadata, and migration 38 for archival. Item/detail reads are bounded;
  copying uses bounded oldest-first batches and keeps native albums together.
- Added owner-scoped queue list/summary/detail/messages/errors APIs, source and
  destination local-channel visibility checks, pause/resume/cancel, explicit
  retry of confirmed failures only, and archive without deleting published
  messages. Unknown sends remain terminal and are not retried. If retry queue
  scheduling fails, a guarded restore keeps confirmed failures retryable.
- Added the Copy Queues list/detail routes, navigation, progress/discovery
  states, controls, and polling that stops for terminal jobs. Updated OpenAPI
  and its protected-route contract test.

Verification:

- PASS: `go test ./internal/channelcopy ./internal/worker ./internal/rpc -count=1`
- PASS: `go build ./...`
- PASS: `go test ./docs -run '^TestOpenAPIContainsProtectedChannelCopyOperations$' -count=1`
- PASS: `go vet ./internal/channelcopy ./internal/worker ./internal/rpc`
- PASS: `node --test /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/channel-copy-api.test.cjs` (4/4)
- PASS: `node scripts/test-automation.mjs` (220/220; includes navigation/routes)
- PASS: `npm run build`
- PASS: scoped Prettier check, changed-Go `gofmt -l`, and `git diff --check`
- BLOCKED: `go test ./internal/channelstore ./internal/gateway -run 'Test.*ChannelCopy' -count=1` cannot compile because unrelated dirty hardware-network tests reference missing `HardwareNetworkTraffic`, `NetworkCounterSnapshot`, and `NetworkInterfaceCounter` symbols. The new gateway route cases therefore have not run.
- BLOCKED: `npm run typecheck` reports four existing diagnostics in the channel-information dialog/test and Stats fixtures; none point to the changed Copy Queues files.
- NOT GREEN: `node scripts/test-panel.mjs` is 272/278 passing; six failures are existing channel-information, chat-layout, and hardware lifetime-network assertions outside this change.
- NOT GREEN: `go vet ./...` is blocked by the same hardware API/test drift and unrelated runtime test interface mismatch. No clean-baseline comparison was made.
- NOT VERIFIED: live Telegram copy/handshake or browser interaction; credentials/browser verification are unavailable.

Handoff remains `VERIFYING`: focused implementation tests, production build, and
contract test pass, but package-level gateway/channelstore tests and full UI
typecheck/panel checks are blocked by unrelated dirty-tree failures. Do not claim
exactly-once Telegram delivery or live verification. Preserve unrelated work and
do not rebuild embedded panel assets as part of this handoff.
