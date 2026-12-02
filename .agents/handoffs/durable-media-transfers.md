---
task_id: durable-media-transfers
title: Durable long-running media transfers
status: BLOCKED
created: 2026-12-02
updated: 2026-12-02
baseline_commit: 6a8a194
approval: granted (by user, 2026-12-02)
---

# Durable long-running media transfers

## Incremental roadmap — supersedes monolithic implementation gate

The user directed independently prepared and approved implementation slices;
this document and the companion design remain reference material, not an
approval to implement all slices.

1. [Queue lease renewal and fencing](01-queue-lease-fencing.md) — active
   preparation; its own approval is required.
2. [Durable media storage and staging](02-durable-media-staging.md) — depends on 01.
3. [Long-running media transfer execution](03-media-transfer-execution.md) —
   depends on 01–02.
4. [Shared publishing integration](04-shared-publishing-integration.md) —
   depends on 01–03.
5. [End-to-end media transfer verification](05-media-transfer-verification.md) —
   depends on 01–04.

Each later item is a scope-only placeholder and requires its own discovery,
Red tests, complete handoff and explicit approval when it becomes active.

## A. Metadata

Approval must explicitly name this handoff. This is a large cross-cutting change;
the single Red test below is a first safety regression, not comprehensive coverage.

## B. Requirements

### Problem

Media publishing currently requires a synchronous destination RPC, which includes
upload and message submission. Its client timeout is an architectural risk for
healthy transfers. The incident for source message 3427 has an unknown delivery
outcome; the originating deadline has not been proven.

### Desired behavior and acceptance criteria

- [ ] Durable, owner-scoped asynchronous transfer operations shared by copy,
  direct publishing, automation, workflows, schedules and applicable webhook
  entry points; acceptance is not publication success.
- [ ] Per-stage progress, renewable fenced ownership, bounded resource use,
  recoverable staging and no total-duration limit for healthy transfers.
- [ ] Independent worker control requests; no request or RPC connection remains
  open for the entire upload and publish; no assumed shared filesystem.
- [ ] Distinguish pre-publish failure from uncertain publication; preserve
  logical idempotency identities, unknown outcomes and existing results.
- [ ] Preserve ordering, authorizations, automation dependencies and existing
  synchronous API contracts; add documented asynchronous contracts as needed.
- [ ] Add API, UI, configuration, migration and actual streaming/integration
  tests for the complete requested behavior, including workflow and webhook paths.
- [ ] Document true recovery and gotd limitations; report live verification honestly.

### Out of scope

Automatically retrying or resending old unknown records, including message
3427, or changing unrelated routing, credentials and authorization.

## C. Code discovery

### Relevant files, symbols and call paths

- `cmd/telesync/runtime.go:638,749-784` uses `api.request_timeout` when
  constructing account clients; one existing automation queue and publisher
  are shared by channel copy, workflows, webhook delivery and direct sends.
- `internal/automation/publishing/send.go:31-102` collects source media with
  `ReadAll`; `internal/rpc/client.go:280` constructs a multipart buffer.
  `internal/rpc/rpc.go:653,1492` limits outgoing attachments to 32 MiB and
  buffers worker-side. Do not remove unrelated small-file limits blindly.
- `internal/rpc/rpc.go:1790-1804` sets both total `http.Client.Timeout` and
  `ResponseHeaderTimeout`; handler invokes `SendMessage(r.Context(), req)`
  at line 1063. `internal/gotdclient/send.go:55-96` uploads with `FromBytes`
  then invokes `messages.sendMedia` in that context. This verifies a plausible
  deadline mechanism, not which deadline caused the historical incident.
- `internal/gotdclient/download.go:50-127` already provides chunked,
  range-aware media reading. gotd v0.162.0 `telegram/uploader/helpers.go`
  exposes `FromFile`, `FromPath`, `FromReader` and its `uploader.go` exposes
  `WithProgress`; inspect their behavior and resource usage before selecting one.
