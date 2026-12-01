# Benchmark protocol and retention

From the repository root:

```sh
go run docs/database-redesign/tools/inventory.go > docs/database-redesign/queries.tsv
go run docs/database-redesign/tools/bench.go
go run docs/database-redesign/tools/bench.go -static-plans
python3 docs/database-redesign/tools/test_preflight.py
```

The benchmark creates a private temp directory, runs the application's migrations and executes `tools/seed.sql` transactionally. It uses SQLite 3.46.0 through the application's Go driver, applies `ANALYZE`, and aborts on any FK violation. No network endpoint is contacted. The reference [measurements and plans](plans-and-timings.md) are from darwin/arm64, Go 1.27.3. Reruns are expected to differ.

**Dataset:** 100 users, 200 accounts, 4,000 managed registrations (remote IDs repeat), 400 categories, 16,000 memberships, 100 globals and 4,000 legacy overrides, 200 source workflows, 800 destinations, 200 hooks/subscriptions, and 40,000 each of events, jobs, runs, deliveries, publishes and connection samples. Queue history has 39,800 completed rows, a tail of pending/retry/expired leases, and paused rows. Test traffic is deterministic; payload sizes, fan-out, tenant skew and timestamps are deliberately simplified. No edit/send media or site credentials needed. Fixture database after checkpoint: 39,972,864 bytes; live index pages: 21,168,128 bytes.

**Method:** one warmup then 120 reads per query at fixed binds, scan every output column and consume the cursor. Report nearest-rank p50/p95/p99. Result rows are returned rows, not physical rows visited; EQP is not a row-visit counter. Claim timing measures only candidate selection, not update, commit, dispatch or completion. The publish experiment changes one lookup predicate, not transactional reservation. The queue experiment creates and analyzes one scratch index and drops it before the pool sweep. Synthetic pool throughput is successful SQL ops/s. The workload is not a calibrated production forecast.

**Further measurements:** production API p50/p95/p99, DB statements per real request, worker completions/s, insert/update amplification per candidate index, live WAL/checkpoint pressure, CPU, RSS and skewed owner/target distributions: **NOT MEASURED — production-equivalent workload unavailable**. Measure full queue cycles with active leases held by multiple processes and hot targets before accepting a new job index. Benchmark visibility-filtered lists and deep pages before changing pagination.

## Growth and retention

|Stream|At default cadence, rows/day → 30 days|Retention / access|
|---|---|---|
|Connection telemetry|2,880 → 86,400 **per sampled account** at 30 s|Default 90 days, cutoff prune; account/time windows; fleet totals scale by eligible accounts.|
|Hardware samples|1,440 → 43,200 per continuously sampled host at 60 s|Default 30 days, prune by sample time; UI time windows and paginated sortable details.|
|WordPress monitoring|1,440 → 43,200 per continuously probed site at 60 s|Default 30 days; auth probe interval 5 min, not a second independent sample stream. Site/time reads and cutoff prune.|
|Events / event sources / jobs|Message/edit rate × observers or subscriber fan-out; monthly ≈ daily × 30|No blanket TTL established. Jobs can be active, paused or leased; events participate in dedup/cascades.|
|Runs / publications|Matched workflow events × destinations|Snapshots support retry/replay; pages by creation time/ID. Do not delete outputs independently of run identity.|
|Deliveries / attempts|Matched events × hooks; attempts per delivery depend on retries|History by hook; attempts by delivery/sequence. Payload sizes can dominate row counts; archive/redaction requirements unknown.|
|Publish, send/edit, copy and creation history|Keyed requests, copy items proportional to selected messages|Publishing/uncertain outcomes and copy mapping are safety state. Sending cleanup already has configurable finished-history and staged-file reconciliation (`CleanupKeeping`); editing has expired-operation lookup. Establish per-operation replay window before changing deletion.|

Timer estimates assume continuous eligibility and successful sampling. They are not observed row counts. No new retention or archive period was selected.
