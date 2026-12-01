# Persistence review: v34, before implementation

**Fix publish reservation first.** Migration 23 already gives a user independent keys on different accounts. The bug is the gap between reading an operation and inserting or reopening it. On a disposable SQLite file, two independent store handles returned execution rights to **16 of 24** callers retrying one failed operation. That is permission to repeat an external post; the test performs no post. Identical concurrent first submissions also returned false body conflicts. [Validation](14-final-validation.md) records both results.

**Keep the existing registration identity.** SQLite already enforces one registration per `(account_id, channel_id)`. `managed_channels.id` identifies the local registration; `telegram_accounts.id` identifies the authenticated session. Some gateway paths discard known scope or issue a lookup per result. Fix those callers before rebuilding any table. A category assignment can precede registration. Treating all such assignments as orphans would lose operator selections.

**Change the query before changing the index.** The current publish predicate does not match the expression in its unique index. In a 40,000-operation fixture an expression-matched read used the whole key and had a median of 15.67 µs versus 115.67 µs. The queue's expensive probe on this fixture was the earlier-job ordering check: an experimental partial index on outstanding predecessors reduced median shared claim *selection* from 23.66 ms to 0.46 ms. Neither experiment changed the application.

| Evidence | Location |
|---|---|
| Application-migrated catalog, migration history and drift | [Runtime](01-runtime-schema.md), [drift](02-schema-drift.md) |
| FK graph, uniqueness, domain ownership, proposed changes | [Current entities](03-current-erd.md), [target](04-target-erd.md), [identity](05-identity-model.md) |
| 355 SQL/transaction call sites, indexes and execution paths | [Inventory](06-query-inventory.md), [indexes](07-index-audit.md), [hot paths](08-hot-path-analysis.md) |
| Authorization, transactions and contention | [Permissions](09-permission-analysis.md), [transactions](10-transaction-analysis.md), [concurrency](11-concurrency-analysis.md) |
| Copy-only diagnostics, rollback, experiments and results | [Migration](12-migration-plan.md), [benchmark](13-benchmarks.md), [validation](14-final-validation.md) |

This is the repository's **Prepare** stage. The [implementation handoff](../../.agents/handoffs/persistence-redesign.md) covers atomic reservation. Inspection tools, a data-quality preflight, repeatable benchmarks and regression tests are implemented. Backend behavior and schema are still v34. No representative deployment backup or traffic trace was available. Latency improvements in the daemon, production drift, and safe disposition of unmatched assignments remain unverified.