- `internal/automation/queue/queue.go:23-34,57-70,180-220` has transactional
  claim and a two-minute default lease, but runner Store has no renewal method.
  The Red test demonstrates another worker can claim an active long job.
- `internal/automation/publishing/telegram.go:54-107` revalidates permission,
  records idempotency, replays confirmed success, and refuses blind retries of
  unknown outcomes. `internal/automation/workflows/publish.go` records each
  destination, retains stable identities and handles partial outcomes.
- `internal/automation/webhooks/delivery.go` implements outbound HTTP webhook
  deliveries, with owner/account bindings; do not assume every webhook is a
  Telegram publishing endpoint. Trace all actual webhook-triggered paths and
  retain ordinary HTTP delivery safety and retry behavior.
- `internal/channelcopy/service.go` implements copy acceptance, parent records,
  unknown handling and item history. Existing historical records must remain intact.

### Graphify findings and limitations

`graphify update .` refreshed the code graph to 15,687 nodes and 71,371 edges,
and graph stats report baseline HEAD `6a8a194`. It warned that SQL extraction
was unavailable and document/image semantic changes still require extraction;
therefore verify all load-bearing facts against source. The command updated
tracked graph artifacts, created cache files and backed up the prior graph
under `graphify-out/2026-12-02/`.

### Expanded preparation

See `.agents/handoffs/durable-media-transfers-design.md` for verified topology,
proposed publication-permit and fencing mechanism, state machine, database
proposal, failure matrix, candidate file contracts and acceptance inventory.
It explicitly identifies remaining details and is not an implementation-ready
contract.

### Constraints and unknowns

The allowed deployment and persistent storage topology for destination-worker
operation records, authenticated cross-host data transfer, scheduling/API entry
points, webhook integration, gotd upload checkpoint guarantees, and an exact
lease-fencing design remain to be verified. Do not assert byte-level upload
resume or exactly-once delivery. A lease expiry alone cannot establish absence
of an external Telegram side effect. Recheck API/UI contracts and existing
permissions; preserve custom backend isolation.

## D. Implementation plan

1. Refresh the stale graph without overwriting user data; finish source-level
   inventory of all entry points, contexts, worker lifecycle, server deadlines,
   idempotency and gotd upload behavior. Identify deployment guarantees before
   finalizing a storage and authenticated data-plane design.
2. Extend the existing queue/store with renewable, owner-checked and fenced
   claims. Test lease loss, cancellation, shutdown and two-worker races against
   real SQLite; preserve ordering and guard external side effects.
3. Design durable transfer and worker operation records and additive migrations:
   phase, checkpoint, owner, lease, progress versus heartbeat, stable publication
   identity and confirmed/unknown result. Acknowledge only after durable commit.
4. Implement secure quota-limited spool and chunked authenticated transport with
   bounded buffers, integrity checks, cancellation, cleanup and recovery across
   independent filesystems; use supported gotd reader/file APIs with acknowledged
   upload progress. Validate download and upload recovery honestly.
5. Separate background worker acceptance/status/cancellation from actual upload
   and publication; use lifecycle contexts, per-operation network timeouts,
   progress-based stall handling and explicit flood-wait states.
6. Integrate existing publisher, copy items, workflow/automation continuation,
   scheduled and direct sends and any applicable webhook entry points; retain
   results and duplicate protection. Do not consume all general queue capacity.
7. Add owner-scoped asynchronous API and queue UI as compatible additions;
   update OpenAPI, configuration defaults and operational documentation.
8. Extend Red coverage first for each boundary in the user's acceptance criteria:
   slow progress, stalls, flood waits, restarts, lease fencing, network failure,
   cross-host spooling, quotas, >32 MiB files, albums, safe unknown outcomes,
   status/auth, workflows and webhook paths. Then implement and validate.

### Must not change

Existing delivery records and message mappings, unknown delivery handling,
ordinary control timeout behavior, auth isolation and WordPress safety guards.

## E. Test inventory

