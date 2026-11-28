---
task_id: fix-telegram-source-edit-propagation
title: Propagate Telegram source edits to copied destination messages
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Propagate Telegram source edits to copied destination messages

## A. Metadata

The requested behavior spans source-update ingestion, existing channel-copy
mappings, and durable per-destination edit jobs. Source-update loss is now
reproduced by a test-only regression in `internal/gotdclient/updates_test.go`.
No production changes have been made. Approval of this handoff authorizes the
implementation described below.

## B. Requirements

### Problem

`gotdclient.forEachUpdate()` accepts only `*tg.UpdateNewChannelMessage`, so
Telegram's `*tg.UpdateEditChannelMessage` is silently discarded before it can
reach the daemon. A regression test reproduces the loss: expected one edit
observation at the ingest sink, received zero. The durable ingestor then only
knows `EventMessageCreated`; duplicate identity suppresses re-fan-out. No
source-message edit event or source-to-destination edit fan-out is present on
this path. Separately,
`internal/editing.Service` accepts an explicit replacement of one already
existing destination message; it is not triggered by Telegram source updates.

### Desired behavior

- A source edit is observed and dispatched independently of initial creation.
- Each related destination mapping is edited in place, never sent as a new
  message.
- Successful destinations remain complete; only failed destinations retry.
- `MESSAGE_NOT_MODIFIED` is successful/no-op when the requested state is
  confirmed.
- Transient failures retry under the existing policy; permanent failures become
  terminal with Telegram's diagnostic preserved.
- Logs correlate operation, source/destination IDs, account key and attempt
  without credentials.

### Acceptance criteria

- [ ] Source edits are represented durably and duplicate deliveries are
  idempotent without suppressing later edits to the same message.
- [ ] All destination mappings for a source message are updated in place.
- [ ] Per-destination success/failure state prevents replaying completed targets.
- [ ] Permanent, transient and no-op Telegram errors have distinct outcomes.
- [ ] Regression tests cover source event, payload/mapping, multiple targets,
  partial success, retry terminality, media/caption/entities and logging.
- [ ] Existing Send/Delete and non-edit retry behavior remain unchanged.

### Out of scope

