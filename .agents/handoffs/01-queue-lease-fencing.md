---
task_id: 01-queue-lease-fencing
title: Queue lease renewal and fencing
status: VERIFYING
created: 2026-12-02
updated: 2026-12-02
baseline_commit: 6a8a194
approval: granted (by user, 2026-12-02)
---

# Queue lease renewal and fencing

## A. Metadata

This focused handoff has not been approved. The old approval for the larger
handoff does not approve this file. See §F for preparation test limitations.

## B. Requirements

### Problem

An active handler can outlive its lease, an expired handler can finish, release,
or fail a job, and an old execution with a reused worker name can act on its
successor. These are independently demonstrated against real SQLite.

### Acceptance criteria

- [ ] Claim is atomic, returns a fresh unique token and a monotonic generation;
  the worker name is diagnostic only.
- [ ] Renew a live lease independently of handler duration; reject renewal and
  completion, failure and release from stale, cancelled or expired claims.
- [ ] On lease loss cancel the handler and quarantine the queue job; do not
  automatically run a replacement. Domain writes are not fenced by this slice.
- [ ] Recover provably unstarted abandoned jobs; never automatically resend a
  potentially delivered message. Preserve unknown and confirmed outcomes.
- [ ] Shutdown, queue ordering, owner/account isolation, retry policy and normal
  existing jobs remain correct.
- [ ] Test migration and concurrency with real SQLite, all supported job kinds,
  crash, lease loss, external unknown outcomes and handler compatibility.

### Out of scope

Media transfer tables, new job kind, data plane, staging, future worker operation
registry, API/UI changes, and total-duration changes.

## C. Code discovery

| File | Verified role |
|---|---|
| `internal/channelstore/automation_jobs.go` | Guarded claim but worker-name-only completion/failure/release; expired processing jobs are claimable. |
| `internal/automation/queue/queue.go` | Runner executes handler inline with no lease renewal; untyped errors are retried. |
| `internal/automation/automation.go` | `Job` does not carry claim identity to handlers. |
| `internal/channelstore/migrate.go` | v39 is latest; additive v40 can preserve existing closed job type CHECK and avoids table rebuild. |
| `internal/channelstore/send_operations.go` | `StartSendOperation` updates by ID alone; retry/finish guard terminal states, not queue ownership. |
| `internal/channelstore/channel_copy.go` | Item progress and results are updated outside queue claim predicates. |
| `internal/channelstore/workflow_runs.go` | Workflow progress and publication results are updated separately from queue ownership. |
| `internal/channelstore/message_edit_operations.go` | Edit progress and result operations lack queue fencing. |
| `internal/automation/webhooks/delivery.go` | Webhook delivery has its own persistent attempt behavior and external HTTP effects. |
| `internal/channelstore/publish_operations.go:87-103,265-275` | In-flight publish reservation is automatically reclaimed after 24 hours, with documented duplicate risk. |

Graphify reported 15,687 nodes at baseline `6a8a194`; graph SQL extraction is
incomplete. Source references above were verified. Existing dirty Graphify
artifacts and earlier preparation files are user work; preserve them.

### Risks and external side effects

Queue fencing by itself does not fence the send/copy/workflow/edit/webhook
records, and context cancellation cannot undo an in-flight Telegram request.
Direct sends persist stable random IDs, but that is not proof of exactly-once
delivery. A successful external response whose persistence fails is uncertain.
The existing 24-hour takeover is not safe for unknown delivery; it must not be
misrepresented as a no-resend guarantee. This slice quarantines every expired
claim rather than automatically re-executing it, and explicitly does not
promise atomic domain-write fencing.

## D. Implementation contract

### Minimal migration

Candidate migration 40 in `internal/channelstore/migrate.go` adds only:

```sql
ALTER TABLE automation_jobs ADD COLUMN lease_generation INTEGER NOT NULL DEFAULT 0
  CHECK (lease_generation >= 0);
ALTER TABLE automation_jobs ADD COLUMN lease_token TEXT NOT NULL DEFAULT ''
  CHECK (lease_token = '' OR (length(lease_token) = 32 AND lease_token NOT GLOB '*[^0-9a-f]*'));
```

