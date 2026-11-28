---
task_id: redesign-hardware-monitoring-dashboard
title: Redesign Statistics hardware as live and historical monitoring
status: IMPLEMENTING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Redesign Statistics hardware as live and historical monitoring

## A. Metadata

Implementation requires an explicit user instruction naming
`.agents/handoffs/redesign-hardware-monitoring-dashboard.md`.

## B. Requirements

### Problem

The authorized `/admin/stats?tab=hardware` view shows simple cards and a short
list of persisted observations. Its one hardware endpoint returns the most
recent stored sample and a downsampled range; it does not provide a fresh live
reading, summary statistics, custom time ranges, or pageable/sortable raw
samples.

### Desired behavior

- Keep the existing hardware tab and its independent `stats.view_hardware`
  permission.
- Render distinct real-time and historical resource sections in that tab.
- Provide fresh CPU, memory, and Telesync data-filesystem readings, with null
  values preserved when a metric is unavailable. Keep live reads independent of
  persistence and share the runtime source/collector rather than starting one
  per request.
- Poll live readings every five seconds only while the authorized hardware tab
  is active; offer manual refresh, report last success and stale/disconnected
  status, and keep a bounded five-minute rolling chart window.
- Use shadcn/ui Chart components (ChartContainer, ChartTooltip and related
  components) backed by the already-installed Recharts dependency. Do not keep
  direct Recharts chart composition in the Statistics route.
- Keep historical range controls independent of live polling; support 1h, 6h,
  12h, 24h, 7d, 30d and start/end date-time selection, defaulting to 24h.
- Show three historical charts, real-sample min/mean/max/latest summaries and a
  server-paged sortable observations table. Compute statistics from valid raw
  samples, not from chart-downsampled points.
- Change the background historical collector default from 30s/90d to 60s/30d,
  make both settings configurable using repository config conventions, and
  preserve daemon-owned background collection.
- Preserve auth, error envelopes, OpenAPI, data retention guarantees and all
  other Statistics tabs.

### Acceptance criteria

- [ ] Hardware tab has independent real-time and historical sections.
- [ ] Live readings come from the current process/container environment, not the
  latest SQLite sample; logical CPU count, available memory and Telesync
  data-volume capacity are represented when measurable.
- [ ] Linux/container readings honor cgroup limits and use the data-directory
  filesystem without aggregating unrelated or duplicate mounts.
- [ ] Live API reads share one source and never create additional historical
  samples or collectors.
- [ ] Five-second polling stops when the hardware tab is inactive/unmounted;
  successful timestamps, stale state, recovery and manual refresh are visible.
- [ ] Realtime charts retain only five minutes, preserve gaps, and CPU axis is
  bounded 0–100.
- [ ] Historical ranges are independent, include custom UTC start/end, and
  default to 24h.
- [ ] Historical charts have time/value tooltips; CPU, RAM and disk colors are
  consistent; custom history is server-downsampled with bounded points.
- [ ] Min/mean/max/latest use valid original samples; null observations do not
  become zero.
- [ ] Historical observations have server-side pagination, sortable supported
  metrics, and newest-first default order.
- [ ] UI is Persian RTL/responsive and uses official shadcn/ui chart primitives,
  shared table/select/date/calendar/skeleton patterns and existing theme/font.
- [ ] The UI distinguishes initial loading, empty history, partial metric gaps,
  and request failures without losing stale usable values.
- [ ] History continues collecting without an open panel, survives restart, and
  expires at configured retention.
- [ ] API permission remains `stats.view_hardware`; OpenAPI and tests accurately
  document every route and query parameter.
- [ ] Relevant collector, store, gateway/OpenAPI and panel tests pass; unrelated
  Statistics tabs and repository regressions are checked.

### Out of scope

- New sidebar destination, external monitoring infrastructure, third-party
  chart library, or redesign of non-hardware Statistics tabs.
