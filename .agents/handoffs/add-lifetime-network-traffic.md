---
task_id: add-lifetime-network-traffic
title: Add durable lifetime network traffic totals to hardware statistics
status: AWAITING_APPROVAL
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: not_requested
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Add durable lifetime network traffic totals to hardware statistics

## A. Metadata

See frontmatter. This task adds cumulative RX/TX totals to the existing hardware
collector and `/current` response, plus a compact UI section. It must not alter
the existing chart layouts, historical-range behavior, live refresh, or network
rate charts.

## B. Requirements

### Problem

The current Linux hardware source reads `/proc/net/dev`, aggregates non-loopback
RX/TX counters, and derives rates from an in-memory baseline. The existing
background `HardwareCollector` persists those rates in retained historical
samples, but does not persist raw counters or lifetime totals. Migration 29 is
the current latest schema and contains only rate columns in
`hardware_resource_samples`; pruning removes those samples. The current
hardware API reads the live source and has no durable lifetime traffic values.

### Desired behavior

- Use the existing hardware collector and current network scope; add no runner,
  endpoint, service, or dependency.
- Persist per-interface counter baselines and cumulative RX/TX totals
  transactionally in SQLite, separately from retention-pruned chart samples.
- Display totals, combined traffic, tracking start, and last update in the
  existing `/current` response and UI.
- Begin at the first valid baseline after the feature is enabled. Existing
  historical rate samples are not raw counters and are retention-bounded, so
  they cannot support a precise, defensible lifetime backfill.
- Do not count a newly observed interface's preexisting counters. Remove stale
  interface baselines when interfaces disappear; re-baseline on interface,
  namespace, boot identity changes, or counter reset without adding an
  unobservable delta.
- A restart must reload baselines and preserve totals. Missing measurements and
  untracked state must not be presented as fabricated traffic.
- Retain `stats.view_hardware` authorization. Current polling already runs every
  five seconds; use it to refresh these cards without another query or a
  historical-range dependency.
- Use shared `StatMetricCard`, current network colors, suitable Lucide icons,
  responsive three-card layout, and the existing byte formatter.

### Acceptance criteria

- [ ] Total RX, TX, and combined byte totals plus tracking start/update are
      shown in the existing current response and hardware page.
- [ ] Cards update via existing live polling, not historical-range changes.
- [ ] Collector snapshots update durable totals atomically; history pruning
      does not affect them.
- [ ] Totals and per-interface last counters survive database/service restart.
- [ ] Initial/new interfaces, interface removal/reappearance, counter resets,
      boot/network-namespace changes, duplicate/concurrent samples and numeric
      overflow cannot create negative or duplicate totals.
- [ ] Existing historical network rates and all unrelated chart/UI behavior
      remain unchanged.
- [ ] No historical totals are fabricated from rate samples.
- [ ] Current API/OpenAPI contract and focused tests cover the additive fields.

### Out of scope

