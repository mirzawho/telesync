# Transactions and external effects

[Call-site ledger](queries.tsv) identifies `BeginTx`, guarded SQL, commit and deferred rollback. The production store uses `database/sql` transactions; no explicit `BEGIN IMMEDIATE` was found in `internal/channelstore`. Scope below groups all 24 direct `BeginTx` sites.

|Begin sites|Unit of work|Concern|
|---|---|---|
|Q-004,015|Event + observer; select/guard/update/read lease|Payload encoding before event transaction; claim commits before worker execution. Empty claim retried up to 3 times just like a lost race.|
|Q-051,059,074,200|Delete category; assign; replace channel/site memberships|Explicit bridge delete after category cascade is redundant on FK-enabled handle. Replacement loops lengthen writer time; preserve all-or-nothing validation and original `created_at` on duplicates.|
|Q-080,087,094,101,106|Copy operation begin, batch items/outcomes, control; channel creation reservation|Durable boundaries around external operations; batch size controls time in writer. Do not reset random IDs, operation generation or uncertain outcomes on retries.|
|Q-128,153|Maintenance clear and migration runner|Administrative long writers; migrations pin connection before changing FK/legacy rename pragmas, check FK inside rebuilt transaction and record version before commit. Maintenance is not an online hot path.|
|Q-160,166,176,224|Replace/grant globals; scoped and legacy channel upserts|Grant loops and owner resolution; reusing key or batching must not widen scope.|
|Q-246,256,260|Account removal, user update/delete|Coordinate soft deletion, pauses, last-user restrictions and dependent FK actions atomically.|
|Q-286,294,336,344|Create/update webhook/workflow and children|Pre-write validation queries per source/destination; transactional rewrite of children. If owner changes between validation and commit, FK existence is not proof of same owner. Recheck execution binding under the write transaction.|

The inspected store transaction bodies issue SQL/local operations. HTTP, AI, Telegram, and WordPress calls belong to services and workers. No external request was found inside these transaction bodies; this is a source review, not a runtime lock trace. Copy-item batch CPU and cascade/trigger costs still affect the lock duration. Do not solve a network retry by keeping a SQLite transaction open.

**Publish has the opposite problem:** related SQL statements are *not* a transaction. `BeginPublishOperation` reads then unconditionally reopens by ID or inserts; a unique constraint prevents duplicate rows but cannot decide which caller may execute. Use a short write-first database reservation (see handoff), commit, then call the destination. `unknown` remains non-retryable; never report a rollback of a SQLite write as a rollback of a remote post. Do not hold a process mutex across the request or rely on the single connection to serialize two statements.
