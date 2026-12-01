# Migration gates and rollback

## First release: no schema migration needed

Make the publish **reservation** atomic against the v23 unique key. Preserve legacy NULL and current WordPress user/key scope. The Telegram service uses the bound destination account; `wordpress.go` explicitly passes `""` to `beginPublish`. Do not make `account_id NOT NULL`, merge the histories, or derive an owner by parsing old destination strings. Rolling back this code-only change does not require restoring SQLite, but would reintroduce the concurrency defect; quiesce publishers before any rollback.

## Category feasibility: run on a private backup

1. Use the existing `telesync database backup <new-file>` (`BackupDatabase` uses `VACUUM INTO`, including committed WAL). Copying just the main file while WAL is active is not a consistent backup. Keep credentials and session material in protected storage.
2. Inspect the copy in read-only mode as described in [01](01-runtime-schema.md). Check the history, object definitions, foreign keys and triggers against the baseline. Never "repair" drift by editing the version ledger.
3. Run `sqlite3 -header -readonly "$copy" < docs/database-redesign/tools/preflight.sql`. It reports source count, exact mapping count, duplicate key groups, owner/route disagreements, deleted/quarantined accounts, malformed decimal IDs, missing parents and **per-row exceptions**. Counts overlap; their sum is not the source count. Exception rowids are private locators in that exact copy, not public IDs. An unmatched row may be a valid discovery selection.
4. Preserve both the full migration report and the original backup. Do not use `MIN(id)`, trim/normalize a malformed ID to force a match, create phantom registrations, or ignore conflicts during copy. Resolve ambiguous records with the owner, or keep the old model.

`tools/test_preflight.py` verifies that two accounts can map the same remote ID independently, discovery rows survive, `042` does not alias `42`, and quarantine and route mismatches are reported even when `foreign_key_check` is empty.

## Proposed structural rollout (not approved DDL)

* Decide whether assignments made before registration persist after unregister/re-register. If all valid selections are remote-addressable, keeping a single account/remote/category bridge may be simpler than introducing promotion/demotion logic.
* If a split is required, introduce an additive `WITHOUT ROWID` shadow bridge keyed by `(managed_channel_id, category_id)` with cascading FKs and reverse `(category_id, managed_channel_id)` index. Keep pending selections separately under account/remote/category; distinguish them explicitly from migration exceptions. Preserve original timestamps.
* Pin a consistent transaction during backfill. Require **source rows = exact registered assignments + explicitly retained pending selections** with no duplicates or rejected rows. Compare old/new pairs **and timestamps in both directions** using `EXCEPT`; validate FK checks, ownership, public string serialization, idempotent assign/remove, old/new category reads and cascade semantics. Cardinality alone misses a substitution between accounts.
* If online compatibility is needed, dual-write each assignment mutation in one SQLite transaction, including replace/delete, promotion on registration and account/category deletion. Stop or fence old binaries that write only the old table. Compare reads on the copy before enabling the new reader. If write fencing is unavailable, use a maintenance window instead.
* Add a new numbered migration only after the policy and validations pass. Rebuild using the existing pinned-connection migration mechanism; abort before version advance on any discrepancy. Verify no dangling renamed parent, lost partial index, stale trigger or FK violation. Exercise fresh install, seeded older schemas, repeat open, rollback on injected mid-copy failure and a verified private backup.
* Delay dropping the old bridge until every reader/writer and operational tool uses the new representation and the compatibility window has ended. Category, account and channel ID externally serialized fields must remain compatible.

## Rollback procedure

Before cutover, old rows remain authoritative: stop new writes, revert the reader, discard only a validated disposable shadow or remove it in a later forward migration. After dual writes begin, verify old rows cover **all** writes before reverting. After destructive DDL, an older binary is not a down migration. Quiesce daemon, workers and publishers, capture a snapshot of the failed state, restore the **matching versioned** private backup to an isolated target using the existing `database restore <backup> --yes`, verify FK/catalog, membership pairs, operation watermarks and access checks, then reopen with the matching binary. Explicitly reconcile post-backup writes and remote outcomes before resuming; restoring SQLite cannot retract an external publication. CLI backup/atomic restore tests passed on disposable databases. No production restore or migration was performed.
