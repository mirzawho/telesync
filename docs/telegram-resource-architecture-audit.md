# Telesync Telegram Resource & Architecture Audit

**Scope:** static source audit of the working tree on 2026-11-26. No benchmark, live Telegram session, load test, profile, or implementation change was performed. This report is the only artifact created for this audit.

## 1. Executive Summary

The implementation has two worker lifecycle paths, and that distinction changes the answer:

- **Current account-keyed daemon path:** one separate worker process and one long-lived gotd client per *running, eligible Telegram account*, with a default supervisor budget of **50 live workers**. Accounts beyond that budget are registered but deferred; they do not yet own a running process or Telegram connection. Startup discovers persisted runner accounts, while successful logins add workers dynamically. See `cmd/telesync/runtime.go` (`ListRunnerAccounts`, `accountAuthorized`) and `internal/supervisor/{supervisor.go,lifecycle.go}`.
- **Legacy configured-client path:** one process/client per enabled configured client, without the account worker budget. This compatibility path is eager and unbounded by `MaxWorkers`. See `internal/supervisor/supervisor.go` (`Run`, `superviseAll`) and `internal/runtime/runtime.go` (`RunDaemon`).

Thus, the broad “every configured account is always connected” model is **not accurate for the normal account path**. The accurate model is “up to the worker budget of eligible accounts are continuously supervised; additional eligible accounts wait for a slot.” Running accounts remain connected or reconnecting for their worker lifetime, including while API-idle. Inactive, disabled, removed, or otherwise ineligible accounts do not receive a worker through startup discovery.

The architecture deliberately pays for process isolation and persistent sessions. An idle connection is not one CPU core: source shows blocking lifecycle/network calls, timers, and callbacks, not a Telesync busy-poll loop. However, fixed RAM, process count, file descriptors, sockets and goroutines scale with the number of *running* accounts. At the default budget, that fixed cost is capped at 50 in the account path. Active transfer/automation traffic is likely to dominate CPU and transient memory before idle protocol waiting does.

No source instrumentation or runtime measurements establish per-account RAM/CPU, exact goroutine count, or an account-count failure threshold. The 50-worker default is a configured operational bound, **not evidence that 50 is a measured safe capacity**. Static analysis supports “reasonable architecture for modest deployment; validate before raising the worker budget or using the unbounded legacy path,” not a numerical redesign threshold.

## 2. Current Architecture

The daemon owns the public HTTP API, shared SQLite-backed application state, account registry, and worker supervisor. It does **not** construct Telegram clients. The worker process owns a `worker.Service`, one `gotdclient.Manager`, one gotd `telegram.Client`, and one private Unix RPC socket:

```text
HTTP caller
  -> daemon gateway / shared stores
  -> account-keyed RPC client over that account's Unix socket
  -> one worker process / worker.Service
  -> one gotdclient.Manager / gotd telegram.Client
  -> MTProto network
```

Evidence:

- `internal/runtime/runtime.go`: `RunDaemon`, `RunWorker`, `WorkerManager`; comments explicitly separate daemon from Telegram client ownership.
- `cmd/telesync/runtime.go`: daemon account discovery and worker construction (`runAccountWorkerProcess`, `loadAccountWorker`); workers are launched with `os/exec` by `execLauncher.Start`.
- `internal/supervisor/lifecycle.go`: `RunAccounts`/`Add` supervise account IDs; `internal/supervisor/supervisor.go`: each admitted target runs in a goroutine and launches one process in `attempt`.
- `internal/worker/worker.go`: `Service` is account-bound and its caches are local; `internal/worker/server.go`: worker RPC uses a Unix listener and Go `net/http`.
- `internal/gotdclient/manager.go`: one manager owns one live client generation at a time; all account RPC operations use that live client.

The current main path is not a shared in-process pool of gotd clients. It has account-level process isolation. The shared component is infrastructure (daemon, SQLite, automation socket, configuration/server definition), not an MTProto authorization/session.

## 3. Telegram Client Lifecycle

