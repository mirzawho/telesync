---
task_id: refine-hardware-network-dashboard
title: Refine hardware monitoring UX and add network traffic metrics
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Refine hardware monitoring UX and add network traffic metrics

## A. Metadata

See frontmatter. This is a new task, separate from
`.agents/handoffs/redesign-hardware-monitoring-dashboard.md`. The previous
approval does not approve this change.

## B. Requirements

### Problem

The current hardware dashboard is CPU/RAM/Disk-only. Its Linux source does not
read network counters, the collector/store/API cannot retain or expose network
rates, and the UI has both a page-level range control and a hardware-history
range control. The UI also includes a redundant available-memory card and a
raw-samples table. Existing chart palette variables are monochrome.

### Desired behavior

- Hardware historical range is selected only within “منابع در بازه زمانی”.
  The live section is independent; its 5-second polling and manual refresh do
  not change or refetch historical data.
- CPU, RAM, Disk, and Network have fixed, distinct chart colors used
  consistently across live/history charts, labels/indicators, and tooltips in
  light and dark themes.
- Linux network rates are measured from real cumulative `/proc/net/dev`
  counters in the daemon's current network namespace. Aggregate non-loopback
  interfaces once each; calculate bytes/second from monotonic counter/time
  deltas. First readings, counter resets, malformed/unavailable counters, and
  invalid intervals remain null, never fabricated zeroes.
- Live network RX/TX appears in the current summary and five-minute rolling
  chart. Network RX/TX is persisted in the daemon collector's historical samples,
  survives restart in SQLite, is returned in current/history/summary API shapes,
  and is aggregated/downsampled for longer windows.
- Remove the available-memory card and historical sample table from the UI;
  keep raw persisted samples and the API unless implementation proves them
  unused elsewhere.
- Keep use of the existing shadcn/ui Recharts wrapper; add no service or chart
  dependency. Preserve permission checks, null semantics, RTL, other tabs, and
  current APIs except adding documented network fields.

### Acceptance criteria

- [ ] The hardware tab presents only its historical range control; the live
      section is not coupled to it.
- [ ] Network RX/TX current rates are sourced from Linux interface counters;
      unavailable/reset/initial values are null.
- [ ] Network rates are collected in the background, persisted and retained
      across restart, and bounded/downsampled in long historical windows.
- [ ] Live and historical API responses expose RX/TX byte rates and summaries;
      OpenAPI and contract tests match.
- [ ] Live and historical UI show RX/TX with correct B/s, KB/s, MB/s, GB/s
      formatting, a useful empty state, and the shared chart components.
- [ ] CPU/RAM/Disk/Network colors are distinct, stable, and readable in both
      themes.
- [ ] The available-memory card and history sample table are absent; persisted
      sample storage/API is retained.
- [ ] Existing targeted tests pass; no new external dependency or mock data.

### Out of scope

- Host-wide metrics when the daemon runs in a container. Report the daemon's
  network namespace so its observed scope is explicit.
- Network capacity/saturation health labels, since no interface capacity or
  meaningful universal threshold is available.