No rebuild, media tables, new job kind, or changes to preexisting records.
Before rollout stop old binaries. Legacy processing rows with empty tokens
must not be treated as claims. Their recovery must retain existing unknown
delivery safety and cannot blindly replay a potentially submitted request.
The SQL was executed in a transaction on an isolated application-created v39
database containing six `telegram_message_send` rows covering each queue
status. All old columns/rows and index/trigger SQL were unchanged, claim
defaults were `(0,'')`, and `foreign_key_check`/`integrity_check` passed.
An injected failure after the first ALTER rolled back that ALTER and all rows,
leaving version 39; retrying the two ALTERs and a version-row insert committed
version 40. This is a Python SQLite simulation of migration transaction
semantics, not a test of the Go `applyMigration` implementation, all job
kinds, or trigger behavior.

### Queue ownership

- Introduce `automation.ClaimIdentity{JobID int64, Token string, Generation
  int64}`; keep token out of public JSON and logs. Every claim obtains a new
  16-byte cryptographic random token encoded as 32 lowercase hex characters.
- In `ClaimAutomationJob`, keep the existing account/target ordering predicate;
  guarded UPDATE in the claim transaction increments generation and attempts,
  stores new token, worker name and lease, then returns the identity only after
  commit. Fail closed if token generation fails or generation overflows.
- Add `RenewAutomationJob(ctx, claim automation.ClaimIdentity, lease
  time.Duration) error`; completion, failure and release take the same identity.
  Each WHERE predicate requires job ID, status `processing`, exact token and
  generation, and `locked_until > now`. Zero affected rows returns
  `ErrAutomationJobNotClaimed`; database failures are preserved as errors.
- In `queue.Runner.Execute`, derive a cancellable lifecycle child context;
  renew every `lease/3` starting immediately after claim, including courtesy
  wait. On failed renewal cancel it; never finish or retry using lost identity.
  Join the renewer before returning; do not treat heartbeat as media progress.
  Shutdown cancels the handler, waits for it, and only releases a live claim
  when it is demonstrably safe; use a bounded cleanup context.
- Carry claim identity in `automation.Job`, never derive it from a worker
  name. Comprehensive atomic domain-write fencing is deferred; quarantine
  prevents concurrent queue replay but cannot invalidate already-running
  code or retroactively make its domain writes safe.

### Conservative recovery contract

The two-column migration does not prove whether a handler started. Therefore,
for **every** existing kind, treat an expired `processing` claim (including
legacy empty tokens) as potentially side-effecting: atomically transition it to
existing queue status `failed`, clear token/lock, set
`last_error_code='ownership_outcome_unknown'`, and never automatically claim it.
Do this in the claim transaction before selecting pending/retry-wait jobs.
`ReopenAutomationJob` must reject this error code; clearing it requires a
separate explicit reconciliation mechanism, outside this handoff. This applies
equally to webhook, workflow, direct send, edit and channel copy; queue failure
is a quarantine label, not evidence that a Telegram operation failed.

A claim can be safely released and then reclaimed only while its lease is valid
and the runner knows it has **not invoked the handler**, e.g. unknown kind or
shutdown during courtesy delay. A crash before dispatch still quarantines
because there is no durable pre-dispatch marker. Automatic retry of existing
`retry_wait` records continues only when the handler already classified the
failure as retryable; ownership-loss errors must never create such a record.
Do not silently requeue an operator cancellation. Existing attempts that are
already `retry_wait` are not rewritten during migration.

On renewal loss cancel the handler context, do not release or record outcome,
and keep the job non-executable even when an old handler remains alive. Do not
call the handler with `context.Background` or retry lost claims. The old
handler may still invoke Telegram or write a domain record despite cancellation:
this change does not prevent or fence that. Quarantine prevents a second queue
execution, not stale domain writes or all duplicates. If the external call
succeeded but storage failed, quarantine remains and needs reconciliation.
The existing 24-hour publish reservation takeover remains a separate explicit
limitation: it is not used to automatically reopen quarantined queue jobs and
is not redesigned here. Other independent callers can still trigger that
existing behavior.