1. **Daemon startup and config:** `cmd/telesync/runtime.go` opens the daemon store and constructs an account supervisor with its paths and lifecycle settings.
2. **Account discovery:** `store.ListRunnerAccounts(ctx)` returns eligible saved runner accounts. Its SQL predicate requires an active owner, non-deleted account, stored encrypted session and remote identity; statuses `connected`, `disconnected`, `reconnecting`, and `error` are eligible. Each is validated against an enabled configured server/network (`accountRunnerRef`). Valid accounts are registered in the gateway account worker registry, then passed to `RunAccounts`; invalid rows are logged/skipped.
3. **Admission:** `Supervisor.Add` registers an account and takes a worker slot if available. The default is `DefaultMaxWorkers = 50` (`internal/supervisor/supervisor.go`); no slot means `PhaseDeferred`, and the account waits. A successful account login adds its runner dynamically in `accountAuthorized` / `accountRunnerRegistry.addRunner`.
4. **Worker process and storage:** `execLauncher.Start` starts the same executable in worker mode. `loadAccountWorker` opens the shared DB briefly to read account data and retrieve/update the current sealed session; it constructs an account-specific `AccountBox`, peer cache and `profile.Spec`.
5. **Session restore/auth:** gotd `Client.Run` loads the session through `session.Storage`. `sessionstore.AccountBox` decrypts an account-scoped sealed file in memory; if missing, startup restores from the account record. `Manager.refreshAccount` calls `Self`, verifies the stored remote identity, then marks the account ready/authorized. Authentication is restored, not interactively repeated, for existing valid sessions.
6. **Connection and updates:** `Manager.Start` spawns the manager lifecycle; `supervise` makes a client generation and `client.Run` owns connection establishment/reconnect. The manager's watchdog may cancel/rebuild a generation that stays disconnected past its reconnect interval. gotd's own reconnection occurs inside the library. A generation installs gotd's no-op update handler unless automation is enabled. With automation enabled, `startUpdates` starts `updates.Manager.Run` after identity verification; new channel-message updates are normalized and synchronously handed to the daemon bridge for durable ingest.
7. **API operations:** gateway selects the account RPC client, which calls the account's worker socket. The worker checks authorization, then invokes that manager's current gotd API. It does not create a client per request.
8. **Shutdown:** daemon stops accepting HTTP work, cancels supervisor contexts, and workers shut down their RPC server and manager context. `Manager.Wait` allows gotd to finish the session write before process exit; supervisor interrupts and eventually kills an unresponsive child.

The current path therefore starts clients **eagerly for eligible accounts admitted by the supervisor**, not lazily on the first request. A persisted `disconnected` status is still runner-eligible and is reconnected at startup; “inactive” here means an account excluded from runner eligibility, not simply one with no recent API traffic. It does not start a worker merely because any account row exists if that row has an inactive owner, is deleted, authentication-required, ownerless/quarantined, lacks a valid saved session, is invalid against config, or is otherwise excluded from runner discovery. Eligible accounts beyond the slot budget are deferred. On the legacy path, every enabled configured client is supervised eagerly and unbudgeted.

## 4. Per-Account Resource Model

```text
Global daemon:
  HTTP listener + request goroutines
  one shared SQLite database handle (MaxOpenConns=1)
  supervisor / account registry / automation runner
  one shared automation Unix socket

Per running account (account path):
  one OS worker process
  one worker HTTP server + Unix socket
  one Manager and one active gotd Client generation
  one account session identity and one account peer cache
  client networking, reconnect/update machinery supplied by gotd
  optional gotd update manager + automation bridge calls
  bounded worker caches and synchronization state

Per request/transfer:
  HTTP and RPC handler work; Telegram request/response objects
  transfer buffers/chunks; concurrency depends on simultaneous callers
```

`worker.Service` retains a dialog snapshot and per-channel pagination cursors. `MaxCachedChannels=64` bounds the pagination cache; dialog snapshots expire (default one minute). `peerstore.Store` caps remembered peers at 2,000 per account. `Manager` keeps a custom-emoji document cache (expiration is used; size bound is not established here). Session and peer state are also persisted per account. These independent objects and caches imply approximately linear fixed-memory growth in **running account count**, but their byte sizes have not been measured.

Channel count can increase transient dialog/history responses and persistent peer cache only up to the configured peer cap. Traffic and concurrency drive message DTOs, update batches, serialization, and transfer buffers. Media download is streamed in 512 KiB protocol parts (`internal/gotdclient/download.go`); avatar/custom-emoji paths can buffer small files up to 32 MiB. Sending transfers media through RPC and gotd's uploader; configured send size is capped at 32 MiB (`internal/appconfig/send.go`). Actual simultaneous peak memory depends on concurrent requests and staging behavior.