- Changing the existing independent Statistics permission model.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | Statistics route, tab UI, current range, current hardware cards/sample list; currently imports Recharts primitives directly. |
| `web/apps/web/app/lib/types.ts` | Current hardware point/dashboard DTOs. |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | Panel runner's Stats tests; extended with a dashboard Red assertion. |
| `web/apps/web/scripts/test-panel.mjs` | Includes `stats.test.tsx` in the panel suite. |
| `web/apps/web/package.json` | Recharts is an existing web-app dependency; shared UI has no ChartContainer. |
| `web/packages/ui/src/components/` | Shared Card, Select, Table and UI primitives; no ChartContainer implementation found. |
| `internal/telemetry/hardware.go` | Background collector; current defaults are 30s and 90d; source and store are injected. |
| `internal/telemetry/hardware_linux.go` | cgroup-v2 CPU delta/memory and filesystem containing configured data directory. |
| `internal/telemetry/hardware_other.go` | Unsupported-platform source returns nil metrics. |
| `cmd/telesync/runtime.go` | Creates one hardware collector and runs it as a daemon background runner. |
| `internal/channelstore/hardware_resources.go` | SQLite sample writes, range reads, pruning. |
| `internal/channelstore/migrate.go` | Migration 28 creates samples and timestamp index. |
| `internal/gateway/stats_hardware.go` | Permission-protected range endpoint; `current` is the last stored sample. |
| `internal/gateway/stats_hardware_test.go` | Existing independent-permission API coverage. |
| `internal/gateway/stats_hardware_expanded_test.go` | New Red test for current/history/summary/paged-sample API routes. |
| `internal/telemetry/hardware_test.go` | Existing collector tests; extended with defaults Red test. |
| `docs/openapi.yaml` | Standalone API contract and existing basic hardware route/schema. |
| `docs/operational_stats_openapi_test.go` | Existing hardware OpenAPI assertion. |
| `.agents/memory/STATE.md`, `.agents/memory/LOG.md` | Current snapshot records migration-28 collector and known verification limits. |

### Symbols and contracts

- `telemetry.NewHardwareCollector(HardwareCollectorConfig)` defaults interval
  and retention when values are nonpositive; runtime currently supplies neither.
- `SystemHardwareSource.Read(context.Context)` returns cgroup CPU percentage,
  memory used/limit and `Statfs` usage for `cfg.Runtime.DataDir`; unsupported
  platforms return nils. Current DTO does not expose logical CPU count or
  available memory.
- `Store.HardwareResourceSamples(ctx, from, to)` reads all matching original
  samples in ascending time order. The schema already has nullable metric
  columns and a timestamp index.
- `GET /api/v1/local/stats/hardware?range=...` is protected by
  `stats.view_hardware`; it returns `{hardware:{range,sampled_at,current,series}}`.
  Its `current` value is persisted history, not a live sample.
- `StatsRoute` loads current hardware history as part of route loading;
  `StatsContent` renders three cards and up to twelve cards for sample history.
- Recharts is an app dependency, but official shadcn ChartContainer and tooltip
  wrappers are absent in shared UI. Add wrappers on the existing dependency.

### Dependencies and call paths

- `cmd/telesync.runDaemon` → `telemetry.NewHardwareCollector` → daemon
  `RunnerGroup` → one periodic `Collect` → source `Read` + prune/persist via
  `channelstore.Store`.
- Statistics loader → `GET /local/stats/hardware?range=...` → gateway
  `hardwareResourceStats` → `HardwareResourceSamples` → current/series response.
- Proposed live route must invoke a runtime-injected shared source, not the
  collector's persistence method. The same source instance can be shared with
  the collector; CPU delta state already has a mutex.
- Proposed history, summary and samples endpoints must authorize with the same
  `stats.view_hardware` permission before storage reads.

### Graphify findings

- `graphify_graph_stats` reports 12,408 nodes, 57,031 edges and 32 communities.
- Targeted queries located telemetry, storage, gateway, Stats route and test
  areas, but broad results were noisy/truncated; source files were read to
  verify load-bearing facts.
