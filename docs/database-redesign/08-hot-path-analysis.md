# Hot paths: joins vs round trips

Counts below are from source for the named phase (SQL data statements, excluding `BEGIN`/`COMMIT`, authorization middleware and external I/O). Latencies are measured p50 on the [same synthetic dataset](13-benchmarks.md), in µs. **New** means an isolated candidate query, not a deployed backend. `NM` = **NOT MEASURED — production-equivalent workload unavailable**; where no candidate was executed this is stated explicitly.

|Hot path|Old query count|New query count|Old join depth|New join depth|Old index|New index|Old plan|New plan|Latency before|Latency after|
|---|---:|---|---|---|---|---|---|---|---:|---|
|Scoped publish **read**, Q-174|1|1 experimental|0|0|account_idx|existing user_account_key_idx|SEARCH account; residual filter|SEARCH user/expression/key|115.67|15.67|
|Queue **selection**, Q-017|1 per try|1 experimental|0 explicit; 3 correlated probes|same|claim/lease + account_idx for earlier|same main indexes + experimental outstanding predecessor index|OR + earlier account/rowid + sort|OR + earlier full equality/ID range + sort|23,655.62|463.00|
|Ingest local/owner resolution, Q-213|1|unmodified|1|same|registration UNIQUE, account PK|same|2 point searches|same|25.25|no candidate run|
|Category → managed rows, Q-073|2 incl. existence|unmodified|2 on list|same|owner, account, bridge PK|same|3 searches + sort|same|299.25 (list only)|pending discovery policy|
|Authorizer load, Q-159|1|unmodified|0|same|global PK|same|covering SEARCH|same|9.71|no candidate run|
|Webhook dispatch, Q-301|1|unmodified|2|same|hook account, registration and bridge PKs|same|3 searches|same|37.54|no candidate run|
|Webhook list sources only|N|target 1 per bounded batch|0|0 planned|subscription PK|reuse proposed|per-parent search + sort|not executed|11.54 per one-source lookup|NM|
|Workflow list targets only|N|target 1 per bounded batch|0|0 planned|workflow_destinations_workflow_idx|reuse proposed|per-parent ordered search|not executed|31.46 per four-destination lookup|NM|
|Scoped channel list resolution only|N|target 1 per bounded batch|0|0 planned|registration UNIQUE|reuse proposed|per-result lookup|not executed|NM|NM|

A single explicit join is not necessarily cheaper than two batched statements. Keep workflow destinations and webhook sources in their own tables: the removable cost is N child queries. Group by parent ID after a bounded sorted fetch; preserve child order and empty slices. Visibility callbacks currently may require scanning every matching config before cutting the page. Batching only the post-pagination subset in that branch would change access or totals.

Job claim is the justified exception to shallow traversal. Both candidate and earlier job are checked for ownership, connected account, pause and lease state. Ordering is per account and target, not merely FIFO over ready rows. Removing either ownership or predecessor checks to improve the plan is a behavior change.