## 5. CPU Analysis

No evidence of a Telesync busy loop was found in the manager/supervisor lifecycle. `Manager.supervise` blocks on a client-run completion channel, a timer, or context cancellation. `watchFirstConnect`, `waitReady`, and supervisor retry/probe paths use timers/tickers and blocking `select`s. `worker.Serve` blocks in `net/http`; no per-account application polling loop is visible.

Idle clients can still incur protocol work: connection maintenance, incoming update processing, and possible heartbeat/ping activity are within gotd/MTProto behavior, not a Telesync spin loop. `internal/gotdclient/manager.go` installs a no-op update handler by default; with automation enabled, gotd updates are processed and channel messages sent through the daemon bridge. The exact heartbeat frequency and idle CPU are not proven by Telesync source alone and were not measured.

Under active load, likely CPU sources are MTProto serialization/encryption, update/message normalization, JSON/RPC encoding, API authorization and SQLite operations, and media encode/decode or encryption in the library. `Manager` has mutexes around state, not a global lock around every API invocation. Operations are not intentionally serialized at the service boundary; concurrent HTTP/RPC calls may invoke the same gotd client concurrently, with gotd providing its own transport/request synchronization. A hot account can therefore have higher CPU than an idle one.

## 6. Memory Analysis

Fixed memory is expected to grow with the number of active worker processes and client instances. In the account path the normal maximum is bounded by the worker budget, while deferred-account bookkeeping still grows with registered account count in the daemon. Separate process heaps duplicate Go runtime and worker/library state; that is a deliberate isolation cost.

Per-account retained state evidenced in source:

- gotd client, API, connection/session state and manager synchronization (`internal/gotdclient/manager.go`);
- worker dialog snapshot, cursor map, bounded cache ordering (`internal/worker/worker.go`);
- peer cache map/order (up to 2,000 entries; `internal/peerstore/store.go`);
- custom emoji cache (`Manager.emojiDocs`, `emojiExpires`);
- optional update manager and account-scoped update state interaction;
- account box and session bytes while loading/storing (not necessarily held as a permanent whole session buffer by Telesync);
- Go runtime, goroutine stacks, HTTP server and socket state per worker process.

The source establishes some bounded maps and transfer chunks, not total heap size. Dialog snapshots are time-limited and bounded by pagination pages (`dialogsPageSize=100`, `maxDialogPages=50`). Message history is fetched per page and messages are not persisted by the channel store. Message-media downloads stream one part at a time. No obvious retained media-byte cache or unbounded message history map was identified in the audited paths. Long-lived leaks cannot be ruled out without heap/goroutine profiles and library inspection.

**Model:** `base daemon + account count × (worker runtime + client + bounded caches + socket/session state) + active transfer concurrency × transient working set`. Linear fixed-cost growth is the safe expectation; slope and dominant structures require measurement.

## 7. Goroutine & Concurrency Analysis

Exact goroutines per account cannot be statically derived because gotd and Go's HTTP server create internal goroutines based on runtime activity/connections. Telesync explicitly starts:

- supervisor goroutine per registered account (`Supervisor.Add`), including deferred waiters;
- a `Process.Wait` goroutine for every launched child (`newProcHandle`);
- in each worker, manager first-connect timer goroutine and manager supervisor goroutine; the manager supervisor starts a client generation goroutine;
- an update-manager goroutine per active client generation when automation is enabled;
- worker HTTP server goroutine; HTTP request-serving goroutines are activity-dependent;
- reconnect refresh goroutines on gotd connection-ready callbacks.

Some lifetimes are explicit: account supervisor goroutines terminate on cancellation/removal; worker manager goroutines are context-tied; gotd `Run` blocks until cancellation; update manager receives the generation context. A reconnect generation is joined/cancelled before or during replacement, but `waitWithin` can time out after five seconds and the supervisor logs that it is starting another generation anyway. This creates a potential overlapping-generation/session-file race under a badly stuck old generation; whether the old library goroutines eventually terminate needs runtime verification. No leak has been demonstrated.

At high account counts, goroutine count scales with running workers and registered waiters. At default account budget, active client/process goroutines are capped by 50; deferred accounts still have supervisor waiter goroutines. Legacy configured-client mode starts one supervisor goroutine per enabled config and has no worker cap. API request goroutines and media transfer goroutines scale with concurrent activity, not configured accounts alone.