### Exact queue-row operations

`AutomationJob` exposes `LeaseToken string`, `LeaseGeneration int64` internally.
`ClaimIdentity` contains ID, token, generation. Proposed methods:

```go
RenewAutomationJob(context.Context, automation.ClaimIdentity, time.Duration) error
ValidateAutomationJobClaim(context.Context, automation.ClaimIdentity) error
CompleteAutomationJob(context.Context, automation.ClaimIdentity) error
RecordAutomationJobFailure(context.Context, automation.ClaimIdentity, automation.JobError, bool, time.Time) (automation.JobStatus, error)
ReleaseAutomationJob(context.Context, automation.ClaimIdentity) error
```

In the existing guarded claim UPDATE add `lease_token=:token,
lease_generation=lease_generation+1`, guard overflow, and select the identity
inside the same transaction. Before selecting, quarantine expired rows with
`UPDATE automation_jobs SET status='failed',locked_by='',locked_until=NULL,
lease_token='',last_error_code='ownership_outcome_unknown',updated_at=:now,
completed_at=:now WHERE status='processing' AND locked_until <= :now`.
Also quarantine legacy `processing` rows with empty token after old binaries
are stopped, even if their previous lease is not expired. This is a
conservative availability tradeoff.

Renew, validate, complete, failure and release require the predicate
`id=:id AND status='processing' AND lease_token=:token AND
lease_generation=:generation AND locked_until>:now AND :token<>''`. Renewal
sets `locked_until=:now_plus_lease,updated_at=:now`; completion sets succeeded
and clears lock/token; failure sets existing failed/retry_wait fields and clears
lock/token; release sets pending and clears lock/token. Zero rows is
`ErrAutomationJobNotClaimed`, other database errors are preserved. A validation
query does not authorize a later external call: there is no atomicity across
SQLite and Telegram. Generation is never reset on cancel, reopen or release.
Cancellation invalidates token atomically; enforce the quarantine reopen check
inside the UPDATE predicate, not only a preceding read.

Existing worker-name-only methods must be replaced, not retained as wrappers
that retrieve the current token by worker name. Adapt their callers and fakes.
The ABA regression must release the old valid claim **before handler dispatch**,
reclaim using the same worker name, then submit the old token/generation and
verify the new identity can complete. The current expired-claim takeover test
must change because automatic takeover is intentionally forbidden.

### Must not change

Existing copy mappings, old unknown outcomes, Telegram identities and
permissions, route contracts and unrelated migrations.

## E. Test inventory

| File | Test | Status | Purpose |
|---|---|---|---|
| `internal/automation/queue/queue_test.go` | `TestExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim` | FAIL | Active execution outlives lease |
| same | `TestExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName` | FAIL | Existing ABA regression; typed identity contract is separately tested below |
| same | `TestExpiredClaimCannotCompleteBeforeTakeover` | FAIL | Expiry itself fences completion |
| same | `TestExpiredClaimCannotReleaseBeforeTakeover` | FAIL | Expiry fences release |
| same | `TestExpiredClaimCannotRecordFailureBeforeTakeover` | FAIL | Expiry fences failure/retry |
| same | `TestExpiredClaimDoesNotAutomaticallyReplayPotentialSideEffect` | FAIL | Expiry alone cannot authorize replay |
| same | `TestClaimReturnsUniqueFence` | FAIL | Proposed claim fields absent; API-contract Red, not proof of token behavior |
| same | `TestLeaseLossCancelsRunningHandler` | FAIL | Expired ownership must cancel running handler |
| same | `TestTwoWorkersNeverClaimTheSameJob` | PASS | Existing atomic-claim behavior |
| same | `TestEnqueueingTheSameWorkTwiceRecordsOneJob` | PASS | Existing enqueue idempotency |

The following preparation-only tests use `//go:build leasefencing`; they are
not part of an ordinary untagged suite. Run them explicitly both before and
after implementation:

