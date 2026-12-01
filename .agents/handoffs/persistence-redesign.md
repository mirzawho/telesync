---
task_id: persistence-redesign
title: Make account-scoped publish reservations atomic
status: DONE
created: 2026-11-28
updated: 2026-11-29
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-11-28)
---

# Make publish reservation atomic on the existing database identity

## A. Metadata

First independently releasable correction from the [persistence redesign](../../docs/database-redesign/00-executive-summary.md). The wider audit, original requirements, remaining N+1 paths, structural migration gates and benchmark evidence are in that directory. A green result on this handoff does not finish the broader redesign.

## B. Requirements

`BeginPublishOperation` looks up one scoped key then either inserts or unconditionally updates a failed row. Two connections can read the same prior state. An identical body may be classified as a conflict, or more than one caller may be allowed to execute. The stored unique row does not prevent two external posts.

Acceptance criteria:

- [x] Exactly one concurrent caller for the same body/scope can execute a new or retryable failed request. Every loser gets the same stored row with `created=false`; no false hash conflict.
- [x] A competing different body is rejected with `ErrIdempotencyConflict` irrespective of scheduling; two different accounts of one user remain independent.
- [x] Success replays its result, in-flight and unknown remain non-executable, a failed retry reuses its ID. WordPress/unresolved legacy operations keep the NULL namespace.
- [x] No ambiguous cross-account read, no new index/migration, no network inside a write transaction. Keep the existing store and gateway contracts.
- [x] Verify the v22→v34 publish-history fixture and scoped tests, and record which full-suite failures predate this work.

Out of scope for this release: category bridge policy, activation of stored ACL rows, queue index rollout, changing public routes/JSON, history retention or pool tuning. Their evidence and follow-on gates are in `docs/database-redesign/04`–`14`.

## C. Code discovery

|Path / symbol|Verified behavior|
|---|---|
|`internal/channelstore/publish_operations.go:69`, `BeginPublishOperation`|Checks empty key, reads, compares hash; unguarded update for failed; uniqueness errors on insert all treated as body conflict. Returns `(PublishOperation, bool, error)`.|
|`getPublishOperation`, same file|Both public readers pass explicit account scope; `account_id IS ?` selects exactly that scope including NULL. User-only Get is legacy-NULL-only.|
|`internal/channelstore/migrate.go`, v23|Unique expression `(user_id,COALESCE(account_id,''),idempotency_key)`; unresolved history can be NULL. Existing engine supports UPSERT.|
|`internal/automation/publishing/telegram.go`, `beginPublish`; `wordpress.go`|Telegram passes resolved destination account; WP passes `""`. Calls without a key do not reserve. Success/unknown/in-flight have distinct service behavior.|
|`internal/channelstore/publish_operations_{test,internal_test}.go`|Behavior tests and a historical-row upgrade fixture. New contention cases use a real WAL database.|

Graphify baseline: 12,408 nodes, 57,031 edges, 32 communities; `channelstore_store_beginpublishoperation` → `GetPublishOperationForAccount` verified at source line 73. The graph identified the service/store seam; the runtime catalog, not the graph, establishes the constraint.

Constraints: app `MaxOpenConns(1)`; nested `s.db` queries while holding a `*sql.Tx` can deadlock. Cross-process safety must come from SQLite. Unknown: production row mix, skew and lock durations. A terminal replay may be common; measure write-lock overhead rather than claiming the standalone read benchmark measures the full reservation.

## D. Implementation plan