## 8. Network / MTProto Connection Analysis

Telesync creates one gotd `telegram.Client` per worker generation and never re-dials per API request. That means at least one live MTProto connection path per connected active account; the number of actual sockets/connections can differ because gotd can connect to DCs or transfer paths as required. No Telesync-defined connection pool shared across accounts was found.

The library is `github.com/gotd/td` v0.162.0 (`go.mod`). It owns protocol-level connection management, reconnecting, request dispatch and encryption. Telesync wraps `Client.Run`, supplies session/profile options and may rebuild a persistently disconnected client. It does not establish from source the exact number of sockets per client at idle or during media transfer. CDN support is explicitly disabled in media fetches to preserve configured endpoint isolation (`download.go`).

Independent Telegram authorizations have independent auth keys/session data and update state. Sharing one authorized client across different Telegram identities would not be a meaningful account pool: it would change which identity makes requests and would conflate session/update state. Multiple logical workers may use the same server definition/configuration, but each needs its own account authorization and state. A transport-level library optimization within a single account is distinct from cross-account client pooling.

## 9. Session & Database Analysis

Each account has separate session data. Account session files are sealed account-scoped boxes (`sessionstore.AccountBox`), with account/network metadata and encryption AAD; the worker's gotd session storage loads plaintext only in memory and seals on store. Session write is atomic and permission-restricted via `sessionstore.Store`. On shutdown, gotd's session write is awaited before worker exit.

Startup DB work is not one permanent DB connection per worker: `loadAccountWorker` opens `channels.db`, loads the runner account and session, updates SQLite with the worker's current session when applicable, then closes that `Store`. The daemon itself owns the long-lived shared `channelstore.Store`, whose `sql.DB` has `SetMaxOpenConns(1)` and WAL mode. Workers do not hold a database handle; automation persistence and ingest cross a shared Unix socket back to the daemon.

This creates serialized SQLite access in the daemon. Under many account updates or simultaneous account startup/session refresh, the single connection can queue DB writes. SQLite's busy timeout is 5 seconds. This is a potential bottleneck for update-heavy workloads and startup bursts, but it may remain insignificant at low event rates. Per-account state is separated by keys; actual database pressure requires update-volume benchmarks.

## 10. API Execution Paths

### Reading channels

`GET /api/v1/telegram/accounts/{id}/channels` (current account API) -> gateway auth/account resolution and account-specific worker registry -> RPC over the worker's Unix socket -> `worker.Service` -> `Manager.Dialogs` -> gotd `messages.getDialogs` pagination -> worker snapshot/cache -> response DTO. There is no client creation per request. The account worker must already be running and connected; early requests wait briefly for initial readiness, otherwise report not connected.

### Reading messages

Gateway -> worker RPC `Messages`/`Message` -> service resolves a channel from its dialog snapshot or performs a live Telegram fetch -> `Manager.History` / `Message` -> gotd request -> normalized page. History is paginated by requested cursor/limit, not accumulated into an unbounded local store. Concurrent calls are not serialized by a worker-wide operation lock in the reviewed interface/service path.

### Publishing messages and media

The publishing service resolves the source and destination account workers via registry. Source reads/media use the source account's client; destination send uses its own client (`internal/automation/publishing` and `internal/gotdclient/send.go`). Media downloads can be streamed in chunks; the send API/staging path enforces size caps and uploads via gotd uploader. Each side requires its own already-running account worker. Long media calls occupy request/job workers and use transient buffers; the system is not creating clients just for the transfer. If source and destination are the same account, it still traverses that same worker; otherwise there are two isolated clients.

HTTP server handlers and worker RPC can serve concurrent requests. Telegram operations are not globally serialized by Telesync; per-account request safety and ordering are largely delegated to gotd. Automation queue concurrency is separately configured, and webhook/AI delivery concurrency is bounded in their respective services.

## 11. Idle vs Active Account Cost

**Idle but running:** persistent worker process, Unix socket/server, gotd client/session state, network connection, goroutines, timers and bounded caches. No evidence of meaningful CPU busy-polling. Expected idle CPU is low but nonzero and runtime-dependent; RAM, process slots and connections are persistent.