| File | Test | Preparation result |
|---|---|---|
| `internal/automation/queue/lease_fencing_contract_test.go` | `TestContractSuccessfulLeaseRenewal` | Cannot compile until specified claim API exists |
| same | `TestContractStaleLeaseRenewal` | Cannot compile until specified claim API exists |
| same | `TestContractSameNameClaimIdentity` | Cannot compile until specified claim API exists |
| same | `TestContractSafeReleaseAndReclaim` | Cannot compile until specified claim API exists |
| same | `TestContractQuarantineSurvivesRestart` | Cannot compile until specified claim API exists |
| `internal/channelstore/lease_migration_contract_internal_test.go` | `TestContractLeaseMigrationFromPopulatedV39` | FAIL: actual Go migration runner reports version 39, not 40 |
| same | `TestContractLeaseMigrationFailureRollsBack` | PASS against the actual Go migration runner with an injected failing test migration |

The migration fixture covers one job kind across six statuses, with a related
user/account, not every job kind or full trigger behavior. Comprehensive
domain-write fencing is deferred. After implementation add remaining
coverage required by §B before marking DONE.

## F. Red-phase evidence

Command:

```sh
go test ./internal/automation/queue -run '^Test(ExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim|ExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName|ExpiredClaimCannotCompleteBeforeTakeover|ExpiredClaimCannotReleaseBeforeTakeover|ExpiredClaimCannotRecordFailureBeforeTakeover|ExpiredClaimDoesNotAutomaticallyReplayPotentialSideEffect|ClaimReturnsUniqueFence|LeaseLossCancelsRunningHandler)$' -count=1
```

Exit 1: eight named tests compile and fail. Seven hit behavior assertions; the
claim-fence test reports its proposed fields are missing, so it is only an API
contract Red. `TestExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName`
now reclaims after an unstarted valid release rather than unsafe expired
takeover; it still needs the old returned identity once that API exists.
The ABA test currently calls the existing `(id, worker string)` API, which
cannot distinguish executions. When the contract exists, replace that argument
with the **old** returned `ClaimIdentity` and assert that the **new** identity
can finish. This is a genuine test-interface correction, not weakening the
assertion. Until then the ABA test alone does not demonstrate token correctness.

`go test ./internal/automation/queue -run '^Test(TwoWorkersNeverClaimTheSameJob|EnqueueingTheSameWorkTwiceRecordsOneJob)$' -count=1` passed.
`git diff --check` passed. No live Telegram or production database was touched.

Additional actual commands:

```sh
go test -tags leasefencing ./internal/automation/queue -run '^TestContract' -count=1
go test -tags leasefencing $(find internal/channelstore -maxdepth 1 -name '*.go' ! -name '*_test.go' -print) internal/channelstore/lease_migration_contract_internal_test.go -run '^TestContractLeaseMigrationFromPopulatedV39$' -count=1
go test -tags leasefencing $(find internal/channelstore -maxdepth 1 -name '*.go' ! -name '*_test.go' -print) internal/channelstore/lease_migration_contract_internal_test.go -run '^TestContractLeaseMigrationFailureRollsBack$' -count=1
```

In order: the queue contract suite fails compilation because `ClaimIdentity`,
claim fields and renewal method are absent and completion/release signatures
are still old; upgrade test fails at `version=39 ... want 40`; rollback test
passes. `go test -tags leasefencing ./internal/channelstore ...` cannot compile
because of pre-existing unrelated hardware-network test API drift; the
file-list command above isolates the actual Go migration runner from those
unrelated tests.

`go build ./...` passed. `go vet ./...` failed on existing telemetry,
channelstore and gateway hardware-network test API drift and a runtime fake
missing `MessagesBefore`. `gofmt -l .` listed
`.claude/worktrees/full-message-replacement-api-b6e9bd/internal/rpc/rpc.go`,
`internal/channelstore/channel_creation_operations.go`,
`internal/channelstore/message_edit_operations.go`,
`internal/editing/service_test.go` and
`internal/gateway/authz_test_helpers_test.go`; the three test files changed for
this handoff are formatted. `git diff --check` passed.

