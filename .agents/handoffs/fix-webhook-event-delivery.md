---
task_id: fix-webhook-event-delivery
title: Fix webhook delivery from Telegram channel updates
status: VERIFYING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-12-01)
---

# Fix webhook delivery from Telegram channel updates

## A. Metadata

See frontmatter. Implementation is gated on explicit user approval naming this
handoff.

## B. Requirements

### Problem

An injected new-channel Telegram update is not resolved to its configured
managed source channel, so the event is never stored or scheduled for webhook
delivery. The reproduction and exact mismatch are in §F and §C.

### Desired behavior

- New and media-bearing channel messages received by the account worker resolve
  through the configured Telegram server key and the remote Telegram channel ID.
- The resolved local managed-channel ID is used for webhook source matching.
- Matching enabled webhooks enqueue independently; unrelated/disabled hooks do
  not run. Replay remains idempotent.
- Successful, HTTP-failed, connection-failed, timed-out and pre-request failed
  deliveries have observable, durable delivery history where a delivery job
  exists.
- Logs trace receipt, resolution, subscription match, enqueue, request outcome
  and persistence without exposing secrets or message content.
- Existing authentication modes, payload shape, owner/account isolation and
  retry semantics remain intact.

### Acceptance criteria

- [x] The injected Telegram-update → database resolution → job → HTTP delivery
  pipeline succeeds with one configured source and webhook.
- [ ] Text/media, unrelated source, disabled/new/updated configuration and
  channel-ID normalization are covered; multiple hooks and multiple accounts
  are only partially covered by package-level tests.
- [x] Success and HTTP/network/timeout/payload/scheduling failures are observable
  and reported without suppressing independent deliveries.
- [x] No-auth, bearer, custom-header and HMAC requests retain their existing
  contracts; duplicate update processing respects existing deduplication.
- [x] Focused tests and relevant regression checks pass; live Telegram status is
  stated separately from integration-test evidence.

### Out of scope

- Changes to Telegram connection routing, credentials, channel permission policy,
  webhook API shape, or unrelated publishing/workflow behavior.