- Removal of the raw-samples storage or endpoint.
- Changes to telemetry tabs other than hiding the global range selector while
  the hardware tab is active.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/telemetry/hardware.go` | `HardwareReading` and background collector; currently persists CPU, memory, and disk fields. |
| `internal/telemetry/hardware_linux.go` | `SystemHardwareSource`; reads cgroup CPU/memory and data-directory filesystem, no network counters. |
| `internal/telemetry/hardware_test.go` | Collector tests using fake source/store; natural place to assert network readings persist and null values remain null. |
| `internal/channelstore/migrate.go` | Version 28 creates `hardware_resource_samples`; add a forward-only migration, do not edit v28. |
| `internal/channelstore/hardware_resources.go` | Insert/read/page/prune sample queries and nullable mapping. |
| `internal/channelstore/hardware_resources_test.go` | SQLite persistence, null, ordering, retention tests. |
| `internal/gateway/stats_hardware.go` | Protected current/history/summary/sample endpoints, aggregation and summary. |
| `internal/gateway/stats_hardware_expanded_test.go` | Hardware route/API contract and current-history separation tests. |
| `docs/openapi.yaml`, `docs/operational_stats_openapi_test.go` | Standalone API contract and hardware route schema assertions. |
| `web/apps/web/app/lib/types.ts` | Hardware point/dashboard/summary frontend DTOs. |
| `web/apps/web/app/routes/_panel/stats.tsx` | Page-level range, hardware live polling, history queries/charts/table and layout. |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | Static hardware dashboard assertions. |
| `web/packages/ui/src/components/chart.tsx` | Existing shadcn/ui Recharts wrappers used by current hardware charts. |
| `web/packages/ui/src/styles/globals.css` | Current monochrome `--chart-*` tokens in light/dark themes. |

### Symbols and contracts

- `HardwareSource.Read(context.Context) (HardwareReading, error)` supplies both
  live HTTP reads and the collector; extend its reading with nullable RX/TX
  bytes-per-second fields.
- `HardwareCollector.Collect` maps the source reading into
  `channelstore.HardwareResourceSample`; extend the sample/store mapping without
  changing read-triggered persistence (live endpoint must remain read-only).
- `SystemHardwareSource.Read` is Linux-only. `/proc/net/dev` is scoped to the
  process network namespace. `readCgroupCPUUsage` and `readFilesystem` already
  follow the source-local OS reader pattern.
- `Store.RecordHardwareResourceSample`, `HardwareResourceSamples`,
  `HardwareResourceSamplesPage`, and `PruneHardwareResourceSamples` are the
  persistent history seam. Add nullable columns using a new migration.
- `hardwareResourceStats` enforces `stats.view_hardware` before reading data.
  `/current` reads the source; `/history` is bucketed to at most 120 points;
  `/summary` summarizes raw samples; `/samples` serves the table being removed
  from the UI but remains a documented API.
- `HardwareSummary` owns independent `live`/`liveSeries` and `history` state.
  Its live interval is 5 seconds; history requests are driven by its own range.
  The page-level selector drives general connection history and currently
  remains visible on every tab.
- The shared `ChartContainer`, `ChartTooltip`, and `ChartTooltipContent` are
  already in use for hardware. Existing `--chart-1..5` variables are gray in
  both themes.

### Dependencies and call paths

- `cmd/telesync/runtime.go` → `NewSystemHardwareSource(dataDir)` → one shared
  source injected into `HardwareCollector` and gateway → background collection
  → `HardwareResourceSample` → SQLite.
- `/api/v1/local/stats/hardware/current` → `HardwareSource.Read` (no write);
  `/history` and `/summary` → SQLite samples → aggregate/summary DTO.
- React `StatsContent` → `HardwareSummary`: current polls independently;
  historical range triggers history and summary; raw-samples endpoint is only
  used for the removed table.

### Graphify findings

- Graph stats reports 12,408 nodes, 57,031 edges, 32 communities (92% extracted).
- Queries located daemon wiring, hardware store/gateway, and Stats route
  components; source verification above confirms the current code paths.
- Graphify reflects the available worktree graph, but exact alignment with
  `baseline_commit` cannot be established: the repository is extensively dirty,
  and the relevant hardware implementation files are untracked at that commit.

### Constraints that apply

- Prepare workflow: add behavior-first tests, verify genuine Red, write handoff,
  then stop. No production implementation before this handoff is explicitly
  approved by name.
- Preserve null for unavailable readings. Reads do not write. Schema changes
  require a new migration. Route/response changes require OpenAPI updates and
  contract tests.
- Preserve `stats.view_hardware`, admin RTL, existing tabs, design system and
  current user/generated work. No external chart package or service.
- `gofmt -l .` and full Go tests previously reported broad unrelated failures
  in this dirty tree; do not claim a clean baseline.

### Unknowns / risks

- `/proc/net/dev` provides namespace-visible interface counters, not host
  counters. Multiple visible non-loopback interfaces are summed; topology may
  include virtual interfaces, and per-interface capacity is unavailable.
- First collection after startup cannot compute a rate until a prior counter
  exists. Historical Network will remain null until subsequent valid samples.
- The existing history handler loads all raw samples before aggregation. At
  default 60-second sampling, 30 days is bounded (~43,200 samples), but measure
  before changing aggregation/storage behavior; do not load unbounded data.
- Existing default hardware range is 24h. The top-level range also serves
  Telegram statistics, so hide it only on hardware rather than removing it
  globally.
- Existing checkout has many modified/deleted/untracked files, including the
  preceding hardware implementation, OpenAPI document and generated assets.
  No clean-baseline comparison is available; preserve them.

## D. Implementation plan

1. **`internal/telemetry/hardware_linux.go`** — parse `/proc/net/dev`, sum each
   non-loopback interface's RX/TX byte counters, and calculate nullable
   bytes/second using counter/time deltas. Guard first sample, reset, malformed
   input, non-monotonic clock, and overflow; add parser/rate tests with supplied
   fixture text and a fake clock. Keep the source scoped to its network
   namespace.
2. **`internal/telemetry/hardware.go`, `internal/channelstore/migrate.go`,
   `internal/channelstore/hardware_resources.go`** — add nullable RX/TX fields
   to readings/samples, collector mapping, and SQLite using migration 29; update
   insert/select/page/scan/prune test coverage. Keep nulls and old rows valid.
3. **`internal/gateway/stats_hardware.go`** — expose RX/TX byte rates on live
   and history points and add RX/TX statistical summaries; include both
   directions in existing bounded buckets, preserving gaps/nulls.
4. **`docs/openapi.yaml`, `docs/operational_stats_openapi_test.go`** — document
   the new response and unit/scope semantics and assert schemas/fields.
5. **`web/apps/web/app/lib/types.ts`, `web/apps/web/app/routes/_panel/stats.tsx`**
   — hide global range selector on hardware tab; retain exactly one range
   selector inside the history section; remove available-memory card and sample
   table UI/fetch/state while retaining API/storage; add current table RX/TX,
   live rolling and historical dual-series network charts, summary rows, null
   states, tooltip formatting, and shared distinct CPU/RAM/Disk/Network colors.
   Keep live polling/manual update independent from history requests.
6. **`web/apps/web/app/routes/_panel/stats.test.tsx` and focused Go tests** —
   assert range-control placement, omitted UI sections, network data/series,
   null handling and live/history separation; run focused test/build commands,
   then broader regression and document dirty-tree failures.

### Must not change

- Existing applied schema migration 28, official API permission behavior,
  other statistics tabs, or current live read-only semantics.
- The `/samples` API/storage contract solely because its UI table is removed.
- Embedded/generated panel assets unless the approved implementation workflow
  explicitly validates and updates them.
- Existing dirty or untracked user work.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/telemetry/hardware_test.go` | `TestHardwareCollectorPersistsNetworkRatesAndKeepsMissingRatesNull` | Source-to-sample mapping and unavailable values. | FAIL (new fields absent) | `go test ./internal/telemetry -run TestHardwareCollectorPersistsNetworkRatesAndKeepsMissingRatesNull -count=1` |
| `internal/telemetry/hardware_linux_test.go` | `TestParseNetworkDeviceCountersAggregatesNonLoopbackInterfaces` and `TestNetworkRatesRequireTwoValidMonotonicSamples` | Counter aggregation; reset/normal rate behavior. | FAIL (parser/rate behavior absent) | `go test ./internal/telemetry -run 'Test(ParseNetworkDeviceCounters|NetworkRatesRequireTwoValidMonotonicSamples)' -count=1` |
| `internal/channelstore/hardware_resources_test.go` | `TestHardwareResourceSamplesPersistAndPrune` | Persist/read nullable RX/TX across SQLite migration. | FAIL (new sample fields absent) | `go test ./internal/channelstore -run TestHardwareResourceSamplesPersistAndPrune -count=1` |
| `internal/gateway/stats_hardware_expanded_test.go` | `TestHardwareNetworkRatesExposeLiveHistoryAndSummary` | Current/history/summary API has rates and nulls. | FAIL (new response fields absent) | `go test ./internal/gateway -run TestHardwareNetworkRatesExposeLiveHistoryAndSummary -count=1` |
| `docs/operational_stats_openapi_test.go` | `TestHardwareOpenAPIDocumentsNetworkRatesAndNamespaceScope` | API contract describes network rate fields, units and namespace scope. | FAIL (new schema properties absent) | `go test ./docs -run TestHardwareOpenAPIDocumentsNetworkRatesAndNamespaceScope -count=1` |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | `hardware tab renders separate live and historical resource dashboards` | One hardware range selector; network shown; redundant sections absent. | FAIL (current markup has extra selector/card/table and no network). | `node scripts/test-panel.mjs` in `web/apps/web` |