`go test ./...` failed: the eight expected queue Reds; pre-existing
channelstore/gateway/telemetry hardware-network and runtime `MessagesBefore`
test compilation drift; docs OpenAPI contract failures; workflow tests whose
fixtures omit required workflow names; and a gotd sticker readback test.
No production changes were made to cause or resolve those failures.

## G. Implementation instructions

Do not implement until the user explicitly approves this exact handoff. Follow
`.agents/workflows/implement-handoff.md` and re-run §F.
Compile the tagged tests with the new API; update the original ABA test to pass
its old `ClaimIdentity` and assert the current identity can complete. Do not
silently omit the tagged suite. Preserve its assertions.

## H. Validation

Run the §F tests, relevant package and SQLite migration tests, `go test ./...`,
`go vet ./...`, `go build ./...`, and `gofmt -l .`; report any pre-existing
compile or environment failures honestly. No live Telegram send without an
authorized isolated destination; never retry the historical 3427 unknown.

## I. Progress

- [x] Focused discovery and side-effect limitations recorded
- [x] Conservative queue recovery policy documented; domain fencing deferred
- [x] Six requested test contracts written; tagged tests need the missing API
- [x] Eight current Red tests run (one is missing-API contract evidence)
- [x] User approval
- [ ] Implementation and validation complete

## J. Final notes

The split makes queue work independent of the future media schema, but it does
not fence domain writes or eliminate the external-side-effect race. Tagged
contract tests intentionally cannot compile before the production claim API;
the original ABA regression needs the documented test-interface repair when
that API is implemented. Full channelstore tests and broad vet are blocked by
pre-existing unrelated API drift, documented above.

### Implementation results

- Implemented additive migration 40, claim tokens and generations, guarded
  completion/failure/release/renewal, independent renewal, cancellation on lost
  ownership, and quarantine of expired/legacy in-flight claims. Reopen rejects
  `ownership_outcome_unknown`. Untyped handler errors no longer automatically
  retry. A confirmed direct send whose outcome cannot be persisted reports
  non-retryable `ownership_outcome_unknown`.
- Removed the preparation-only build tags from both contract test files. The
  original ABA test was updated to use both actual claim identities. The old
  queue and channelstore tests expecting automatic expired-lease takeover were
  changed to assert quarantine, as explicitly required by the approved plan.
  The prior untyped-error retry test was updated to assert no automatic retry,
  matching the approved conservative recovery contract.
- PASS: `go test ./internal/automation/queue ./internal/channelcopy
  ./internal/sending ./internal/automation/publishing
  ./internal/automation/webhooks -count=1`; `go test -race
  ./internal/automation/queue -count=1`; `go test $(find internal/channelstore
  -maxdepth 1 -name '*.go' ! -name '*_test.go' -print)
  internal/channelstore/lease_migration_contract_internal_test.go -run
  '^TestContractLeaseMigration' -count=1`; `go build ./...`; changed-file
  gofmt and `git diff --check`.
- A first race-suite run after a change logged a cancellation-time claim error.
  The runner now checks its parent cancellation before logging claim errors; a
  focused 3-run race check and the full race suite subsequently passed.
- `go test ./...` and `go vet ./...` still fail on pre-existing hardware-network
  test API drift, runtime fake missing `MessagesBefore`, unrelated OpenAPI and
  workflow-fixture failures, and the gotd sticker readback test. Full
  channelstore package tests cannot compile because of the hardware drift;
  migration tests were run through the source-file isolation command above.
- No live Telegram or production database testing. Queue fencing does not fence
  domain writes or eliminate an in-flight external side effect. Existing
  24-hour publish reservation takeover by other callers remains unchanged.
  Prior daemons must be stopped before migrating, because older binaries do not
  honor the new fence. Expired and legacy in-flight jobs require reconciliation
  and are intentionally not automatically reopened.
- Status remains VERIFYING, not DONE: broad checks are not green and complete
  per-kind integration coverage and live operational behavior are unverified.
