---
task_id: channel-copy-publishing-diagnostics
title: Preserve and expose end-to-end Telegram publishing diagnostics
status: VERIFYING
created: 2026-12-02
updated: 2026-12-02
baseline_commit: f11124777b50a6d476ea8ded4798c7ef1cf8e81e
approval: granted (by user, 2026-12-02)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Preserve and expose end-to-end Telegram publishing diagnostics

## A. Metadata

Approved implementation handoff. Approval was explicitly granted by the user
naming this handoff. It does not authorize speculative document upload, timeout,
media-limit, or Telegram response-semantics changes.

## B. Requirements

### Problem

At baseline `f111247`, `classifySend()` returns a new `publishing.Error` with
no `Unwrap`, so `errors.Is/As` cannot recover the original send failure.
`channelcopy.setGroupOutcome()` stores a fixed generic unknown message, and
`ItemView` has no diagnostics. A successful worker result without a message ID
also becomes unknown in `copyItemBatch()`. The existing unknown status therefore
does not explain either the technical failure or the delivery evidence.

The queue’s `attempt_count` is incremented when the item transitions to sending.
The per-account worker RPC timeout is configured from `api.request_timeout`
(default 30 seconds). No source-message-3427 runtime trace, effective deployed
configuration, or actual delivery result is available.

### Desired behavior

- Represent delivery outcome independently from technical failure.
- Preserve the original Go error chain through publishing classification.
- Create one opaque trace ID per queue item attempt; keep job/source/group
  relationships and use a distinct ID for every later attempt.
- Carry trace metadata across source and destination worker RPC boundaries.
- Record bounded, sanitized stage events and timeout/media measurements where
  observed; represent unavailable values as unknown.
- Instrument both caller and worker. Worker events must be emitted before and
  after upload/publish operations even if the caller disconnects or times out.
- Distinguish worker RPC, source download, Telegram upload, Telegram send
  invocation/response, response parsing, message-ID extraction, persistence,
  and queue finalization.
- Persist caller-observed attempt history; emit independent worker-side
  structured logs carrying the same trace ID.
- Expose latest diagnostic summary in existing paginated item responses and a
  bounded attempt-history detail endpoint, under current authorization rules.
- Add a focused RTL queue-detail disclosure with trace copy, stage timeline,
  prior attempts, and explicit unknown fields for unavailable evidence.
- Preserve no-blind-retry and queue-continuation behavior. Diagnostics must
  never re-submit a send.

### Acceptance criteria

- [ ] Classified publishing errors retain original causes for `errors.Is/As`.
- [ ] Every channel-copy item attempt has a unique trace ID correlated to job,
  source message, attempt number, and album/group when applicable.
- [ ] Trace metadata reaches source and destination worker handlers and the
  gotd adapter.
- [ ] Caller-side events are timed and persisted without exceeding a bounded
  per-attempt event limit.
- [ ] Worker-side structured events survive caller-side timeout and differentiate
  upload from `MessagesSendMedia` invocation and returned response.
- [ ] Timeout events name observed timeout source and report configured/effective
  values without guessing which deadline fired.
- [ ] Document metadata contains no file bytes, access hashes, file references,
  private caption text, or unredacted filename unless existing authorization
  explicitly permits that view.
- [ ] Send response type/parser result and destination-ID extraction are
  observable without logging raw Telegram response content.
- [ ] Diagnostics and attempt history are persisted, bounded, and readable for
  old items with no diagnostic row.
- [ ] Existing item response remains backward compatible; new diagnostics are
  authorization-scoped and paginated/bounded.
- [ ] Queue detail shows technical failure separately from delivery status and
  keeps the duplicate-delivery warning for unknown outcomes.
- [ ] Tests exercise multipart RPC and the production gotd document adapter/test
  transport, not only a successful mocked Publisher.
- [ ] Existing queue continuation and idempotency/no-resend behavior remain.
- [ ] No timeout defaults, size limits, media constructors, or Telegram
  response-parsing semantics change absent evidence.