- Changing message creation, send, delete, or unrelated queue retry policy.
- Claiming live Telegram verification without a reachable authorized account.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/automation/events/events.go` | Normalizes observed messages and deduplicates/fans out automation events. |
| `internal/automation/automation.go` | Defines event and job contracts; only created-message event is defined. |
| `internal/editing/service.go` | Durable explicit destination edit operation and Telegram readback. |
| `internal/gotdclient/edit.go` | `messages.editMessage`, peer resolution, Telegram error classification, readback. |
| `internal/worker/edit.go` | Worker permission checks and RPC error translation. |
| `internal/rpc/rpc.go` | Wire error codes and retryability classification. |
| `internal/automation/queue/queue.go` | Durable job enqueue/claim/retry and target serialization. |
| `internal/channelstore/message_edit_operations.go` | Persistent single-target edit operation lifecycle. |
| `internal/channelstore/channel_copy.go` | Durable channel-copy operation/message mappings; distinct from source edit events. |

### Symbols and contracts

- `events.Source.Event()` always returns `automation.EventMessageCreated`.
- `events.Ingestor.Ingest()` returns `OutcomeDuplicate` and does not fan out
  when `InsertMessageEvent` reports an existing identity.
- `automation.MessageEvent` has one payload snapshot and no edit revision/
  update marker; `EventMessageCreated` is currently the only event type.
- `editing.Service.Execute()` is a single destination operation addressed by
  `(ClientKey, DestinationChannelID, TargetMessageID)`. It pre-reads and
  post-reads the same destination ID, and never creates a replacement message.
- `gotdclient.Manager.EditMessage()` uses the keyed manager's own authenticated
  client and known channel access hash. It calls `messages.editMessage`, then
  reads back the same message ID.
- `worker.Service.mapEditError()` maps classified adapter failures to bare RPC
  sentinels, dropping the underlying Telegram error before the RPC handler
  generates a generic message. This explains why detailed Telegram diagnostics
  are unavailable to upper layers for those classifications.
- `queue.Runner.finishFailure()` treats an untyped error as retryable; retry and
  final logs include job ID, attempt and code but omit `JobError.Message` (the
  failure record still stores the message). `channelcopy.retryOperation()`
  returns a generic temporary-failure message. These mechanisms can explain
  retries and poor observability, but no supplied runtime log proves which one
  produced the reported retry loop.
- Existing editing tests cover explicit durable replacement, caption media
  retention, permissions and one flood-wait retry; they do not cover source
  update ingestion or multi-destination propagation.

### Dependencies and call paths

- Current incoming path: Telegram update → `gotdclient.updateHandler.Handle()`
  → `normalizeIngest()` / `forEachUpdate()` → RPC ingest → `events.Source.Event()`
  → `events.Ingestor.Ingest()` → created-event job fan-out. The exact loss point
  is `forEachUpdate()` skipping `UpdateEditChannelMessage`.
- Current explicit edit path: gateway acceptance → durable
  `MessageEditOperation` → `EnqueueMessageEdit` → `editing.Service.Execute()`
  → worker RPC → keyed gotd manager → Telegram native edit → readback →
  operation completion.

### Graphify findings

- Graphify stats: 12,408 nodes, 57,031 edges, 32 communities. The saved graph
  exists, but its freshness against current HEAD is unverified; use it as a
  locator only.
- Relevant graph nodes point to `internal/editing/service.go`,
  `internal/automation/events/events.go`, `internal/automation/queue/queue.go`,
  and the existing edit test files. Source was checked directly for all
  load-bearing findings.

### Constraints that apply

- Follow `.agents/workflows/prepare-change.md` then
  `.agents/workflows/implement-handoff.md`; implementation needs explicit
  approval naming this handoff.
- Keep clients/session/access hashes isolated; use existing Logger conventions
  and never log credentials.
- Preserve other operation retry policies; classify edit errors from the
  original Telegram error without swallowing it.
- Current worktree is heavily dirty, including untracked graphify output and
  many unrelated files. Preserve all existing work.

### Unknowns / risks

- No real Telegram logs were supplied; no live account test was performed.
- This handoff scopes propagation to durable Channel Copy mappings. Whether
  workflow-published messages and webhook subscriptions should also react to
  source edits remains out of scope absent a separate requirement.
- `internal/channelstore/channel_copy.go` persists
  `(operation_id, source_message_id, destination_message_id)` mappings. A source
  may appear in separate copy operations for separate destinations, so fan-out
  must address each matching item, not assume one aggregate operation.
- Telegram update delivery/recovery currently documents incoming messages, not
  edit revisions. An event identity/revision strategy is needed so a later edit
  is not mistaken for a duplicate creation.
- Permanent error behavior and the current job runner's terminal-attempt
  contract need to be traced together before changing retry semantics.

## D. Implementation plan

1. Extend update normalization to deliver channel edit observations distinctly
   from new-message observations, and add event identity/deduplication that
   distinguishes later content revisions while remaining replay-safe.
2. Add store lookup for all completed Channel Copy items matching source
   account/channel/message; obtain destination client/channel/message only from
   persisted operation/item records.
3. Persist per-mapping edit progress and enqueue one existing-message edit per
   destination. Resume only retryable/incomplete mappings; never create a new
   message. Reuse existing native edit/worker routes where their ownership and
   authorization contracts fit.
4. Add behavior-first tests for edit observation, replay/idempotence, mapping
   lookup and multi-target partial completion.
5. Trace exact errors through gotd → worker → RPC → edit service → queue; classify
   transient/permanent/no-op outcomes while retaining original error codes and
   details. Add focused error and retry tests.
6. Add safe structured edit logs with operation/source/destination correlation,
   attempts, classification, delay, final status and duration.
7. Run focused package tests, relevant automation/channelstore/worker/rpc/
   gotdclient tests, `go test ./...`, `go vet ./...`, `go build ./...`, scoped
   gofmt and diff checks. Record live Telegram limitation.

### Must not change

- Existing direct send/delete contracts and retry policies for other operation
  kinds.
- Session, client-key, custom endpoint, DC, resolver or key isolation.
- Existing content permission separation or Telegram authorization checks.
- Any unrelated dirty or generated worktree files.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/editing/service_test.go` | `TestExecuteRevalidatesUpdatePermissionAndEditsTheExistingMessage` | Existing in-place edit behavior | Not run in this preparation | `go test ./internal/editing -run TestExecuteRevalidatesUpdatePermissionAndEditsTheExistingMessage -count=1` |
| `internal/editing/service_test.go` | `TestExecuteExplicitlyKeepsExistingMediaDuringCaptionEdit` | Existing caption/media retention behavior | Not run in this preparation | `go test ./internal/editing -run TestExecuteExplicitlyKeepsExistingMediaDuringCaptionEdit -count=1` |
| `internal/editing/service_test.go` | `TestExecuteRecordsRateLimitAsRetryWithoutCreatingAnotherMessage` | Existing flood-wait retry behavior | Not run in this preparation | `go test ./internal/editing -run TestExecuteRecordsRateLimitAsRetryWithoutCreatingAnotherMessage -count=1` |
| `internal/gotdclient/updates_test.go` | `TestAnEditedChannelMessageReachesTheIngestSink` | Reproduces channel edit silently dropped by update normalizer | FAIL (genuine Red) | `go test ./internal/gotdclient -run '^TestAnEditedChannelMessageReachesTheIngestSink$' -count=1` |

