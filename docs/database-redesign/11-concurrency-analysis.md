# SQLite concurrency

WAL, 5 s busy timeout, FK enforcement and one open connection are intentional in `channelstore.Open`. One connection serializes **statements**, not a Go function that executes several statements separately. The publish regression fails even on one handle; a second handle shows that an in-process mutex would not be a complete fix.

[Recorded pool sweep](plans-and-timings.md) uses `database/sql.SetMaxOpenConns(1,2,4,8)` in separate runs on independent `VACUUM INTO` copies of the same analyzed dataset. Eight concurrent clients each make 250 calls: 90% account/remote point reads, 10% autocommit telemetry inserts. Each statement includes pool wait, and write latency includes commit. One sample run:

|Max open|SQL ops/s|DB p50/p95/p99 µs|Write p99 µs|SQLITE_BUSY|WAL bytes|Passive checkpoint|
|---:|---:|---:|---:|---:|---:|---:|
|1|36,849|105 / 619 / 1,252|5,487|0|3,720,392|435 µs|
|2|33,192|82 / 767 / 1,529|6,947|0|3,637,992|470 µs|
|4|23,515|29 / 444 / 1,349|19,361|0|3,699,792|374 µs|
|8|14,818|7 / 138 / 1,159|77,836|0|3,712,152|502 µs|

More connections reduced median read-dominated latency here but **did not** improve throughput, and the write tail worsened. Counts and timings vary by run; zero busy errors in a short sweep is not proof of contention-free operation. Leave the pool setting alone. Benchmark production storage and mixed claims, cascades, dashboard scans and checkpoint behavior before tuning. API percentiles, worker throughput, process CPU/RSS and instrumented multi-statement lock duration: **NOT MEASURED — production-equivalent workload unavailable**. SQL ops/s is not worker jobs/s.
