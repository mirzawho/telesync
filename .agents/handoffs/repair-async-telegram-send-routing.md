---
task_id: repair-async-telegram-send-routing
title: Repair asynchronous Telegram send routing and terminal outcomes
status: VERIFYING
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-26)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Repair asynchronous Telegram send routing and terminal outcomes

## A. Metadata

This handoff is prepared against the baseline commit above. The user approved it
by name on 2026-11-26 and later authorized careful in-place changes to the
overlapping dirty files documented in §C and §J. Implementation is complete;
repository-wide regression validation remains under review.

## B. Requirements

### Problem

The durable send operation records an `AccountID` and the queued job is checked
against it, but execution resolves an actor by user only. That actor has no
`AccountID`; `SendDirect` therefore takes the legacy client-key path. Runtime's
publishing registry is account-ID keyed, so the real account registry rejects
that lookup as `worker_unavailable`.

The focused tests also expose related defects:

- destination preflight collapses both `not_connected` and `needs_auth` into
  `publish_destination_unavailable`, and the latter is retried;
- an exhausted queue attempt leaves the send operation in `retrying`;
- the send idempotency implementation and index scope the key to `user_id`,
  despite the migration comment promising account scope;
- the supervisor's liveness-probe failure log contains only a PID, not the
  account ID.

### Desired behavior

- A queued send uses exactly the account persisted on its operation. It never
  falls back to another account or to a server-key/client-key registry entry.
- A transient not-ready/disconnected worker failure is safe to retry and is
  reported as worker unavailability, not as a missing destination.
- Authorization-required failures retain their actionable code and become
  terminal; they are not mislabeled as worker unavailability or retried
  indefinitely.
- The final allowed failed attempt leaves both the queue job and send operation
  terminal.
- Idempotency is scoped consistently to the account: retries on that account
  reuse one operation; the same key on a different account is independent.
- A process restart resumes the durable job with its persisted `RandomID`.
  Unknown outcomes remain terminal and are never blindly resent.
- Send logs correlate operation, account, and attempt without logging message
  text, attachment contents, or idempotency keys. Account-worker liveness logs
  identify the account.

### Acceptance criteria

- [x] Account-only registry test sends through the operation's exact account.
- [x] Startup/readiness, authorization, and exhausted-attempt tests assert
  retryability, error code, and persisted operation status.
- [x] Restart test resumes once and reuses the original `RandomID`.
- [x] Same-account retries converge; identical keys on separate accounts do
  not share an operation; concurrent acceptance passes under `-race`.
- [x] Send and supervisor logs carry safe correlation identifiers.
- [ ] Relevant package tests, race tests, full Go regression, vet, build, and
  formatting checks pass.

### Out of scope

- Changing HTTP routes or the OpenAPI contract.
- Changing Telegram account/session isolation, permissions, reconnect policy,
  or MTProto send semantics beyond correctly classifying the current failure.