**Not runner-eligible:** no worker/client/network connection for the account. The account may have a DB row and sealed session on disk. A `disconnected` account is still eligible and is reconnected; authentication-required/disabled/removed/inactive-owner accounts are not. At capacity, deferred eligible records consume daemon bookkeeping/waiter goroutines but not Telegram workers/connections.

**Active:** adds request/update CPU, serialization, database writes (if automation), and transient request/media working sets. CPU and traffic scale with account activity and concurrency. Busy accounts may hit Telegram rate/flood limits before local CPU on modest traffic; this is workload-specific.

## 12. Scalability Analysis

These classifications refer to source-derived architectural shape, not measured capacity. “Active” assumes the same number of registered eligible accounts, but only the first 50 account workers run by default; raising the budget changes that bound. Legacy mode has no such cap.

### 1 account

One worker process, one persistent client/session and socket. Fixed cost is negligible at deployment scale; active media/update work depends on usage. Startup/reconnect is straightforward.

### 10 accounts

Ten account workers can run concurrently under the default budget. Idle fixed cost is low-to-moderate overall and broadly linear. File descriptors and SQLite load are unlikely to be limiting solely from this count, but no measurements establish that.

### 50 accounts

Exactly the default account worker budget can be occupied. Fifty independent processes/connections and client runtimes are a meaningful operational footprint; still no evidence of idle CPU pathology. Reconnect/startup bursts and aggregate RAM/socket limits merit measurement. Active update traffic serializes through daemon SQLite.

### 100 accounts

At default budget, up to 50 run and the remainder are deferred. Resource usage does not become 100 live Telegram clients by default, but availability/latency is capacity-limited: deferred accounts cannot serve Telegram calls until a slot is available. Startup eligibility and slot scheduling matter. Increasing budget to activate all 100 makes process/RAM/socket costs linear.

### 500 accounts

At default budget, only 50 can be live; the other 450 remain deferred and are architecture/availability-limited rather than connection-heavy. There is a supervisor waiter/record per account. If configured to run all, hundreds of OS processes, clients, sockets and gotd state are likely operationally problematic absent evidence of sufficient host resources. Bulk restart/startup could overload CPU, disk/session loading, DB and backend capacity.

### 1000 accounts

At default budget, 950 eligible accounts wait; the runtime is not a 1,000-live-client deployment, but the product becomes heavily constrained by worker slots and queue/waiter state. If the cap is raised or legacy mode used, a thousand isolated processes and client runtimes should be treated as potentially problematic and architecture-limited until profiled and load-tested. No exact RAM, CPU or safe maximum is claimed.

Across all scales, **idle** connection count is proportional to running workers, while **active** CPU/traffic/update/transfer cost depends on event rates and concurrency. Hundreds reconnecting together create an expensive burst: connection handshakes, auth/session loads, `Self` probes, optional update-state recovery and DB activity. Account worker restart backoff has jitter; manager rebuild intervals and shared backend outages can still synchronize enough work to require observation.

## 13. Bottleneck Ranking

| Rank | Candidate | Evidence and confidence |
|---|---|---|
| High (conditional) | Worker/process budget and deferred availability | Default account worker cap is 50 (`supervisor.go`); beyond it accounts wait. Directly proven design constraint. |
| High (conditional) | RAM/process and connection count when many workers are active | One worker process/client per running account. Linear shape proven; actual per-worker footprint unmeasured. |
| Medium-high (traffic-dependent) | SQLite serialization for automation update ingestion/state | Shared DB with `MaxOpenConns(1)`; worker updates cross one daemon bridge. Queueing under volume is plausible, not measured. |
| Medium (burst-dependent) | Startup/reconnect storms | Per-account process restart and client connection/session probe; backoff/jitter exist, but aggregate impact unmeasured. |
| Medium (concurrency-dependent) | Media transfer memory/network | Chunked streaming helps downloads; sends carry bounded attachment payloads and active transfers consume bandwidth/working memory. |
| Medium (account-volume-dependent) | OS process/file descriptor limits | One worker process/socket and Telegram connection path per running account; OS limits/configuration are deployment-specific. |
| Low while idle | Telesync CPU busy loop | No busy-loop evidence in audited lifecycle. Idle library behavior still requires profiles. |
| Unknown | Exact gotd goroutine/socket count and per-session heap | Library-owned internals; source audit did not derive exact figures or inspect runtime profiles. |
| Workload-dependent | Telegram flood-wait/rate limits | Adapter classifies flood waits; Telegram-side thresholds vary by operation/account and are not established here. |

