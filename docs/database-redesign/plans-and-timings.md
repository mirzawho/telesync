# Synthetic baseline

SQLite via the application driver; ANALYZE after seed, foreign_key_check empty. SQL timings include reading all returned columns and rows. Units: microseconds.

|Populated table|Rows|
|---|---:|
|automation_events|40000|
|automation_jobs|40000|
|categories|400|
|channel_categories|16000|
|connection_telemetry_samples|40000|
|managed_channels|4000|
|publish_operations|40000|
|schema_version|34|
|telegram_accounts|200|
|user_channels_permission|4000|
|user_permissions|100|
|users|100|
|webhook_deliveries|40000|
|webhook_sources|200|
|webhooks|200|
|workflow_destinations|800|
|workflow_runs|40000|
|workflows|200|

## Q-017 shared claim selection only

```sql
SELECT id, job_type, target_id FROM automation_jobs WHERE ((? = '' OR automation_jobs.account_id = ?) AND
	automation_jobs.account_id IS NOT NULL AND automation_jobs.owner_user_id IS NOT NULL AND
	automation_jobs.paused = 0 AND EXISTS (
		SELECT 1 FROM telegram_accounts AS owning_account
		WHERE owning_account.id = automation_jobs.account_id
		  AND owning_account.owner_user_id = automation_jobs.owner_user_id
		  AND owning_account.status = 'connected'
		  AND owning_account.deleted_at IS NULL
	) AND (
	(status IN ('pending', 'retry_wait') AND available_at <= ?)
	OR (status = 'processing' AND locked_until IS NOT NULL AND locked_until <= ?)
) AND NOT EXISTS (
	SELECT 1 FROM automation_jobs AS earlier
	WHERE earlier.job_type = automation_jobs.job_type
	  AND earlier.target_id = automation_jobs.target_id
	  AND earlier.account_id = automation_jobs.account_id
	  AND earlier.owner_user_id = automation_jobs.owner_user_id
	  AND earlier.id < automation_jobs.id
	  AND earlier.paused = 0
	  AND earlier.account_id IS NOT NULL
	  AND earlier.owner_user_id IS NOT NULL
	  AND earlier.status IN ('pending', 'processing', 'retry_wait')
	  AND EXISTS (
		SELECT 1 FROM telegram_accounts AS earlier_account
		WHERE earlier_account.id = earlier.account_id
		  AND earlier_account.owner_user_id = earlier.owner_user_id
		  AND earlier_account.status = 'connected'
		  AND earlier_account.deleted_at IS NULL
	  )
)) ORDER BY id LIMIT 1
```

```text
6 <- 0 MULTI-INDEX OR
7 <- 6 INDEX 1
35 <- 7 SEARCH automation_jobs USING INDEX automation_jobs_claim_idx (status=? AND available_at<?)
41 <- 6 INDEX 2
57 <- 41 SEARCH automation_jobs USING INDEX automation_jobs_lease_idx (status=? AND locked_until>? AND locked_until<?)
73 <- 0 CORRELATED SCALAR SUBQUERY 1
78 <- 73 SEARCH owning_account USING INDEX sqlite_autoindex_telegram_accounts_1 (id=?)
96 <- 0 CORRELATED SCALAR SUBQUERY 3
101 <- 96 SEARCH earlier USING INDEX automation_jobs_account_idx (account_id=? AND rowid<?)
141 <- 96 CORRELATED SCALAR SUBQUERY 2
146 <- 141 SEARCH earlier_account USING INDEX sqlite_autoindex_telegram_accounts_1 (id=?)
179 <- 0 USE TEMP B-TREE FOR ORDER BY
```

1 result rows; n=120, p50 23655.62 / p95 35009.12 / p99 47600.54 µs.

## Q-073 category members

```sql
SELECT m.id, m.client_key, m.account_id, m.channel_id, m.peer_type, m.title, m.username,
	m.description, m.avatar_photo_id, m.avatar_available, m.membership_status, m.participants_count,
	m.verified, m.scam, m.fake, m.notices_known,
	m.permission_new, m.permission_edit, m.permission_delete, m.permission_read,
	m.permissions_known,
	m.created_at, m.updated_at, m.last_synced_at FROM managed_channels m JOIN channel_categories cc ON cc.account_id = m.account_id AND cc.channel_id = CAST(m.channel_id AS TEXT) JOIN telegram_accounts a ON a.id = m.account_id WHERE cc.category_id = ? AND a.owner_user_id = ? AND a.deleted_at IS NULL AND a.status <> 'quarantined' ORDER BY m.title, m.id
```