- Attributing a live Telegram delivery or a supervisor PID from timestamps
  alone.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/sending/service.go` | Accepts/persists sends; validates queued owner; executes, retries, and records terminal state. |
| `internal/automation/publishing/publishing.go` | `Actor`, `actorFor`, and `ActorFor`; background actor currently has no account binding. |
| `internal/automation/publishing/direct.go` | `SendDirect` uses `Actor.AccountID` to select account-scoped destination handling. |
| `internal/automation/publishing/resolve.go` | Selects account or legacy worker, performs Telegram destination preflight, currently maps all `Channel` errors to destination-missing. |
| `internal/automation/publishing/errors.go` | RPC error classification and public failure mapping. |
| `cmd/telesync/runtime.go` | Runtime publishing registry calls `accountWorkers.Worker(accountID)` only. |
| `internal/channelstore/send_operations.go` | Durable operation lookup and idempotency handling currently query by `(user_id, idempotency_key)`. |
| `internal/channelstore/migrate.go` | Existing unique index is `(user_id, idempotency_key)`; a correction requires a new migration. |
| `internal/automation/queue/queue.go` | Owns attempt budget and queue-row terminal failure. |
| `internal/supervisor/supervisor.go` | Account worker lifecycle; liveness failure log currently emits PID only. |
| `internal/sending/service_test.go` | New account-routing, readiness, authorization, terminal-attempt, restart, concurrency, and send-log regressions. |
| `internal/channelstore/send_operations_test.go` | New same-user, different-account idempotency regression. |
| `internal/supervisor/lifecycle_test.go` | New account liveness-log correlation regression. |

### Symbols and contracts

- `sending.Service.Execute(ctx, job)` verifies `job.Owner` against the durable
  operation, then calls `Sender.ActorFor(ctx, op.UserID)`. It does not pass
  `op.AccountID` into the actor.
- `publishing.actorFor(ctx, userID)` returns `Actor{UserID, Auth}` with an empty
  `AccountID`.
- `publishing.resolvePublishDestination` uses `accountID` when present and
  otherwise falls back to the legacy `clientKey`. Runtime's registry accepts
  account IDs only.
- `recordFailure` stores retryable failures as `SendRetrying`; it does not use
  `job.Attempt`/`job.MaxAttempts` to finish the send operation.
- The worker's `Channel` preflight currently turns every error into
  `CodePublishDestMissing`, before send error classification can distinguish
  readiness from authorization.
- `BeginSendOperation` and `SendOperationFor` use the user's ID for idempotency.
  The existing migration comment says account scope, but the unique index does
  not implement that scope.
- Successful and same-key repeat behavior already has tests. `RandomID` is
  persisted before sending and reused on retries. `PublishUnknown` is terminal.

### Dependencies and call paths

- HTTP accept → `sending.Service.Accept` → durable send operation with
  `AccountID`/`RandomID` → durable automation job with matching owner →
  `sending.Service.Execute` → `ActorFor(userID)` → `SendDirect` →
  account registry lookup → worker RPC.
- `SendDirect` destination resolution → worker `Channel` permission/readiness
  preflight → worker `SendMessage`.
- Queue retry exhaustion is recorded in the job row by `queue.Runner`; the send
  operation is a separate row and currently remains `retrying`.
- Supervisor starts/reconnects account workers independently of queued sends;
  runtime config's gotd reconnect default is 10 seconds, while supervisor
  account restart backoff is separately configured (default 5 seconds).

### Graphify findings

- `graphify stats` is unavailable (`unknown command 'stats'`). The current
  saved graph reports 12,408 nodes, but broad and call-filtered queries were
  noisy/truncated and did not establish reliable call edges. Graphify was used
  only as a locator; source and the tests below are authoritative. No claim that
  the graph matches HEAD is made.
- Source inspection at baseline `053a02791a90de7defd51391172d88cf0c51cd39`
  verified the account-binding and registry behavior above.

### Constraints that apply

- Preserve strict account isolation; never fall back from an account to a
  configured client key, another account, endpoint, or key.
- Preserve `RandomID`, unknown-outcome terminal behavior, and durable
  idempotency. Never turn an uncertain outcome into an automatic resend.
- Keep authorization failures distinct from transient worker unavailability.
- Schema changes require a new migration; never edit an applied migration.
- No route changes are planned, so OpenAPI updates are not expected.
- Do not log message content, attachment bytes/names, idempotency keys,
  credentials, phone numbers, or access hashes.

### Unknowns / risks

- The supplied supervisor lines naming one opaque account do not identify the
  different account named by the send operation. A PID-only liveness line cannot
  be attributed without a correlated account/PID lifecycle record. No live
  Telegram delivery was verified.
- The worktree has extensive pre-existing modifications. In particular,
  `internal/automation/publishing/resolve.go` has an existing WordPress
  owner-scope edit, `internal/channelstore/migrate.go` has migration 24 for
  administrator ownership, and `cmd/telesync/runtime.go` has documentation/
  admin-path changes. The user explicitly authorized careful in-place edits to
  the overlapping files; those changes were preserved.
- Confirm compatibility behavior for legacy send rows whose `account_id` is
  NULL before choosing the new idempotency index predicate. New account-bound
  rows must be isolated by account.
- Confirm whether the runtime startup status gate fully prevents claims before
  the account worker is ready; the new readiness test exercises the worker
  preflight/retry seam, not a live daemon startup.

## D. Implementation plan

1. **`internal/sending/service.go`** — carry the operation's exact
   `AccountID` into the execution actor, retaining the actor's current
   user-scoped permissions and relying on account-owner validation in the
   destination resolver. Do not introduce a client-key fallback.
2. **`internal/automation/publishing/resolve.go` and `errors.go`** — classify
   preflight `not_connected`/unavailable as retryable worker unavailability;
   preserve `needs_auth` as an actionable terminal failure; keep true
   destination-not-found and permission-denied responses distinct.
3. **`internal/sending/service.go`** — when a known failed send exhausts
   `job.MaxAttempts`, finish the send operation as failed and return a terminal
   `JobError`. Preserve `SendUnknown` as terminal and preserve the persisted
   `RandomID` for all safe retries.
4. **`internal/channelstore/send_operations.go`** — scope both lookup and
   insert-conflict resolution consistently to account identity. Add a new
   migration after the current latest migration to replace the old index; do
   not modify the existing idempotency migration. Preserve/explicitly handle
   legacy NULL-account rows.
5. **`internal/sending/service.go` and `internal/supervisor/supervisor.go`** —
   add safe correlation logging for operation/account/attempt and include the
   account ID on account-worker liveness failures. Avoid request content and
   credentials.
6. **Tests** — keep the prepared regressions; add/adjust only for genuine
   contract clarifications. Run targeted packages, then race, full Go tests,
   `gofmt -l .`, `go vet ./...`, and `go build ./...`.

### Must not change

- Telegram account ownership, sessions, worker endpoints/keys, and fallback
  policy.
- HTTP routes, OpenAPI, web frontend, or embedded assets.
- Existing applied migrations.
- Existing user edits in `resolve.go`, `migrate.go`, `runtime.go`, or other
  dirty files.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/sending/service_test.go` | `TestExecuteRoutesThroughTheOperationAccount` | Strict account-only registry must receive the operation account. | PASS | `go test ./internal/sending -run '^TestExecuteRoutesThroughTheOperationAccount$' -count=1` |