1. Repair only the pre-v23 account seed in `publish_operations_internal_test.go`: insert the required v22 account columns directly, as other historical fixtures do. Do not weaken preservation assertions or run a modern writer against a historical schema.
2. Refactor the row scanner/lookup in `publish_operations.go` to accept the existing SQL query interface usable by both DB and transaction (or narrow `QueryRowContext` locally). Require a concrete account scope; both existing public readers remain. Reuse one normalized identity for insert and read. Use the existing expression-key index for the point lookup; preserve exact NULL-vs-actual-ID semantics (retain residual `account_id IS ?` if necessary). Check compatibility of whitespace/empty account IDs and malformed historical rows instead of selecting an arbitrary operation.
3. In `BeginPublishOperation`, perform a **write-first** insert with `ON CONFLICT(user_id, COALESCE(account_id,''), idempotency_key) DO NOTHING` inside a short transaction. Do not swallow unrelated integrity errors. Inspect `RowsAffected` and perform any reads through that same transaction. Do not use `LastInsertId` for a conflict. If conflict: read the existing scoped row, reject a different hash, replay an existing non-failed row, or conditionally reopen exactly a failed row (same scoped identity/hash/ID). Check the update count. Return execution rights only **after successful commit**. Roll back on error; do not reissue external work on an uncertain commit.
4. Keep `FinishPublishOperation` and service semantics compatible. Verify that result/error/status/timestamps reflect the persisted row; no service calls between transaction begin/commit. Keep conflict messages predictable; a busy database is not a different request body.
5. Run §H and record actual Red→Green, scoped replay EQP and new full-reservation behavior/latency. Do not ship the experimental queue index. Rollback is binary-only with publishers drained; no schema/table backfill is part of this fix.

## E. Test inventory

|File|Test / behavior|Prepare result|
|---|---|---|
|`publish_operations_test.go`|`TestConcurrentPublishReservationHasExactlyOneExecutor/new` — 24 callers, two independent handles, same request|FAIL: identical body flagged as different|
|same|`.../failed` — previously failed row, exactly one retry|FAIL: 16 executors in recorded run|
|same|`TestCompetingPublishBodiesCannotShareAReservation`|PASS; keep winning hash and one execution right|
|same|`TestTheIdempotencyKeyIsScopedToTheAccount`, `TestAConfirmedSuccessIsReplayedNotRepeated`, `TestAnUncertainOutcomeIsNeverReRun`, `TestTheSameKeyWithADifferentRequestIsAConflict`|PASS with focused overlay|
|`publish_operations_internal_test.go`|`TestMigrationTwentyThreeScopesPublishKeysAndPreservesLegacyRows`|Existing fixture fails before migration with missing v34 column|

## F. Red-phase evidence

Reproduce from repository root using the exact [overlay recipe](../../docs/database-redesign/14-final-validation.md). Command:

```sh
go test -overlay="$scratch/overlay.json" ./internal/channelstore \
  -run 'Test(ConcurrentPublishReservation|CompetingPublishBodies)' -count=1 -v
```

Exit 1 with successful compilation:

```text
same request returned channelstore: idempotency key already used for a different request
16 callers may publish; want exactly one
--- PASS: TestCompetingPublishBodiesCannotShareAReservation
```

Only `hardware_network_traffic_test.go` was excluded from the focused test build. Its missing hardware-network API blocks a plain run and is unrelated to the SQL bug. Counts vary; do not assert a particular number of duplicate executors.

## G. Implementation instructions

Require explicit approval naming this handoff; then follow `.agents/workflows/implement-handoff.md` and `.agents/skills/tdd-go/SKILL.md`. Check baseline and user changes, reproduce §F, execute §D. Preserve the concurrency assertions. Use the report and catalog rather than assuming any deployed database is identical.

## H. Validation

Focused: run contention tests repeatedly (`-count=20`) and with `-race`, all publish operation/replay/upgrade tests, `go test ./internal/automation/publishing`, then `go test ./...`, `go vet ./...`, `go build ./...`, `gofmt -l` on changed Go files. Use the overlay only as a separately labeled diagnostic if the baseline hardware blockage persists. Run the catalog inspector/FK check on a private fixture, and `go run docs/database-redesign/tools/bench.go` after adapting the benchmark to include the actual new query. Acceptance is behavior on the normal service/store entry points, not merely a faster SELECT.

## I. Progress

- [x] Discovery complete; catalog, constraints and blockers recorded.
- [x] Plan written.
- [x] Tests written.
- [x] Genuine assertion Red verified.
- [x] Approved by user.
- [x] Implementation started.
- [x] Targeted and regression tests passed.
- [x] Validation complete.

## J. Final notes

### Implemented (2026-11-29)

Approval was named by the user on 2026-11-28 and recorded in the frontmatter.