## 14. Architecture Risks

1. **One process per running account.** Observation: `Supervisor.attempt` launches child and `RunWorker` creates one manager. Evidence: `internal/supervisor/supervisor.go`, `internal/runtime/runtime.go`. Impact: duplicated runtime/heap and operational process count. Important as the live-worker budget rises toward hundreds; currently bounded to 50 on the account path.
2. **Default cap means account availability queueing.** Observation: registered accounts can be deferred indefinitely while slots remain occupied. Evidence: `Options.MaxWorkers`, `acquire`, `PhaseDeferred` and `RunAccounts`. Impact: configured/authenticated does not mean currently connected or API-ready. Becomes material above 50 concurrent eligible accounts unless worker budget is adjusted or lifecycle semantics change.
3. **Legacy path lacks that cap.** Observation: `Run` starts one target per enabled configured client and calls `superviseAll(..., false)`. Evidence: `internal/supervisor/supervisor.go`. Impact: no account-pool safety bound for this compatibility mode. Important if deployments use many configured clients.
4. **Shared serialized DB bridge.** Observation: one daemon DB connection, worker updates use shared automation socket. Evidence: `internal/channelstore/store.go`, `cmd/telesync/runtime.go`. Impact: event bursts can queue; importance depends on update rate.
5. **Reconnect generation overlap possibility.** Observation: watchdog proceeds after a five-second wait timeout, logging that previous generation did not stop. Evidence: `Manager.supervise`. Impact: temporary overlap and concurrent session writes if a generation is stuck. A possible failure mode, not demonstrated.
6. **Session startup I/O multiplies with workers.** Observation: each worker opens/reads its account session and peer state; `loadAccountWorker` may update DB session copy. Impact: mass restart increases disk/crypto/SQLite activity. Relevant during broad outages.
7. **Bounded but duplicated peer state.** Observation: each worker has independent cache up to 2,000 entries. Impact: memory/disk grows with active accounts × populated caches; likely secondary to gotd process state but not measured.

No architecture smell indicating one OS thread or CPU core per client was found. Go goroutines do not imply dedicated OS threads, and idle sockets alone do not imply high CPU.

## 15. Alternative Architectures

### Always Connected

This is the current worker behavior for admitted accounts. Benefits: low request latency, ongoing update reception, straightforward per-account ownership and session consistency. Costs: persistent process/connection/client state; idle RAM and descriptors; account worker capacity is consumed even when unused. The implementation's default account cap bounds this at 50.

### Lazy Activation

Could reduce idle process/connection/RAM if many configured accounts are rarely used. It is technically plausible to restore a persisted authorization session and reconnect on demand, but requires lifecycle serialization, first-request latency, worker admission policy, and decisions about update continuity. Disconnecting loses real-time updates while offline; correctness then depends on Telegram difference/backfill recovery and durable counters, which the current automation machinery already uses for reconnect gaps. It can create reconnect storms and repeated session I/O if many accounts are touched together. Safety and completeness need live tests and rate-limit analysis before treating it as equivalent.

### Active/Inactive Lifecycle

Explicit active state can make the current distinction legible: persisted account/session without worker versus actively supervised account with connection. This could materially reduce resource usage only if inactive accounts are actually disconnected and not admitted. It improves operator control but adds state transitions and must define update-gap behavior, request errors, and restart semantics. It is not currently evidenced as a configurable per-account lifecycle state; current account status and worker admission govern actual activity.

### Pooling

Cross-account pooling is not a meaningful way to share authenticated Telegram clients: authorization keys, session state, identity and update counters are account-specific. Reusing one transport/client for different accounts would violate identity isolation. A pool of worker *slots* exists (default 50), but clients themselves are not interchangeable. Connection reuse within one account is already achieved by the long-lived client.

### Worker Processes

Current design. Benefits: crash/security/resource isolation, private per-account socket and session ownership, restart one account independently. Costs: separate Go runtime/heap, process/sockets, process startup and IPC. Moving multiple accounts into fewer processes can reduce process overhead but weakens crash isolation and introduces in-process tenant scheduling/failure coupling. IPC is local Unix socket and likely not first bottleneck relative to MTProto, but benchmark if consolidating.