| `internal/sending/service_test.go` | `TestStartupRaceKeepsNotConnectedRetryableAndThenSendsOnce` | Not-connected is retryable; no premature send; recovery sends once. | PASS | Same package, `-run '^TestStartupRaceKeepsNotConnectedRetryableAndThenSendsOnce$'` |
| `internal/sending/service_test.go` | `TestSendStageNotConnectedFailureRetriesWithSameRandomID` | A send-stage disconnect retries without changing the persisted message identity. | PASS | `go test ./internal/sending -run '^TestSendStageNotConnectedFailureRetriesWithSameRandomID$' -count=1` |
| `internal/sending/service_test.go` | `TestUnauthorizedAccountIsRecordedAsTerminalNeedsAuth` | `needs_auth` remains actionable and terminal at preflight and send. | PASS | Same package, `-run '^TestUnauthorizedAccountIsRecordedAsTerminalNeedsAuth$'` |
| `internal/sending/service_test.go` | `TestLastAttemptRecordsTerminalSendFailure` | Final allowed failed attempt terminates queue and operation. | PASS | Same package, `-run '^TestLastAttemptRecordsTerminalSendFailure$'` |
| `internal/sending/service_test.go` | `TestQueuedSendResumesAfterStoreRestartWithSameRandomID` | Durable claim resumes and uses the same `RandomID`. | PASS | Same package, `-run '^TestQueuedSendResumesAfterStoreRestartWithSameRandomID$'` |
| `internal/sending/service_test.go` | `TestConcurrentIdempotentAcceptsConvergeOnOneOperation` | Concurrent same-key requests create one operation. | PASS under race detector. | `go test -race ./internal/sending -run '^TestConcurrentIdempotentAcceptsConvergeOnOneOperation$' -count=1` |
| `internal/sending/service_test.go` | `TestSendLogsCorrelateOperationAndAccountWithoutLoggingPayload` | Logs correlate operation/account/attempt without request content. | PASS | Same package, `-run '^TestSendLogsCorrelateOperationAndAccountWithoutLoggingPayload$'` |
| `internal/channelstore/send_operations_test.go` | `TestSendIdempotencyKeyIsScopedToTheTelegramAccount` | Same user/key on two accounts creates independent operations. | PASS | `go test ./internal/channelstore -run '^TestSendIdempotencyKeyIsScopedToTheTelegramAccount$' -count=1` |
| `internal/supervisor/lifecycle_test.go` | `TestAccountLivenessProbeLogNamesTheAccount` | Liveness failure log identifies its account. | PASS | `go test ./internal/supervisor -run '^TestAccountLivenessProbeLogNamesTheAccount$' -count=1` |
| `internal/sending/service_test.go` | `TestCTheSameKeyAndContentIsTheSameSend` | Existing same-account repeat remains idempotent. | PASS | `go test ./internal/sending -run '^TestCTheSameKeyAndContentIsTheSameSend$' -count=1` |
| `internal/sending/service_test.go` | `TestJTheBackgroundSendPostsTheMessageAndRecordsItsID` | Existing successful delivery path remains green. | PASS through the account-scoped test registry. | `go test ./internal/sending -run '^TestJTheBackgroundSendPostsTheMessageAndRecordsItsID$' -count=1` |
| `internal/channelstore/send_operations_test.go` | `TestDAKeyIsScopedToItsAccount` | Existing cross-user key isolation remains intact. | PASS | `go test ./internal/channelstore -run '^TestDAKeyIsScopedToItsAccount$' -count=1` |