**Red reproduced before any code change**, exactly as §F recorded, on the
overlay recipe in `14-final-validation.md`:
`same request returned channelstore: idempotency key already used for a different
request` (13 of 24 callers in the observed run) and `8 callers may publish; want
exactly one` for the failed-retry case; `TestCompetingPublishBodiesCannotShareAReservation`
passed. The pre-v23 fixture failed before upgrade with
`table telegram_accounts has no column named remote_first_name`. Counts are
scheduling dependent and no particular count is asserted.

**§D.1 — fixture repair.** `publish_operations_internal_test.go` now seeds the
v22 `telegram_accounts` row with v22 columns directly, as
`telegram_accounts_migration_internal_test.go` does. It had been calling the
modern `Create` writer, which names `remote_first_name`/`remote_last_name`
added in migration 34, so it failed on the schema before reaching the upgrade it
was written to exercise. No preservation assertion was weakened and no modern
writer runs against a historical schema.

**§D.2 — scanner/lookup.** Moved onto the package's existing `queryer`
(`users.go`) and `scanner` (`store.go`) seams, so one lookup runs on `*sql.DB`
and `*sql.Tx`; the `accountScope *string` parameter and its unreachable nil
branch are gone, so a concrete scope is now required and both public readers
remain. The account scope is normalized once by `publishAccountScope`
(`strings.TrimSpace`) and reused for insert and read; account ids are minted
`acc_` + 26 Crockford base32, so trimming can never merge two accounts. The
lookup is `WHERE user_id = ? AND COALESCE(account_id,'') = ? AND account_id IS ?
AND idempotency_key = ?` — the unique key's own expression seeks the index, and
the residual `IS ?` preserves the NULL-vs-empty distinction the public readers
document.

**§D.3 — write-first reservation.** `BeginPublishOperation` opens one
transaction and inserts with
`ON CONFLICT(user_id, COALESCE(account_id,''), idempotency_key) DO NOTHING`.
`RowsAffected` decides; `LastInsertId` is not used at all, and every read goes
through that transaction (`s.db` would need a second connection and deadlock
under `MaxOpenConns(1)`). On conflict the stored row is read back: a different
hash is `ErrIdempotencyConflict`, a non-failed row replays with `created=false`,
and a failed row is reopened by a guarded `UPDATE` naming its own id, scope, key
and hash while it is still `failed`, with the update count checked. Unrelated
integrity failures still surface as themselves. `created=true` is returned only
after `Commit`; every error path rolls back and nothing implies the external
work should be reissued on an uncertain commit.

**§D.4 — service compatibility.** `FinishPublishOperation` is unchanged. The
returned operation always comes from a read of the persisted row through the
same transaction, so status/result/error_code/timestamps are the stored ones.
`ErrIdempotencyConflict` is now decided by the stored request hash rather than
by matching an error string, so a busy or full database can no longer be
reported as a different request body. `internal/automation/publishing` behaviour
(409 conflict / 409 unknown / 409 in-flight / success replay) is unchanged.

**§E — two tests added beyond the prepared inventory.**

- Acceptance criterion 3's "WordPress/unresolved legacy operations keep the NULL
  namespace" had no write-path coverage:
  `TestAPublishKeyInTheLegacyNamespaceDoesNotShareAReservationWithAnAccount`
  pins it. This is a characterization test, not one of the prepared Red tests:
  it passes on the pre-fix code too, so it pins the criterion rather than
  evidencing the fix.
- Acceptance criterion 2's "different body is a conflict" was only exercised
  against a fresh key and an in-flight row; the retryable `failed` state was only
  exercised with an identical body.
  `TestAFailedAttemptIsNotReopenedForADifferentRequest` pins the missing branch:
  a `failed` row for `hash-a` is not reopened for `hash-b`, the conflict is
  `ErrIdempotencyConflict` with `created=false`, the stored row is left
  untouched, and `hash-a` remains retryable on its own row. Its teeth were
  checked by temporarily weakening the implementation: with the body comparison
  removed from both the read-back and the reopen guard it FAILS
  (`err = <nil>, want ErrIdempotencyConflict`, i.e. the retryable row would have
  been handed to the other body). Weakening either guard alone is caught by the
  surviving check and does not fail — which is why both are kept.