- [ ] No claim that message 3427 is fixed or that its delivery is known without
  an authorized runtime reproduction.

### Out of scope

- Changing the 30-second default or any timeout configuration.
- Raising/removing the 32 MiB source/send limit.
- Changing Telegram media constructors or response parsing behavior.
- Resending message 3427, resetting historical item states, or changing
  production database records.
- Rewriting queue scheduling, recovery, pagination, or queue continuation.
- Storing attachment bytes, message text/caption, raw Telegram responses,
  credentials, access hashes, or file references in diagnostics.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/automation/publishing/errors.go` | `publishing.Error`, `classifySend`, retry metadata |
| `internal/automation/publishing/telegram.go` | publish lifecycle, source resolve, send call, idempotency persistence |
| `internal/automation/publishing/send.go` | source media read/buffer and safe source diagnostics |
| `internal/channelcopy/service.go` | queue item attempt, publish call, outcome and `ItemView` |
| `internal/channelstore/channel_copy.go` | queue item and operation storage; schema-facing repository methods |
| `internal/channelstore/migrate.go` | forward-only SQLite migrations; highest migration currently 38 |
| `internal/rpc/client.go` | multipart worker client and HTTP timeout/error mapping |
| `internal/rpc/rpc.go` | worker HTTP handlers, send DTO, `MaxSendMediaBytes=32 MiB`, client construction |
| `internal/worker/worker.go` | source `Media` and destination `SendMessage` service |
| `internal/worker/server.go` | per-worker HTTP server; request context and 15s read/60s write limits |
| `internal/gotdclient/download.go` | Telegram source media part download |
| `internal/gotdclient/send.go` | gotd uploader, document input, `MessagesSendMedia`, `sentMessageOf` |
| `cmd/telesync/runtime.go` | account RPC client timeout wiring and copy service/log wiring |
| `internal/gateway/channel_copy.go` | owner-scoped copy job/item routes and DTOs |
| `docs/openapi.yaml` | standalone public API contract |
| `web/apps/web/app/routes/_panel/copy-queue-detail.tsx` | RTL queue detail view |
| `web/apps/web/app/lib/channel-copy-api.ts` | frontend queue API types/calls |

### Symbols and contracts

- `classifySend(err, mediaSent)` — current return loses `err`; make returned
  publishing error unwrap its cause while keeping user-facing text sanitized.
- `Service.copyItemBatch()` — transitions item to sending, calls publisher,
  classifies unknown, and currently writes fixed generic error text.
- `Service.PublishTelegram()` — reads source media, invokes destination worker,
  classifies send error, persists idempotency result.
- `rpc.Client.postMultipart()` / `do()` — builds multipart request before
  `Client.Do`; the configured client timeout covers HTTP transfer/handler
  response. Header propagation must be backward-compatible.
- `handler.ServeHTTP()` — request context is available to worker methods;
  parse trace header into validated internal context metadata.
- `worker.Service.SendMessage()` and `Manager.SendMessage()` — production path
  into gotd.
- `Manager.SendMessage()` — `uploader.FromBytes` completes before
  `MessagesSendMedia`; its return then passes through `sentMessageOf`.
- `channelstore.SetChannelCopyItemOutcomes()` — current persistence stores only
  terminal status/error string; attempt history needs a forward migration and
  old-row-compatible reads.
- `Service.Items()` and gateway `messages/errors` route — bounded paginated
  item surface; API must not inline unbounded stage history.

### Dependencies and call paths

- Queue item → `requestFor()` → trace-bearing context → `PublishTelegram()`.
- Publisher → `resolvePublishSource()`/`buildSend()` → source `rpc.Client` →
  worker → `DownloadMedia()` → gotd `UploadGetFile`.
- Publisher → destination `rpc.Client.SendMessage()` → worker multipart decode
  → `worker.SendMessage()` → gotd `uploader.FromBytes()` →
  `MessagesSendMedia()` → `sentMessageOf()` → destination ID extraction.
- Caller-side recorder → daemon `channelstore` attempt/stage records →
  authorized copy item/API read.
- Worker stage logs → existing per-process logger, independent of request
  connection lifetime; correlate through propagated trace ID.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities.
- Targeted call traversal connects copy/publishing, RPC, worker, and gotd send
  symbols. Broad schema/UI traversal overmatches; those paths were verified in
  source.
- Graph provenance was not proven to match `f111247`; treat graph output as a
  map only. Source and current test seams are authoritative.

### Constraints that apply

- TDD Go skill: genuine assertion Red before production edits; use existing
  `tgtest.Server`/`net.Pipe` and worker interfaces, no new mocking framework.
- OpenAPI changes require updating `docs/openapi.yaml` and contract tests.
- Admin UI must use existing route loaders, API client, shared components, RTL,
  and bounded item pagination.
- SQLite schema changes require a new migration; never edit applied migrations.
- Reads do not publish; unknown outcomes are never automatically resent.
- Preserve media limit, custom/official client isolation, and sensitive-data
  handling. No raw captions, media bytes, tokens, sessions, access hashes, or
  raw Telegram responses in logs/API.
- Current task began with pre-existing changes in `.agents/memory/STATE.md` and
  `.agents/memory/LOG.md` from the preceding investigation; preserve them.

### Unknowns / risks

- Whether the durable attempt history should retain 30, 90, or another number
  of days needs an explicit bounded policy; plan proposes 90 days with
  opportunistic pruning, to be documented/tested before Green.
- Exact request-transmission confirmation is not available merely from entering
  gotd `MessagesSendMedia`; telemetry must not label invocation as transport
  delivery. Keep transmitted/acknowledged nullable unless a transport seam
  establishes it.
- Worker logs survive an HTTP caller timeout, but are not automatically queryable
  through the daemon API. API must expose only caller-persisted or otherwise
  durably collected values and identify the last observed stage.
- Stage details need a fixed allowlist and sanitizer; arbitrary `err.Error()`
  can contain backend-private or file-reference data.
- Queue/group attempts have one publisher/idempotency operation for albums;
  item-level diagnostics must relate each item to a shared group trace without
  claiming independent Telegram sends.
- Integration tests can prove adapter request/response behavior using
  `tgtest.Server`; a production live Telegram reproduction remains separately
  authorized and is not part of automated tests.

## D. Implementation plan

1. **`internal/automation/publishing/errors.go`** — add `Unwrap()`/cause field
   on publishing errors; retain the original cause from `classifySend()` and
   preserve error identity through `withRetryAfter()`. Keep public message
   construction on a sanitized allowlist. Add structured diagnostic conversion
   that never copies arbitrary cause strings directly to the API.
2. **New publishing diagnostics package/types** — define delivery outcome,
   stage, origin, safe media/timeout fields, event timestamps/duration, tri-state
   evidence, trace ID validation/generation, and bounded stage count. Add context
   helpers/recorder interfaces; no raw payload fields.
3. **`internal/channelcopy/service.go`** — generate one attempt trace before
   item `sending`; attach job/source/attempt/group metadata to context; record
   queue claim and finalization; persist the resulting diagnostic summary. Keep
   stable idempotency key and no-resend behavior unchanged.
4. **`internal/rpc/rpc.go`, `internal/rpc/client.go`** — propagate a validated
   trace header on all worker calls; expose configured/effective client timeout
   through internal diagnostics; time multipart encode, request round trip, and
   decode separately; preserve wrapped causes and timeout origin. Do not put
   trace ID into user-controlled request bodies.
5. **`internal/worker/worker.go`, `internal/worker/server.go`** — validate/read
   trace metadata into request context, log worker request receipt and context
   cancellation, and time media/send handler stages with the worker logger.
   Completion logging must not depend on writing to the caller’s response.
6. **`internal/gotdclient/download.go`, `internal/gotdclient/send.go`** — emit
   safe stage events around metadata resolution, each bounded aggregate download,
   uploader invocation, media construction, `MessagesSendMedia`, returned
   response type, and message ID extraction. Record upload bytes/parts only
   where the library exposes them; use unknown otherwise. Do not change media
   constructors or parser semantics.
7. **`internal/channelstore/migrate.go` and `channel_copy.go`** — add a new
   migration (next version after 38) for attempt summary/history, indexed by
   operation/source/attempt and trace ID. Store a bounded stage-event payload or
   normalized rows, not media/message content. Add 90-day opportunistic pruning
   and a hard maximum row/event bound; old queue rows return no diagnostics.
   Keep one transaction for item terminal outcome and attempt summary where
   possible.
8. **`internal/channelcopy/service.go` / gateway DTOs** — include a compact
   latest-attempt diagnostic summary in paginated item views, add an
   owner-authorized bounded attempt-history route, and retain nullable unknowns.
   Enforce the same operation/channel visibility checks as current queue reads.
9. **`docs/openapi.yaml` and contract tests** — document real DTOs, limits,
   security, and historical/no-diagnostic behavior; test latest summary,
   attempt-history bounds, and authorization isolation.
10. **Frontend API and queue detail** — add typed data and a compact disclosure
    for status, stage, error, duration, trace copy, previous attempts, and
    incomplete evidence. Keep page layout/pagination unchanged and unknown
    delivery warning prominent.
11. **Tests/validation** — first rerun §F Red tests; add real multipart RPC,
    migration/store, gotd `tgtest.Server` document upload/response, caller-timeout
    with worker-log correlation, gateway auth/OpenAPI, UI tests; run focused
    suites, `go test ./...`, `go build ./...`, `go vet ./...`, frontend
    typecheck/build and scoped formatting/diff checks. Report existing unrelated
    failures without calling them passes.

### Must not change

- `rpc.MaxSendMediaBytes`, timeout defaults, queue pagination/recovery, or the
  idempotency key/random-ID policy.
- Telegram document media construction or `sentMessageOf()` success semantics.
- Existing sent/unknown queue records or production data.
- Logging/API of raw request bodies, caption/message text, document bytes,
  access hashes, file references, credentials, or raw Telegram responses.
- Any implicit retry when outcome is unknown.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/automation/publishing/errors_diagnostics_test.go` | `TestClassifySendPreservesTimeoutCause` | `errors.Is` still finds `rpc.ErrTimeout` after classification | FAIL (genuine Red) | `go test ./internal/automation/publishing -run '^TestClassifySendPreserves' -count=1` |
| `internal/automation/publishing/errors_diagnostics_test.go` | `TestClassifySendPreservesStructuredRPCCause` | `errors.As` recovers the original `*rpc.Error` | FAIL (genuine Red) | same |
| `internal/channelcopy/service_test.go` | `TestUnknownCopyItemExposesPersistedAttemptDiagnostics` | Unknown document exposes durable trace and separate delivery outcome | FAIL (genuine Red) | `go test ./internal/channelcopy -run '^TestUnknownCopyItemExposesPersistedAttemptDiagnostics$' -count=1` |
| Future `internal/rpc/rpc_test.go` | trace header client→handler round trip | Same trace crosses both directions; missing/invalid header is safe | Planned | focused RPC test |
| Future `internal/gotdclient/send_diagnostics_test.go` | document upload/send/response stage events | Real gotd adapter test transport reports upload separately from send and parse | Planned | focused gotdclient test |
| Future `internal/channelstore/channel_copy_diagnostics_test.go` | migration, bounds, retention, attempt history | Old rows readable; attempts independent; pruning bounded | Planned | focused channelstore test |
| Future gateway/OpenAPI tests | diagnostics fields and owner authorization | No cross-owner details; bounded response shape | Planned | focused gateway/docs tests |
| Future panel test | diagnostic details and missing-history state | UI displays trace, timeline, unknowns and old-item message | Planned | panel test runner |