## F. Red-phase evidence

- Routing/readiness/auth/terminal/log command:
  `go test ./internal/sending -run 'TestExecuteRoutesThroughTheOperationAccount|TestStartupRaceKeepsNotConnectedRetryableAndThenSendsOnce|TestUnauthorizedAccountIsRecordedAsTerminalNeedsAuth|TestLastAttemptRecordsTerminalSendFailure|TestQueuedSendResumesAfterStoreRestartWithSameRandomID|TestConcurrentIdempotentAcceptsConvergeOnOneOperation|TestSendLogsCorrelateOperationAndAccountWithoutLoggingPayload' -count=1`
- Exit code: `1`; compilation succeeded and assertions failed.
- Failure excerpt:
  ```
  Execute: worker_unavailable: The Telegram client this channel belongs to is unavailable.
  first Execute error = publish_destination_unavailable: The destination channel is not available to this connection.
  status/code = "retrying"/"publish_destination_unavailable", want failed/"needs_auth"
  last-attempt error = publish_failed: slow down, want terminal after exhausting the attempt budget
  status = "retrying", want "failed" after the queue's final attempt
  send log does not contain correlation value "attempt=1": ""
  ```
- Idempotency command:
  `go test ./internal/channelstore -run '^TestSendIdempotencyKeyIsScopedToTheTelegramAccount$' -count=1`
  exits `1`: the second account reused the first account's operation.
- Supervisor command:
  `go test ./internal/supervisor -run '^TestAccountLivenessProbeLogNamesTheAccount$' -count=1`
  exits `1`: `supervisor: pid 1: probe 1/1 failed: probe failed` has no account ID.
- Why these are genuine Reds:
  - Account routing uses the exact runtime registry contract and fails before
    any send when `ActorFor` omits `AccountID`.
  - The downstream readiness/auth tests inject a bound actor, so those failures
    are not consequences of the routing regression.
  - The exhausted-attempt test reaches the worker send and observes the durable
    operation state after the final attempt.
  - The store test creates two real accounts owned by one user; the current
    lookup/index returns the other account's operation.
  - The supervisor test provokes an account worker's liveness failure and
    checks the emitted line.
- Already passing: restart with persisted `RandomID`, concurrent same-key
  acceptance under `-race`, existing same-account repeat, and existing
  cross-user idempotency.
- `git diff --check` passes. No full suite, live Telegram send, or daemon/browser
  verification was performed. `graphify stats` failed because the CLI does not
  provide that command; Graphify findings remain locator-only.
- Environment/unrelated failures: none in these targeted Red runs.

## G. Implementation instructions

1. Verify the user explicitly approved this handoff by name; otherwise stop.
2. Re-read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file,
   `.agents/skills/tdd-go/SKILL.md`, and relevant account-routing/gotd skills.
3. Re-check `git status` and diffs. Preserve all pre-existing changes in
   overlapping dirty files; the user authorized careful in-place edits.
4. Re-run the §F Red commands and compare with recorded evidence.
5. Implement §D in order. Do not weaken these tests. Do not edit applied
   migrations or overwrite existing user changes.