- Host-wide traffic or traffic outside the daemon's existing network namespace.
- Reconstructing exact lifetime bytes from historical rates.
- Changing hardware charts, historical ranges, retention, refresh interval, or
  raw-sample API.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/telemetry/hardware.go` | `HardwareReading` and existing background collector; `Collect` reads once and persists one `HardwareResourceSample`. |
| `internal/telemetry/hardware_linux.go` | Reads `/proc/net/dev`, skips `lo`, currently aggregates counters and keeps only in-memory rate baselines. |
| `internal/channelstore/hardware_resources.go` | Persists and prunes retained resource samples; no cumulative state exists. |
| `internal/channelstore/migrate.go` | Migration 29 adds RX/TX rate columns; add a forward-only migration 30. |
| `internal/gateway/stats_hardware.go` | Protected `/current` handler reads live hardware source and serializes `hardwarePoint`; this is the no-new-endpoint integration seam. |
| `internal/gateway/stats_hardware_expanded_test.go` | Current hardware response, permission and network-rate integration tests. |
| `docs/openapi.yaml`, `docs/operational_stats_openapi_test.go` | Standalone current-response contract and network documentation tests. |
| `web/apps/web/app/lib/types.ts` | `HardwareResourcePoint` / current dashboard DTOs. |
| `web/apps/web/app/routes/_panel/stats.tsx` | `HardwareSummary` polls `/current` every five seconds; the page already imports `StatMetricCard` and has current network colors and byte formatter. |
| `web/apps/web/app/components/stat-metric-card.tsx` | Shared dashboard metric card; no duplicate component is needed. |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | SSR behavior tests for the hardware dashboard. |

### Symbols and contracts

- `HardwareCollector.Collect(ctx)` → `HardwareSource.Read(ctx)` →
  `RecordHardwareResourceSample(ctx, sample)` is the existing collection path.
- `SystemHardwareSource.networkRates(now)` currently holds aggregated
  `networkCounters` and a clock baseline only in memory; it does not expose
  interface identities or raw snapshots to persistence.
- `Store.RecordHardwareResourceSample` is an existing upsert; `PruneHardwareResourceSamples`
  deletes rows by time. Lifetime totals must be stored separately and updated in
  the same transaction as the collector observation.
- `/api/v1/local/stats/hardware/current` is protected before reading and returns
  `data.current`; `/current` currently reads the live source and does not persist.
- `HardwareSummary.readCurrent` polls that route every five seconds and stores
  its response in `live`; historical state is separate.
- `StatMetricCard` supports icon, description, value and styling props. Existing
  shared `formatBytes` renders B through TB in localized units.

### Dependencies and call paths

- `runtime` → existing `HardwareCollector` → Linux source → sample persistence.
  Extend this path with per-interface snapshots; do not start another collector.
- Protected current request → live `HardwareSource.Read` + durable totals reader
  on the existing channelstore → current DTO → five-second UI polling →
  three `StatMetricCard`s between live and historical sections.
- Historical `hardware_resource_samples` remain retention-bound and continue
  to drive rate charts only.

### Graphify findings

- `graph_stats` reports 12,408 nodes, 57,031 edges and 32 communities (92%
  extracted). Targeted queries did not resolve the current hardware collector
  path; they returned unrelated nodes.
- The graph cannot be confirmed aligned with the baseline: the current hardware
  source, gateway, store and frontend files are untracked in this worktree.
  Source reads and existing tests are the evidence for the facts above.

### Constraints that apply

- Prepare workflow is mandatory: tests and handoff only, then stop. No
  production implementation without explicit approval naming this handoff.
- Preserve the existing user-owned dirty/untracked tree. Current related files
  including `migrate.go`, hardware collector/source/store/API, OpenAPI and Stats
  page are already modified or untracked.
- Use behavior-first tests. Schema changes use a new migration; current route
  response changes update standalone OpenAPI and contract tests.
- Do not let live reads write collector totals. Do not change existing
  permissions, charts, historical state or network-rate semantics.

### Unknowns / risks

- Exact historical lifetime traffic is unavailable: stored history contains
  derived aggregate B/s samples, is sampled, and is pruned. The truthful start
  is the first valid baseline after activation, not database creation or
  inferred prior traffic.
- Linux provides the process network namespace counters. Identify interface
  incarnations (name plus ifindex), namespace and boot identity so a replaced
  interface or reboot does not appear as a valid continuation. On an
  unobservable reset or collection gap, preserve existing totals and skip the
  unknowable interval.
- Signed SQLite INTEGER is the available exact integer storage. Reject or
  safely refuse additions that exceed `int64` rather than wrapping. A combined
  RX+TX value can also overflow and must not become negative.
- `network namespace inode`, boot ID, and per-interface ifindex need a
  null-safe source contract on unsupported platforms. Do not invent values
  there.
- No authenticated browser or live-container viewport verification is available
  in this preparation session.

## D. Implementation plan

1. **`internal/telemetry/hardware_linux.go` and `hardware.go`** — retain the
   existing rate path, but also expose one immutable non-loopback interface
   snapshot per collector read, including name, ifindex, RX/TX counters,
   network-namespace identity and OS boot ID. The Collector forwards it with the
   same historical sample; it must not create another runner or let live reads
   mutate persistent totals.
2. **`internal/channelstore/migrate.go`, `hardware_resources.go`** — add
   migration 30 for durable aggregate state and per-interface baselines, outside
   the retention-pruned sample table. In one SQLite write transaction, compare
   each interface to its stored baseline, add only valid positive deltas, update
   baselines and the latest observation timestamp, and persist the sample.
   First/new interfaces baseline without counting their preexisting bytes;
   absent interfaces are removed; counter decreases or namespace/boot changes
   rebaseline without a guessed delta. Guard `int64` overflow. Make repeated or
   concurrent observations idempotent/serialized. Add a store reader that returns
   nullable totals before the first valid baseline and `tracking_started_at` /
   `updated_at` afterward.
3. **`internal/gateway/stats_hardware.go`** — extend only the current response
   (same protected `/current` endpoint) with `total_rx_bytes`, `total_tx_bytes`,
   `total_traffic_bytes`, `tracking_started_at`, and `updated_at`. Compute
   combined bytes with overflow protection; do not read totals from the selected
   history range or write from a request.
4. **`docs/openapi.yaml`, `docs/operational_stats_openapi_test.go`** — document
   the current DTO fields, first-valid-baseline start, namespace scope,
   unavailable/reset gaps and no-backfill/retention-independent lifetime
   semantics. Add a structural response-schema contract test.
5. **`web/apps/web/app/lib/types.ts`, `stats.tsx`** — type the additive current
   fields and add one section between live and historical resources. Render
   exactly three responsive cards with the shared `StatMetricCard`, Lucide
   Download/Upload/network icons, existing purple/teal network colors,
   `formatBytes`, and the tracking start/update description. Consume only the
   existing `live` value so five-second polling updates cards and the history
   selector cannot change them. Keep all charts, tables and other sections
   untouched.
6. **Focused tests and validation** — cover counter parsing, collector snapshot
   forwarding, persistent/reopened totals, retention independence, interface
   add/remove/replacement, reset, reboot/namespace change, idempotency and
   concurrency, missing/overflow behavior, protected current API/OpenAPI, and
   responsive SSR card output. Then run targeted suites, typecheck/build, Go
   static checks, OpenAPI contracts and broad regression. Do not claim browser
   visual testing unless an actual browser viewport is available.

### Must not change

- Existing chart colors/layouts, time-range controls, historical data, five-second
  refresh behavior, rate charts or chart APIs.
- Existing permission checks or the read-only nature of `/current`.
- Existing migration 29 or pruning semantics for `hardware_resource_samples`.
- Existing network scope or aggregation contract; no new collector, endpoint,
  dependency, mock data, or embedded-panel regeneration that could overwrite
  dirty generated work.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/telemetry/hardware_linux_test.go` | `TestParseNetworkDeviceInterfaceCountersKeepsNonLoopbackInterfacesSeparate` | Preserve interface identity/counters and exclude loopback. | BLOCKED before assertion by missing collector snapshot API in another package test. | `go test ./internal/telemetry -run TestParseNetworkDeviceInterfaceCountersKeepsNonLoopbackInterfacesSeparate -count=1` |