### Validation actually run

|Check|Observed|
|---|---|
|§F Red reproduction|Exit 1, assertions executed, before any edit.|
|Focused publish + replay + upgrade tests|All pass, including both contention subtests and `TestMigrationTwentyThreeScopesPublishKeysAndPreservesLegacyRows`.|
|Contention `-count=20`|Pass.|
|Contention `-race` (5×) and whole publish set `-race -count=3`|Pass.|
|`go test ./internal/channelstore` **in-tree**|**DOES NOT BUILD — and never has.** `hardware_network_traffic_test.go` references `store.HardwareNetworkTraffic`, `NetworkCounters`, `NetworkInterfaceCounter`, `NetworkTrafficTotals`, none of which exist in any non-test file. The file is in the external `channelstore_test` package, so the whole test binary fails to compile and *no* test in the package runs, including the two contention tests. This is pre-existing and unrelated (same break in `internal/gateway` and `internal/telemetry`).|
|`go test ./internal/channelstore` **via overlay** (the overlay replaces only `hardware_network_traffic_test.go` with an empty file; no source or test is modified)|Pass — the whole package, so no collateral change elsewhere in it. **This, not an in-tree run, is where the exactly-one-executor evidence comes from.**|
|`go test ./internal/automation/publishing`|Pass.|
|`go build ./...`, `gofmt -l` on touched Go files|Build clean; no formatting issues.|
|`go vet ./...`|**Fails, pre-existing**: `NetworkCounterSnapshot` / `NetworkInterfaceCounter` / `NetworkCounters` are undefined for `internal/telemetry`, `internal/channelstore` and `internal/gateway` test files. Unrelated to this change.|
|`go test ./...`|31 packages pass. 3 build-fail (channelstore, gateway, telemetry — same hardware APIs) and 24 tests fail in `docs`, `internal/automation/workflows`, `internal/gotdclient`.|
|Baseline comparison|**Measured, not assumed**: the one production file was stashed and the three failing packages re-run. The failing test set is byte-identical before and after — no new failure, none fixed.|
|Catalog inspector on a private fixture|v34, 40 tables, 101 indexes, 8 triggers, `PRAGMA foreign_key_check` empty — identical to the recorded baseline, so **no migration and no index were added**.|
|Scoped replay EQP|`SEARCH publish_operations USING INDEX publish_operations_user_account_key_idx (user_id=? AND <expr>=? AND idempotency_key=?)`. The pre-fix query planned `USING INDEX publish_operations_account_idx (account_id=?)`.|
|`bench.go` (adapted to the shipped query)|Shipped lookup p50 16.96 / p95 19.08 µs vs pre-fix p50 116.88 / p95 134.83 µs (n=120).|
|Full reservation latency (`BeginPublishOperation`, n=120 each)|new key p50 127.17 / p95 203.92 / p99 333.42 µs; in-flight replay p50 45.33 / p95 50.96 µs; failed reopen p50 154.08 / p95 221.08 / p99 3636.17 µs. Measured through the real entry point, not a standalone SELECT.|

Sandbox only: no live traffic, sessions, deployments or external publishes were
used, and no deployed database was inspected. Nothing was committed.

### Not done / out of scope (unchanged)

Category bridge policy, activation of stored ACL rows, queue index rollout,
changing public routes or JSON, history retention and pool tuning. The
experimental queue index used in the bench experiment was dropped and is not
shipped. Rollback remains binary-only with publishers drained. Remaining N+1
paths and the structural migration gates are still open in `docs/database-redesign/04`–`14`.

### Deliberate decisions worth knowing

- The account scope is **trimmed**; the idempotency key is **not**. Trimming a
  key would merge two genuinely different requests, and the schema's own
  `CHECK (length(trim(idempotency_key)) > 0)` already rejects a blank key. The
  key stays byte-exact, as stored.