6. Run §H and record actual results below.

## H. Validation

- Targeted:
  - `go test ./internal/sending ./internal/automation/publishing -count=1`
  - `go test ./internal/channelstore -run 'Test(SendIdempotencyKeyIsScopedToTheTelegramAccount|DAKeyIsScopedToItsAccount)$' -count=1`
  - `go test ./internal/supervisor -run 'Test(AccountLivenessProbeLogNamesTheAccount|SupervisorLogsCarryOnlyAnOpaqueAccountID)$' -count=1`
  - `go test -race ./internal/sending -run 'Test(ConcurrentIdempotentAcceptsConvergeOnOneOperation|CTheSameKeyAndContentIsTheSameSend)$' -count=1`
- Regression: `go test ./...`
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, `git diff --check`
- Done when: all §B acceptance criteria pass, validations are recorded, and no
  live or authorization verification is claimed without actually performing it.

### Results (2026-11-26)

- PASS: `go test ./internal/sending ./internal/automation/publishing -count=1`.
- PASS: `go test ./internal/channelstore ./internal/supervisor -count=1`.
- PASS: `go test ./cmd/telesync -run '^TestTheDaemonWiresDirectSendingEndToEnd$' -count=1`.
  Its fixture was updated to use the exact account-scoped registry and channel
  row; this was required by the newly enforced account binding.
- PASS: `go test ./internal/gateway -run
  '^(TestHARecordingIsAcceptedAsVoice|TestTACompletedSendReportsItsDestinationMessage)$' -count=1`.
  These tests now submit the owner binding persisted on the operation and use
  the account-ID-only worker registry.
- PASS: account-scoped idempotency regression also confirms a bound account
  does not reuse an older NULL-account operation, while legacy NULL-account
  retries still converge within their own scope.
- PASS: `go test -race ./internal/sending -run
  '^TestConcurrentIdempotentAcceptsConvergeOnOneOperation$' -count=1`.
  The full sending package also passed under `-race` before the final
  correlation-log refactor.
- PASS: `go vet ./...`, `go build ./...`, scoped `gofmt` for task files, and
  `git diff --check`.
- PASS earlier: `gofmt -l .` reported only six other dirty files:
  `.claude/worktrees/full-message-replacement-api-b6e9bd/internal/rpc/rpc.go`,
  `internal/channelstore/channel_creation_operations.go`,
  `internal/channelstore/message_edit_operations.go`,
  `internal/editing/service_test.go`,
  `internal/gateway/authz_test_helpers_test.go`, and
  `internal/gateway/gateway_test.go`.
- NOT PASS: final `go test ./... -count=1` failed in `docs`,
  `internal/automation/webhooks`, `internal/channelstore`,
  `internal/gateway`, and `internal/gotdclient`. It exposed task-related
  manual-owner fixtures in `cmd/telesync` and `internal/gateway/send_test.go`;
  those were corrected, their focused tests pass, and they no longer fail in
  the full run. Remaining failures include canonical/OpenAPI expectations,
  webhook account-scope expectations, gateway route/authz/automation/publish
  expectations, `TestWebhookUpdateMovesAccountWithItsSourceRegistration`, and
  gotd sticker readback. The failures span the heavily modified worktree and
  are not proven baseline or all unrelated.
- No live Telegram send, account authentication check, browser verification, or
  supplied-log attribution was performed.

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

The user approved this handoff by name and later authorized careful in-place
changes to the overlapping dirty files. Implementation now binds the actor to
the operation's account; classifies readiness versus authorization failures;
records the last failed attempt as terminal; scopes send idempotency to
`(user_id, account_id, key)` through migration 25 while retaining NULL-account
scope; and adds safe operation/account/attempt and supervisor account
correlation. Tests also cover send-stage disconnection and the daemon wiring
fixture.

Focused task tests and static checks pass. The final full-suite run still fails
in the extensively modified worktree; the task-related command and gateway send
fixtures are fixed and pass their focused tests. Other suite failures are not
proven baseline or all unrelated, so status remains `VERIFYING`. No live
Telegram send or account-status check was performed. The supplied supervisor
PID-only line cannot be attributed to the send account from its contents or
timestamps alone.