| `internal/telemetry/hardware_test.go` | `TestHardwareCollectorPersistsNetworkCounterSnapshotThroughExistingCycle` | Forward raw interface counters through existing collector. | FAIL (new fields/types absent at baseline compile) | `go test ./internal/telemetry -run TestHardwareCollectorPersistsNetworkCounterSnapshotThroughExistingCycle -count=1` |
| `internal/channelstore/hardware_network_traffic_test.go` | `TestHardwareNetworkTrafficTotalsPersistAcrossRestartAndRetention` | Exact deltas, restart, reset, new interface, retention independence, duplicate idempotency. | FAIL (new storage contract absent at baseline compile) | `go test ./internal/channelstore -run TestHardwareNetworkTraffic -count=1` |
| `internal/channelstore/hardware_network_traffic_test.go` | `TestHardwareNetworkTrafficRebaselinesAfterScopeAndInterfaceChanges` | Boot/network namespace rebaseline without losing totals. | FAIL (new storage contract absent at baseline compile) | `go test ./internal/channelstore -run TestHardwareNetworkTrafficRebaselinesAfterScopeAndInterfaceChanges -count=1` |
| `internal/channelstore/hardware_network_traffic_test.go` | `TestHardwareNetworkTrafficConcurrentDuplicateSamplesAreCountedOnce` | Concurrent duplicate collector observations do not double count. | FAIL (new storage contract absent at baseline compile) | `go test ./internal/channelstore -run TestHardwareNetworkTrafficConcurrentDuplicateSamplesAreCountedOnce -count=1` |
| `internal/gateway/stats_hardware_expanded_test.go` | `TestHardwareCurrentIncludesPersistentLifetimeNetworkTraffic` | Current API uses durable totals independent of range and pruned history. | FAIL (new snapshot/store contracts absent at baseline compile) | `go test ./internal/gateway -run TestHardwareCurrentIncludesPersistentLifetimeNetworkTraffic -count=1` |
| `docs/operational_stats_openapi_test.go` | `TestHardwareCurrentOpenAPIDocumentsLifetimeNetworkTotals` | Current response schema declares all lifetime fields and semantics. | FAIL (missing OpenAPI fields/schema) | `go test ./docs -run TestHardwareCurrentOpenAPIDocumentsLifetimeNetworkTotals -count=1` |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | `hardware live dashboard shows lifetime network totals independent of history` | Three cards show RX/TX/total, formatted values and start time. | FAIL (248 pass, new assertion fails on missing section) | `node scripts/test-panel.mjs` in `web/apps/web` |