## F. Red-phase evidence

- Only tests and this handoff were changed. `git diff --check` passes.
- `go test ./internal/telemetry -run 'TestHardwareCollector(PersistsNetworkRatesAndKeepsMissingRatesNull|DoesNotInventUnavailableMetrics)|Test(ParseNetworkDeviceCounters|NetworkRatesRequireTwoValidMonotonicSamples)' -count=1`
  exits 1 at compile time because the expected nullable network fields are
  absent from `HardwareReading` and `HardwareResourceSample`. The exact missing
  fields are `NetworkRXBytesPerSecond` and `NetworkTXBytesPerSecond`.
- `go test ./internal/channelstore -run TestHardwareResourceSamplesPersistAndPrune -count=1`
  exits 1 at compile time because `HardwareResourceSample` has no network fields.
- `go test ./internal/gateway -run TestHardwareNetworkRatesExposeLiveHistoryAndSummary -count=1`
  exits 1 at compile time because the live source and persisted sample DTOs have
  no network fields.
- `go test ./docs -run TestHardwareOpenAPIDocumentsNetworkRatesAndNamespaceScope -count=1`
  exits 1 on four genuine contract assertions: RX property, TX property,
  bytes-per-second units, and network-namespace scope are undocumented.
- `node scripts/test-panel.mjs` in `web/apps/web` exits 1: 246 tests pass and
  the new hardware assertion fails because the rendered hardware dashboard has
  no Network row/chart. The test stops at that missing label, so its later
  assertions are not yet observed against the old markup.