| File | Test | Purpose | Current result | Command |
| --- | --- | --- | --- | --- |
| `internal/automation/queue/queue_test.go` | `TestExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim` | Real SQLite lease remains owned while a handler runs | FAIL | `go test ./internal/automation/queue -run '^TestExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim$' -count=1` |
| `internal/automation/queue/queue_test.go` | `TestExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName` | Expired execution must not finish another execution using a reused slot name | FAIL | `go test ./internal/automation/queue -run '^TestExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName$' -count=1` |
| `internal/automation/queue/queue_test.go` | `TestExpiredClaimCannotCompleteBeforeTakeover` | An expired lease cannot authorize completion even before another claim | FAIL | `go test ./internal/automation/queue -run '^TestExpiredClaimCannotCompleteBeforeTakeover$' -count=1` |

Further tests are essential: this one regression does not implement or prove the
requested transfer lifecycle.

## F. Red-phase evidence

- Command: `go test ./internal/automation/queue -run '^TestExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim$' -count=1`
- Exit: 1; compiled successfully.
- Failure: `active job 1 was concurrently claimed by a second worker`.
- The test claims a real SQLite job, executes its handler, advances store time
  and verifies another worker cannot claim it. Current runner does not renew.
- Baseline prior to adding the test: `go test ./internal/rpc ./internal/channelcopy ./internal/automation/publishing ./internal/automation/queue -count=1` passed.
- No live Telegram test was attempted.
- Also ran `go test ./internal/automation/queue -run '^Test(ExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim|ExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName)$' -count=1`: exit 1; both assertions fail. The second test demonstrates the existing `CompleteAutomationJob(ctx, id, worker)` cannot distinguish two claims that reuse a worker name. Its required replacement contract is a unique per-claim token and generation checked by completion.
- `git diff --check` and `gofmt -l internal/automation/queue/queue_test.go` passed (no output).
- 2026-12-02: running all three named regressions together compiled and failed
  on all three expected assertions. Existing
  `TestTwoWorkersNeverClaimTheSameJob` and
  `TestEnqueueingTheSameWorkTwiceRecordsOneJob` passed in a separate run.
  The ABA test needs the documented test-interface correction to pass an old
  claim identity once that API exists; the existing string-only API cannot
  distinguish old and new claims.

## G. Implementation instructions

Only proceed when the user explicitly approves this named handoff. Read
`AGENTS.md`, the implement-handoff workflow and `tdd-go`. Re-run §F; preserve
the regression. Finish the explicitly identified discovery and tests before
claiming the overall design is complete. Use the applicable API and UI skills.

## H. Validation

Run focused tests and production adapter/integration tests, then `go test ./...`,
`go vet ./...`, `go build ./...`, `gofmt -l .`, API contract tests and web
typecheck as applicable. Report prior unrelated suite failures separately.
No production message 3427 resend without reconciliation; use an authorized
isolated destination and a larger test file if live verification is available.

## I. Progress

- [ ] Complete discovery (code graph refreshed; semantic graph and some entry points remain)
- [x] Initial plan written, with unresolved topology and capability questions
- [x] Initial Red test written and verified
- [ ] Complete acceptance test inventory
- [x] Approved by user
- [ ] Implementation started
- [ ] Targeted and regression tests passed
- [ ] Validation complete

## J. Final notes

Preparation is deliberately partial: the initial Red covers an important queue
hazard, not the full user request. On implementation preflight the user approved
this handoff and the Red test reproduced the recorded failure. The mandatory
implementation workflow requires stopping when the handoff is incomplete:
discovery, topology, fencing design and the acceptance test inventory remain
unresolved, and §D lacks executable file-level contracts. A completed
preparation handoff is needed before implementation. No production code or
Telegram data changed.