```text
7 <- 0 SEARCH a USING INDEX telegram_accounts_owner_idx (owner_user_id=?)
18 <- 0 SEARCH m USING INDEX managed_channels_account_idx (account_id=?)
24 <- 0 SEARCH cc USING COVERING INDEX sqlite_autoindex_channel_categories_1 (account_id=? AND channel_id=? AND category_id=?)
65 <- 0 USE TEMP B-TREE FOR ORDER BY
```

40 result rows; n=120, p50 299.25 / p95 328.88 / p99 448.54 µs.

## Q-159 global grants

```sql
SELECT permission FROM user_permissions WHERE user_id = ? ORDER BY permission
```

```text
3 <- 0 SEARCH user_permissions USING COVERING INDEX sqlite_autoindex_user_permissions_1 (user_id=?)
```

1 result rows; n=120, p50 9.71 / p95 12.46 / p99 22.08 µs.

## Q-174 publish replay

```sql
SELECT id,user_id,account_id,idempotency_key,request_hash,destination_type,destination_id,status,result,error_code,created_at,updated_at FROM publish_operations WHERE user_id=? AND idempotency_key=? AND account_id IS ?
```

```text
3 <- 0 SEARCH publish_operations USING INDEX publish_operations_account_idx (account_id=?)
```

1 result rows; n=120, p50 115.67 / p95 117.75 / p99 129.38 µs.

## Q-174 proposed expression match

```sql
SELECT id,user_id,account_id,idempotency_key,request_hash,destination_type,destination_id,status,result,error_code,created_at,updated_at FROM publish_operations WHERE user_id=? AND idempotency_key=? AND COALESCE(account_id,'') = ?
```

```text
3 <- 0 SEARCH publish_operations USING INDEX publish_operations_user_account_key_idx (user_id=? AND <expr>=? AND idempotency_key=?)
```

1 result rows; n=120, p50 15.67 / p95 16.50 / p99 18.88 µs.

## Q-213 ingest

```sql
SELECT m.id, COALESCE(a.owner_user_id, 0) FROM managed_channels AS m JOIN telegram_accounts AS a ON a.id = m.account_id WHERE m.account_id = ? AND m.client_key = ? AND m.channel_id = ? AND a.deleted_at IS NULL
```

```text
5 <- 0 SEARCH m USING INDEX sqlite_autoindex_managed_channels_1 (account_id=? AND channel_id=?)
16 <- 0 SEARCH a USING INDEX sqlite_autoindex_telegram_accounts_1 (id=?)
```

1 result rows; n=120, p50 25.25 / p95 25.67 / p99 26.29 µs.

## Q-301 dispatch

```sql
SELECT w.id FROM webhooks w JOIN webhook_sources s ON s.webhook_id = w.id JOIN managed_channels c ON c.id = s.managed_channel_id WHERE s.managed_channel_id = ? AND w.enabled = 1 AND w.account_id IS NOT NULL AND c.account_id IS NOT NULL AND s.account_id = w.account_id AND w.account_id = c.account_id ORDER BY w.id
```

```text
8 <- 0 SEARCH c USING INTEGER PRIMARY KEY (rowid=?)
12 <- 0 SEARCH w USING INDEX webhooks_account_idx (account_id=?)
21 <- 0 SEARCH s USING INDEX sqlite_autoindex_webhook_sources_1 (webhook_id=? AND managed_channel_id=?)
```

1 result rows; n=120, p50 37.54 / p95 42.79 / p99 47.46 µs.

## Q-302 sources

```sql
SELECT managed_channel_id FROM webhook_sources WHERE webhook_id = ? ORDER BY created_at, managed_channel_id
```

```text
4 <- 0 SEARCH webhook_sources USING INDEX sqlite_autoindex_webhook_sources_1 (webhook_id=?)
16 <- 0 USE TEMP B-TREE FOR ORDER BY
```

1 result rows; n=120, p50 11.54 / p95 12.08 / p99 12.38 µs.

## Q-334 destinations

```sql
SELECT d.id, d.workflow_id, d.destination_type, d.client_key, d.channel_id, d.site_id, d.account_id, d.options, d.position, d.enabled FROM workflow_destinations d WHERE d.workflow_id = ? ORDER BY d.position, d.id
```

```text
4 <- 0 SEARCH d USING INDEX workflow_destinations_workflow_idx (workflow_id=?)
```