- `COALESCE(account_id,'')` and `account_id IS ?` are both kept. The first is
  the unique key's own expression and is what makes a point lookup; the second
  keeps a NULL account distinct from an empty one. If a row ever exists with
  `account_id = ''` (nothing this codebase writes — `nullableText` stores NULL),
  the insert can conflict on the shared key scope while the lookup finds no row
  in the caller's exact namespace. That path returns a clear error and hands out
  **no** execution right, rather than replaying or overwriting a row from
  another namespace. This is the one place the design refuses instead of guessing.
- A read-only replay (in-flight / succeeded / unknown) still opens and rolls
  back a write-capable transaction, because the alternative is reading first —
  which is the bug. The extra cost is what the reservation numbers above measure.

### Adversarial review (21 agents, 5 lenses)

An independent review ran over the diff on five lenses (atomicity, transactions,
contract, SQL, project invariants), each finding then checked by one adversarial
refuter and one independent verifier. 8 findings were raised; 2 survived.

**Surviving 1 (minor) — the reservation tests do not run in-tree.** Noted above
and now stated plainly in the validation table: `go test ./internal/channelstore`
does not compile in this tree, so the exactly-one-executor proof is overlay-only
until the phantom hardware-network API is resolved. Both verifiers confirmed the
tests themselves are sound and pass under `-race`. This is a verification gap,
not a defect in the change, and it is the one thing a reader must not mistake
for an in-tree pass.

**Surviving 2 (major) — a test gap, now closed.** No test pinned that a `failed`
row is not reopened for a different body; a weakened implementation could pass
the whole suite. Closed by `TestAFailedAttemptIsNotReopenedForADifferentRequest`
(see §E above), whose teeth were confirmed against a deliberately weakened build.

**Dismissed 6** — including one that is worth keeping visible because it was
dismissed on *scope*, not on correctness:

> **Found, pre-existing, out of scope: a publish attempt can be wedged
> permanently.** `finishPublish` (`internal/automation/publishing/telegram.go:229`)
> passes the request's own `ctx` to `FinishPublishOperation` and discards the
> error (`_ =`). If the client disconnects or the gateway's request timeout
> expires before the outcome is recorded, `ExecContext` returns `context.Canceled`
> without touching the database, the row stays `in_flight`, and — because an
> `in_flight` row is deliberately never reopened — every later retry of that key
> gets `created=false` and the service answers 409 "still in flight" **forever**.
> The publish is silently lost.

  Verified empirically against the real `Store` (probe written, run, deleted):
  `FinishPublishOperation(cancelled ctx)` returned `context canceled`, the row
  stayed `status="in_flight"`, and the retry returned `created=false`. Both the
  NULL/legacy and the account scope wedge identically.

  **It is not a regression.** `FinishPublishOperation` is not in this diff at
  all (`git diff` on it is empty), and the `in_flight`-is-not-reopenable rule is
  byte-identical before and after — the rewrite changes *who wins* a reservation,
  not which statuses can ever be reclaimed. Both reviewers who examined it agreed
  on the mechanism; they split on whether it is in scope, and the handoff's §D.4
  ("keep `FinishPublishOperation` and service semantics compatible") settles
  that it is not. Fixing it means either not cancelling the finish write (a
  background context) or surfacing the failure so the attempt is not stranded —
  a change to `internal/automation/publishing`, not to this store contract.

  Nothing else in the dismissed set survived, including a claimed leak of the
  idempotency key and account id through the 500 body (both verifiers agreed the
  trigger state — a row with `account_id = ''` — cannot be produced by any writer
  or migration in this repository), a claimed wedge of the single connection by a
  failed `Commit`, and a complaint that the benchmark doc is stale.

### Later schema, for anyone reading the catalog numbers above

Migrations 35 and 36 landed after this handoff, in
[`stranded-publish-key.md`](stranded-publish-key.md). They add two columns to
`publish_operations` (`reserved_at`, `reclaimed_attempt`) and two to
`workflow_publications` (`outcome_recorded`, `reclaimed_attempt`), and no index,
so the catalog is now v36 and 40 tables / 101 indexes / 8 triggers still hold.
`PRAGMA foreign_key_check` is still empty on a fresh v36 fixture. The v34
figures above are what this handoff measured and are unchanged by it: this
change added no migration and no index, as its acceptance criteria require.