2026-12-02 preparation continuation: expanded design and failure matrix are in
the companion document; a second genuine ABA/fencing Red was added. The code
graph was refreshed, but its SQL and semantic limitations are explicit. The
remaining blockers are enumerated in the companion document: exact DTO and SQL
contracts, config defaults, continuation state transitions, resumable input,
worker durable operation ownership, per-account fairness, scheduled entry-point
inventory and the remaining written boundary tests. The previous approval was
for the incomplete handoff, not a completed revised handoff; do not treat it as
authorization for future production changes without the workflow's approval gate.

Further preparation added proposed private RPC DTOs, chunk rules, quota and
configuration defaults, scheduling rules, and a third real SQLite Red. These
are design proposals, not implemented or validated infrastructure. A final
preflight audit is below; do not interpret it as approval to implement.

| Requirement | Evidence | Actual result |
|---|---|---|
| Graph statistics and source tracing | §C and design | Code graph at baseline; SQL and semantic extraction incomplete |
| Deployment and side-effect analysis | design topology and permit sections | Documented; implementation/race behavior unverified |
| Exact database migration and transactional contracts | design database section | BLOCKED: proposed columns are not complete executable SQL and no migration tests exist |
| RPC and data path | design protocol section | PARTIAL: proposed worker DTOs and bounded chunks; daemon/worker durable registry and reconciliation APIs not fully specified or tested |
| Defaults and scheduling | design defaults section | Proposed only; not validated against all application conventions |
| Parent continuations and scheduled entry points | design entry-point observations | PARTIAL: exact transitions remain unresolved; searches found no scheduled-time fields, not exhaustive proof |
| Behavior-first Red | §E–F | Three queue tests FAIL as expected; broader acceptance tests not written |
| Production change | `git status` | No production files edited by this preparation |
| Working-tree preflight | previous and current status | Graph refresh and preparation changes present; not a clean implementation preflight |
| Live reproduction | none | NOT RUN; historical 3427 remains unknown |

### Ordered continuation checkpoint — Phase 1, incomplete

The user requested completing database contracts before any later phase.
`.agents/handoffs/durable-media-transfers-design.md` now contains two explicit
SQL draft blocks: additive queue fencing columns, and four new transfer tables.
Neither constitutes a complete migration. The actual v39 queue schema uses a
closed `job_type` CHECK and cross-table triggers (migration 27); the exact
rebuild preserving them and its ownership triggers is still missing. Also
missing are checkpoint/chunk and quota tables, safe retention/deletion,
parent continuation transactions and exact fenced claim/permit SQL.

Validation performed on an isolated temporary database initialized by
`channelstore.Open` to actual schema version 39: Python `sqlite3` executed both
documented SQL blocks in transactions; table creation succeeded,
`PRAGMA foreign_key_check` returned no rows and `PRAGMA integrity_check`
returned `ok`. This validates syntax and empty-schema integrity only; it does
not validate an upgrade containing historical records, constraints under
concurrency, migration rollback, queue rebuild, claim fencing or publication
safety. The temporary Go helper used to initialize the database was removed;
no production database was touched.

**Next task:** finish the exact migration 40 SQL, especially rebuild of
`automation_jobs` preserving every current index and trigger and adding the
new job kind and its owner validation; then add stage/quota/checkpoint schema
and transactional CAS contracts, and exercise populated v39 upgrade, invalid
foreign keys and rollback in isolation. Do not proceed to Phase 2 until that
is complete. Phases 2–5 remain unstarted under this ordered continuation.

### Phase 1 queue rebuild continuation

The companion design now contains an executable **queue-only candidate** and
records an isolated test: six `telegram_message_send` rows across all statuses
were preserved; previous index and trigger names remained; default claim fields
and SQLite integrity checks passed; invalid job types were rejected. It does
not include the transfer-owner insertion trigger or validate trigger behavior,
all existing job kinds, real foreign-key relationships, rollback, or the
combined migration. It must not be used in production. Next: implement and
validate the full coherent migration and the fencing/permit/quota transactions,
including populated real-parent data and injected rollback. Phase 1 remains
incomplete; no production code or database changed.