- Graph JSON freshness against current HEAD is not independently confirmed.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit approval
  naming this handoff. Follow `.agents/skills/tdd-go/SKILL.md` and
  `.agents/skills/telesync-admin-ui/SKILL.md`.
- For route/schema changes, follow `.agents/skills/api-documentation/SKILL.md`
  and update `docs/openapi.yaml` plus contract tests.
- Preserve independent hardware permission; null means unavailable, never
  zero. Reads must not write or trigger external operations. Use daemon
  background collection, SQLite and UTC timestamps.
- Preserve the extensive dirty/untracked tree, including embedded panel files.
  Do not run the mirror/prune build script without checking its effects.

### Unknowns / risks

- Current app config has no hardware interval/retention settings. Choose names
  and validation using existing appconfig JSON patterns; no names are
  established by current code.
- Confirm custom range wire format and maximum span. Proposed API uses RFC3339
  UTC `from`/`to`; empty, invalid or reversed ranges should be 400.
- For sorted pages, whitelist metric sort keys, cap `per_page` at 100 and never
  interpolate raw user input into SQL.
- `SystemHardwareSource` is Linux/cgroup-v2 specific. Unsupported platforms
  should remain null unless a real tested source is added.
- API and background sample reads both inspect CPU counters; use the shared
  source to keep deltas coherent. Never create a source per request.
- Date picker/calendar primitives are not currently in shared UI; determine
  whether existing Base UI/shadcn dependencies support a small shared
  implementation before adding any dependency.
- Existing dirty OpenAPI, Stats, migration, collector and embedded assets may
  be concurrent user work; recheck `git status` before each edit.

## D. Implementation plan

1. **`internal/telemetry/hardware.go`, `hardware_linux.go`, `hardware_other.go`**
   — Extend live reading DTO with logical CPU count and available-memory
   information, preserving nil when unsupported. Keep cgroup limits and
   `DataDir` filesystem source; use one injected/shared source instance.
2. **`internal/appconfig` and `cmd/telesync/runtime.go`** — Add validated,
   documented sample interval and retention settings following config
   conventions, defaulting to 60s and 30d; inject them into the single
   background collector. Keep periodic pruning and SQLite persistence.
3. **`internal/gateway` and `internal/channelstore`** — Add protected live read,
   history/downsample, raw-sample page/sort and summary endpoints under
   `/api/v1/local/stats/hardware`; share permission and error envelope. Compute
   summaries from valid original rows. Keep bounded history reads and existing
   indexed UTC schema; add a migration only if new persisted fields/indexes are
   proven necessary.
4. **Gateway/store/config tests, `docs/openapi.yaml`, contract tests** — Cover
   auth, fresh-vs-stored values, range validation, downsampling, null metrics,
   summary validity, pagination/sort, retention configuration and OpenAPI.
5. **`web/packages/ui/src/components/chart.tsx` and exports** — Add official
   shadcn/Recharts chart primitives using existing dependency and theme colors.
6. **`web/apps/web/app/lib/types.ts` and `stats.tsx`** — Add typed DTOs and
   separate live/history state. Add active-tab-only 5-second polling with
   cleanup, manual refresh, last-success/stale status, capped five-minute
   rolling points, and independent history range state with presets/custom
   date-time. Replace old cards with charts, status table, summary and
   DataTable/DataPagination. Preserve gaps, errors, empty/loading states,
   Persian formatting and other tabs.
7. **Tests and validation** — Extend store/collector/runtime/API/OpenAPI/panel
   coverage; run focused tests, full Go tests, vet/build, web typecheck, relevant
   panel tests and web build, scoped formatting and `git diff --check`. Report
   existing dirty-tree failures separately; unit tests do not imply live
   deployment/browser verification.

### Must not change

- Other tabs, permission model, Statistics navigation/sidebar, unrelated APIs,
  worker/Telegram behavior, WordPress behavior, or historical data.
- Do not replace unavailable values with zero, seed mock data, write samples
  from live/UI reads, or aggregate unrelated filesystem mounts.