4 result rows; n=120, p50 31.46 / p95 34.54 / p99 45.71 µs.

## Q-017 experiment: earlier outstanding jobs

```sql
SELECT id, job_type, target_id FROM automation_jobs WHERE ((? = '' OR automation_jobs.account_id = ?) AND
	automation_jobs.account_id IS NOT NULL AND automation_jobs.owner_user_id IS NOT NULL AND
	automation_jobs.paused = 0 AND EXISTS (
		SELECT 1 FROM telegram_accounts AS owning_account
		WHERE owning_account.id = automation_jobs.account_id
		  AND owning_account.owner_user_id = automation_jobs.owner_user_id
		  AND owning_account.status = 'connected'
		  AND owning_account.deleted_at IS NULL
	) AND (
	(status IN ('pending', 'retry_wait') AND available_at <= ?)
	OR (status = 'processing' AND locked_until IS NOT NULL AND locked_until <= ?)
) AND NOT EXISTS (
	SELECT 1 FROM automation_jobs AS earlier
	WHERE earlier.job_type = automation_jobs.job_type
	  AND earlier.target_id = automation_jobs.target_id
	  AND earlier.account_id = automation_jobs.account_id
	  AND earlier.owner_user_id = automation_jobs.owner_user_id
	  AND earlier.id < automation_jobs.id
	  AND earlier.paused = 0
	  AND earlier.account_id IS NOT NULL
	  AND earlier.owner_user_id IS NOT NULL
	  AND earlier.status IN ('pending', 'processing', 'retry_wait')
	  AND EXISTS (
		SELECT 1 FROM telegram_accounts AS earlier_account
		WHERE earlier_account.id = earlier.account_id
		  AND earlier_account.owner_user_id = earlier.owner_user_id
		  AND earlier_account.status = 'connected'
		  AND earlier_account.deleted_at IS NULL
	  )
)) ORDER BY id LIMIT 1
```

```text
6 <- 0 MULTI-INDEX OR
7 <- 6 INDEX 1
35 <- 7 SEARCH automation_jobs USING INDEX automation_jobs_claim_idx (status=? AND available_at<?)
41 <- 6 INDEX 2
57 <- 41 SEARCH automation_jobs USING INDEX automation_jobs_lease_idx (status=? AND locked_until>? AND locked_until<?)
73 <- 0 CORRELATED SCALAR SUBQUERY 1
78 <- 73 SEARCH owning_account USING INDEX sqlite_autoindex_telegram_accounts_1 (id=?)
96 <- 0 CORRELATED SCALAR SUBQUERY 3
101 <- 96 SEARCH earlier USING INDEX bench_earlier (account_id=? AND owner_user_id=? AND job_type=? AND target_id=? AND id<?)
119 <- 96 CORRELATED SCALAR SUBQUERY 2
124 <- 119 SEARCH earlier_account USING INDEX sqlite_autoindex_telegram_accounts_1 (id=?)
157 <- 0 USE TEMP B-TREE FOR ORDER BY
```

1 result rows; n=120, p50 463.00 / p95 491.46 / p99 538.25 µs.

All baseline indexes: 21168128 bytes (dbstat).

Pool 1: p50 105.04 / p95 619.12 / p99 1252.17 µs; writes p50 299.71 / p95 1210.04 / p99 5487.42 µs; 0 busy; 36849 SQL ops/s; WAL 3720392 bytes; passive checkpoint 434.834µs (903/903 pages, busy flag 0).

Pool 2: p50 81.67 / p95 767.00 / p99 1528.71 µs; writes p50 337.71 / p95 3542.79 / p99 6947.38 µs; 0 busy; 33192 SQL ops/s; WAL 3637992 bytes; passive checkpoint 469.959µs (883/883 pages, busy flag 0).

Pool 4: p50 28.62 / p95 443.88 / p99 1349.29 µs; writes p50 246.79 / p95 8668.00 / p99 19361.00 µs; 0 busy; 23515 SQL ops/s; WAL 3699792 bytes; passive checkpoint 374.25µs (898/898 pages, busy flag 0).

Pool 8: p50 6.71 / p95 137.67 / p99 1158.75 µs; writes p50 137.58 / p95 3686.62 / p99 77835.79 µs; 0 busy; 14818 SQL ops/s; WAL 3712152 bytes; passive checkpoint 501.833µs (901/901 pages, busy flag 0).

Checkpointed dataset: 39972864 bytes.