- Claiming live Telegram verification when it is unavailable.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gotdclient/updates.go` | Normalizes `UpdateNewChannelMessage` into a bounded observation and sends it to the daemon sink. |
| `internal/gotdclient/manager.go` | Builds the gotd update manager and currently supplies the observation client key. |
| `cmd/telesync/runtime.go` | Wires account/server identity, the ingest socket, webhook service and queue handlers at startup. |
| `internal/automation/events/observe.go` | Resolves `(accountID, clientKey, TelegramChannelID)` to a local managed-channel row and ingests the event. |
| `internal/channelstore/store.go` | `ManagedChannelForAccount` requires account ID, client key and remote channel ID to match. |
| `internal/automation/events/events.go` | Persists a new event and fans out webhook jobs by local managed-channel ID. |
| `internal/channelstore/webhooks.go` | Queries enabled webhook subscriptions and enforces account ownership. |
| `internal/automation/webhooks/delivery.go` | Creates one delivery row, generates payload, sends, and records attempts/status. |
| `internal/automation/queue/` | Durable job execution, retry and queue logging. |
| `internal/gotdclient/updates_test.go` | New integration regression reproduces failed source resolution. |

### Symbols and contracts

- `Manager.buildUpdatesManager()` currently computes `scope := m.scopeKey()` and
  passes `scope` to `newUpdateHandler` as its `clientKey`. For account workers,
  `scopeKey()` is the opaque account ID.
- `updateHandler.Handle()` forwards normalized observations and returns sink
  errors so gotd can replay an update whose storage failed.
- `ManagedChannelForAccount()` performs an exact SQL match on account ID,
  `managed_channels.client_key`, and Telegram channel ID; `false, nil` is a
  normal unmatched result.
- `Ingestor.Observe()` turns an unmatched registration into `OutcomeUnmanaged`
  without creating an event. `Ingestor.fanOut()` runs only for inserted events
  and asks for webhook IDs using `event.ManagedChannelID`.
- `Service.Handle()` creates the delivery record when a webhook job starts, not
  when the webhook is configured or when the message event is first received.

### Dependencies and call paths

- gotd update → `updateHandler.Handle` → automation RPC sink →
  `NewRPCIngestBackend` → `Ingestor.Observe` → account-scoped store resolver →
  `Ingestor.Ingest` → `WebhookIDsForChannel(localID)` → durable queue job →
  `webhooks.Service.Handle` → payload/HTTP attempt → delivery and attempt rows.
- `UpsertFor` preserves `Channel.ClientKey` in `managed_channels.client_key`;
  account ID is stored separately. The webhook source table stores local channel
  row IDs, not Telegram channel IDs.

### Graphify findings

- Graphify stats: 12,408 nodes, 57,031 edges, 32 communities. It points to the
  update handler, `Manager.buildUpdatesManager`, ingest bridge, store resolver,
  fan-out, queue, webhook service and delivery-recording path.
- Graph freshness against current HEAD cannot be independently established from
  the graph metadata; all load-bearing claims above were checked against source.
- The current `DECISIONS.md` D10 text describes discarded updates as historical
  behavior and conflicts with the later update-ingestion implementation. Do not
  treat that older note as the current runtime contract.

### Constraints that apply

- Preserve account ownership and server-key/client-key isolation; do not use
  local managed IDs as Telegram IDs.
- Do not expose authentication secrets, tokens, sensitive headers, or message
  content in logs.
- Preserve no-auth/bearer/custom-header/HMAC compatibility and the durable
  queue's retry/dedup semantics.
- Current worktree has unrelated dirty publishing, workflow, channelstore,
  frontend and embedded-panel changes. Do not overwrite or rebuild those files.

### Unknowns / risks

- Live Telegram, deployed webhook configuration, application logs and the
  operator's database were not available/inspected in this preparation run.
- The identified identity mismatch reproduces in an injected-update integration
  test; whether it is the only defect in the user's deployment remains unknown.
- `Service.record()` and `Service.finish()` currently ignore persistence errors
  after retaining only limited error context. The implementation must decide
  how to report failures without losing the original delivery outcome.
- Configuration reads appear store-backed, but create/update/enable transitions
  need an end-to-end test to establish there is no separate cache or UI mapping
  defect.

## D. Implementation plan

1. **`internal/gotdclient/manager.go`** — pass the Telegram connection/server
   key (`m.spec.Key`) as `updateHandler.clientKey`; retain account ID separately
   for ownership and retain `scopeKey()` for durable update state. Add a
   behavior test proving these identities are not conflated.
2. **`internal/gotdclient/updates_test.go` and event/store tests** — extend the
   failing injected-update test to assert event persistence and webhook job
   creation using a real SQLite registration and local source-channel ID. Cover
   an unrelated channel, account mismatch, replay, and media metadata.
3. **`cmd/telesync/runtime_test.go` or a focused integration test** — exercise
   daemon startup wiring through queue handler and local HTTP receiver, from an
   injected Telegram update through persisted delivery report. Keep real Telegram
   credentials/network out of the test.
4. **`internal/automation/events/` and queue/service tests** — add structured
   lifecycle logs and verify matching, scheduling and per-webhook failure
   isolation. Add tests for config changes, disabled hooks and multiple hooks.
5. **`internal/automation/webhooks/delivery.go` and tests** — report/log request
   result, duration, status and history persistence errors; make payload,
   scheduling, network and timeout outcomes visible in the existing delivery
   history without logging secrets. Preserve retry and auth contracts.
6. **Validation** — run focused gotdclient/events/channelstore/queue/webhook/
   runtime tests; relevant automation/webhook UI/API tests if affected; then
   `go test ./...`, `go build ./...`, scoped formatting and `git diff --check`.
   Report pre-existing dirty-tree failures distinctly.

### Must not change

- Do not conflate account ID, Telegram connection key, Telegram channel ID, and
  local managed-channel ID.
- Do not execute webhooks in the gotd callback or require a forwarding rule.
- Do not weaken webhook target restrictions, authentication, owner isolation,
  or delivery idempotency.
- Do not modify unrelated dirty files listed in the preparation session's
  working-tree status.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gotdclient/updates_test.go` | `TestAccountUpdateResolvesManagedChannelByServerKey` | Full injected update → RPC bridge → real SQLite resolution → queue → local HTTP endpoint → persisted report; text, media, unrelated channel, replay, post-start create/update and disabled-hook filtering. | PASS | `go test ./internal/gotdclient -run '^TestAccountUpdateResolvesManagedChannelByServerKey$' -count=1` |