- Do not add external services or another charting library.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/telemetry/hardware_test.go` | `TestHardwareCollectorDefaultsToSixtySecondSamplingAndThirtyDayRetention` | Pin requested sampling/retention defaults. | FAIL (genuine assertions) | `go test ./internal/telemetry -run TestHardwareCollectorDefaultsToSixtySecondSamplingAndThirtyDayRetention -count=1` |
| `internal/gateway/stats_hardware_expanded_test.go` | `TestHardwareStatisticsExposesSeparateLiveHistorySummaryAndPagedSamples` | Require separate current, history, summary and paged sample API routes. | FAIL (four routes return 404) | `go test ./internal/gateway -run TestHardwareStatisticsExposesSeparateLiveHistorySummaryAndPagedSamples -count=1` |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | `hardware tab renders separate live and historical resource dashboards` | Require independent dashboard sections and chart/table concepts. | FAIL (missing first section label) | `cd web/apps/web && node scripts/test-panel.mjs` |

## F. Red-phase evidence

- `go test ./internal/telemetry -run TestHardwareCollectorDefaultsToSixtySecondSamplingAndThirtyDayRetention -count=1`
  exited 1:
  ```
  sampling interval = 30s, want 60s
  retention = 2160h0m0s, want 30d
  ```
  Test compiles; current defaults contradict requested behavior.
- `go test ./internal/gateway -run TestHardwareStatisticsExposesSeparateLiveHistorySummaryAndPagedSamples -count=1`
  exited 1. Four proposed routes (`/current`, `/history`, `/summary`,
  `/samples`) each return 404 instead of 200.
- `cd web/apps/web && node scripts/test-panel.mjs` exited 1; 246 tests passed
  and the new assertion failed:
  ```
  hardware dashboard is missing منابع در لحظه
  ```
- `git diff --check` passed after test-only edits.
- No production code was changed.

## G. Implementation instructions

1. Verify approval explicitly names this handoff; otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file,
   `.agents/skills/tdd-go/SKILL.md`,
   `.agents/skills/telesync-admin-ui/SKILL.md`, and
   `.agents/skills/api-documentation/SKILL.md`.
3. Recheck the dirty tree and rerun the three Red commands in §F.
4. Execute §D in order. Keep endpoint DTOs consistent with source and OpenAPI;
   do not silently alter other tabs.
5. Record actual validation and limitations below.

## H. Validation

- Targeted: all §E commands plus added store/runtime/OpenAPI tests.
- Regression: `go test ./... -count=1`; `npm run typecheck` in `web/`; focused
  and full relevant frontend tests/build.
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, scoped Prettier and
  `git diff --check`.
- API: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs|Hardware' -count=1`.
- Done only when behavior, tests, regression checks and §J notes are accurate.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented the live/history dashboard and four protected API paths. Collector
defaults are now 60s/30d with validated runtime settings; the shared Linux source
is injected into both the one background collector and gateway. SQLite pages
whitelist sort keys, and history summaries use original persisted samples.
OpenAPI, config docs, shared Recharts chart wrappers, typed UI, date range
controls, polling state, charts, summary table and paginated observations were
updated.

Verified: all three §E Red tests now pass, along with focused hardware
telemetry/store/config/gateway/OpenAPI tests, `web` typecheck, 247/247 panel
tests, UI package typecheck, web production build, Go vet/build, scoped
Prettier, and `git diff --check`. Full `go test ./... -count=1` failed in
existing dirty-tree docs/channel OpenAPI, broad gateway authorization/routes,
automation, and gotdclient tests; the run also caught an accidental 12h addition
to the unrelated connection-telemetry range enum. That enum was restored, and
the focused connection/hardware OpenAPI contract tests now pass. The broader
docs suite still fails on existing canonical local-channel path assertions; no
clean baseline was available. `gofmt -l .` reports pre-existing unrelated files.
No browser, live daemon/container metric, or generated embedded-panel mirror was
verified. Preserve the extensively dirty/untracked tree and generated assets.