### Account Sharding

Multiple daemon/worker groups can distribute CPU/RAM and isolate backend or tenant failure domains. Sharding does not reduce total per-account protocol state or connections; it improves capacity distribution and operations rather than fundamental resource slope. Requires account-to-shard routing, shared/partitioned persistence, and deployment coordination.

## 16. Telegram Protocol Constraints vs Telesync Design Choices

**Protocol/library constraints:** each separately authorized Telegram identity needs its own authorization/session key and account-specific update state. Requests must be made as the selected identity. gotd owns MTProto framing, encryption, connection behavior and request dispatch. These explain independent client/session state; they do not require one OS process per account.

**Telesync choices:** one worker process and one manager/client per active account; long-lived connections; per-account Unix socket, peer cache and sealed session; 50 active account worker default; deferred account admission; daemon-shared SQLite and automation bridge. Process isolation and permanent connectivity are design decisions, not MTProto requirements.

## 17. Profiling & Observability Readiness

No `pprof`, Prometheus exporter, `runtime/metrics`, `expvar`, or production goroutine/heap/GC instrumentation was located in the audited source search. Health/status exposes worker/account state, process ID/start time and last-success/error information; supervisor state includes phase, PID and restart count. Lifecycle logs emit connection transitions and supervisor retries.

This permits operational checks of connected/deferred/failed states and restart behavior, but not reliable per-account CPU, heap, goroutine count, socket count, MTProto request latency, update rate, reconnect duration, or DB queue/latency. Tests cover lifecycle logic and data behavior, not resource load. Production sizing therefore requires representative runtime profiles/load tests; no instrumentation was added in this analysis.

## 18. Findings Proven from Code

- Main account path uses one child worker and one `Manager`/gotd client per admitted account; gateway talks over Unix RPC, not direct gotd.
- Account workers are eagerly restored/supervised at startup when discovered as runner-eligible and enabled; successful login can add a worker dynamically.
- Account path has default maximum 50 running workers; beyond-budget accounts are deferred. This is a source/config default, not a measured capacity.
- Legacy enabled-client supervisor path starts one worker per enabled configured client and does not use the account budget.
- Worker/client stays up for worker lifetime; manager and library reconnect rather than dialing for each API request.
- Sessions and peer caches are account-isolated; message history is fetched live and not persisted.
- Daemon SQLite handle is shared and single-open-connection; workers do not retain independent DB handles.
- Telesync lifecycle loops block on timers, channels or contexts; no idle busy-poll loop identified.
- Media download path uses 512 KiB parts; small-media cap and send size limits are source/config-derived.
- gotd version is v0.162.0 (`go.mod`).
- Graphify's saved graph has 11,333 nodes and zero edges; its query output is therefore not reliable for relationship traversal. The focused query surfaced candidate symbols, but architecture claims in this report were checked against source. Graph stats CLI/tool is unavailable in this environment.
- The working tree had extensive pre-existing modifications/deletions, including `cmd/telesync/runtime.go`, `internal/runtime/runtime.go`, docs and memory files. They were not changed or reverted. Findings describe the current working-tree implementation, not necessarily HEAD.

## 19. Findings Requiring Runtime Measurement

- RAM/heap per running worker and how much is gotd state versus Go runtime/caches.
- Exact goroutine count and OS thread count per account, idle and active.
- Exact number of MTProto TCP sockets per idle account and during upload/download/DC migration.
- Idle CPU and heartbeat/ping overhead under the deployed gotd configuration.
- CPU/heap/GC under many concurrent history reads, updates, uploads and downloads.
- SQLite latency/queueing under update bursts and mass account startup.
- Reconnect storm duration, session flush behavior, overlap/leak risk and backend limits.
- Safe worker budget and whether the 50 default is appropriate for the deployment host.
- Telegram-side rate/flood limits at target traffic and account mix.

All account-scale classifications above are theoretical source-based assessments; no CPU/RAM numbers are measurements.

## 20. Recommendations

These are architecture-level priorities only; they are not implementation instructions.

### P0 — Measure a representative worker budget before increasing concurrency