| `internal/automation/events/events_test.go` | `TestAReplayRetriesFanOutAfterAnEnqueueFailure` | An event replay retries a failed enqueue without creating duplicate durable jobs. | PASS | `go test ./internal/automation/events -count=1` |
| `internal/automation/events/events_test.go` | `TestAWebhookSchedulingFailureDoesNotBlockOtherWebhooks` | One webhook enqueue failure does not prevent another match from scheduling. | PASS | `go test ./internal/automation/events -count=1` |
| `internal/automation/webhooks/delivery_test.go` | `TestPayloadPreparationFailureUpdatesTheDeliveryReport` | Payload preparation error leaves a retryable report with a diagnostic. | PASS | `go test ./internal/automation/webhooks -count=1` |
| `internal/automation/webhooks/delivery_test.go` | `TestDeliverySignsSendsAndRecordsOneAttempt` | Request signing, payload, response, report persistence and redacted lifecycle logs. | PASS | `go test ./internal/automation/webhooks -count=1` |
| `internal/automation/webhooks/*_test.go` | Existing auth, HTTP status, timeout, connection, retry and source/config tests | Preserve webhook compatibility and retry/report semantics. | PASS | `go test ./internal/automation/webhooks -count=1` |

## F. Red-phase evidence

- Command:
  `go test ./internal/gotdclient -run '^TestAccountUpdateResolvesManagedChannelByServerKey$' -count=1`
- Exit code: `1` (compilation succeeds; intended behavior assertion fails).
- Failure excerpt:
  ```
  --- FAIL: TestAccountUpdateResolvesManagedChannelByServerKey
      updates_test.go:329: Telegram update did not become an event for managed channel 123456789 (local id 1)
  ```
- Why this is a genuine Red:
  - The test creates a real account and a managed channel whose persisted
    `client_key` is `official`, then injects an actual `tg.Updates` batch through
    `updateHandler`, `NewRPCIngestBackend`, `Ingestor.Observe`, and the real
    `ManagedChannelForAccount` SQL resolver.
  - It supplies the account ID as the update handler's client key, matching the
    current `Manager.buildUpdatesManager()` wiring. Resolution returns
    `OutcomeUnmanaged`; no automation event exists. The assertion expects the
    registered source message to become a persisted event.
- Environment/unrelated failures: none in the focused command. No live Telegram
  request was attempted.

## G. Implementation instructions

1. Verify explicit user approval names this handoff. If not, stop and report
   `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`. Do not re-run repository-wide discovery.
3. Confirm the baseline commit still exists and the working tree is sane; re-run
   the Red command in §F and compare with the recorded evidence.
4. Execute §D in order. Do not rewrite §E tests except to fix genuine test bugs,
   and say so in §J if you do.
5. Run §H validation. Record results in §I and §J.

## H. Validation

- Targeted: `go test ./... -run '<pattern>' -count=1`
- Regression: `go test ./...` (and `npm run typecheck` in `web/` if touched)
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`; OpenAPI contract
  tests if routes/contracts change.
- Done when: all acceptance criteria in §B are checked, targeted and regression
  tests pass, static checks are clean, and §J records actual commands/outcomes.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

The root fix and integration/observability work are implemented. The targeted
gotdclient update regression, full events/webhooks/rpc package tests, cmd tests,
scoped vet, full `go build ./...`, scoped gofmt and scoped `git diff --check`
pass. The full `go test ./...` is not green in this already-dirty tree:
unrelated hardware test/API compile drift, docs OpenAPI assertions, workflow
fixtures missing required names, and a gotd sticker readback failure. Full
`go vet ./...` is blocked by hardware test/API drift. These failures were not
reproduced against a clean baseline. No live Telegram or deployment DB
verification was performed. Multiple-account and multi-hook end-to-end cases
remain gaps; current tests cover webhook enqueue isolation and package auth,
retry and ownership behavior. Preserve unrelated dirty work; status remains
`VERIFYING`.