## F. Red-phase evidence

- `go test ./internal/channelstore -run TestHardwareNetworkTraffic -count=1`
  exits 1 during compilation: `HardwareNetworkTraffic` and the exact contract
  types (`NetworkCounterSnapshot`, `NetworkInterfaceCounter`,
  `NetworkTrafficTotals`) do not exist; `HardwareResourceSample.NetworkCounters`
  is absent. These are the explicit new store contracts in §D.
- `go test ./internal/telemetry -run TestHardwareCollectorPersistsNetworkCounterSnapshotThroughExistingCycle -count=1`
  exits 1 during compilation because `HardwareReading` and
  `HardwareResourceSample` do not yet carry the explicit counter snapshot and
  snapshot types are absent.
- `go test ./internal/telemetry -run TestParseNetworkDeviceInterfaceCountersKeepsNonLoopbackInterfacesSeparate -count=1`
  also stops during package compilation on those missing collector snapshot
  fields in `hardware_test.go`; the parser assertion itself has not executed.
- `go test ./internal/gateway -run TestHardwareCurrentIncludesPersistentLifetimeNetworkTraffic -count=1`
  exits 1 during compilation on those same missing network snapshot contracts.
- `go test ./docs -run TestHardwareCurrentOpenAPIDocumentsLifetimeNetworkTotals -count=1`
  compiles and exits 1 on missing lifetime RX/TX/combined fields, tracking start,
  retention semantics, and the `HardwareCurrentResourcePoint` schema properties.
- `node scripts/test-panel.mjs` runs 249 tests: 248 pass and the new test fails
  because “مصرف کل ترافیک شبکه” and its cards are not rendered. This is a
  genuine missing user-visible behavior, not an environment failure.
- No production code, schema, API or frontend implementation was changed for
  this preparation. Changes for this task are behavior tests, this handoff, and
  the required state/log preparation notes.

## G. Implementation instructions

1. Verify the user explicitly approved
   `.agents/handoffs/add-lifetime-network-traffic.md`; otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file,
   `.agents/skills/tdd-go/SKILL.md`, and `.agents/skills/api-documentation/SKILL.md`.
3. Confirm the baseline commit exists and preserve all current dirty/untracked
   work. Rerun §F and compare the recorded Red.
4. Implement §D in order. Keep all cumulative accounting in the existing
   collector/store path and keep API reads read-only.
5. Run §H, record actual outcomes in §I/§J, and update state/log memory.

## H. Validation

- Targeted Go: the named telemetry, channelstore, gateway and docs tests above;
  `go test ./internal/telemetry ./internal/channelstore ./internal/gateway -run 'Hardware|Network' -count=1`.
- Frontend: `node scripts/test-panel.mjs`, `npm run typecheck` and `npm run build`
  in `web/apps/web`; `npm run typecheck` in `web/packages/ui`.
- Contract: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs|Hardware' -count=1`.
- Static/regression: `go vet ./...`, `go build ./...`, `go test ./... -count=1`,
  scoped gofmt/Prettier, and `git diff --check`.
- Browser sizes: verify mobile/tablet/desktop only if a real browser is available;
  otherwise report visual verification as unverified.
- Done only when the focused behavior and regression checks pass and the results
  are recorded honestly; dirty-tree baseline failures are not assumed unrelated.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [ ] Approved by user
- [ ] Implementation started
- [ ] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Prepared only. The repository is extensively dirty; directly related baseline
files are untracked or modified and were preserved. Exact lifetime traffic cannot
be reconstructed from retained rates, so tracking must truthfully begin at the
first valid counter baseline after activation. No production implementation has
started. The Linux parser test is currently blocked at package compilation by
the new missing snapshot API; it has not yet demonstrated a parser assertion
Red. Awaiting explicit approval naming this handoff.