- **Problem:** fixed process/client costs and active transfer peaks have no local measured slope.
- **Why it matters:** the current 50-worker default is not a benchmark-derived guarantee, and the legacy path is unbounded.
- **Expected benefit:** deployment-specific safe capacity and earlier warning of RAM/FD/CPU limits.
- **Complexity:** moderate operational benchmark/profile work.
- **When necessary:** before raising the account worker cap materially or using hundreds of simultaneously active accounts.
- **Evidence:** one process/client per active account; no pprof/Prometheus resource metrics found.

### P1 — Treat active-account admission and deferred status as capacity policy

- **Problem:** accounts above the slot cap are registered but cannot make Telegram calls until a slot frees.
- **Why it matters:** at 100+ eligible accounts, availability is constrained even though resource use remains capped.
- **Expected benefit:** predictable user-facing behavior and deliberate sizing/priority decisions.
- **Complexity:** low-to-moderate product/operations design; changing lifecycle is out of scope here.
- **When necessary:** once expected simultaneous eligible accounts approach the configured worker budget.
- **Evidence:** `PhaseDeferred`, `MaxWorkers`, `acquire`, `RunAccounts`.

### P1 — Validate reconnect and update-bridge capacity under correlated outages

- **Problem:** many independent clients can reconnect and restore update state together; update persistence is serialized through one DB connection.
- **Why it matters:** the outage recovery burst may be more demanding than idle steady state.
- **Expected benefit:** confidence in restart behavior and durable update processing under peak recovery.
- **Complexity:** moderate load/fault testing.
- **When necessary:** before broad deployments with many connected accounts or high update volume.
- **Evidence:** manager reconnect/watchdog; account process restarts/backoff; single-connection SQLite and shared automation socket.

### P2 — Consider explicit active/inactive policy only if idle-resource measurements justify it

- **Problem:** admitted accounts hold workers/connections when no API traffic exists.
- **Why it matters:** this is the main avoidable fixed cost if a large fraction of accounts are rarely used.
- **Expected benefit:** lower idle process/RAM/socket count if inactive clients can be safely disconnected.
- **Complexity:** high correctness and lifecycle complexity because updates can be missed and reactivation adds latency.
- **When necessary:** only if profiles show idle workers are the actual limiting resource and product tolerates update gaps or robust catch-up.
- **Evidence:** current `Manager.Start` is lifetime-scoped and automation depends on update stream plus durable recovery.

### P3 — Do not pursue cross-account client pooling as a resource shortcut

- **Problem:** pooling is sometimes proposed as if account clients were interchangeable.
- **Why it matters:** separate identities require separate auth/session/update state.
- **Expected benefit:** avoids an unsafe redesign; process consolidation or sharding can be evaluated separately if measured process overhead dominates.
- **Complexity:** low to reject conceptually; any transport-level same-account optimization belongs to gotd/library analysis.
- **When necessary:** not applicable as cross-account client pooling.
- **Evidence:** per-account session box, remote identity verification and account-scoped update manager/state.

## 21. Final Verdict

The primary account architecture is not “one expensive process for every configured account.” It is one isolated process/client per **running eligible account**, bounded by a default 50-worker budget; configured accounts beyond that are deferred. There is also an unbounded compatibility path for enabled configured clients. Idle connected workers consume persistent memory, descriptors, processes and network state, but the audited Telesync code does not imply one core per client or meaningful idle CPU spin. The main current scaling constraints are active worker slots and linear per-worker RAM/process/network overhead; traffic-dependent update/database and media load can dominate once accounts are active.

Questions 1–18: answered explicitly in sections 2–16. The practical answers are: yes, each running account has an independent client; yes, it stays active for its worker lifetime; idle accounts should not be presumed CPU-heavy; memory/goroutines/connections scale with running—not merely configured—accounts; hundreds are deferred by default rather than all connected; simultaneous reconnects can cause bursts; lazy activation may save idle resources but trades update continuity and latency; and cross-account pooling is not technically useful.

```text
Current architecture efficiency:
Good

Idle account scalability:
Acceptable

Active account scalability:
Concerning

Primary limiting resource:
Per-running-account process/client memory and the 50-worker admission budget; under automation traffic, shared serialized SQLite may become limiting.

Is one Telegram client per account currently a real problem?
Depends

Should the architecture be redesigned now?
Only beyond approximately N accounts
```

For the last category, `N` **cannot be established reliably from static analysis**. Measure the deployment before selecting a threshold; 50 is the current default worker budget, not a demonstrated redesign boundary.