- The Linux parser/rate test file is added, but Go package compilation stops on
  the absent DTO fields above before those assertions can execute. This is a
  compile-time Red for the specified contract, not evidence that parser
  behavior has been implemented.
- A compile-time Red is acceptable only for the explicit new nullable fields
  `NetworkRXBytesPerSecond` / `NetworkTXBytesPerSecond` on
  `telemetry.HardwareReading`, `channelstore.HardwareResourceSample`, and the
  corresponding JSON/API/TypeScript DTOs; the Linux parser/rate helper contract
  is documented in §D and §E.
- No production code is changed during preparation.

## G. Implementation instructions

1. Verify the user explicitly approved this handoff by name; otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`. Load API documentation and admin UI skills.
3. Confirm baseline commit exists; preserve unrelated tree state; rerun §F Red.
4. Implement §D in order with behavior-first TDD. Add a forward-only SQLite
   migration and synchronize API/OpenAPI contracts.
5. Validate Linux rate logic with deterministic fixtures/fake clock; do not
   claim host metrics or live container metrics not actually verified.
6. Update `STATE.md` and append `LOG.md` only after implementation/validation;
   record test/build failures honestly.

## H. Validation

- Targeted: the §E Go tests; `go test ./internal/telemetry ./internal/channelstore ./internal/gateway -run 'Hardware|Network' -count=1`; relevant docs OpenAPI tests.
- Frontend: `node scripts/test-panel.mjs`, `npm run typecheck`, and `npm run build` in `web/apps/web`; UI package typecheck in `web/packages/ui`.
- Regression/static: `go test ./... -count=1`, `go vet ./...`, `go build ./...`, scoped `gofmt`, Prettier, and `git diff --check`.
- OpenAPI: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs|Hardware' -count=1`.
- Done only when the acceptance criteria are verified and §I/§J record actual
  outcomes; sandbox skips and unverified live metrics are not passes.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed (full `go test ./... -count=1` exceeded the
      120-second timeout and reported canonical local-channel OpenAPI failures
      before termination)
- [x] Scoped validation complete

## J. Final notes

Implementation is complete and the named handoff was explicitly approved.
Migration 29 adds nullable network RX/TX byte-rate columns; Linux samples real
non-loopback `/proc/net/dev` counters and emits rates only after valid monotonic
deltas. Live reads and the daemon collector use separate source instances so
five-second polling cannot alter the collector's rate baseline. SQLite,
hardware current/history/summary APIs, OpenAPI, TypeScript DTOs, and the Persian
hardware dashboard now carry the rates. The hardware tab has one historical
range selector; the live section remains independently refreshed. The
available-memory card and raw-samples table were removed from the UI while API
and storage remain.

Focused telemetry/channelstore/gateway network tests pass, including persistence
across store reopen and network summary/history aggregation; focused OpenAPI
contract tests pass. Panel tests, web typecheck/build, UI-package typecheck,
scoped Prettier, `go vet ./...`, `go build ./...`, scoped Linux/arm64 telemetry
cross-compilation, `cmd/telesync` tests, and `git diff --check` pass. The broader
OpenAPI command still fails the existing canonical local-channel route
assertions. Full `go test ./... -count=1` exceeded its 120-second timeout and
was terminated (SIGTERM); the canonical-route docs failures appeared before
termination, while `cmd/telesync` and numerous packages passed. No complete
repository-wide Go test pass is claimed. No browser or live Linux/container
metrics were verified.
Embedded panel assets were not rebuilt because the generated directory contains
extensive dirty/untracked work; preserve it. The worktree remains heavily dirty,
so broad failures cannot be attributed to this change without a clean-baseline
comparison.