## F. Red-phase evidence

- Command: `go test ./internal/gotdclient -run '^TestAnEditedChannelMessageReachesTheIngestSink$' -count=1`
- Exit code: `1`.
- Failure excerpt:
  ```
  --- FAIL: TestAnEditedChannelMessageReachesTheIngestSink
      updates_test.go:175: produced 0 observations for edited channel message, want 1
  ```
- Genuine Red: current `forEachUpdate()` skips Telegram's edit update type;
  the test asserts propagation to the daemon ingest sink.
- Environment/unrelated failures: none in this focused command.

## G. Implementation instructions

1. Verify explicit user approval names
   `.agents/handoffs/fix-telegram-source-edit-propagation.md`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`.
3. Run Red before production edits. If a material scope or contract issue arises,
   update the handoff and obtain approval for the change.
4. Record every focused and broad validation result in §J.

## H. Validation

- Targeted: after contract resolution, add and run exact tests in
  `internal/automation/events`, `internal/editing`, and relevant persistence /
  queue packages.
- Regression: `go test ./...`.
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, and `git diff --check`.
- No live Telegram verification is claimed unless performed explicitly.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted propagation / editing tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implementation now forwards edit updates to ingest, gives edit revisions
content-derived deduplication identities, persists revision-aware uniqueness in
schema migration 32, finds confirmed Channel Copy mappings, and accepts a
durable native edit per mapped target. Ingest replay retries edit fan-out
without re-running creation subscribers; edit operations have their own
idempotency and retry state.

Verified: focused gotd edit observation, automation/events, editing, worker, RPC,
channelcopy propagation, `go build ./...`, scoped `go vet`, and `cmd/telesync`
compile checks pass. The complete gotd package test has an unrelated existing
media-send failure (`TestSendStickerCarriesNativeAttributesAndVerifiesDestinationReadback`).
The channelstore package tests cannot compile because the dirty tree contains
`hardware_network_traffic_test.go` referring to missing hardware telemetry API
symbols. Therefore the new migration/event persistence tests could not be run.
`git diff --check` reports a trailing whitespace error in the unrelated,
already-dirty `web/apps/web/app/components/accounts/account-option.tsx`.

`go test ./...` was also attempted. In addition to the failures above, the
dirty-tree docs OpenAPI tests fail on local channel path and hardware network
contract mismatches, and workflow tests fail because existing fixtures omit
the now-required workflow name. Other unaffected packages passed in that run.

Remaining verification gaps: error-detail preservation and correlated
attempt/final edit logs have not been implemented; requested media replacement
and multi-destination partial-failure coverage are incomplete. Existing
`editing.Service` handles caption/entity edits while retaining destination
media, but source media changes are not copied. No live Telegram verification;
the reported retry loop's specific runtime trigger remains unattributed.
Preserve all unrelated dirty and generated worktree files.