## F. Red-phase evidence

- Command:
  `go test ./internal/automation/publishing -run '^TestClassifySendPreserves' -count=1`
- Exit code: `1`; package compiled and the two new assertions failed:
  ```
  classified failure *publishing.Error The message could not be published.
  does not retain rpc.ErrTimeout
  classified failure *publishing.Error worker transport diagnostic
  does not retain the structured RPC error
  ```
- Command:
  `go test ./internal/channelcopy -run '^TestUnknownCopyItemExposesPersistedAttemptDiagnostics$' -count=1`
- Exit code: `1`; package compiled and the expected API diagnostics are absent:
  ```
  unknown copy item has no persisted attempt diagnostics:
  {"source_message_id":3427,...,"status":"unknown",...}
  ```
- These are behavior Reds, not build/environment failures. No production code was
  modified.

## G. Implementation instructions

1. Do not start Green unless the user explicitly approves this handoff by name.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   `.agents/skills/tdd-go/SKILL.md`, `.agents/skills/api-documentation/SKILL.md`,
   and `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Confirm baseline and preserve existing investigation memory edits; rerun §F.
4. Execute §D in order. Do not weaken §E assertions. Keep diagnostic data
   sanitized and bounded; no live Telegram send without separate explicit
   authorization.
5. Run §H and update §I/§J with actual results.

## H. Validation

- Focused: publishing error tests, channelcopy diagnostics/continuation tests,
  RPC trace/timeout tests, gotd document transport tests, channelstore migration
  and persistence tests, gateway diagnostics/auth tests, OpenAPI contracts,
  frontend diagnostic details tests.
- Regression: `go test ./...`, `go build ./...`, `go vet ./...`,
  `npm run typecheck` and `npm run build` in `web/apps/web`, plus panel tests.
- Static: `gofmt -l` scoped Go files, scoped Prettier, `git diff --check`.
- Run migration tests against prior schema versions and verify no applied
  migration changes; verify historical rows remain readable.
- Done only after all acceptance criteria pass and the actual API/log shape,
  retention behavior, and reproduction procedure are recorded in §J.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed (listed below)
- [ ] Regression tests passed (broad suite blocked by unrelated baseline failures)
- [ ] Validation complete → status remains `VERIFYING`

## J. Final notes

Implemented the approved diagnostic path: original error causes are retained
behind sanitized publishing errors; queue attempts receive opaque trace IDs;
caller/worker/RPC/gotd events are correlated; per-item attempt snapshots are
persisted under migration 39 with retention/cap bounds; owner-scoped item
diagnostic history is exposed through the API/OpenAPI and copy-queue detail UI.
The reproduction procedure is in `docs/publishing-diagnostics-reproduction.md`.
No send/retry semantics or media limits were changed.

Verified:

- PASS: `go test ./internal/automation/publishing ./internal/channelcopy ./internal/rpc ./internal/cli -count=1`
- PASS: `go build ./...`
- PASS: focused OpenAPI validity/copy contract tests
- PASS: focused frontend copy API tests (5/5) and queue-detail diagnostics tests (4/4)
- PASS: `git diff --check`
- FAIL/BLOCKED: `go test ./...` and `go vet ./...` cannot compile due to existing
  hardware-network API drift and runtime fake-interface mismatch.
- FAIL: full gotd suite has a sticker readback test failure; the focused gotd
  document diagnostics test passed earlier.
- FAIL: web typecheck reports existing channel-information/hardware-stats errors.
  The panel-wide test runner also has unrelated existing failures; focused
  diagnostics tests pass.
- NOT VERIFIED: migration retention/pruning and diagnostics-history route
  authorization tests could not be run in the full channelstore/gateway suites,
  which are blocked by the hardware-network test drift.
- NOT DONE: no authorized live Telegram reproduction was performed. Message
  3427's underlying cause and actual delivery outcome remain unknown. Do not
  resend it or automatically retry unknown outcomes.

Handoff remains `VERIFYING`, not `DONE`, because the broad regression suites and
specific persistence/route authorization checks are not green.
